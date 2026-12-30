// Package server serves the dashboard web UI: panels defined by the graphs
// config, refreshed in place by htmx polling panel fragments from this
// server, which fetches metric data from the agent server-side.
package server

import (
	"cmp"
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
	stateTable              = "table"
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

func (c *connectivity) set(ctx context.Context, sourceID string, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Closing a category can cancel the request while the agent is healthy.
	if ctx.Err() != nil {
		return
	}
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
	*frontend
	hasOS      bool
	self       bool
	id, prefix string
	cfg        config.SystemConfig
	graphs     []config.Graph
	categories []string
	palettes   map[string]*chart.DynamicPalette
	client     *agent.Client
	now        func() time.Time
	conn       connectivity
	requests   *agentRequests
	agentHost  string
}

// The dashboard instances share immutable templates and one frontend-wide
// history budget. Their clients and connectivity state remain independent.
type frontend struct {
	log          *slog.Logger
	tmpl         *template.Template
	webHost      string
	dynamicSlots chan struct{}
	reportSlots  chan struct{}
}

// NewServer creates the dashboard server. The agent client must be
// preconfigured with the agent address and timeout.
func NewServer(cfg config.SystemConfig, graphs []config.Graph, client *agent.Client, log *slog.Logger) (*Server, error) {
	f, err := newFrontend(log)
	if err != nil {
		return nil, err
	}
	return f.dashboard("", cfg, graphs, client), nil
}

func newFrontend(log *slog.Logger) (*frontend, error) {
	if log == nil {
		log = slog.Default()
	}
	tmpl, err := parseTemplates()
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	webHost, err := os.Hostname()
	if err != nil || webHost == "" {
		webHost = "Unknown"
	}
	return &frontend{
		log:          log,
		tmpl:         tmpl,
		webHost:      webHost,
		dynamicSlots: make(chan struct{}, dynamic.MaxConcurrentHistories),
		reportSlots:  make(chan struct{}, 2),
	}, nil
}

func parseTemplates() (*template.Template, error) {
	return template.New("").Funcs(template.FuncMap{
		"trimSpace": strings.TrimSpace,
		"localHref": localHref,
	}).ParseFS(templatesFS, "templates/*.tmpl")
}

// localHref is only for generated dashboard and recovery links. Escape the
// complete attribute as HTML without normalizing any raw query bytes.
func localHref(target string) template.HTMLAttr {
	path, _, _ := strings.Cut(target, "?")
	if path != "/" && path != "/chart" && !strings.HasPrefix(path, "/agents/") {
		return ""
	}
	return template.HTMLAttr(`href="` + template.HTMLEscapeString(target) + `"`)
}

// Scope only the logger. Copies share the same templates and admission channel.
func (f frontend) dashboard(id string, cfg config.SystemConfig, graphs []config.Graph, client *agent.Client) *Server {
	f.log = f.log.With("agent_id", cmp.Or(id, "default"))
	// Allocate per configured graph only. No request can create a partition.
	palettes := make(map[string]*chart.DynamicPalette)
	hasOS := false
	for _, graph := range graphs {
		hasOS = hasOS || graph.OS
		if graph.Family != "" {
			palettes[graph.Name] = &chart.DynamicPalette{}
		}
	}
	return &Server{
		hasOS:     hasOS,
		frontend:  &f,
		requests:  new(agentRequests),
		id:        id,
		cfg:       cfg,
		graphs:    graphs,
		palettes:  palettes,
		client:    client,
		now:       time.Now,
		agentHost: agent.FormatEndpoint(cfg.Agent.Host, cfg.Agent.Port),
	}
}

// Handler returns the routed HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	s.register(mux)
	mux.Handle("GET /static/", staticHandler())
	return mux
}

