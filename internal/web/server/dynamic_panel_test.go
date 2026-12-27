package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/chart"
	"github.com/bazaruzero/yama/internal/web/config"
)

const dynamicTestFamily = "pg/wait?実行"
const dynamicTestRoute = "/api/v1/dynamic/snapshots"

func testDynamicGraph(name string) config.Graph {
	return config.Graph{Name: name, Family: dynamicTestFamily}
}

func writeDynamicHistory(w http.ResponseWriter, r *http.Request, id, observations string) {
	w.Header().Set(source.IDHeader, id)
	fmt.Fprintf(w, "{\"family\":%q,\"snapshots\":[{\"timestamp\":%q,\"value_type\":\"gauge\",\"observations\":%s}]}",
		r.URL.Query().Get("family"), r.URL.Query().Get("to"), observations)
}

func refuseDynamicHistory(w http.ResponseWriter) {
	w.WriteHeader(http.StatusUnprocessableEntity)
	fmt.Fprint(w, `{"code":"dynamic_range_too_large","error":"test limit"}`)
}

func writeDynamicSnapshots(w http.ResponseWriter, snapshots []dynamic.Snapshot) {
	json.NewEncoder(w).Encode(struct {
		Family    string             `json:"family"`
		Snapshots []dynamic.Snapshot `json:"snapshots"`
	}{dynamicTestFamily, snapshots})
}

func TestDynamicColorsScopedToAgentSourceAndGraph(t *testing.T) {
	one, two := fixtureSource(t).ID, testSource(t, "second-db", "second-metrics").ID
	var subset atomic.Bool
	serve := func(w http.ResponseWriter, r *http.Request) {
		keys := `[{"key":"IO:WALSync","value":9},{"key":"Lock:extend","value":2}]`
		if subset.Load() {
			keys = `[{"key":"Lock:extend","value":2}]`
		}
		writeDynamicHistory(w, r, r.URL.Query().Get("source"), keys)
	}
	graphs := []config.Graph{testDynamicGraph("First"), testDynamicGraph("Other")}
	agentA, agentB := newRawTestServer(t, serve, graphs), newRawTestServer(t, serve, graphs)
	colorRE := regexp.MustCompile(`data-series="Lock:extend" data-series-index="\d+" style="--series-color:([^"]+)"`)
	color := func(server *httptest.Server, panel, id string) string {
		t.Helper()
		body, err := getResponseBody(server.URL + "/panels/" + panel + "?source=" + id)
		if err != nil {
			t.Error(err)
			return ""
		}
		found := colorRE.FindStringSubmatch(body)
		if len(found) != 2 {
			t.Errorf("missing Lock color for %s", panel)
			return ""
		}
		return found[1]
	}
	initial := color(agentA, "First", one)
	subset.Store(true)
	fresh := color(agentA, "Other", one)
	if fresh == initial {
		t.Error("an independent panel with only Lock should have a fresh first choice")
	}
	for _, scope := range []struct {
		server *httptest.Server
		id     string
	}{{agentA, two}, {agentB, one}} {
		if got := color(scope.server, "First", scope.id); got != fresh {
			t.Errorf("fresh agent/source inherited an earlier panel color %q, want %q", got, fresh)
		}
	}
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			if got := color(agentA, "First", one); got != "" && got != initial {
				t.Errorf("Lock changed color on overlapping refresh from %q to %q", initial, got)
			}
		})
	}
	group.Wait()
}

func TestDynamicAreaPanelUsesGraphPriorities(t *testing.T) {
	graph := testDynamicGraph("Waits")
	graph.StackOrder = []string{"absent", "B", "C"}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Minute)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeDynamicSnapshots(w, []dynamic.Snapshot{
			{Timestamp: start, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
				{Key: "A", Value: 20}, {Key: "B", Value: 2}, {Key: "C", Value: 30},
			}},
			{Timestamp: end, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
				{Key: "A", Value: 10}, {Key: "B", Value: 34}, {Key: "C", Value: 1},
			}},
		})
	}, []config.Graph{graph})
	query := url.Values{"from": {start.Format(time.RFC3339)}, "to": {end.Format(time.RFC3339)}}
	body := getBound(t, ts.URL+"/panels/Waits?"+query.Encode())
	matches := regexp.MustCompile(`<rect class="hit"[^>]*data-series="([^"]+)"`).FindAllStringSubmatch(body, -1)
	var keys []string
	for _, match := range matches {
		keys = append(keys, match[1])
	}
	if strings.Join(keys, ",") != "A,C,B,A,C,B" {
		t.Errorf("area hits from top to bottom = %v, want A C B in both frames", keys)
	}
}

