package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	comparisonRoute = "/agents/east/export"
	comparisonA     = "2027-01-15T08:00:00.123456789Z"
	comparisonB     = "2027-01-15T08:00:30.987654321Z"
	endA            = "2027-01-15T08:01:00.123456788Z"
	endB            = "2027-01-15T08:01:30.98765432Z"
)

func comparisonRequest(sourceID, to, compareTo string) string {
	return fmt.Sprintf(`{"source":%q,"from":%q,"to":%q,"compare_from":%q,"compare_to":%q}`, sourceID, comparisonA, to, comparisonB, compareTo)
}

func TestReportComparisonInvalidSelectors(t *testing.T) {
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid comparison reached source discovery")
		w.WriteHeader(500)
	})
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, nil)
	start := fmt.Sprintf(`{"source":%q,"from":%q,"to":%q,`, fixtureSource(t).ID, comparisonA, endA)
	from := fmt.Sprintf(`"compare_from":%q`, comparisonB)
	to := fmt.Sprintf(`"compare_to":%q`, endB)
	for name, selectors := range map[string]string{
		"from only":        from,
		"to only":          to,
		"duplicate start":  from + "," + from + "," + to,
		"duplicate end":    from + "," + to + "," + to,
		"null":             from + `,"compare_to":null`,
		"number":           `"compare_from":0,` + to,
		"empty pair":       `"compare_from":"","compare_to":""`,
		"malformed":        from + `,"compare_to":"invalid"`,
		"invalid hour":     from + `,"compare_to":"2027-01-15T8:01:30.9876543211Z"`,
		"excess precision": from + `,"compare_to":"2027-01-15T08:01:30.9876543211Z"`,
		"reversed":         from + fmt.Sprintf(`,"compare_to":%q`, comparisonA),
		"zero duration":    from + fmt.Sprintf(`,"compare_to":%q`, comparisonB),
	} {
		t.Run(name, func(t *testing.T) {
			w := postReport(t.Context(), h, comparisonRoute, start+selectors+"}")
			if w.Code != 400 || w.Header().Get("Content-Disposition") != "" {
				t.Fatalf("ambiguous comparison returned %d", w.Code)
			}
		})
	}
}

func TestReportComparisonCapture(t *testing.T) {
	desc := fixtureSource(t)
	const earlierStart, earlierEnd = "2027-01-14T11:00:30.987654321Z", "2027-01-14T11:01:30.98765432Z"
	for _, tc := range []struct{ name, to, compareTo string }{
		{"longer A", "2027-01-15T09:00:00Z", earlierEnd},
		{"longer B", endA, "2027-01-15T10:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var discoveries, readsA, readsB atomic.Int32
			ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/source" {
					discoveries.Add(1)
					json.NewEncoder(w).Encode(desc)
					return
				}
				q := r.URL.Query()
				if q.Get("source") != desc.ID {
					t.Error("report read without source pin")
				}
				switch {
				case q.Get("from") == comparisonA && q.Get("to") == endA:
					readsA.Add(1)
				case q.Get("from") == earlierStart && q.Get("to") == earlierEnd:
					readsB.Add(1)
				default:
					t.Errorf("untrimmed read %v", q)
				}
				sourcePoint(w, r, desc.ID, 1)
			})
			id := strings.Repeat("a", 250)
			h := directoryHandler(t, map[string]config.AgentConfig{id: ep}, map[string][]config.Graph{
				id: {{Name: "Series", Metric: config.MetricList{"m"}}},
			})
			request := strings.Replace(comparisonRequest(desc.ID, tc.to, tc.compareTo), comparisonB, earlierStart, 1)
			w := postReport(t.Context(), h, "/agents/"+id+"/export", request)
			if discoveries.Load() != 1 || readsA.Load() != 1 || readsB.Load() != 1 {
				t.Fatalf("status %d, discovery %d, A reads %d, B reads %d", w.Code, discoveries.Load(), readsA.Load(), readsB.Load())
			}
			if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
				t.Skip("make report is required for a complete attachment")
			}
			want := `attachment; filename="yama-` + id[:128] + `-15012027T0800UTC-15012027T0801UTC-vs-14012027T1100UTC-14012027T1101UTC.html"`
			if got := w.Header().Get("Content-Disposition"); w.Code != 200 || got != want || !strings.Contains(w.Body.String(), id) {
				t.Fatalf("comparison attachment status %d, disposition %q", w.Code, got)
			}
			reader, err := openAttachment(t, w.Body.String())
			if err != nil {
				t.Fatal(err)
			}
			var state struct {
				From, To string
				Compare  struct{ From, To string }
			}
			if err := json.Unmarshal([]byte(reader.State()), &state); err != nil || state.From != comparisonA || state.To != endA ||
				state.Compare.From != earlierStart || state.Compare.To != earlierEnd {
				t.Fatalf("incorrect effective bounds %s", reader.State())
			}
		})
	}
}

