// Package server serves the dashboard web UI: panels defined by the graphs
// config, refreshed in place by htmx polling panel fragments from this
// server, which fetches metric data from the agent server-side.
package server

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

//go:embed templates/*.tmpl
var templatesFS embed.FS

// Panel body states.
const (
	stateChart              = "chart"
	stateNoData             = "nodata"
	stateError              = "error"
	stateDynamicNotice      = "dynamic-notice"
	stateDynamicUnavailable = "dynamic-unavailable"
)

// connectivity records the last metric load and its source for the banner.
// A discovery failure is reported separately by the request that sees it.
type connectivity struct {
	mu       sync.Mutex
	sourceID string
	ok       bool
}

func (c *connectivity) set(sourceID string, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sourceID = sourceID
	c.ok = ok
}

func (c *connectivity) failed(sourceID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sourceID == sourceID && !c.ok
}

// Server renders the dashboard and proxies metric data from the agent.
type Server struct {
	cfg          config.SystemConfig
	graphs       []config.Graph
	client       *agent.Client
	log          *slog.Logger
	now          func() time.Time
	conn         connectivity
	tmpl         *template.Template
	webHost      string
	agentHost    string
	dynamicSlots chan struct{}
}

// NewServer creates the dashboard server. The agent client must be
// preconfigured with the agent address and timeout.
func NewServer(cfg config.SystemConfig, graphs []config.Graph, client *agent.Client, log *slog.Logger) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}
	tmpl, err := template.New("").Funcs(template.FuncMap{"trimSpace": strings.TrimSpace}).ParseFS(templatesFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	webHost, err := os.Hostname()
	if err != nil || webHost == "" {
		webHost = "Unknown"
	}
	return &Server{
		cfg:          cfg,
		graphs:       graphs,
		client:       client,
		log:          log,
		now:          func() time.Time { return time.Now().UTC() },
		tmpl:         tmpl,
		webHost:      webHost,
		agentHost:    agent.FormatEndpoint(cfg.Agent.Host, cfg.Agent.Port),
		dynamicSlots: make(chan struct{}, dynamic.MaxConcurrentHistories),
	}, nil
}

// Handler returns the routed HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleDashboard)
	mux.HandleFunc("GET /chart", s.handleChart)
	mux.HandleFunc("GET /panels/{name}", s.handlePanel)
	mux.HandleFunc("GET /banner", s.handleBanner)
	mux.Handle("GET /static/", staticHandler())
	return mux
}

type panelView struct {
	UpdatedAt               string
	Legend                  template.HTML
	Presets                 []string
	RangeValue, WindowLabel string
	Graph                   config.Graph
	PanelURL                string
	ChartURL                string
	Interval                string
	State                   string
	Compact                 bool
	Chart                   template.HTML
	ZoomData                template.JS
	DynamicZoomData         template.JS
	Message                 string
	ShowAllDynamicSeries    bool
	dynamicFilter           string
}

type dashboardView struct {
	RefreshValue, DefaultRefresh, UpdatedAt string
	RefreshSeconds, DefaultRefreshSeconds   float64
	Presets                                 []string
	RangeValue                              string
	RangeFrom, RangeTo                      string
	Interval                                string
	WebEndpoint, AgentHost                  string
	Source                                  sourceView
	Panels                                  []panelView
	SingleChart                             bool
	PageTitle                               string
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	s.renderDashboard(w, r, s.graphs, false)
}