func TestDynamicGroupedAreaUsesSourcePositionsAndExactPriorities(t *testing.T) {
	path := filepath.Join(t.TempDir(), "graphs.yaml")
	const graphs = `graphs:
  - name: Waits
    family: ` + dynamicTestFamily + `
    stack_groups: {inherit_from: Types, metric_prefix: wet., separator: "::"}
    stack_order: [missing, IOOther, Lock]
  - name: Types
    metric: [total, wet.CPU, {name: wet.IO, color_hex: "#264CC7"}, wet.Lock, wet.LWLock]
`
	if err := os.WriteFile(path, []byte(graphs), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	const hidden = "Lock::待機::😀"
	raw := []string{"A", "A-::x", "A::z", "CPU", "IO::Read", "IOOther::X", "LWLock::Y", "Lock::X", hidden, "io::later"}
	want := []string{"IOOther::X", "Lock::X", hidden, "CPU", "IO::Read", "LWLock::Y", "A", "A::z", "A-::x", "io::later"}
	var observations []dynamic.Observation
	for i, key := range raw {
		observations = append(observations, dynamic.Observation{Key: key, Value: float64(i + 1)})
	}
	var calls atomic.Int32
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != dynamicTestRoute || calls.Add(1) != 1 {
			t.Errorf("unexpected request for %s", r.URL.Path)
		}
		writeDynamicSnapshots(w, []dynamic.Snapshot{
			{Timestamp: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ValueType: dynamic.Gauge, Observations: observations},
			{Timestamp: time.Date(2026, 1, 1, 0, 1, 0, 0, time.UTC), ValueType: dynamic.Gauge, Observations: observations},
		})
	}, cfg.Graphs)
	token := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	q := url.Values{"from": {"2026-01-01T00:00:00Z"}, "to": {"2026-01-01T00:01:00Z"},
		"p.Waits.dynamic_series": {"exclude." + token(dynamicTestFamily) + "." + token(hidden)}}
	body := getBound(t, ts.URL+"/panels/Waits?"+q.Encode())
	payload := regexp.MustCompile(`<script class="dynamic-zoom-data" type="application/json">([^<]+)</script>`).FindStringSubmatch(body)
	var coverage struct {
		StackOrder     []string
		CategoryColors [][2]string
		Snapshots      []dynamic.Snapshot
	}
	if len(payload) != 2 || json.Unmarshal([]byte(payload[1]), &coverage) != nil || len(coverage.Snapshots) != 2 {
		t.Fatal("missing grouped coverage")
	}
	if !reflect.DeepEqual(coverage.Snapshots[0].Observations, observations) {
		t.Error("grouping changed original observations")
	}
	if len(coverage.CategoryColors) != len(want) {
		t.Fatalf("got %d category colors, want %d", len(coverage.CategoryColors), len(want))
	}
	if !reflect.DeepEqual(coverage.StackOrder, want) {
		t.Errorf("order with hidden identities = %q, want %q", coverage.StackOrder, want)
	}
	bases := map[string]string{"CPU": "#3f72af", "IO::Read": "#264CC7", "Lock::X": "#8e6bbf", "LWLock::Y": "#c44e52"}
	for i, pair := range coverage.CategoryColors {
		if base := bases[pair[0]]; base != "" && pair[1] != base {
			t.Errorf("color for %q = %s, want %s", pair[0], pair[1], base)
		}
		if pair[0] != want[i] || !strings.Contains(body, fmt.Sprintf(`data-series="%s" data-series-index="%d" style="--series-color:%s"`, want[i], i, pair[1])) {
			t.Errorf("legend entry %d = %q, want %q", i, pair, want[i])
		}
		inPlot := strings.Contains(body, `class="stack-layer" data-series="`+pair[0]+`" fill="`+pair[1]+`"`)
		if inPlot != (pair[0] != hidden) {
			t.Errorf("wrong layer for %q after filtering %q", pair[0], hidden)
		}
	}
}

func TestDynamicPanelSplitHistory(t *testing.T) {
	desc := fixtureSource(t)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(ns int) time.Time { return from.Add(time.Duration(ns) * time.Nanosecond) }
	sample := func(ns int, key string, value float64) dynamic.Snapshot {
		return dynamic.Snapshot{
			Timestamp: at(ns), ValueType: dynamic.Gauge,
			Observations: []dynamic.Observation{{Key: key, Value: value}},
		}
	}
	type bounds struct{ from, to int }
	left := []dynamic.Snapshot{
		sample(0, "only-left", 1),
		sample(1998, "shared", 0), sample(1999, "shared", 2), sample(2000, "shared", 4),
	}
	right := make([]dynamic.Snapshot, 0, 512)
	for i := range 511 {
		right = append(right, sample(2001+i, fmt.Sprintf("right-%03d", i), float64(i+1)))
	}
	right = append(right, sample(4000, "shared", 10))
	for _, tc := range []struct {
		name      string
		window    bounds
		requests  []bounds
		responses map[bounds][]dynamic.Snapshot
		originals []dynamic.Snapshot
		wantCache bool
	}{
		{
			name: "wide history", window: bounds{0, 4000},
			requests:  []bounds{{0, 4000}, {0, 2000}, {0, 1000}, {1001, 2000}, {1001, 1500}, {1501, 2000}, {2001, 4000}},
			responses: map[bounds][]dynamic.Snapshot{{0, 1000}: left[:1], {1001, 1500}: {}, {1501, 2000}: left[1:], {2001, 4000}: right},
			originals: append(append([]dynamic.Snapshot(nil), left...), right...),
		},
		{
			name: "ordinary success", window: bounds{2001, 4000},
			requests:  []bounds{{2001, 4000}},
			responses: map[bounds][]dynamic.Snapshot{{2001, 4000}: right},
			originals: right, wantCache: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				i := int(calls.Add(1)) - 1
				if i >= len(tc.requests) {
					t.Errorf("unexpected dynamic history request %s", r.URL)
					http.NotFound(w, r)
					return
				}
				b := tc.requests[i]
				want := url.Values{
					"source": {desc.ID}, "family": {dynamicTestFamily},
					"from": {at(b.from).Format(time.RFC3339Nano)}, "to": {at(b.to).Format(time.RFC3339Nano)},
				}
				if got := r.URL.Query(); r.URL.Path != dynamicTestRoute || !reflect.DeepEqual(got, want) {
					t.Errorf("history request %d = %s, want %s?%s", i+1, r.URL, dynamicTestRoute, want.Encode())
					http.NotFound(w, r)
					return
				}
				snapshots, ok := tc.responses[b]
				if !ok {
					refuseDynamicHistory(w)
					return
				}
				writeDynamicSnapshots(w, snapshots)
			}, []config.Graph{testDynamicGraph("Waits")})
			window := chart.Options{From: at(tc.window.from), To: at(tc.window.to), Panel: "Waits"}
			q := url.Values{"source": {desc.ID}, "from": {window.From.Format(time.RFC3339Nano)}, "to": {window.To.Format(time.RFC3339Nano)}}
			body := get(t, ts.URL+"/panels/Waits?"+q.Encode())
			if got := int(calls.Load()); got != len(tc.requests) {
				t.Errorf("history requests = %d, want %d", got, len(tc.requests))
			}
			want := chart.RenderStacked(dynamicTestFamily, tc.originals, nil, window)
			if want.Chart == "" || !strings.Contains(body, want.Chart) {
				t.Error("chart differs from direct rendering of the complete fixture")
			}
			if want.Legend == "" || !strings.Contains(body, want.Legend) {
				t.Error("legend differs from complete raw statistics and category identities")
			}
			if !tc.wantCache && !strings.Contains(body, `<span class="legend-name">shared</span> <strong class="legend-current">10</strong> <span class="legend-min">min 0</span> <span class="legend-max">max 10</span> <span class="legend-mean">mean 4.00</span>`) {
				t.Error("the split history lost the original mean or inclusive end reading")
			}
			if got := strings.Contains(body, `class="dynamic-zoom-data"`); got != tc.wantCache {
				t.Errorf("complete browser cache present = %t, want %t", got, tc.wantCache)
			}
		})
	}
}