func TestReportComparisonHostChange(t *testing.T) {
	desc := fixtureSource(t)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		w.Header().Set("Yama-OS-Metrics", "enabled")
		w.Header().Set("Yama-OS-Host-ID", chartHost)
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		q := r.URL.Query()
		if q.Get("source") != desc.ID || q.Get("host_id") != chartHost {
			t.Error("missing source or host pin")
		}
		if q.Get("from") == comparisonB {
			w.Header().Set("Yama-OS-Host-ID", strings.Repeat("d", 64))
			w.WriteHeader(409)
			return
		}
		fmt.Fprint(w, "[]")
	})
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, map[string][]config.Graph{
		"east": {{Name: "Host", OS: true, Metric: config.MetricList{"memory.used"}}},
	})
	body := strings.TrimSuffix(comparisonRequest(desc.ID, endA, endB), "}") + `,"host_id":"` + chartHost + `"}`
	w := postReport(t.Context(), h, comparisonRoute, body)
	if w.Code != 409 || w.Header().Get("Content-Disposition") != "" {
		t.Fatalf("host change in B returned %d", w.Code)
	}
}

func TestReportComparisonAboveOldBudget(t *testing.T) {
	if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
		t.Skip("make report required")
	}
	desc := fixtureSource(t)
	// Each report reading expands to 3 MiB in escaped JSON. Eleven panels
	// fit either period alone but exceeded the old 64 MiB cap when paired.
	reading := `{"timestamp":"2027-01-15T07:59:00Z","type":"text","value":"` + strings.Repeat("<", 1<<19) + `"}`
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		fmt.Fprintf(w, `{"at_start":%s,"at_end":%s,"records":[],"next":""}`, reading, reading)
	})
	graphs := make([]config.Graph, 11)
	for i := range graphs {
		graphs[i] = config.Graph{Name: fmt.Sprintf("Table%d", i), Table: true, Metric: config.MetricList{"role"}}
	}
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, map[string][]config.Graph{"east": graphs})
	w := postReport(t.Context(), h, comparisonRoute, comparisonRequest(desc.ID, endA, endB))
	if w.Code != 200 || w.Header().Get("Content-Disposition") == "" {
		t.Fatalf("combined histories returned %d", w.Code)
	}
	reader, err := openAttachment(t, w.Body.String())
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{reader.History("Table0", "role", comparisonA, endA, 0), reader.HistoryB("Table10", "role", comparisonB, endB, 0)} {
		var page reportHistoryPage
		if json.Unmarshal([]byte(raw), &page) != nil || page.Start == nil || page.Start.Value != strings.Repeat("<", 1<<19) {
			t.Fatal("lost original large opening")
		}
	}
}