// renderDashboard fetches initial panel content concurrently so a slow
// agent cannot serialize the page's data requests.
func (s *Server) renderDashboard(w http.ResponseWriter, r *http.Request, graphs []config.Graph, singleChart bool) {
	q := r.URL.Query()
	interval := refreshInterval(q, s.cfg.Refresh.EffectiveInterval())
	global := dashboardRange(q)
	now := s.now().UTC()
	scope, views := s.loadDashboardSource(r, graphs, interval, q, global, now)
	q.Del("source")
	if scope.ID != "" {
		q.Set("source", scope.ID)
	} else if !scope.Follow {
		// Keep an unavailable explicit pin in navigation. An invalid pin
		// stays invalid even if the hidden link's target is opened directly.
		q.Set("source", scope.requestedID)
	}
	for i := range views {
		views[i].ChartURL = chartViewURL(views[i].Graph.Name, q, views[i].dynamicFilter)
	}

	title := "YAMA Dashboard"
	if singleChart {
		views[0].PanelURL = views[0].ChartURL
		if scope.ID == "" {
			// A discovery probe is unbound. Leave the browser URL pinned.
			q.Del("source")
			views[0].PanelURL = chartViewURL(graphs[0].Name, q, views[0].dynamicFilter)
		}
		title = graphs[0].Name + " — YAMA"
	}
	var from, to string
	if global.preset == "" {
		from = global.from.Format(time.RFC3339Nano)
		to = global.to.Format(time.RFC3339Nano)
	}
	webEndpoint := s.webHost
	if addr, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); ok && addr != nil {
		webEndpoint = agent.FormatEndpoint(s.webHost, addr.Port)
	}
	s.render(w, http.StatusOK, "dashboard.tmpl", dashboardView{
		Interval:     interval.String(),
		RefreshValue: refreshValue(interval), DefaultRefresh: refreshValue(s.cfg.Refresh.EffectiveInterval()),
		RefreshSeconds: interval.Seconds(), DefaultRefreshSeconds: s.cfg.Refresh.EffectiveInterval().Seconds(), UpdatedAt: now.Format(time.RFC3339Nano),
		WebEndpoint: webEndpoint,
		AgentHost:   s.agentHost,
		Source:      scope,
		Presets:     presets,
		RangeValue:  global.value(),
		RangeFrom:   from,
		RangeTo:     to,
		Panels:      views,
		SingleChart: singleChart,
		PageTitle:   title,
	})
}

// handlePanel returns one panel body fragment: chart, no-data, or error
// state. The persistent panel body polls for this content. Each result
// updates the connectivity state that drives the banner.
func (s *Server) handlePanel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	name := r.PathValue("name")
	g, ok := s.findGraph(name)
	if !ok {
		http.Error(w, "unknown panel", http.StatusNotFound)
		return
	}
	s.renderPanel(w, r, g)
}

func (s *Server) renderPanel(w http.ResponseWriter, r *http.Request, g config.Graph) {
	id, ok := s.fragmentSource(w, r, false)
	if !ok {
		return
	}
	q := r.URL.Query()
	views, conflict := s.fetchPanels(r.Context(), []config.Graph{g}, s.cfg.Refresh.EffectiveInterval(), q, r.URL.RawQuery, dashboardRange(q), s.now().UTC(), id)
	if conflict != nil {
		writeSourceConflict(w, conflict.CurrentID)
		return
	}
	if views[0].State != stateDynamicUnavailable {
		s.conn.set(id, views[0].State != stateError)
	}
	w.Header().Set(source.IDHeader, id)
	s.render(w, http.StatusOK, "panelbody.tmpl", views[0])
}

// handleBanner returns the connectivity banner fragment: a visible
// indication when the agent is unreachable, empty when healthy.
func (s *Server) handleBanner(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id, ok := s.fragmentSource(w, r, true)
	if !ok {
		return
	}
	w.Header().Set(source.IDHeader, id)
	s.render(w, http.StatusOK, "banner.tmpl", bannerView{BackendDown: s.conn.failed(id)})
}

// fetchPanels shares one source and cancellation context across the load.
// A verified conflict invalidates the entire set, even if a series succeeded.
func (s *Server) fetchPanels(ctx context.Context, graphs []config.Graph, interval time.Duration, q url.Values, rawQuery string, global timeRange, now time.Time, sourceID string) ([]panelView, *agent.SourceConflict) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	views := make([]panelView, len(graphs))
	var wg sync.WaitGroup
	for i, graph := range graphs {
		wg.Go(func() {
			views[i] = s.fetchPanel(ctx, cancel, graph, interval, q, rawQuery, global, now, sourceID)
		})
	}
	wg.Wait()
	var conflict *agent.SourceConflict
	errors.As(context.Cause(ctx), &conflict)
	return views, conflict
}

