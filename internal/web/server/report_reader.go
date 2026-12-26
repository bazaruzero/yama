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

type reportState struct {
	From        time.Time `json:"from"`
	To          time.Time `json:"to"`
	GeneratedAt time.Time `json:"generatedAt"`
	Query       string    `json:"query"`
	Open        []string  `json:"open"`
	Legends     []string  `json:"legends"`
}

// Only the resolved graph and its own verified evidence cross the boundary.
// Graph contains presentation and calculation settings, never agent settings.
type reportPanel struct {
	Graph   config.Graph
	Chart   *reportChart `json:",omitempty"`
	Table   *reportTable `json:",omitempty"`
	OSState string       `json:",omitempty"`
}

// ReportReader holds the immutable saved interval and its private palettes.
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
	if len(raw) > maxReportBytes || json.Unmarshal(raw, &payload) != nil || !payload.State.From.Before(payload.State.To) {
		return nil, errInvalidReport
	}
	tmpl, err := parseTemplates()
	if err != nil {
		return nil, err
	}
	generated := payload.State.GeneratedAt
	renderer := &Server{frontend: &frontend{tmpl: tmpl}, now: func() time.Time { return generated }, palettes: map[string]*chart.DynamicPalette{}}
	reader := &ReportReader{renderer: renderer, state: payload.State, panels: make(map[string]reportPanel, len(payload.Panels))}
	for _, p := range payload.Panels {
		g := p.Graph
		if _, duplicate := reader.panels[g.Name]; duplicate || g.Name == "" ||
			p.OSState != "" && (!g.OS || p.OSState != "unsupported" && p.OSState != "disabled") ||
			p.OSState == "" && (g.Table && p.Table == nil || !g.Table && p.Chart == nil) {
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
	// Reject truncation of excess fractional digits by time.Parse.
	for _, s := range []string{from, to} {
		if len(s) > len("2006-01-02T15:04:05.999999999Z") || !strings.HasSuffix(s, "Z") || strings.Contains(s, ",") {
			return timeRange{}, false
		}
	}
	return readRange(url.Values{"from": {from}, "to": {to}}, "")
}

func (r *ReportReader) selection(name, from, to string) (reportPanel, timeRange, bool) {
	p, known := r.panels[name]
	window, ok := reportRange(from, to)
	return p, window, known && ok && !window.from.Before(r.state.From) && !window.to.After(r.state.To)
}

// Panel returns the live panel body markup or an empty string for a rejected
// selection. The explicit interval always wins over URL range preferences.
func (r *ReportReader) Panel(name, from, to, query string) string {
	p, window, ok := r.selection(name, from, to)
	if !ok {
		return ""
	}
	q, err := url.ParseQuery(strings.TrimPrefix(query, "?"))
	if err != nil {
		return ""
	}
	view := panelMetadata(p.Graph, q, q.Encode(), window, &window)
	view.from, view.to = window.from, window.to
	switch {
	case p.OSState != "":
		view.State, view.Message = stateDynamicUnavailable, "OS metrics "+p.OSState+"."
	case p.Graph.Table:
		view = r.renderer.replayTable(p.Table, view)
	default:
		view = r.renderer.replayChart(context.Background(), p.Chart, view, q)
	}
	var body strings.Builder
	if view.State == "" || r.renderer.tmpl.ExecuteTemplate(&body, "panelbody.tmpl", view) != nil {
		return ""
	}
	return body.String()
}

// History returns one complete drawer page (zero-based) as JSON.
func (r *ReportReader) History(name, metric, from, to string, page int) string {
	p, window, ok := r.selection(name, from, to)
	if !ok || !p.Graph.Table || p.Table == nil || p.OSState != "" {
		return ""
	}
	data, err := p.Table.history(metric, window.from, window.to, page)
	if err != nil {
		return ""
	}
	return string(data)
}