func TestDynamicPanelSplitIntervalGrid(t *testing.T) {
	desc := fixtureSource(t)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(8001 * time.Millisecond)
	middle := from.Add(4000500 * time.Microsecond)
	snapshot := func(at time.Duration, value float64) dynamic.Snapshot {
		return dynamic.Snapshot{
			Timestamp: from.Add(at), ValueType: dynamic.Gauge,
			Observations: []dynamic.Observation{{Key: "shared", Value: value}},
		}
	}
	var left, right []dynamic.Snapshot
	for ms := 0; ms <= 8000; ms += 2 {
		if ms >= 20 && ms < 25 {
			continue // Leave the entire [20ms, 25ms) interval unobserved.
		}
		value := 2.0
		switch ms {
		case 2:
			value = 0
		case 4:
			value = 10
		case 4000:
			value = 1
		case 4002:
			value = 5
		case 4004:
			value = 12
		}
		reading := snapshot(time.Duration(ms)*time.Millisecond, value)
		if ms <= 4000 {
			left = append(left, reading)
		} else {
			right = append(right, reading)
		}
		if ms == 4000 {
			left = append(left, snapshot(4000500*time.Microsecond, 3))
			right = append(right, snapshot(4000500*time.Microsecond+time.Nanosecond, 4))
		}
	}
	right = append(right, snapshot(8001*time.Millisecond, 10))
	var calls atomic.Int32
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		windows := [3][2]time.Time{{from, to}, {from, middle}, {middle.Add(time.Nanosecond), to}}
		i := int(calls.Add(1)) - 1
		q := r.URL.Query()
		if i >= len(windows) || r.URL.Path != dynamicTestRoute || q.Get("family") != dynamicTestFamily ||
			q.Get("from") != windows[i][0].Format(time.RFC3339Nano) || q.Get("to") != windows[i][1].Format(time.RFC3339Nano) {
			t.Errorf("unexpected split history request %d: %s", i+1, r.URL)
			http.NotFound(w, r)
			return
		}
		switch i {
		case 0:
			refuseDynamicHistory(w)
		case 1:
			writeDynamicSnapshots(w, left)
		case 2:
			writeDynamicSnapshots(w, right)
		}
	}, []config.Graph{testDynamicGraph("Waits")})
	q := url.Values{"source": {desc.ID}, "from": {from.Format(time.RFC3339Nano)}, "to": {to.Format(time.RFC3339Nano)}}
	body := get(t, ts.URL+"/panels/Waits?"+q.Encode())
	if calls.Load() != 3 || !strings.Contains(body, `data-resolution="interval"`) || strings.Contains(body, `class="dynamic-zoom-data"`) {
		t.Fatal("full split selection did not use interval resolution without a raw zoom cache")
	}
	pattern := regexp.MustCompile(`<rect class="hit"[^>]*data-series="shared" data-interval-start="([^"]+)" data-interval-end="([^"]+)" data-value="([^"]+)"`)
	hits := pattern.FindAllStringSubmatch(body, -1)
	if len(hits) != 1600 {
		t.Errorf("got %d occupied intervals, want 1600", len(hits))
	}
	for i, hit := range hits {
		index := i
		if i >= 4 {
			index++ // The fifth full-window bucket is the gap.
		}
		start := from.Add(time.Duration(index) * 5 * time.Millisecond)
		end := start.Add(5 * time.Millisecond)
		if end.After(to) {
			end = to
		}
		want := "2"
		switch index {
		case 0:
			want = "4" // The first interval includes an observed zero.
		case 800:
			want = "5" // Two left readings and three right readings share this interval.
		case 1600:
			want = "6" // Includes the reading exactly at the clipped end once.
		}
		if hit[1] != start.Format(time.RFC3339Nano) || hit[2] != end.Format(time.RFC3339Nano) || hit[3] != want {
			t.Fatalf("interval %d = %v, want %s to %s, mean %s", index, hit[1:], start.Format(time.RFC3339Nano), end.Format(time.RFC3339Nano), want)
		}
	}
}