// fetchPanel builds the panel view for one graph, fetching every series'
// points for the effective display window from the agent concurrently. Any
// series fetch failing marks the panel as error; a chart renders when at
// least one series has data in the window.
func (s *Server) fetchPanel(ctx context.Context, cancel context.CancelCauseFunc, g config.Graph, interval time.Duration, q url.Values, rawQuery string, selected timeRange, now time.Time, sourceID string) panelView {
	value := "inherit"
	if override, ok := readRange(q, "p."+g.Name+"."); ok {
		selected = override
		value = selected.value()
	}
	var filter dynamicFilter
	if g.Family != "" {
		filter = readDynamicFilter(q, rawQuery, g.Name, g.Family)
	}
	view := panelView{
		Graph:         g,
		PanelURL:      selected.panelURL(g.Name, sourceID, filter.value),
		Presets:       presets,
		RangeValue:    value,
		WindowLabel:   selected.label(),
		Interval:      interval.String(),
		State:         stateError,
		Compact:       compactMode(q, g.Name),
		dynamicFilter: filter.value,
	}
	if sourceID == "" {
		return view
	}
	from, to := selected.bounds(now)
	prefix := g.SharedMetricPrefix()
	window := chart.Options{
		From: from, To: to, Panel: g.Name, CompactYAxis: view.Compact,
		Columns: g.ColumnChart, StackColumns: g.ColumnChart && prefix != "",
		FamilyLines: g.FamilyLines, Rate: g.Rate, Thresholds: g.Thresholds,
	}
	if g.Family != "" {
		return s.fetchDynamicPanel(ctx, cancel, view, filter, window, sourceID)
	}

	visible := visibleSeries(q, g.Name, g.Metric)
	series := make([]chart.Series, len(g.Metric))
	failed := make([]bool, len(g.Metric))
	var wg sync.WaitGroup
	for i, name := range g.Metric {
		series[i] = chart.Series{Name: name, Hidden: !visible[i], ColorHex: g.MetricColors[name]}
		if prefix != "" {
			series[i].Label = strings.TrimPrefix(name, prefix)
		}
		if !visible[i] {
			continue
		}
		wg.Go(func() {
			points, err := s.client.SourcePoints(ctx, sourceID, name, from, to)
			series[i].Points = points
			if err != nil {
				failed[i] = true
				var conflict *agent.SourceConflict
				if errors.As(err, &conflict) {
					cancel(conflict)
				}
				s.log.Debug("panel fetch failed", "graph", g.Name, "metric", name, "error", err)
			}
		})
	}
	wg.Wait()

	for _, failure := range failed {
		if failure {
			if len(series) > 1 {
				for i := range series {
					series[i].Points = nil
				}
				view.Legend = template.HTML(chart.Legend(series))
			}
			return view
		}
	}

	view.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
	if snapshot, err := chart.ZoomSnapshot(series, window, sourceID); err != nil {
		s.log.Warn("panel zoom snapshot encoding failed", "graph", g.Name, "from", from, "to", to, "error", err)
	} else {
		// ZoomSnapshot marshals JSON with markup escapes for the script element.
		view.ZoomData = template.JS(snapshot)
	}
	var rendered chart.View
	if window.StackColumns {
		rendered = chart.RenderMetricStack(series, window)
	} else {
		rendered = chart.Render(series, window)
	}
	view.State = stateNoData
	view.Message = rendered.Message
	view.Legend = template.HTML(rendered.Legend)
	if rendered.Chart != "" {
		view.State = stateChart
		view.Chart = template.HTML(rendered.Chart)
	}
	return view
}

func (s *Server) findGraph(name string) (config.Graph, bool) {
	for _, g := range s.graphs {
		if g.Name == name {
			return g, true
		}
	}
	return config.Graph{}, false
}

func (s *Server) render(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		s.log.Error("template render failed", "template", name, "error", err)
	}
}
