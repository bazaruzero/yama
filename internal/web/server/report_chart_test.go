package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

func chartTime(sec int) time.Time {
	return time.Unix(1800000000+int64(sec), 123456789).UTC()
}

type chartReading struct {
	At    time.Time `json:"timestamp"`
	Type  string    `json:"type"`
	Value any       `json:"value"`
}

type chartFixture struct {
	metrics  map[string][]chartReading
	families map[string][]dynamic.Snapshot
	os       []osmetrics.Sample
}

func (f chartFixture) serve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, _ := time.Parse(time.RFC3339Nano, q.Get("from"))
	to, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
	within := func(at time.Time) bool { return !at.Before(from) && !at.After(to) }
	enc := json.NewEncoder(w)
	switch r.URL.Path {
	case dynamicTestRoute:
		name := q.Get("family")
		var frames = []dynamic.Snapshot{}
		for _, frame := range f.families[name] {
			if within(frame.Timestamp) {
				frames = append(frames, frame)
			}
		}
		enc.Encode(map[string]any{"family": name, "snapshots": frames})
	case "/api/v1/os/history":
		rows := []osmetrics.Sample{}
		for _, sample := range f.os {
			if within(sample.Timestamp) {
				rows = append(rows, sample)
			}
		}
		enc.Encode(rows)
	default:
		name, op, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/v1/metrics/"), "/")
		rows, found := f.metrics[name]
		if !found {
			http.Error(w, "missing", 500)
			return
		}
		var start, end *chartReading
		inside := []chartReading{}
		for _, row := range rows {
			if row.At.After(to) {
				break
			}
			end = &row
			if !row.At.After(from) {
				start = &row
			}
			if row.At.After(from) || op == "data" && row.At.Equal(from) {
				inside = append(inside, row)
			}
		}
		switch op {
		case "data":
			enc.Encode(inside)
		case "latest":
			enc.Encode(end)
		case "history":
			slices.Reverse(inside)
			enc.Encode(map[string]any{"at_start": start, "at_end": end, "records": inside, "next": ""})
		default:
			http.Error(w, "unknown operation", 500)
		}
	}
}