func (s *Server) register(mux *http.ServeMux) {
	base := "GET " + s.prefix
	if s.id != "" && !s.self {
		child := &Server{frontend: s.frontend, id: s.id, prefix: s.prefix + "/self-monitoring", cfg: s.cfg, client: s.client,
			self: true, graphs: selfGraphs(), now: s.now, agentHost: s.agentHost, requests: s.requests}
		child.register(mux)
		mux.HandleFunc("GET "+child.prefix, child.handleDashboard)
	}
	mux.HandleFunc(base+"/{$}", s.handleDashboard)
	mux.HandleFunc(base+"/chart", s.handleChart)
	mux.HandleFunc(base+"/panels/{name}", s.handlePanel)
	if !s.self {
		mux.HandleFunc(base+"/table-history", s.handleTableHistory)
		mux.Handle("POST "+s.prefix+"/export", http.NewCrossOriginProtection().Handler(http.HandlerFunc(s.handleReport)))
	}
	mux.HandleFunc(base+"/banner", s.handleBanner)
}

func (f *frontend) endpoint(r *http.Request) string {
	if addr, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); ok && addr != nil {
		return agent.FormatEndpoint(f.webHost, addr.Port)
	}
	return f.webHost
}

type panelView struct {
	Offline                 bool
	HostID                  string
	hostConflict            *agent.HostConflict
	sourceConflict          *agent.SourceConflict
	Index                   int
	UpdatedAt               string
	Legend                  template.HTML
	Presets                 []string
	RangeValue, WindowLabel string
	BaseRangeValue          string
	DashboardRange          string
	Graph                   config.Graph
	Table                   *tableWindow
	PanelURL                string
	ChartURL                string
	DashboardURL            string
	ChartAvailable          bool
	State                   string
	Compact                 bool
	Chart                   template.HTML
	ZoomData                template.JS
	DynamicZoomData         template.JS
	SelfEvents              template.JS
	AutoUnit                bool
	EmptyUnit               string
	pairScale               *chart.PairScale
	SelfNote                string
	Message                 string
	FamilyStatus            familyStatus
	StatusAt                string
	FamilyOmissions         *omissionPeak
	emptyReason             string
	ShowAllDynamicSeries    bool
	filter                  dynamicFilter
	selected                timeRange
	from, to                time.Time
}

// EmptyFrame uses the exact request bounds, even when a rolling fetch was slow.
func (p panelView) EmptyFrame() template.HTML {
	if p.pairScale != nil {
		return template.HTML(p.pairScale.EmptyFrame(p.from, p.to))
	}
	return template.HTML(chart.EmptyFrame(p.from, p.to))
}

type categoryView struct {
	Name   string
	Panels []*panelView
}

func groupPanels(views []panelView, categories []string) ([]*panelView, []categoryView) {
	var ungrouped []*panelView
	groups := []categoryView{{Name: "Default"}}
	index := map[string]int{"": 0, "Default": 0}
	groupIndex := func(name string) int {
		n, found := index[name]
		if !found {
			n = len(groups)
			index[name] = n
			groups = append(groups, categoryView{Name: name})
		}
		return n
	}
	defaultDeclared := false
	for _, name := range categories {
		if groupIndex(name) == 0 {
			defaultDeclared = true
		}
	}
	for i := range views {
		if views[i].Graph.Ungrouped {
			ungrouped = append(ungrouped, &views[i])
			continue
		}
		n := groupIndex(views[i].Graph.Category)
		groups[n].Panels = append(groups[n].Panels, &views[i])
	}
	if !defaultDeclared && len(groups[0].Panels) == 0 {
		groups = groups[1:]
	}
	return ungrouped, groups
}

type dashboardView struct {
	Self                                  bool
	RefreshValue, DefaultRefresh          string
	RefreshSeconds, DefaultRefreshSeconds float64
	Presets                               []string
	RangeValue, BaseRangeValue            string
	RangeFrom, RangeTo                    string
	ZoomFrom, ZoomTo                      string
	WebEndpoint, AgentHost                string
	AgentID, Prefix                       string
	Source                                sourceView
	Ungrouped                             []*panelView
	Categories                            []categoryView
	SingleChart                           *panelView
	PageTitle                             string
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	s.renderDashboard(w, r, s.graphs, false)
}

