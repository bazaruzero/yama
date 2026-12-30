package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

type reportPeriod struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

type reportState struct {
	From        time.Time     `json:"from"`
	To          time.Time     `json:"to"`
	Compare     *reportPeriod `json:"compare,omitempty"`
	GeneratedAt time.Time     `json:"generatedAt"`
	Query       string        `json:"query"`
	Open        []string      `json:"open"`
	Legends     []string      `json:"legends"`
}

// Only the resolved graph and its own verified evidence cross the boundary.
// Graph contains presentation and calculation settings, never agent settings.
type reportPanel struct {
	Graph config.Graph
	reportEvidence
	Compare *reportEvidence `json:",omitempty"`
}

const reportVersion = 2

type reportManifest struct {
	Version int           `json:"version"`
	Count   int           `json:"blocks"`
	State   reportState   `json:"state"`
	Panels  []reportPanel `json:"panels"`
}

type reportEvidence struct {
	Index   *reportIndex `json:",omitempty"`
	Chart   *reportChart `json:",omitempty"`
	Table   *reportTable `json:",omitempty"`
	OSState string       `json:",omitempty"`
}

func (data reportEvidence) valid(g config.Graph, from, to time.Time) bool {
	if data.OSState != "" {
		return g.OS && (data.OSState == "unsupported" || data.OSState == "disabled") && data.Table == nil && data.Chart == nil
	}
	if !g.Table {
		return data.Chart != nil && data.Table == nil && data.Chart.hasInputs(g)
	}
	table := data.Table
	if table == nil || data.Chart != nil || !table.From.Equal(from) || !table.To.Equal(to) {
		return false
	}
	if table.Disabled {
		return g.OS
	}
	for _, metric := range g.Metric {
		if _, ok := table.Metrics[metric]; !ok {
			return false
		}
	}
	return true
}

func (data *reportChart) hasInputs(g config.Graph) bool {
	if g.OS {
		// Both disabled groups and empty sample lists are valid OS evidence.
		return true
	}
	if g.Family != "" {
		return data.Family != nil
	}
	if g.Derived != nil && g.Derived.Denominator != "" {
		if _, ok := data.Inputs[g.Derived.Denominator]; !ok {
			return false
		}
	}
	for _, name := range g.Metric {
		// An empty series retains its map key. Lookback charts instead
		// save the calculated changes and any missing baselines.
		if g.Derived != nil && g.Derived.Lookback > 0 {
			if data.Changes[name] == nil {
				return false
			}
		} else if _, ok := data.Inputs[name]; !ok {
			return false
		}
	}
	return true
}

// ReportReader holds the immutable saved periods and their private palettes.
// It has neither agent configuration nor a client.
type ReportReader struct {
	renderer *Server
	state    reportState
	panels   map[string]reportPanel
	read     func(int) ([]byte, error)
}

var errInvalidReport = errors.New("invalid offline report")

// OpenReport opens an in-memory, single-piece payload.
func OpenReport(raw []byte) (*ReportReader, error) {
	return openReport(raw, nil)
}

// OpenReportBlocks opens only the manifest. Read returns the compressed
// bytes of one inert element each time the requested view needs it.
func OpenReportBlocks(raw []byte, read func(int) ([]byte, error)) (*ReportReader, error) {
	if read == nil {
		return nil, errInvalidReport
	}
	return openReport(raw, read)
}

func openReport(raw []byte, read func(int) ([]byte, error)) (*ReportReader, error) {
	var payload reportManifest
	if json.Unmarshal(raw, &payload) != nil || read != nil && payload.Version != reportVersion ||
		read == nil && (payload.Version != 0 || len(raw) > 64<<20) {
		return nil, errInvalidReport
	}
	seen := make(map[int]string)
	valid := func(g config.Graph, e reportEvidence, from, to time.Time) bool {
		if e.Index == nil {
			return (read == nil || e.OSState != "") && e.valid(g, from, to)
		}
		return read != nil && e.validIndex(g, from, to, payload.Count, seen)
	}
	state := payload.State
	duration := state.To.Sub(state.From)
	if duration <= 0 || !state.From.Add(duration).Equal(state.To) ||
		state.Compare != nil && !state.Compare.From.Add(duration).Equal(state.Compare.To) {
		return nil, errInvalidReport
	}
	tmpl, err := parseTemplates()
	if err != nil {
		return nil, err
	}
	generated := state.GeneratedAt
	renderer := &Server{frontend: &frontend{tmpl: tmpl}, now: func() time.Time { return generated }, palettes: map[string]*chart.DynamicPalette{}}
	reader := &ReportReader{renderer: renderer, read: read, state: state, panels: make(map[string]reportPanel, len(payload.Panels))}
	for _, p := range payload.Panels {
		g := p.Graph
		if _, duplicate := reader.panels[g.Name]; duplicate || g.Name == "" || !valid(g, p.reportEvidence, state.From, state.To) ||
			(p.Compare == nil) != (state.Compare == nil) ||
			p.Compare != nil && !valid(g, *p.Compare, state.Compare.From, state.Compare.To) {
			return nil, errInvalidReport
		}
		if g.Family != "" {
			renderer.palettes[g.Name] = &chart.DynamicPalette{}
		}
		reader.panels[g.Name] = p
	}
	if len(seen) != payload.Count {
		return nil, errInvalidReport
	}
	return reader, nil
}