func chartServer(t *testing.T, g config.Graph, serve http.HandlerFunc) *Server {
	t.Helper()
	id := fixtureSource(t).ID
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("source") != id {
			t.Error("unbound chart read")
		}
		w.Header().Set(source.IDHeader, id)
		if g.OS {
			if r.URL.Query().Get("host_id") != chartHost {
				t.Error("unbound host read")
			}
			w.Header().Set("Yama-OS-Metrics", "enabled")
			w.Header().Set("Yama-OS-Host-ID", chartHost)
		}
		serve(w, r)
	})
	ep.Timeout = &config.Duration{Duration: 10 * time.Second}
	s, err := NewServer(config.SystemConfig{Agent: ep}, []config.Graph{g}, agent.NewClient(ep.Host, ep.Port, ep.EffectiveTimeout()), nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var chartHost = strings.Repeat("c", 64)

// The reader has no HTTP client or access to the acquisition server's palette.
func captureAndCompare(t *testing.T, s *Server, g config.Graph) (string, func(int, int, url.Values) panelView) {
	t.Helper()
	sourceID := fixtureSource(t).ID
	captured, err := s.captureChart(t.Context(), g, chartTime(0), chartTime(10), sourceID, chartHost)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(captured)
	if err != nil {
		t.Fatal(err)
	}
	var saved reportChart
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	reader := &Server{now: s.now, palettes: map[string]*chart.DynamicPalette{g.Name: {}}}
	return string(raw), func(a, b int, q url.Values) panelView {
		t.Helper()
		selected := timeRange{from: chartTime(a), to: chartTime(b)}
		view := panelMetadata(g, q, q.Encode(), selected, nil)
		view.from, view.to, view.HostID = selected.from, selected.to, chartHost
		live, conflict := s.fetchPanel(t.Context(), view, q, sourceID)
		if conflict != nil || live.State == stateError {
			t.Fatalf("fixture failed for %q", g.Name)
		}
		got := reader.replayChart(t.Context(), &saved, view, q)
		if got.Chart != live.Chart || got.Legend != live.Legend || got.Graph.Unit != live.Graph.Unit || got.AutoUnit != live.AutoUnit ||
			got.State != live.State || got.Message != live.Message || got.ShowAllDynamicSeries != live.ShowAllDynamicSeries ||
			got.FamilyStatus != live.FamilyStatus || got.StatusAt != live.StatusAt || !reflect.DeepEqual(got.FamilyOmissions, live.FamilyOmissions) {
			t.Fatalf("%s [%d,%d] differs from live, state %s/%s, chart lengths %d/%d, legends %s / %s, messages %q / %q", g.Name, a, b, got.State, live.State, len(got.Chart), len(live.Chart), got.Legend, live.Legend, got.Message, live.Message)
		}
		after, err := json.Marshal(saved)
		if err != nil || string(after) != string(raw) {
			t.Fatal("replay changed the saved inputs")
		}
		return got
	}
}

func TestReportChartDenseHiddenAndEmpty(t *testing.T) {
	g := config.Graph{Name: "Dense", Metric: config.MetricList{"io.read", "io.write"}, MetricColors: map[string]string{"io.write": "#abcdef"}}
	f := chartFixture{metrics: map[string][]chartReading{"io.read": {{chartTime(0), "gauge", 11}}}}
	for i := 0; i <= 3000; i++ {
		v := 1
		if i == 1501 {
			v = 735
		}
		f.metrics["io.write"] = append(f.metrics["io.write"], chartReading{chartTime(0).Add(time.Duration(i) * time.Millisecond), "gauge", v})
	}
	_, compare := captureAndCompare(t, chartServer(t, g, f.serve), g)
	compare(0, 10, url.Values{"p.Dense.series": {"io.read"}})
	compare(0, 10, nil)
	v := compare(1, 2, url.Values{"p.Dense.series": {"io.write"}, "p.Dense.compact": {"1"}})
	if !strings.Contains(string(v.Chart), `data-value="735.00"`) || !strings.Contains(string(v.Legend), "#abcdef") {
		t.Error("lost original spike or color")
	}
	if compare(4, 5, nil).State != stateNoData {
		t.Error("invented a reading in the empty interval")
	}
}

func TestReportChartRankLabelsStatusOmissionsAndThresholds(t *testing.T) {
	g := config.Graph{Name: "Rank", Family: "sizes", FamilyLines: true, IdentityKeys: true, Rank: &config.FamilyRank{By: "max", Limit: 1, Contains: "public"},
		StatusMetric: "status", OmittedMetric: "omitted", Thresholds: []config.Threshold{{Metric: "limit", Label: "Limit"}}}
	f := chartFixture{families: map[string][]dynamic.Snapshot{"sizes": {
		{Timestamp: chartTime(0), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "v1:a::public.main", Value: 5}, {Key: "v1:b::public.old", Value: 4}, {Key: "v1:c::private", Value: 998877}}},
		{Timestamp: chartTime(3), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "v1:a::public.main", Value: 6}, {Key: "v1:b::public.win", Value: 8}}},
		{Timestamp: chartTime(8), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "v1:a::public.main", Value: 12}, {Key: "v1:b::renamed", Value: 16}}},
		{Timestamp: chartTime(10), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "v1:c::private", Value: 998877}}},
	}}, metrics: map[string][]chartReading{
		"status":  {{chartTime(-1), "text", dynamic.StatusPartialPrivileges}, {chartTime(7), "text", dynamic.StatusPollFailed}},
		"omitted": {{chartTime(1), "gauge", 2}, {chartTime(5), "gauge", 0}},
		"limit":   {{chartTime(-1), "gauge", 30}, {chartTime(4), "gauge", 42}},
	}}
	raw, compare := captureAndCompare(t, chartServer(t, g, f.serve), g)
	if strings.Contains(raw, "private") || strings.Contains(raw, "998877") {
		t.Fatal("permanently excluded member in report")
	}
	full := compare(0, 10, nil)
	if !strings.Contains(string(full.Legend), "public.main") || full.FamilyStatus.Severity != chartError || !full.FamilyOmissions.OpeningUnknown {
		t.Fatal("lost winner or range evidence")
	}
	earlier := compare(1, 4, nil)
	if !strings.Contains(string(earlier.Legend), "public.win") || earlier.FamilyStatus.Severity != chartWarning || earlier.FamilyOmissions.Count != 2 {
		t.Fatal("did not recalculate earlier window")
	}
	compare(1, 4, url.Values{dynamicFilterKey(g.Name): {"exclude.c2l6ZXM.djE6Yjo6"}})
	later := compare(6, 9, nil)
	if !strings.Contains(string(later.Chart), `data-threshold-caption="Limit · 42"`) || later.FamilyOmissions.Count != 0 {
		t.Error("stale gauge opening")
	}
	compare(9, 10, nil)
	compare(0, 10, nil)
	g.FamilyLines = false
	_, compare = captureAndCompare(t, chartServer(t, g, f.serve), g)
	if v := compare(0, 10, nil); strings.Contains(string(v.Chart), "empty-hit") {
		t.Error("an excluded population is not an empty observation")
	}
}

