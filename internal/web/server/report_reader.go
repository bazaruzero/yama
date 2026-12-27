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

type reportEvidence struct {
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
}

var errInvalidReport = errors.New("invalid offline report")

// OpenReport decodes the uncompressed JSON carried in a report.
func OpenReport(raw []byte) (*ReportReader, error) {
	var payload struct {
		State  reportState
		Panels []reportPanel
	}
	if len(raw) > maxReportBytes || json.Unmarshal(raw, &payload) != nil {
		return nil, errInvalidReport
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
	reader := &ReportReader{renderer: renderer, state: state, panels: make(map[string]reportPanel, len(payload.Panels))}
	for _, p := range payload.Panels {
		g := p.Graph
		if _, duplicate := reader.panels[g.Name]; duplicate || g.Name == "" || !p.valid(g, state.From, state.To) ||
			(p.Compare == nil) != (state.Compare == nil) ||
			p.Compare != nil && !p.Compare.valid(g, state.Compare.From, state.Compare.To) {
			return nil, errInvalidReport
		}
		if g.Family != "" {
			renderer.palettes[g.Name] = &chart.DynamicPalette{}
		}
		reader.panels[g.Name] = p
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
		replay()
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
	case g.Table:
		view = r.renderer.replayTable(data.Table, view)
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
	return r.panels[name].reportEvidence.history(metric, from, to, page)
}

// HistoryB uses B's own evidence and absolute bounds, even during an overlap.
func (r *ReportReader) HistoryB(name, metric, from, to string, page int) string {
	b := r.panels[name].Compare
	if b == nil {
		return ""
	}
	return b.history(metric, from, to, page)
}

func (p reportEvidence) history(metric, from, to string, page int) string {
	window, ok := reportRange(from, to)
	if !ok || p.Table == nil || p.Table.Disabled {
		return ""
	}
	data, err := p.Table.history(metric, window.from, window.to, page)
	if err != nil {
		return ""
	}
	return string(data)
}