// Dashboard panels need their controls and source-bound links on entry.
// Only a standalone panel needs readings in the initial HTML.
func (s *Server) renderDashboard(w http.ResponseWriter, r *http.Request, graphs []config.Graph, singleChart bool) {
	q := r.URL.Query()
	interval := refreshInterval(q, s.cfg.Refresh.EffectiveInterval())
	global := dashboardRange(q)
	var zoom *timeRange
	if !singleChart {
		zoom = dashboardZoom(q, r.URL.RawQuery)
	}
	views := make([]panelView, len(graphs))
	for i, graph := range graphs {
		views[i] = panelMetadata(graph, q, r.URL.RawQuery, global, zoom)
		views[i].Index = i
	}
	var focused *panelView
	var ungrouped []*panelView
	var categories []categoryView
	if singleChart {
		focused = &views[0]
	} else {
		ungrouped, categories = groupPanels(views, s.categories)
	}
	scope := s.loadDashboardSource(r, q, focused)
	q.Del("source")
	if scope.ID != "" {
		q.Set("source", scope.ID)
	} else if !scope.Follow {
		// Keep an unavailable explicit pin in navigation. An invalid pin
		// stays invalid even if the hidden link's target is opened directly.
		q.Set("source", scope.requestedID)
	}
	for i := range views {
		panel := &views[i]
		q.Del("host_id")
		if panel.Graph.OS && scope.Host != nil {
			panel.HostID = scope.Host.ID
			if panel.HostID != "" {
				q.Set("host_id", panel.HostID)
			}
		}
		panel.ChartAvailable = scope.ID != ""
		panel.ChartURL = s.prefix + chartViewURL(panel.Graph.Name, q, panel.filter.value, zoom)
		switch panel.Graph.Name {
		case ".", "..", "/":
			// These names can be normalized away as path segments.
			panel.PanelURL = panel.ChartURL
		default:
			panel.PanelURL = s.prefix + panel.selected.panelURL(panel.Graph.Name, scope.ID, panel.HostID, panel.filter.value)
		}
	}

	title := "YAMA Dashboard"
	if s.self && focused == nil {
		title = "Self-monitoring — " + s.id + " — YAMA"
		if scope.ID != "" {
			scope.Banner = s.selfBanner(r.Context())
		}
	}
	if focused != nil {
		focused.DashboardURL = s.prefix + "/?" + panelViewQuery(focused.Graph.Name, q, focused.filter.value, nil).Encode()
		focused.PanelURL = focused.ChartURL
		if scope.ID == "" {
			// A discovery probe is unbound. Leave the browser URL pinned.
			q.Del("source")
			focused.PanelURL = s.prefix + chartViewURL(focused.Graph.Name, q, focused.filter.value, nil)
		}
		title = focused.Graph.Name + " — YAMA"
	}
	view := dashboardView{
		Self:         s.self,
		RefreshValue: refreshValue(interval), DefaultRefresh: refreshValue(s.cfg.Refresh.EffectiveInterval()),
		RefreshSeconds: interval.Seconds(), DefaultRefreshSeconds: s.cfg.Refresh.EffectiveInterval().Seconds(),
		WebEndpoint: s.endpoint(r),
		AgentID:     s.id,
		Prefix:      s.prefix,
		AgentHost:   s.agentHost,
		Source:      scope,
		Presets:     presets,
		RangeValue:  global.value(),
		Ungrouped:   ungrouped,
		Categories:  categories,
		SingleChart: focused,
		PageTitle:   title,
	}
	if global.preset == "" {
		view.RangeFrom = global.from.Format(time.RFC3339Nano)
		view.RangeTo = global.to.Format(time.RFC3339Nano)
	}
	if zoom != nil {
		view.BaseRangeValue, view.RangeValue = view.RangeValue, zoom.value()
		view.ZoomFrom = zoom.from.Format(time.RFC3339Nano)
		view.ZoomTo = zoom.to.Format(time.RFC3339Nano)
	}
	s.render(w, r, http.StatusOK, "dashboard.tmpl", view)
}