func TestReportChartNamedRatio(t *testing.T) {
	g := config.Graph{Name: "Ratio", Metric: config.MetricList{"failed"}, Derived: &config.Derived{Denominator: "transactions", Unit: "%"}}
	f := chartFixture{metrics: map[string][]chartReading{
		"failed":       {{chartTime(0), "counter", 5}, {chartTime(5), "counter", 9}, {chartTime(10), "counter", 12}},
		"transactions": {{chartTime(0), "counter", 50}, {chartTime(5), "counter", 100}, {chartTime(6), "counter", 120}, {chartTime(10), "counter", 130}},
	}}
	_, compare := captureAndCompare(t, chartServer(t, g, f.serve), g)
	if v := compare(0, 10, nil); !strings.Contains(string(v.Chart), `data-value="8"`) || strings.Count(string(v.Chart), `class="hit"`) != 1 {
		t.Error("ratio should only include aligned pairs")
	}
	compare(1, 10, nil)
}

func TestReportChartPairsResetsAndTotals(t *testing.T) {
	f := chartFixture{families: map[string][]dynamic.Snapshot{"resets": {
		{Timestamp: chartTime(5), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "privateA", Value: 1800000003}}},
	}}}
	for i, sec := range []int{0, 5, 10} {
		for _, name := range []string{"hits", "reads"} {
			a, b := 9*i, i
			if name == "reads" {
				a, b = i, 89*i
			}
			f.families[name] = append(f.families[name], dynamic.Snapshot{Timestamp: chartTime(sec), ValueType: dynamic.Counter, Observations: []dynamic.Observation{
				{Key: "privateA", Value: 9912345 + float64(a)}, {Key: "privateB", Value: 8876543 + float64(b)},
			}})
		}
	}
	for _, g := range []config.Graph{
		{Name: "Rate", Family: "hits", Rate: true, ResetFamily: "resets"},
		{Name: "Delta", Family: "hits", Delta: true, SumMembers: true, FamilyLines: true, ResetFamily: "resets"},
		{Name: "Ratio", Family: "hits", Derived: &config.Derived{Denominator: "reads", SumInputs: true, Unit: "%"}, SumMembers: true, FamilyLines: true, ResetFamily: "resets"},
		{Name: "Per member", Family: "hits", Derived: &config.Derived{Denominator: "reads", SumInputs: true, Unit: "%"}, FamilyLines: true, ResetFamily: "resets"},
	} {
		t.Run(g.Name, func(t *testing.T) {
			raw, compare := captureAndCompare(t, chartServer(t, g, f.serve), g)
			if g.SumMembers && (strings.Contains(raw, "private") || strings.Contains(raw, "9912345") || strings.Contains(raw, "8876543")) {
				t.Fatal("member details in a total")
			}
			full := compare(0, 10, nil)
			if g.SumMembers && !strings.Contains(string(full.Chart), `data-partial="true"`) {
				t.Error("reset lost partial coverage")
			}
			if compare(1, 9, nil).State != stateNoData {
				t.Error("first reading was used as a change")
			}
			compare(5, 10, nil)
			compare(0, 5, nil)
		})
	}
}

