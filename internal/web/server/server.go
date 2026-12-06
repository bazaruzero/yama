// Package server serves the dashboard web UI: panels defined by the graphs
// config, refreshed in place by htmx polling panel fragments from this
// server, which fetches metric data from the agent server-side.
package server

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

//go:embed templates/*.tmpl
var templatesFS embed.FS

// Panel body states.
const (
	stateChart  = "chart"
	stateNoData = "nodata"
	stateError  = "error"
)

// connectivity tracks whether the last agent interaction cycle succeeded.
// It is coarse by design: the dashboard talks to a single agent, so any
// panel failure marks the backend as unreachable until any fetch succeeds.
type connectivity struct {
	mu sync.Mutex
	ok bool
}

func (c *connectivity) set(ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ok = ok
}

func (c *connectivity) healthy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ok
}

// Server renders the dashboard and proxies metric data from the agent.
type Server struct {
	cfg    config.SystemConfig
	graphs []config.Graph
	client *agent.Client
	log    *slog.Logger
	now    func() time.Time
	conn   connectivity
	tmpl   *template.Template
}

// NewServer creates the dashboard server. The agent client must be
// preconfigured with the agent address and timeout.
func NewServer(cfg config.SystemConfig, graphs []config.Graph, client *agent.Client, log *slog.Logger) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}
	tmpl, err := template.ParseFS(templatesFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return &Server{
		cfg:    cfg,
		graphs: graphs,
		client: client,
		log:    log,
		now:    func() time.Time { return time.Now().UTC() },
		tmpl:   tmpl,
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
}

type dashboardView struct {
	RefreshValue, DefaultRefresh, UpdatedAt string
	RefreshSeconds, DefaultRefreshSeconds   float64
	Presets                                 []string
	RangeValue                              string
	RangeFrom, RangeTo                      string
	Interval                                string
	BackendDown                             bool
	Panels                                  []panelView
	SingleChart                             bool
	PageTitle                               string
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	s.renderDashboard(w, r, s.graphs, false)
}

// renderDashboard fetches initial panel content concurrently so a slow
// agent cannot serialize the page's data requests.
func (s *Server) renderDashboard(w http.ResponseWriter, r *http.Request, graphs []config.Graph, singleChart bool) {
	q := r.URL.Query()
	interval := refreshInterval(q, s.cfg.Refresh.EffectiveInterval())
	global := dashboardRange(q)
	now := s.now().UTC()
	views := make([]panelView, len(graphs))
	var wg sync.WaitGroup
	for i, g := range graphs {
		wg.Add(1)
		go func(i int, g config.Graph) {
			defer wg.Done()
			views[i] = s.fetchPanel(r.Context(), g, interval, q, global, now)
			views[i].ChartURL = chartViewURL(g.Name, q)
		}(i, g)
	}
	wg.Wait()

	title := "YAMA Dashboard"
	if singleChart {
		views[0].PanelURL = views[0].ChartURL
		title = graphs[0].Name + " — YAMA"
	}
	down := false
	for _, v := range views {
		if v.State == stateError {
			down = true
		}
	}
	s.conn.set(!down)
	var from, to string
	if global.preset == "" {
		from = global.from.Format(time.RFC3339Nano)
		to = global.to.Format(time.RFC3339Nano)
	}
	s.render(w, http.StatusOK, "dashboard.tmpl", dashboardView{
		Interval:     interval.String(),
		RefreshValue: refreshValue(interval), DefaultRefresh: refreshValue(s.cfg.Refresh.EffectiveInterval()),
		RefreshSeconds: interval.Seconds(), DefaultRefreshSeconds: s.cfg.Refresh.EffectiveInterval().Seconds(), UpdatedAt: now.Format(time.RFC3339Nano),
		BackendDown: down,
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
	name := r.PathValue("name")
	g, ok := s.findGraph(name)
	if !ok {
		http.Error(w, "unknown panel", http.StatusNotFound)
		return
	}
	s.renderPanel(w, r, g)
}

func (s *Server) renderPanel(w http.ResponseWriter, r *http.Request, g config.Graph) {
	q := r.URL.Query()
	view := s.fetchPanel(r.Context(), g, s.cfg.Refresh.EffectiveInterval(), q, dashboardRange(q), s.now().UTC())
	s.conn.set(view.State != stateError)
	s.render(w, http.StatusOK, "panelbody.tmpl", view)
}

// handleBanner returns the connectivity banner fragment: a visible
// indication when the agent is unreachable, empty when healthy.
func (s *Server) handleBanner(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "banner.tmpl", !s.conn.healthy())
}

// fetchPanel builds the panel view for one graph, fetching every series'
// points for the effective display window from the agent concurrently. Any
// series fetch failing marks the panel as error; a chart renders when at
// least one series has data in the window.
func (s *Server) fetchPanel(ctx context.Context, g config.Graph, interval time.Duration, q url.Values, selected timeRange, now time.Time) panelView {
	value := "inherit"
	if override, ok := readRange(q, "p."+g.Name+"."); ok {
		selected = override
		value = selected.value()
	}
	view := panelView{
		Graph:       g,
		PanelURL:    selected.panelURL(g.Name),
		Presets:     presets,
		RangeValue:  value,
		WindowLabel: selected.label(),
		Interval:    interval.String(),
		State:       stateError,
		Compact:     compactMode(q, g.Name),
	}
	from, to := selected.bounds(now)

	visible := visibleSeries(q, g.Name, g.Metric)
	series := make([]chart.Series, len(g.Metric))
	errs := make([]error, len(g.Metric))
	var wg sync.WaitGroup
	for i, name := range g.Metric {
		series[i] = chart.Series{Name: name, Hidden: !visible[i]}
		if !visible[i] {
			continue
		}
		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			points, err := s.client.Points(ctx, name, from, to)
			series[i].Points = points
			errs[i] = err
		}(i, name)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			if len(series) > 1 {
				view.Legend = template.HTML(chart.Legend(series))
			}
			s.log.Debug("panel fetch failed", "graph", g.Name, "metric", g.Metric[i], "error", err)
			return view
		}
	}

	view.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
	window := chart.Options{From: from, To: to, Panel: g.Name, CompactYAxis: view.Compact}
	if snapshot, err := chart.ZoomSnapshot(series, window); err != nil {
		s.log.Warn("panel zoom snapshot encoding failed", "graph", g.Name, "from", from, "to", to, "error", err)
	} else {
		// ZoomSnapshot marshals JSON with markup escapes for the script element.
		view.ZoomData = template.JS(snapshot)
	}
	if markup := chart.Render(series, window); markup != "" {
		view.State = stateChart
		view.Chart = template.HTML(markup)
		return view
	}
	view.State = stateNoData
	if len(series) > 1 {
		view.Legend = template.HTML(chart.Legend(series))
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