func TestReportComparisonFamilyPreferences(t *testing.T) {
	if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
		t.Skip("make report is required for a complete attachment")
	}
	desc := fixtureSource(t)
	g := config.Graph{Name: "Family", Family: "sizes", FamilyLines: true}
	f := chartFixture{families: map[string][]dynamic.Snapshot{"sizes": {
		{Timestamp: chartTime(1), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "a", Value: 7}}},
		{Timestamp: chartTime(70), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "b", Value: 19}}},
	}}}
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		f.serve(w, r)
	})
	s, err := NewServer(config.SystemConfig{Agent: ep}, []config.Graph{g}, agent.NewClient(ep.Host, ep.Port, ep.EffectiveTimeout()), nil)
	if err != nil {
		t.Fatal(err)
	}
	// Seed B's color from an earlier live view alongside an unrelated key.
	plot := chart.NewDynamicPlot(g.Family, nil, chart.Options{From: chartTime(0), To: chartTime(90), FamilyLines: true})
	plot.Add(dynamic.Snapshot{Timestamp: chartTime(0), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "private", Value: 1}, {Key: "b", Value: 1}}})
	plot.RenderWithPalette(t.Context(), s.palettes[g.Name], desc.ID)
	keys := map[string]bool{"b": true, "private": true}
	want := s.palettes[g.Name].ReportColors(desc.ID, map[string]bool{"b": true})
	body := strings.TrimSuffix(comparisonRequest(desc.ID, endA, endB), "}") + `,"query":"p.Family.dynamic_series=include.c2l6ZXM.YQ,Yg,cHJpdmF0ZQ"}`
	w := postReport(t.Context(), s.Handler(), "/export", body)
	if w.Code != 200 {
		t.Fatalf("family capture status %d", w.Code)
	}
	raw := reportAttachment(t, w.Body.String(), "report-data")
	reader, err := OpenReportBlocks(raw, attachmentLoader(w.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery(reader.state.Query)
	checkReportPrivacy(t, w.Body.String(), raw, "private", desc.ID)
	if q.Get("p.Family.dynamic_series") != "include.c2l6ZXM.YQ,Yg" {
		t.Errorf("wrong saved family identities %q", reader.state.Query)
	}
	a, b := reader.PanelPair(g.Name, comparisonA, endA, reader.state.Query)
	if !strings.Contains(a, `data-series="a" data-time=`) || !strings.Contains(b, `data-series="b" data-time=`) ||
		strings.Contains(a, `data-series="b" data-time=`) || strings.Contains(b, `data-series="a" data-time=`) {
		t.Error("missing one-sided readings")
	}
	if got := reader.renderer.palettes[g.Name].ReportColors("", keys); len(want) != 1 || !slices.Equal(got, want) {
		t.Errorf("lost B's assigned color, got %v want %v", got, want)
	}
}

func TestReportComparisonFailureInB(t *testing.T) {
	desc := fixtureSource(t)
	for _, tc := range []struct{ status, want int }{{409, 409}, {422, 413}, {500, 502}} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/source" {
					json.NewEncoder(w).Encode(desc)
					return
				}
				if r.URL.Query().Get("from") == comparisonA {
					sourcePoint(w, r, desc.ID, 1)
					return
				}
				w.Header().Set(source.IDHeader, desc.ID)
				if tc.status == http.StatusConflict {
					w.Header().Set(source.IDHeader, chartHost)
				}
				http.Error(w, "private failure", tc.status)
			})
			h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, map[string][]config.Graph{
				"east": {{Name: "Series", Metric: config.MetricList{"m"}}},
			})
			w := postReport(t.Context(), h, comparisonRoute, comparisonRequest(desc.ID, endA, endB))
			if w.Code != tc.want || w.Header().Get("Content-Disposition") != "" || strings.Contains(w.Body.String(), "private failure") ||
				tc.want == 413 && !strings.Contains(w.Body.String(), "shorter") {
				t.Fatalf("failed B returned status %d, bytes %d", w.Code, w.Body.Len())
			}
		})
	}
}