func TestReportChartLookback(t *testing.T) {
	f := chartFixture{metrics: map[string][]chartReading{"size": {}}, families: map[string][]dynamic.Snapshot{}}
	for i, sec := range []int{-5, 0, 5, 7, 10} {
		n := 7812345 - i*10
		f.metrics["size"] = append(f.metrics["size"], chartReading{chartTime(sec), "gauge", n})
		f.families["size"] = append(f.families["size"], dynamic.Snapshot{Timestamp: chartTime(sec), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "db", Value: float64(n)}}})
	}
	for _, g := range []config.Graph{
		{Name: "Named", Metric: config.MetricList{"size"}},
		{Name: "Family", Family: "size", FamilyLines: true, Rank: &config.FamilyRank{By: "max", Limit: 1}},
	} {
		g.Derived = &config.Derived{Lookback: 5 * time.Second, ByteDivisor: 10}
		raw, compare := captureAndCompare(t, chartServer(t, g, f.serve), g)
		if strings.Contains(raw, "78123") || strings.Contains(raw, chartTime(-5).Format(time.RFC3339Nano)) {
			t.Fatal("exposed absolute gauge history")
		}
		if !strings.Contains(string(compare(0, 10, nil).Chart), `data-value="-1"`) {
			t.Error("missing signed change")
		}
		compare(5, 8, nil)
		compare(7, 10, nil)
	}
}

func TestReportChartOS(t *testing.T) {
	for _, g := range []config.Graph{
		{Name: "Memory", OS: true, Metric: config.MetricList{"memory.used"}},
		{Name: "Network", OS: true, Family: "network.traffic", FamilyLines: true},
	} {
		key := "memory.used"
		if g.Family != "" {
			key = "eth0 IN"
		}
		f := chartFixture{os: []osmetrics.Sample{
			{Timestamp: chartTime(0), Values: map[string]float64{key: 1 << 20}},
			{Timestamp: chartTime(3), Values: map[string]float64{}},
			{Timestamp: chartTime(5), Values: map[string]float64{key: 2048}},
		}}
		_, compare := captureAndCompare(t, chartServer(t, g, f.serve), g)
		compare(0, 10, nil)
		if v := compare(3, 6, nil); !strings.HasPrefix(v.Graph.Unit, "KiB") {
			t.Error("did not recompute OS scale")
		}
	}
}

func TestReportChartReadErrors(t *testing.T) {
	g := config.Graph{Name: "Evidence", Family: "series", StatusMetric: "status", OmittedMetric: "omitted"}
	id := fixtureSource(t).ID
	other := testSource(t, "another", "replacement").ID
	s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case dynamicTestRoute:
			writeDynamicHistory(w, r, id, `[{"key":"ok","value":1}]`)
		case "/api/v1/metrics/omitted/history":
			w.Header().Set(source.IDHeader, other)
			w.WriteHeader(http.StatusConflict)
		default:
			http.Error(w, "optional failure", 500)
		}
	})
	_, err := s.captureChart(t.Context(), g, chartTime(0), chartTime(10), id, "")
	if _, ok := errors.AsType[*agent.SourceConflict](err); !ok {
		t.Fatalf("did not reject an optional conflict: %v", err)
	}
	g.OmittedMetric = ""
	_, compare := captureAndCompare(t, s, g)
	if v := compare(0, 10, nil); v.State != stateChart || v.FamilyStatus.Label != "" {
		t.Error("optional failure lost chart or invented a status")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.captureChart(ctx, g, chartTime(0), chartTime(10), id, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled capture returned %v", err)
	}

	g = config.Graph{Name: "CPU", OS: true, Metric: config.MetricList{"cpu.total"}}
	disabled := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) })
	_, compare = captureAndCompare(t, disabled, g)
	if v := compare(0, 10, nil); v.State != stateDynamicUnavailable {
		t.Error("disabled group treated as empty")
	}
	s = chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Yama-OS-Host-ID", other)
		w.WriteHeader(http.StatusConflict)
	})
	if _, err := s.captureChart(t.Context(), g, chartTime(0), chartTime(10), id, chartHost); err == nil {
		t.Error("accepted changed host")
	}

	g = config.Graph{Name: "Bounded", Metric: config.MetricList{"events"}}
	s = chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(dynamic.MaxHistoryBytes+1))
		fmt.Fprint(w, "[]")
	})
	if _, err := s.captureChart(t.Context(), g, chartTime(0), chartTime(10), id, ""); !errors.Is(err, agent.ErrDynamicRange) {
		t.Fatalf("did not reject oversized data: %v", err)
	}
}