// handlePanel returns one panel body fragment: chart, table, no-data, or error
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
	panel := panelMetadata(g, q, r.URL.RawQuery, dashboardRange(q), dashboardZoom(q, r.URL.RawQuery))
	if g.OS {
		panel.HostID, _ = hostSelector(r.URL.RawQuery)
		if !source.ValidID(panel.HostID) {
			http.Error(w, "invalid OS host selection", http.StatusBadRequest)
			return
		}
	}
	view, conflict := s.fetchPanel(r.Context(), panel, q, id)
	if conflict != nil {
		writeSourceConflict(w, conflict.CurrentID)
		return
	}
	if g.OS {
		if view.hostConflict != nil {
			writeHostConflict(w, id, view.hostConflict)
			return
		}
		setHostHeaders(w, agent.OSState{State: "enabled", HostID: panel.HostID})
	} else if view.State != stateDynamicUnavailable {
		s.conn.set(r.Context(), id, view.State != stateError)
	}
	w.Header().Set(source.IDHeader, id)
	s.render(w, r, http.StatusOK, "panelbody.tmpl", view)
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
	view := bannerView{BackendDown: s.conn.failed(id)}
	if s.self && !r.URL.Query().Has("panel") {
		view = s.selfBanner(r.Context())
	}
	s.render(w, r, http.StatusOK, "banner.tmpl", view)
}

func panelMetadata(g config.Graph, q url.Values, rawQuery string, selected timeRange, zoom *timeRange) panelView {
	if g.OS && !g.Table {
		g.Unit = osUnit(g)
	}
	dashboardRange := selected.value()
	value := "inherit"
	if override, ok := readRange(q, "p."+g.Name+"."); ok {
		selected = override
		value = selected.value()
	}
	var base string
	if zoom != nil {
		base, value, selected = value, zoom.value(), *zoom
	}
	var filter dynamicFilter
	if g.Family != "" {
		filter = readDynamicFilter(q, rawQuery, g.Name, g.Family)
	}
	return panelView{
		Graph:          g,
		Presets:        presets,
		RangeValue:     value,
		BaseRangeValue: base,
		DashboardRange: dashboardRange,
		WindowLabel:    selected.label(),
		Compact:        compactMode(q, g.Name),
		filter:         filter,
		selected:       selected,
	}
}

// A verified source conflict invalidates every series in the panel.
func (s *Server) fetchPanel(ctx context.Context, view panelView, q url.Values, sourceID string) (panelView, *agent.SourceConflict) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	view = s.fetchHistory(ctx, cancel, view, q, sourceID)
	var conflict *agent.SourceConflict
	errors.As(context.Cause(ctx), &conflict)
	return view, conflict
}