func TestDynamicPanelSplitFailures(t *testing.T) {
	const from = "2026-01-01T00:00:00Z"
	const to = "2026-01-01T00:00:00.000000001Z"
	desc := fixtureSource(t)
	replacement := testSource(t, "db-b", "after")
	for _, tc := range []struct {
		name, message string
		status        int
		second        func(http.ResponseWriter, *http.Request)
	}{
		{
			name: "busy", status: http.StatusOK, message: "Dynamic history is busy",
			second: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusServiceUnavailable)
				fmt.Fprint(w, `{"code":"dynamic_history_busy","error":"test busy"}`)
			},
		},
		{
			name: "malformed", status: http.StatusOK, message: "Data unavailable",
			second: func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, `{"family":"wrong family","snapshots":[]}`)
			},
		},
		{
			name: "different verified source", status: http.StatusConflict,
			second: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set(source.IDHeader, replacement.ID)
				w.WriteHeader(http.StatusConflict)
			},
		},
		{
			name: "mixed types", status: http.StatusOK, message: "Cannot stack mixed value types",
			second: func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"family":%q,"snapshots":[{"timestamp":%q,"value_type":"counter","observations":[{"key":"shared","value":6}]}]}`,
					r.URL.Query().Get("family"), r.URL.Query().Get("to"))
			},
		},
		{
			name: "unsplittable", status: http.StatusOK, message: "Select a shorter range",
			second: func(w http.ResponseWriter, _ *http.Request) { refuseDynamicHistory(w) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/metrics/named/data" {
					sourcePoint(w, r, desc.ID, 7282)
					return
				}
				if r.URL.Path != dynamicTestRoute || r.URL.Query().Get("family") != dynamicTestFamily {
					t.Errorf("unexpected dynamic history request %s", r.URL)
					http.NotFound(w, r)
					return
				}
				switch i := calls.Add(1); i {
				case 1, 2, 3:
					want := [3][2]string{{from, to}, {from, from}, {to, to}}[i-1]
					if q := r.URL.Query(); q.Get("from") != want[0] || q.Get("to") != want[1] {
						t.Errorf("history request %d used the wrong window: %s", i, r.URL)
						http.NotFound(w, r)
						return
					}
					switch i {
					case 1:
						refuseDynamicHistory(w)
					case 2:
						writeDynamicHistory(w, r, desc.ID, `[{"key":"shared","value":2}]`)
					case 3:
						tc.second(w, r)
					}
				case 4:
					writeDynamicHistory(w, r, desc.ID, `[{"key":"next","value":38}]`)
				default:
					t.Errorf("unexpected retry %s", r.URL)
					http.NotFound(w, r)
				}
			}, []config.Graph{testDynamicGraph("Waits"), {Name: "Named", Metric: config.MetricList{"named"}}})
			panelURL := ts.URL + "/panels/Waits?source=" + desc.ID
			status, headers, body := requestChartView(t, panelURL+"&from="+from+"&to="+to, true)
			if status != tc.status {
				t.Errorf("split history status = %d, want %d", status, tc.status)
			}
			if tc.status == http.StatusConflict {
				if headers.Get(source.IDHeader) != replacement.ID || body != "" {
					t.Error("verified child source conflict did not invalidate the old fragment")
				}
			} else if headers.Get(source.IDHeader) != desc.ID || !strings.Contains(body, tc.message) {
				t.Errorf("split history did not show its source and %q state", tc.message)
			}
			if tc.name == "mixed types" {
				if !strings.Contains(body, `>mean 4.00<`) || !strings.Contains(body, `<strong class="legend-current">6</strong>`) || strings.Contains(body, `class="chart"`) {
					t.Error("mixed types did not retain complete verified legend statistics without a chart")
				}
			} else {
				assertNoSourceReadings(t, body)
				if strings.Contains(body, `class="dynamic-zoom-data"`) {
					t.Error("failure published partial zoom coverage")
				}
			}
			if got := calls.Load(); got != 3 {
				t.Fatalf("history requests = %d, want 3", got)
			}
			if fragment := get(t, panelURL); !strings.Contains(fragment, `data-series="next"`) {
				t.Error("a later dynamic panel could not use the released admission slot")
			}
			if fragment := get(t, ts.URL+"/panels/Named?source="+desc.ID); !strings.Contains(fragment, `data-value="7282.00"`) {
				t.Error("ordinary panel lost its verified readings")
			}
		})
	}
}

func TestDynamicPanelSplitCancellation(t *testing.T) {
	const from = "2026-01-01T00:00:00Z"
	const to = "2026-01-01T00:00:00.000000001Z"
	desc := fixtureSource(t)
	for _, timedOut := range []bool{false, true} {
		name := "parent canceled"
		if timedOut {
			name = "panel deadline expired"
		}
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			entered, stopped := make(chan struct{}), make(chan struct{})
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(source.IDHeader, desc.ID)
				switch calls.Add(1) {
				case 1:
					refuseDynamicHistory(w)
				case 2:
					writeDynamicHistory(w, r, desc.ID, `[{"key":"first","value":2}]`)
				case 3:
					close(entered)
					<-r.Context().Done()
					close(stopped)
				case 4:
					writeDynamicHistory(w, r, desc.ID, `[{"key":"next","value":38}]`)
				default:
					t.Errorf("unexpected retry %s", r.URL)
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(upstream.Close)
			u, err := url.Parse(upstream.URL)
			if err != nil {
				t.Fatal(err)
			}
			port, err := strconv.Atoi(u.Port())
			if err != nil {
				t.Fatal(err)
			}
			cfg := config.SystemConfig{Agent: config.AgentConfig{Host: u.Hostname(), Port: port}}
			if timedOut {
				cfg.Agent.Timeout = &config.Duration{Duration: 500 * time.Millisecond}
			}
			srv, err := NewServer(cfg, []config.Graph{testDynamicGraph("Waits")}, agent.NewClient(u.Hostname(), port, 2*time.Second), nil)
			if err != nil {
				t.Fatal(err)
			}
			// Occupy the other slot so the next successful request proves this one released its slot.
			srv.dynamicSlots <- struct{}{}
			defer func() { <-srv.dynamicSlots }()
			handler := srv.Handler()
			panelURL := "/panels/Waits?source=" + desc.ID
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() {
				r := httptest.NewRequest(http.MethodGet, panelURL+"&from="+from+"&to="+to, nil).WithContext(ctx)
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				done <- w
			}()
			select {
			case <-entered:
			case w := <-done:
				t.Fatalf("split never reached second child: status %d after %d requests", w.Code, calls.Load())
			case <-time.After(time.Second):
				t.Fatal("second child did not start")
			}
			select {
			case srv.dynamicSlots <- struct{}{}:
				<-srv.dynamicSlots
				t.Error("split history released admission while its second child was active")
			default:
			}
			if !timedOut {
				cancel()
			}
			select {
			case <-stopped:
			case <-time.After(time.Second):
				t.Fatal("second child did not receive cancellation")
			}
			var w *httptest.ResponseRecorder
			select {
			case w = <-done:
			case <-time.After(time.Second):
				t.Fatal("panel did not finish after its second child was canceled")
			}
			if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Data unavailable") {
				t.Errorf("split history did not report its cancellation: %d", w.Code)
			}
			assertNoSourceReadings(t, w.Body.String())
			if strings.Contains(w.Body.String(), `class="dynamic-zoom-data"`) {
				t.Error("canceled request published partial zoom coverage")
			}
			next := httptest.NewRecorder()
			handler.ServeHTTP(next, httptest.NewRequest(http.MethodGet, panelURL, nil))
			if next.Code != http.StatusOK || !strings.Contains(next.Body.String(), `data-series="next"`) || calls.Load() != 4 {
				t.Error("cancellation prevented a later dynamic panel from using the released slot")
			}
		})
	}
}

func TestDynamicPanelSourceConflict(t *testing.T) {
	for _, tc := range []struct{ panel, route, reading string }{
		{"Waits", dynamicTestRoute, `data-series="replacement"`},
		{"Named", "/api/v1/metrics/named/data", `data-value="7282.00"`},
	} {
		t.Run(tc.panel, func(t *testing.T) {
			a := testSource(t, "db-a", "before")
			b := testSource(t, "db-b", "after")
			var discoveries, replacementReads atomic.Int32
			ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v1/source":
					if discoveries.Add(1) == 1 {
						json.NewEncoder(w).Encode(a)
					} else {
						json.NewEncoder(w).Encode(b)
					}
					return
				case tc.route:
				default:
					t.Errorf("unexpected agent path %s", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				if discoveries.Load() == 1 {
					if id := r.URL.Query().Get("source"); id != a.ID {
						t.Errorf("initial read used source %q", id)
					}
					w.Header().Set(source.IDHeader, b.ID)
					w.WriteHeader(http.StatusConflict)
					return
				}
				replacementReads.Add(1)
				if id := r.URL.Query().Get("source"); id != b.ID {
					t.Errorf("replacement read used source %q", id)
				}
				if r.URL.Path == dynamicTestRoute {
					writeDynamicHistory(w, r, b.ID, "[{\"key\":\"replacement\",\"value\":38}]")
				} else {
					sourcePoint(w, r, b.ID, 7282)
				}
			}, []config.Graph{testDynamicGraph("Waits"), {Name: "Named", Metric: config.MetricList{"named"}}})
			page := get(t, ts.URL+"/chart?refresh=off&panel="+tc.panel)
			if discoveries.Load() != 2 || replacementReads.Load() != 1 {
				t.Fatalf("got %d discovery calls and %d replacement reads, want 2 and 1", discoveries.Load(), replacementReads.Load())
			}
			if !strings.Contains(page, "data-source-id=\""+b.ID+"\"") || !strings.Contains(page, tc.reading) || strings.Contains(page, a.ID) {
				t.Error("the standalone chart did not replace A with B's readings")
			}
		})
	}

	a := testSource(t, "db-a", "before")
	b := testSource(t, "db-b", "after")
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != dynamicTestRoute || r.URL.Query().Get("source") != a.ID {
			t.Errorf("unexpected fragment read %s", r.URL)
		}
		w.Header().Set(source.IDHeader, b.ID)
		w.WriteHeader(http.StatusConflict)
	}, []config.Graph{testDynamicGraph("Waits")})
	for _, path := range []string{"/panels/Waits?source=", "/chart?panel=Waits&source="} {
		status, headers, body := requestChartView(t, ts.URL+path+a.ID, true)
		if status != http.StatusConflict || headers.Get(source.IDHeader) != b.ID || body != "" {
			t.Errorf("fragment %s returned %d, source %q, body bytes %d", path, status, headers.Get(source.IDHeader), len(body))
		}
	}
}

func TestEmptyFamilyFrame(t *testing.T) {
	desc := fixtureSource(t)
	token := base64.RawURLEncoding.EncodeToString
	filter := "include." + token([]byte(dynamicTestFamily)) + "." + token([]byte("retired"))
	for _, tc := range []struct {
		name, observations, message string
	}{
		{"unknown", "[]", "No categories observed"},
		{"filtered", `[{"key":"known","value":1}]`, "No selected categories"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				writeDynamicHistory(w, r, desc.ID, tc.observations)
			}, []config.Graph{testDynamicGraph("Waits")})
			body := getBound(t, ts.URL+"/panels/Waits?from="+chartTestFrom+"&to="+chartTestTo+"&p.Waits.dynamic_series="+filter)
			assertEmptyFrame(t, body, chartTestFrom, chartTestTo)
			for _, want := range []string{tc.message, `class="dynamic-show-all"`, `class="dynamic-zoom-data"`, "data-updated-at="} {
				if !strings.Contains(body, want) {
					t.Errorf("missing %q in filtered family", want)
				}
			}
			if strings.Contains(body, `class="legend"`) != (tc.name == "filtered") ||
				strings.Contains(body, `data-series="known"`) != (tc.name == "filtered") || strings.Contains(body, `data-series="retired"`) {
				t.Error("legend must contain only observed categories")
			}
		})
	}
}

func TestDynamicPanelErrors(t *testing.T) {
	const fixed = "&from=2026-01-01T00:00:00Z&to=2026-01-01T00:00:00.000000001Z"
	desc := fixtureSource(t)
	for _, tc := range []struct {
		name, payload, want string
		status              int
		proven              bool
	}{
		{name: "range", status: 422, proven: true, payload: "{\"code\":\"dynamic_range_too_large\",\"error\":\"test limit\"}", want: "Select a shorter range"},
		{name: "busy", status: 503, proven: true, payload: "{\"code\":\"dynamic_history_busy\",\"error\":\"test busy\"}", want: "Dynamic history is busy"},
		{name: "old agent", status: 404, want: "Dynamic history is unavailable on this agent"},
		{name: "invalid limit proof", status: 422, payload: "{\"code\":\"dynamic_range_too_large\",\"error\":\"test limit\"}", want: "Data unavailable"},
		{name: "invalid payload", status: 200, proven: true, payload: "{\"family\":\"other\",\"snapshots\":[]}", want: "Data unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reads atomic.Int32
			ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v1/source":
					json.NewEncoder(w).Encode(desc)
				case dynamicTestRoute:
					reads.Add(1)
					if r.URL.Query().Get("source") != desc.ID {
						t.Error("unscoped dynamic history request")
					}
					if tc.proven {
						w.Header().Set(source.IDHeader, desc.ID)
					}
					w.WriteHeader(tc.status)
					fmt.Fprint(w, tc.payload)
				case "/api/v1/metrics/named/data":
					sourcePoint(w, r, desc.ID, 7282)
				default:
					http.NotFound(w, r)
				}
			}, []config.Graph{testDynamicGraph("Waits"), {Name: "Named", Metric: config.MetricList{"named"}}})
			page := get(t, ts.URL+"/?refresh=off"+strings.ReplaceAll(fixed, "&", "&p.Waits."))
			waits := getPanelBody(t, ts.URL, page, "Waits")
			named := getPanelBody(t, ts.URL, page, "Named")
			if !strings.Contains(waits, tc.want) || !strings.Contains(named, "data-value=\"7282.00\"") || strings.Contains(page, "banner-down") {
				t.Error("the dynamic state did not stay local alongside verified ordinary data")
			}
			status, headers, body := requestChartView(t, ts.URL+"/panels/Waits?source="+desc.ID+fixed, true)
			if status != 200 || headers.Get(source.IDHeader) != desc.ID || !strings.Contains(body, tc.want) ||
				strings.Contains(body, "dynamic-zoom-data") || (tc.want == "Data unavailable" && strings.Contains(body, "Select a shorter range")) {
				t.Errorf("missing scoped error fragment: %d, %s", status, body)
			}
			assertNoSourceReadings(t, body)
			assertEmptyFrame(t, body, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00.000000001Z")
			if banner := get(t, ts.URL+"/banner?source="+desc.ID); strings.TrimSpace(banner) != "" {
				t.Errorf("dynamic refusal marked the verified backend down: %s", banner)
			}
			wantReads := int32(2)
			if tc.name == "range" {
				// Each full request and its first single instant are refused.
				wantReads = 4
			}
			if reads.Load() != wantReads {
				t.Errorf("got %d history requests for two renders, want %d", reads.Load(), wantReads)
			}
		})
	}
}

func TestDynamicNativeLink(t *testing.T) {
	const panel = "Waits / 履歴"
	const observations = "[{\"key\":\"a,b./+\",\"value\":0},{\"key\":\"待機\",\"value\":14}]"
	desc := fixtureSource(t)
	reads := make(chan url.Values, 30)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/metrics/ordinary/data" {
			okAgent(w, r)
			return
		}
		if r.URL.Path != dynamicTestRoute {
			t.Errorf("unexpected agent route %s", r.URL)
			http.NotFound(w, r)
			return
		}
		reads <- r.URL.Query()
		writeDynamicHistory(w, r, desc.ID, observations)
	}, []config.Graph{testDynamicGraph(panel), {Name: "Other", Metric: config.MetricList{"ordinary"}}})
	token := base64.RawURLEncoding.EncodeToString
	family := token([]byte(dynamicTestFamily))
	filter := "include." + family + "." + token([]byte("待機"))
	missing := "include." + family + "." + token([]byte("retired"))
	exclude := "exclude." + family + "." + token([]byte("a,b./+"))
	largeKeys := make([]string, 25)
	for i := range largeKeys {
		largeKeys[i] = token([]byte(strings.Repeat("a", 253) + fmt.Sprintf("%03d", i)))
	}
	prefix := "p." + panel + "."
	key := prefix + "dynamic_series"
	field := url.QueryEscape(key)
	for _, tc := range []struct {
		name, rawFilter, projected string
		showAll                    bool
	}{
		{name: "included Unicode key", rawFilter: filter, projected: filter},
		{name: "excluded punctuation key", rawFilter: exclude, projected: exclude},
		{name: "retired category", rawFilter: missing, projected: missing, showAll: true},
		{name: "repeated value", rawFilter: filter + "&" + field + "=" + filter},
		{name: "malformed duplicate", rawFilter: filter + "&%" + fmt.Sprintf("%02X", field[0]) + field[1:] + "=%ZZ"},
		{name: "malformed first value", rawFilter: "%ZZ&" + field + "=" + filter},
		{name: "malformed semicolon duplicate", rawFilter: filter + "&" + field + "=bad;input"},
		{name: "malformed UTF-8", rawFilter: "include." + family + "._w"},
		{name: "different family", rawFilter: "include.b3RoZXI." + token([]byte("待機"))},
		{name: "padded token", rawFilter: filter + "%3D"},
		{name: "nonzero base64 padding bits", rawFilter: "include." + family + ".YR"},
		{name: "duplicate category", rawFilter: filter + "," + token([]byte("待機"))},
		{name: "empty token list", rawFilter: "include." + family + "."},
		{name: "oversized filter", rawFilter: "include." + family + "." + strings.Join(largeKeys, ",")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := url.Values{
				"refresh": {"off"}, "range": {"3h"}, "source": {desc.ID},
				prefix + "from": {chartTestFrom}, prefix + "to": {chartTestTo},
				prefix + "compact": {"1"}, "p.Other.range": {"5m"}, "p.Other.dynamic_series": {filter},
			}
			page := get(t, ts.URL+"/?"+q.Encode()+"&"+field+"="+tc.rawFilter)
			if !strings.Contains(page, "data-family=\""+dynamicTestFamily+"\"") {
				t.Fatal("missing exact family on the panel")
			}
			link := renderedLink(t, page, "chart-open")
			u, err := url.Parse(link)
			if err != nil {
				t.Fatal(err)
			}
			got := u.Query()
			if u.Path != "/chart" || got.Get("panel") != panel || got.Get("source") != desc.ID ||
				got.Get("refresh") != "off" || got.Get(prefix+"from") != chartTestFrom || got.Get(prefix+"to") != chartTestTo ||
				got.Get(prefix+"compact") != "1" || got.Has("p.Other.range") ||
				got.Has("p.Other.dynamic_series") || got.Get(key) != tc.projected || got.Has(key) != (tc.projected != "") {
				t.Errorf("unfaithful native link: %s", link)
			}
			if tc.name == "included Unicode key" {
				focused := get(t, ts.URL+link)
				if !strings.Contains(focused, "data-follow-source=\"false\"") ||
					!strings.Contains(focused, "data-series=\"待機\" aria-pressed=\"true\"") ||
					strings.Contains(focused, "<h2>Other</h2>") {
					t.Error("the independent focused view lost its pin or category filter")
				}
			}
			fragment := getPanelBody(t, ts.URL, page, panel)
			if got := strings.Contains(fragment, "class=\"dynamic-show-all\""); got != tc.showAll {
				t.Errorf("Show all action present = %t, want %t", got, tc.showAll)
			}
			if got := strings.Contains(fragment, "data-series=\"a,b./+\" aria-pressed=\"true\""); got != (tc.projected == "") {
				t.Error("category visibility differs from the validated native filter")
			}
			if tc.showAll && !strings.Contains(fragment, "No selected categories") {
				t.Error("missing empty-selection state")
			}
			coverage := regexp.MustCompile("<div data-updated-at=\"[^\"]+\"><script class=\"dynamic-zoom-data\" type=\"application/json\">([^<]+)</script>").FindStringSubmatch(fragment)
			if len(coverage) != 2 || !json.Valid([]byte(coverage[1])) || !strings.Contains(coverage[1], "\"key\":\"a,b./+\",\"value\":0") ||
				!strings.Contains(coverage[1], "\"sourceId\":\""+desc.ID+"\"") {
				t.Error("complete original snapshots are missing from the fresh fragment root")
			}
			wantReads := 1
			if tc.name == "included Unicode key" {
				wantReads++
			}
			if len(reads) != wantReads {
				t.Fatalf("got %d dynamic fetches, want %d", len(reads), wantReads)
			}
			for range wantReads {
				req := <-reads
				want := url.Values{"family": {dynamicTestFamily}, "source": {desc.ID}, "from": {chartTestFrom}, "to": {chartTestTo}}
				if !reflect.DeepEqual(req, want) {
					t.Errorf("history request = %v, want %v", req, want)
				}
			}
		})
	}
}

func TestDynamicPanelAdmission(t *testing.T) {
	desc := fixtureSource(t)
	entered := make(chan struct{}, 4)
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		select {
		case <-release:
			writeDynamicHistory(w, r, desc.ID, "[]")
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(upstream.Close)
	defer close(release)
	u, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.SystemConfig{Agent: config.AgentConfig{Host: u.Hostname(), Port: port}}
	srv, err := NewServer(cfg, []config.Graph{testDynamicGraph("Waits")}, agent.NewClient(u.Hostname(), port, time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	handler := srv.Handler()
	request := func(ctx context.Context) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/panels/Waits?source="+desc.ID, nil).WithContext(ctx)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { done <- request(ctx) }()
	}
	for range 2 {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("two requests were not admitted concurrently")
		}
	}
	wait, stop := context.WithTimeout(ctx, 50*time.Millisecond)
	defer stop()
	body := request(wait).Body.String()
	if len(entered) != 0 || !strings.Contains(body, "Dynamic history is busy") {
		t.Errorf("a third request was not held within its deadline: %s", body)
	}
	release <- struct{}{}
	if body := (<-done).Body.String(); !strings.Contains(body, "No categories observed") {
		t.Errorf("admitted request lost the empty observation state: %s", body)
	}
	go func() { done <- request(ctx) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("rendered request did not release admission")
	}
	cancel()
	<-done
	<-done
}

func TestDynamicPanelLineMode(t *testing.T) {
	graphsPath := filepath.Join(t.TempDir(), "graphs.yaml")
	graphsYAML := fmt.Sprintf("graphs:\n  - name: Users\n    family: %q\n    chart: line\n", dynamicTestFamily)
	if err := os.WriteFile(graphsPath, []byte(graphsYAML), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadGraphs(graphsPath)
	if err != nil {
		t.Fatal(err)
	}
	desc := fixtureSource(t)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != dynamicTestRoute || r.URL.Query().Get("family") != dynamicTestFamily {
			t.Errorf("unexpected agent request %s", r.URL)
			http.NotFound(w, r)
			return
		}
		writeDynamicHistory(w, r, desc.ID, "[{\"key\":\"application\",\"value\":7},{\"key\":\"postgres\",\"value\":10}]")
	}, cfg.Graphs)
	q := url.Values{
		"source": {desc.ID}, "panel": {"Users"}, "refresh": {"off"},
		"p.Users.from": {chartTestFrom}, "p.Users.to": {chartTestTo},
	}
	for _, route := range []string{"/", "/chart"} {
		t.Run(route, func(t *testing.T) {
			body := get(t, ts.URL+route+"?"+q.Encode())
			if route == "/" {
				if !strings.Contains(body, "data-family-lines") {
					t.Error("dashboard lost line mode before first expansion")
				}
				body = getPanelBody(t, ts.URL, body, "Users")
			}
			for _, user := range []string{"application", "postgres"} {
				if !strings.Contains(body, `<path class="line" data-series="`+user+`"`) {
					t.Errorf("%s did not render the configured independent line for %s", route, user)
				}
			}
			if strings.Contains(body, `class="stack-plot`) {
				t.Error("line panel rendered a stack")
			}
		})
	}
}