// State returns the original display preferences as a JSON object.
func (r *ReportReader) State() string {
	raw, _ := json.Marshal(r.state)
	return string(raw)
}

func reportRange(from, to string) (timeRange, bool) {
	// time.Parse accepts one-digit hours and truncates excess fractions.
	for _, s := range []string{from, to} {
		if len(s) < len("2006-01-02T15:04:05Z") || len(s) > len("2006-01-02T15:04:05.999999999Z") ||
			s[13] != ':' || !strings.HasSuffix(s, "Z") || strings.Contains(s, ",") {
			return timeRange{}, false
		}
	}
	return readRange(url.Values{"from": {from}, "to": {to}}, "")
}

func (r *ReportReader) selection(name, from, to, query string) (reportPanel, timeRange, url.Values, bool) {
	p, known := r.panels[name]
	window, ok := reportRange(from, to)
	q, err := url.ParseQuery(strings.TrimPrefix(query, "?"))
	return p, window, q, known && ok && err == nil && !window.from.Before(r.state.From) && !window.to.After(r.state.To)
}

// Panel returns the live panel body markup or an empty string for a rejected
// selection. The explicit interval always wins over URL range preferences.
func (r *ReportReader) Panel(name, from, to, query string) string {
	p, window, q, ok := r.selection(name, from, to, query)
	if !ok {
		return ""
	}
	return r.panelBody(r.replayPanel(p.Graph, p.reportEvidence, window, q, nil))
}

// PanelPair maps the selected A interval to B by elapsed time. Both panel
// bodies are empty if this is a single-period file or either side fails.
func (r *ReportReader) PanelPair(name, from, to, query string) (string, string) {
	p, window, q, ok := r.selection(name, from, to, query)
	if !ok || p.Compare == nil {
		return "", ""
	}
	start := r.state.Compare.From
	other := timeRange{from: start.Add(window.from.Sub(r.state.From)), to: start.Add(window.to.Sub(r.state.From))}
	var scale *chart.PairScale
	replay := func() (panelView, panelView) {
		return r.replayPanel(p.Graph, p.reportEvidence, window, q, scale),
			r.replayPanel(p.Graph, *p.Compare, other, q, scale)
	}
	if !p.Graph.Table {
		scale = &chart.PairScale{}
		if a, b := replay(); a.State == "" || b.State == "" {
			return "", ""
		}
		factor := 1.0
		if p.Graph.OS {
			_, factor = displayScale(osUnit(p.Graph), scale.OSPeak)
		}
		scale.Resolve(factor)
	}
	first, second := replay()
	if first.State == stateChart && second.State != stateChart {
		second.EmptyUnit = first.Graph.Unit
	} else if second.State == stateChart && first.State != stateChart {
		first.EmptyUnit = second.Graph.Unit
	}
	a, b := r.panelBody(first), r.panelBody(second)
	if a == "" || b == "" {
		return "", ""
	}
	return a, b
}

func (r *ReportReader) replayPanel(g config.Graph, data reportEvidence, window timeRange, q url.Values, scale *chart.PairScale) panelView {
	view := panelMetadata(g, q, q.Encode(), window, &window)
	view.from, view.to = window.from, window.to
	view.pairScale = scale
	switch {
	case data.OSState != "":
		view.State, view.Message = stateDynamicUnavailable, "OS metrics "+data.OSState+"."
	case data.Index != nil && data.Index.Disabled:
		view.State, view.Message = stateDynamicUnavailable, "OS metric group disabled."
	case g.Table:
		table := data.Table
		if data.Index != nil {
			var err error
			table, err = r.selectedTable(data, window.to)
			if err != nil {
				return panelView{}
			}
		}
		view = r.renderer.replayTable(table, view)
	case data.Index != nil:
		if g.Family != "" {
			r.renderer.palettes[g.Name].LoadReportColors(data.Chart.Colors)
		}
		visit := func(emit func(*reportChart) error) error {
			return r.visitCharts(g, data.Index.Charts, window, emit)
		}
		var err error
		view, err = r.renderer.replayBlocks(context.Background(), view, q, visit)
		if err != nil {
			return panelView{}
		}
	default:
		view = r.renderer.replayChart(context.Background(), data.Chart, view, q)
	}
	return view
}

func (r *ReportReader) panelBody(view panelView) string {
	var body strings.Builder
	if view.State == "" || r.renderer.tmpl.ExecuteTemplate(&body, "panelbody.tmpl", view) != nil {
		return ""
	}
	return body.String()
}

// History returns one complete drawer page (zero-based) as JSON.
func (r *ReportReader) History(name, metric, from, to string, page int) string {
	return r.history(r.panels[name].reportEvidence, metric, from, to, page)
}

// HistoryB uses B's own evidence and absolute bounds, even during an overlap.
func (r *ReportReader) HistoryB(name, metric, from, to string, page int) string {
	b := r.panels[name].Compare
	if b == nil {
		return ""
	}
	return r.history(*b, metric, from, to, page)
}

func (r *ReportReader) history(p reportEvidence, metric, from, to string, page int) string {
	window, ok := reportRange(from, to)
	if !ok || p.Table == nil || p.Table.Disabled {
		return ""
	}
	var data []byte
	var err error
	if p.Index != nil {
		data, err = r.indexedHistory(p, metric, window, page)
	} else {
		data, err = p.Table.history(metric, window.from, window.to, page)
	}
	if err != nil {
		return ""
	}
	return string(data)
}