func (s *Server) fetchHistory(ctx context.Context, cancel context.CancelCauseFunc, view panelView, q url.Values, sourceID string) panelView {
	view.State = stateError
	g := view.Graph
	view.from, view.to = view.selected.bounds(s.now().UTC())
	if g.Table && !g.OS {
		return s.fetchTable(ctx, cancel, view, sourceID)
	}
	window := view.chartOptions()
	if g.OS {
		view = s.fetchOS(ctx, view, window, q, sourceID)
		if view.sourceConflict != nil {
			cancel(view.sourceConflict)
		}
		return view
	}
	if g.HasSampledThresholds() {
		window.GaugeHistory = make(map[string][]agent.Point)
	}
	if g.Family != "" {
		return s.fetchDynamicPanel(ctx, cancel, view, view.filter, window, sourceID)
	}

	if s.self {
		return s.fetchSelf(ctx, view, window, q, sourceID)
	}
	series := namedSeries(g, q)
	if g.Derived != nil {
		return s.fetchDerivedSeries(ctx, cancel, view, window, series, sourceID)
	}
	if window.GaugeHistory != nil {
		var stop context.CancelFunc
		ctx, stop = context.WithTimeout(ctx, s.cfg.Agent.EffectiveTimeout())
		defer stop()
	}
	failed := make([]bool, len(g.Metric))
	var wg sync.WaitGroup
	for i, name := range g.Metric {
		if series[i].Hidden {
			continue
		}
		wg.Go(func() {
			finish := s.observe(ctx, "series", g.Name, name)
			points, err := s.client.SourcePoints(ctx, sourceID, name, window.From, window.To)
			finish(err)
			series[i].Points = points
			if err != nil {
				failed[i] = true
				var conflict *agent.SourceConflict
				if errors.As(err, &conflict) {
					cancel(conflict)
				}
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

	if conflict := s.fetchThresholds(ctx, window, g, sourceID, &agent.GaugeBudget{}); conflict != nil {
		cancel(conflict)
		return view
	}
	return s.renderSeries(ctx, view, window, series, sourceID)
}

func (view panelView) chartOptions() chart.Options {
	g := view.Graph
	return chart.Options{
		From: view.from, To: view.to, Panel: g.Name, CompactYAxis: view.Compact,
		Columns: g.ColumnChart, StackColumns: g.ColumnChart && g.SharedMetricPrefix() != "",
		StackedArea: g.StackedArea, StackOrder: g.StackOrder, StackGroups: g.StackGroups,
		AreaSmoothing: g.SmoothingPx != nil && *g.SmoothingPx > 0,
		FamilyLines:   g.FamilyLines, Rate: g.Rate, Delta: g.Delta, Thresholds: g.Thresholds,
		IdentityKeys: g.IdentityKeys, SumMembers: g.SumMembers, Derived: g.Derived, Rank: g.Rank,
	}
}

func namedSeries(g config.Graph, q url.Values) []chart.Series {
	prefix := g.SharedMetricPrefix()
	visible := visibleSeries(q, g.Name, g.Metric)
	series := make([]chart.Series, len(g.Metric))
	for i, name := range g.Metric {
		series[i] = chart.Series{Name: name, Hidden: !visible[i], ColorHex: g.MetricColors[name]}
		if prefix != "" {
			series[i].Label = strings.TrimPrefix(name, prefix)
		}
	}
	return series
}

func (s *Server) renderSeries(ctx context.Context, view panelView, window chart.Options, series []chart.Series, sourceID string) panelView {
	g := view.Graph
	view.UpdatedAt = s.now().UTC().Format(time.RFC3339Nano)
	if sourceID != "" {
		if snapshot, err := chart.ZoomSnapshot(series, window, sourceID); err != nil {
			s.zoomFailure(ctx, g)
		} else {
			// ZoomSnapshot marshals JSON with markup escapes for the script element.
			view.ZoomData = template.JS(snapshot)
		}
	}
	var rendered chart.View
	if window.StackColumns || window.StackedArea {
		rendered = chart.RenderMetricStack(series, window)
	} else {
		rendered = chart.Render(series, window)
	}
	return finishSeries(view, rendered)
}

func finishSeries(view panelView, rendered chart.View) panelView {
	view.State = stateNoData
	view.Message = rendered.Message
	view.Legend = template.HTML(rendered.Legend)
	if rendered.Chart != "" {
		if rendered.Unit != "" {
			view.Graph.Unit = rendered.Unit
		}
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

func (s *frontend) render(w http.ResponseWriter, r *http.Request, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil && r.Context().Err() == nil {
		s.log.Error("render_failed", "component", "dashboard", "template", name)
	}
}