func TestDynamicPanelLineMixedUnmatchedFilter(t *testing.T) {
	graph := testDynamicGraph("Users")
	graph.FamilyLines = true
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		from, fromErr := time.Parse(time.RFC3339Nano, r.URL.Query().Get("from"))
		to, toErr := time.Parse(time.RFC3339Nano, r.URL.Query().Get("to"))
		if r.URL.Path != dynamicTestRoute || r.URL.Query().Get("family") != dynamicTestFamily || fromErr != nil || toErr != nil {
			t.Errorf("unexpected agent request %s", r.URL)
			http.NotFound(w, r)
			return
		}
		writeDynamicSnapshots(w, []dynamic.Snapshot{
			{Timestamp: from, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "gauge", Value: 1}}},
			{Timestamp: to, ValueType: dynamic.Counter, Observations: []dynamic.Observation{{Key: "counter", Value: 2}}},
		})
	}, []config.Graph{graph})
	token := base64.RawURLEncoding.EncodeToString
	filter := "include." + token([]byte(dynamicTestFamily)) + "." + token([]byte("retired"))
	q := url.Values{
		"source": {fixtureSource(t).ID}, "panel": {"Users"}, "refresh": {"off"},
		"p.Users.from": {chartTestFrom}, "p.Users.to": {chartTestTo}, "p.Users.dynamic_series": {filter},
	}
	body := get(t, ts.URL+"/chart?"+q.Encode())
	if !strings.Contains(body, "Cannot plot mixed value types") || !strings.Contains(body, `class="dynamic-show-all"`) {
		t.Error("the mixed-type line state should explain the type change and offer to restore all series")
	}
}