func TestReportChartOptionalEvidence(t *testing.T) {
	id := fixtureSource(t).ID
	other := testSource(t, "another", "replacement").ID
	for _, scenario := range []string{"slow status", "mismatched status", "unverified conflict", "oversized threshold"} {
		t.Run(scenario, func(t *testing.T) {
			g := config.Graph{Name: "Bound", Family: "series", StatusMetric: "state"}
			if scenario == "oversized threshold" {
				g.Thresholds = []config.Threshold{{Metric: "setting", Label: "Limit"}}
				g.StatusMetric = ""
			}
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == dynamicTestRoute {
					writeDynamicHistory(w, r, id, `[{"key":"sample","value":1}]`)
					return
				}
				switch scenario {
				case "slow status":
					<-r.Context().Done()
				case "mismatched status":
					w.Header().Set(source.IDHeader, other)
					fmt.Fprint(w, `{"at_start":null,"at_end":null,"records":[],"next":""}`)
				case "unverified conflict":
					w.Header().Del(source.IDHeader)
					w.WriteHeader(http.StatusConflict)
				case "oversized threshold":
					w.WriteHeader(http.StatusUnprocessableEntity)
				}
			})
			s.cfg.Agent.Timeout = &config.Duration{Duration: 500 * time.Millisecond}
			data, err := s.captureChart(t.Context(), g, chartTime(0), chartTime(10), id, "")
			switch scenario {
			case "slow status":
				if err != nil || data == nil || len(data.Status) != 0 {
					t.Fatalf("lost verified chart on unavailable optional evidence: %v", err)
				}
			case "mismatched status", "unverified conflict":
				if !errors.Is(err, agent.ErrSourceMismatch) || data != nil {
					t.Fatal("accepted unverifiable source on an optional read")
				}
			case "oversized threshold":
				if !errors.Is(err, agent.ErrDynamicRange) || data != nil {
					t.Fatalf("failed to reject excessive history: %v", err)
				}
			}
		})
	}
}

func TestReportChartResponseLimits(t *testing.T) {
	id := fixtureSource(t).ID
	for _, g := range []config.Graph{
		{Name: "status", Family: "series", StatusMetric: "state"},
		{Name: "omissions", Family: "series", OmittedMetric: "lost"},
		{Name: "threshold", Family: "series", Thresholds: []config.Threshold{{Metric: "setting", Label: "Limit"}}},
		{Name: "OS bytes", OS: true, Family: "io.utilization"},
		{Name: "OS categories", OS: true, Family: "io.utilization"},
	} {
		t.Run(g.Name, func(t *testing.T) {
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == dynamicTestRoute {
					writeDynamicHistory(w, r, id, `[{"key":"sample","value":1}]`)
					return
				}
				switch g.Name {
				case "OS categories":
					values := make(map[string]float64)
					for i := range dynamic.MaxCategories + 1 {
						values[fmt.Sprint("device", i)] = 0
					}
					json.NewEncoder(w).Encode([]osmetrics.Sample{{Timestamp: chartTime(1), Values: values}})
				case "OS bytes":
					w.Header().Set("Content-Length", fmt.Sprint(dynamic.MaxHistoryBytes+1))
					fmt.Fprint(w, "[]")
				case "status":
					w.Header().Set("Content-Length", fmt.Sprint((64<<10)+1))
					fmt.Fprint(w, "{}")
				default:
					w.(http.Flusher).Flush()
					fmt.Fprint(w, strings.Repeat(" ", (64<<10)+1))
				}
			})
			data, err := s.captureChart(t.Context(), g, chartTime(0), chartTime(10), id, chartHost)
			if data != nil || !errors.Is(err, agent.ErrDynamicRange) {
				t.Fatalf("excessive chart input did not request a shorter interval: %v", err)
			}
		})
	}
}