func TestReportComparisonIncompleteData(t *testing.T) {
	state := reportState{From: chartTime(0), To: chartTime(60), Compare: &reportPeriod{From: chartTime(30), To: chartTime(90)}}
	panel := reportPanel{
		Graph:          config.Graph{Name: "State", Table: true, Metric: config.MetricList{"role"}},
		reportEvidence: reportEvidence{Table: &reportTable{From: chartTime(0), To: chartTime(60), Metrics: map[string]reportReadings{"role": {}}}},
		Compare:        &reportEvidence{Table: &reportTable{From: chartTime(30), To: chartTime(90), Metrics: map[string]reportReadings{"role": {}}}},
	}
	for name, change := range map[string]func(*reportState, *reportPanel){
		"missing B bounds": func(s *reportState, p *reportPanel) { s.Compare = nil },
		"unequal duration": func(s *reportState, p *reportPanel) {
			s.Compare = &reportPeriod{From: chartTime(30), To: chartTime(89)}
			p.Compare = &reportEvidence{Table: &reportTable{From: chartTime(30), To: chartTime(89), Metrics: p.Table.Metrics}}
		},
		"missing A":       func(s *reportState, p *reportPanel) { p.Table = nil },
		"missing B":       func(s *reportState, p *reportPanel) { p.Compare = nil },
		"wrong B kind":    func(s *reportState, p *reportPanel) { p.Compare = &reportEvidence{Chart: &reportChart{}} },
		"wrong B cutoffs": func(s *reportState, p *reportPanel) { p.Compare = &p.reportEvidence },
		"missing history": func(s *reportState, p *reportPanel) {
			p.Compare = &reportEvidence{Table: &reportTable{From: chartTime(30), To: chartTime(90)}}
		},
		"missing series": func(s *reportState, p *reportPanel) {
			p.Graph = config.Graph{Name: "Series", Metric: config.MetricList{"a", "b"}}
			p.reportEvidence = reportEvidence{Chart: &reportChart{Inputs: map[string][]agent.Point{"a": nil, "b": nil}}}
			p.Compare = &reportEvidence{Chart: &reportChart{Inputs: map[string][]agent.Point{"a": nil}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, p := state, panel
			change(&s, &p)
			raw, err := json.Marshal(map[string]any{"state": s, "panels": []reportPanel{p}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := OpenReport(raw); !errors.Is(err, errInvalidReport) {
				t.Fatalf("accepted incomplete comparison, err %v", err)
			}
		})
	}
	state.Compare, panel.Compare = nil, nil
	raw, err := json.Marshal(map[string]any{"state": state, "panels": []reportPanel{panel}})
	if err != nil {
		t.Fatal(err)
	}
	reader, err := OpenReport(raw)
	if err != nil {
		t.Fatal(err)
	}
	a, b := reader.PanelPair("State", comparisonA, endA, "")
	if a != "" || b != "" || reader.HistoryB("State", "role", comparisonA, endA, 0) != "" ||
		reader.Panel("State", comparisonA, endA, "") == "" || strings.Contains(reader.State(), `"compare"`) {
		t.Error("single-period report exposed comparison data or lost its panel")
	}
}

func TestReportComparisonReplay(t *testing.T) {
	if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
		t.Skip("make report is required for a complete attachment")
	}
	desc := fixtureSource(t)
	const cutoffB = "2027-01-15T08:00:44.987654321Z"
	edgeB, _ := time.Parse(time.RFC3339Nano, cutoffB)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		// The two reads intentionally observe different writes within the overlap.
		label, edge := "first run", chartTime(14)
		if r.URL.Query().Get("from") == comparisonB {
			label, edge = "second run", edgeB
		}
		f := chartFixture{metrics: map[string][]chartReading{
			"role": {{chartTime(-1), "text", "opening " + label}, {edge, "text", label}, {edge.Add(time.Nanosecond), "text", "later " + label}},
			"m":    {{edge, "gauge", 7}, {edge.Add(time.Nanosecond), "gauge", 99}},
		}}
		f.serve(w, r)
	})
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, map[string][]config.Graph{
		"east": {{Name: "State", Table: true, Metric: config.MetricList{"role"}}, {Name: "Series", Metric: config.MetricList{"m"}}},
	})
	w := postReport(t.Context(), h, comparisonRoute, comparisonRequest(desc.ID, endA, endB))
	if w.Code != 200 {
		t.Fatalf("comparison status %d", w.Code)
	}
	reader, err := openAttachment(t, w.Body.String())
	if err != nil {
		t.Fatal(err)
	}
	const from, to = "2027-01-15T08:00:10.123456789Z", "2027-01-15T08:00:14.123456789Z"
	a, b := reader.PanelPair("State", from, to, "")
	if !strings.Contains(a, "first run") || !strings.Contains(b, "second run") || strings.Contains(a+b, "later") {
		t.Fatal("table cutoffs did not follow exact elapsed offsets")
	}
	a, b = reader.PanelPair("Series", from, to, "")
	for _, body := range []string{a, b} {
		if !strings.Contains(body, `data-value="7.00"`) || strings.Contains(body, `data-value="99.00"`) {
			t.Error("chart did not include its precise right edge")
		}
	}
	const overlap = "2027-01-15T08:00:40Z"
	for want, raw := range map[string]string{
		"later first run": reader.History("State", "role", overlap, cutoffB, 0),
		"second run":      reader.HistoryB("State", "role", overlap, cutoffB, 0),
	} {
		var page reportHistoryPage
		if err := json.Unmarshal([]byte(raw), &page); err != nil || page.End == nil || page.End.Value != want {
			t.Fatalf("expected %q in overlapping history, got %s", want, raw)
		}
	}
	if reader.HistoryB("State", "role", from, to, 0) != "" {
		t.Fatal("B history accepted a selection outside B")
	}
	for _, tc := range []struct{ name, from, to, query string }{
		{"State", "2027-01-15T08:00:00Z", to, ""},
		{"State", from, "2027-01-15T08:01:00.123456789Z", ""},
		{"State", to, from, ""},
		{"Other", from, to, ""},
		{"Series", from, to, "%"},
	} {
		if a, b := reader.PanelPair(tc.name, tc.from, tc.to, tc.query); a != "" || b != "" {
			t.Errorf("partial or invalid pair for %+v", tc)
		}
	}
}
