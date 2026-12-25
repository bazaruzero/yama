package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestNamedSeriesColors(t *testing.T) {
	const graphs = `
graphs:
  - name: Lines
    metric:
      - {name: db_stats.commits, color_hex: "#3EA31C"}
      - db_stats.rollbacks
  - name: Columns
    column_chart: true
    metric:
      - {name: db_stats.rollbacks, color_hex: "#E53935"}
      - {name: db_stats.commits, color_hex: "#8141A9"}
  - name: Single
    metric: active_sessions
    color_hex: "#ABCDEF"
  - name: Missing
    metric:
      - {name: empty_series, color_hex: "#112233"}
      - db_stats.rollbacks
`
	path := filepath.Join(t.TempDir(), "graphs.yaml")
	if err := os.WriteFile(path, []byte(graphs), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/metrics/empty_series/data" {
			w.Write([]byte("[]"))
			return
		}
		w.Write([]byte(`[{"timestamp":"2026-01-01T00:30:00Z","value":5}]`))
	}, cfg.Graphs)

	type legendEntry struct{ Name, Color string }
	lines := []legendEntry{{"db_stats.commits", "#3EA31C"}, {"db_stats.rollbacks", "#3f72af"}}
	metadata := regexp.MustCompile(`<script class="zoom-data" type="application/json">(.*?)</script>`)
	lineColors := regexp.MustCompile(`<path class="line" [^>]*style="stroke:([^"]+)"`)
	columnColors := regexp.MustCompile(`<rect class="stack-layer stack-bar" [^>]*fill="([^"]+)"`)
	for _, tc := range []struct {
		name, route, selection string
		columns                bool
		plot                   []string
		legend                 []legendEntry
	}{
		{"lines", "/panels/Lines", "", false, []string{"#3EA31C", "#3f72af"}, lines},
		{"isolated series in chart tab", "/chart?panel=Lines", "db_stats.rollbacks", false, []string{"#3f72af"}, lines},
		{"reordered stacked columns with independent colors", "/panels/Columns", "", true, []string{"#E53935", "#8141A9"},
			[]legendEntry{{"db_stats.rollbacks", "#E53935"}, {"db_stats.commits", "#8141A9"}}},
		{"scalar", "/panels/Single", "", false, []string{"#ABCDEF"}, []legendEntry{{"active_sessions", "#ABCDEF"}}},
		{"empty leading series", "/panels/Missing", "", false, []string{"#3f72af"},
			[]legendEntry{{"empty_series", "#112233"}, {"db_stats.rollbacks", "#3f72af"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"from": {"2026-01-01T00:00:00Z"}, "to": {"2026-01-01T01:00:00Z"}}
			separator := "?"
			if tc.selection != "" {
				query.Set("p.Lines.series", tc.selection)
				separator = "&"
			}
			body := getBound(t, ts.URL+tc.route+separator+query.Encode())
			pattern := lineColors
			if tc.columns {
				pattern = columnColors
			}
			var plot []string
			for _, match := range pattern.FindAllStringSubmatch(body, -1) {
				plot = append(plot, match[1])
			}
			if !reflect.DeepEqual(plot, tc.plot) {
				t.Errorf("plot colors = %v, want %v", plot, tc.plot)
			}
			if !tc.columns {
				for _, color := range tc.plot {
					if !strings.Contains(body, `stop-color="`+color+`"`) {
						t.Errorf("gradient missing for %s", color)
					}
				}
			}
			for _, entry := range tc.legend {
				pattern := `<li class="legend-chip" data-series="` + regexp.QuoteMeta(entry.Name) +
					`"[^>]*style="--series-color:` + entry.Color + `"`
				if !regexp.MustCompile(pattern).MatchString(body) {
					t.Errorf("legend missing %s with color %s", entry.Name, entry.Color)
				}
			}
			match := metadata.FindStringSubmatch(body)
			if match == nil {
				t.Fatal("zoom metadata missing")
			}
			var snapshot struct{ Series []legendEntry }
			if err := json.Unmarshal([]byte(match[1]), &snapshot); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(snapshot.Series, tc.legend) {
				t.Errorf("zoom series = %+v, want %+v", snapshot.Series, tc.legend)
			}
		})
	}
}

func TestZoomAssetDelivery(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Metric: config.MetricList{"a"}}})
	page := get(t, ts.URL+"/")
	previous := -1
	for _, path := range []string{
		"/static/htmx.min.js",
		"/static/axis-labels.js?v=stacked-area-3",
		"/static/zoom.js?v=housekeeping-1",
		"/static/area-smoothing.js?v=stacked-area-4",
		"/static/stacked.js?v=thresholds-1",
		"/static/column-paint.js?v=1",
		"/static/panel-description.js?v=chart-details-1",
		"/static/table.js?v=records-1",
		"/static/app.js?v=chart-details-1",
	} {
		t.Run(path, func(t *testing.T) {
			resp, err := http.Get(ts.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/javascript; charset=utf-8" {
				t.Errorf("GET %s: %s, %s", path, resp.Status, resp.Header.Get("Content-Type"))
			}
			position := strings.Index(page, `<script src="`+path+`" defer></script>`)
			if position <= previous {
				t.Errorf("missing or out-of-order deferred script %s", path)
			}
			previous = position
		})
	}
}

func TestPanelZoomSnapshot(t *testing.T) {
	const (
		from         = "2026-01-01T00:00:00.123456789Z"
		to           = "2026-01-01T01:00:00.987654321Z"
		overrideFrom = "2026-01-01T00:15:00.234567891Z"
		overrideTo   = "2026-01-01T00:45:00.345678912Z"
		hidden       = "hidden</script>&\u2028\u2029"
	)
	type observation struct {
		Timestamp string  `json:"timestamp"`
		Value     float64 `json:"value"`
	}
	type coverage struct {
		Index    int
		Name     string
		Hidden   bool
		Complete bool
		Points   []observation
	}
	samples := []observation{{Timestamp: "2026-01-01T00:30:00.456789123Z", Value: -1.23456789}}
	empty := []observation{}
	metadata := regexp.MustCompile(`(?s)<div data-updated-at="([^"]+)">\s*<script class="zoom-data" type="application/json">(.*?)</script>`)

	for _, route := range []struct{ name, path string }{{"standalone", "/chart"}, {"fragment", "/panels/Queries"}} {
		for _, tc := range []struct {
			name, wantFrom, wantTo string
			state                  string
			points                 []observation
			failed                 bool
		}{
			{"chart", from, to, `class="chart"`, samples, false},
			{"empty", from, to, `class="state nodata"`, empty, false},
			{"override", overrideFrom, overrideTo, `class="chart"`, samples, false},
			{"failed", from, to, `class="state error"`, empty, true},
		} {
			t.Run(route.name+"/"+tc.name, func(t *testing.T) {
				var mu sync.Mutex
				seen := map[string][]url.Values{}
				ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					seen[r.URL.Path] = append(seen[r.URL.Path], r.URL.Query())
					mu.Unlock()
					var points []observation
					switch r.URL.Path {
					case "/api/v1/metrics/loaded/data":
						points = tc.points
					case "/api/v1/metrics/secondary/data":
						if tc.failed {
							w.WriteHeader(http.StatusServiceUnavailable)
							return
						}
						points = empty
					default:
						http.NotFound(w, r)
						return
					}
					if err := json.NewEncoder(w).Encode(points); err != nil {
						t.Errorf("encode fixture samples: %v", err)
					}
				}, []config.Graph{{Name: "Queries", Metric: config.MetricList{"loaded", hidden, "secondary"}}})
				query := url.Values{"from": {from}, "to": {to}, "p.Queries.series": {"loaded", "secondary"}}
				if route.path == "/chart" {
					query.Set("panel", "Queries")
				}
				if tc.wantFrom != from {
					query.Set("p.Queries.from", tc.wantFrom)
					query.Set("p.Queries.to", tc.wantTo)
				}
				body := getBound(t, ts.URL+route.path+"?"+query.Encode())
				mu.Lock()
				if len(seen) != 2 || len(seen["/api/v1/metrics/loaded/data"]) != 1 || len(seen["/api/v1/metrics/secondary/data"]) != 1 {
					t.Errorf("agent requests = %v, want exactly one request per visible series", seen)
				}
				for path, requests := range seen {
					for _, request := range requests {
						if request.Get("from") != tc.wantFrom || request.Get("to") != tc.wantTo {
							t.Errorf("agent %s received bounds %v, want [%s, %s]", path, request, tc.wantFrom, tc.wantTo)
						}
					}
				}
				mu.Unlock()
				if !strings.Contains(body, tc.state) {
					t.Fatalf("response missing expected panel state %s", tc.state)
				}
				if tc.failed {
					if strings.Contains(body, `class="zoom-data"`) || strings.Contains(body, `data-updated-at=`) {
						t.Error("failed panel exposes a reusable payload or successful fetch timestamp")
					}
					return
				}
				match := metadata.FindStringSubmatch(body)
				if match == nil {
					t.Fatal("missing zoom coverage metadata inside the successful panel root")
				}
				if _, err := time.Parse(time.RFC3339Nano, match[1]); err != nil {
					t.Errorf("invalid successful fetch timestamp %q: %v", match[1], err)
				}
				if strings.ContainsAny(match[2], "<>&\u2028\u2029") {
					t.Error("zoom coverage metadata includes unescaped markup-sensitive text")
				}
				var snapshot struct {
					Version, MaxPoints, MaxValues int
					Panel, From, To, SourceID     string
					Series                        []coverage
				}
				if err := json.Unmarshal([]byte(match[2]), &snapshot); err != nil {
					t.Fatalf("decode zoom coverage metadata: %v", err)
				}
				if snapshot.Version != 2 || snapshot.SourceID != fixtureSource(t).ID || snapshot.MaxPoints != 3000 || snapshot.MaxValues != 48000 || snapshot.Panel != "Queries" || snapshot.From != tc.wantFrom || snapshot.To != tc.wantTo {
					t.Errorf("incorrect metadata header: %+v", snapshot)
				}
				wantSeries := []coverage{
					{Index: 0, Name: "loaded", Complete: true, Points: tc.points},
					{Index: 1, Name: hidden, Hidden: true},
					{Index: 2, Name: "secondary", Complete: true, Points: empty},
				}
				if !reflect.DeepEqual(snapshot.Series, wantSeries) {
					t.Errorf("metadata series = %+v, want %+v", snapshot.Series, wantSeries)
				}
			})
		}
	}
}

// Drive the real frontend and its HTTP agent client. The fake agent returns
// only observations inside the requested window, including both endpoints.
func TestZoomRefetchesDetailAndRefitsAxis(t *testing.T) {
	start := time.Date(2026, 10, 1, 0, 0, 0, 123456789, time.UTC)
	end := start.Add(24 * time.Hour)
	zoomStart := start.Add(10 * time.Hour)
	zoomEnd := zoomStart.Add(299 * time.Second)
	type observation struct {
		Timestamp time.Time `json:"timestamp"`
		Value     int       `json:"value"`
	}
	samples := make([]observation, 86400)
	for i := range samples {
		samples[i] = observation{start.Add(time.Duration(i) * time.Second), 10 + i%3}
	}
	samples[0].Value = 10000
	requests := make(chan url.Values, 1)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		requests <- query
		from, _ := time.Parse(time.RFC3339Nano, query.Get("from"))
		to, _ := time.Parse(time.RFC3339Nano, query.Get("to"))
		first, last := 0, len(samples)
		for first < last && samples[first].Timestamp.Before(from) {
			first++
		}
		for last > first && samples[last-1].Timestamp.After(to) {
			last--
		}
		if err := json.NewEncoder(w).Encode(samples[first:last]); err != nil {
			t.Error(err)
		}
	}, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	query := url.Values{"from": {start.Format(time.RFC3339Nano)}, "to": {end.Format(time.RFC3339Nano)}, "refresh": {"off"}}
	panel := func(from, to time.Time) string {
		t.Helper()
		body := getBound(t, ts.URL+"/panels/A?"+query.Encode())
		seen := <-requests
		if seen.Get("from") != from.Format(time.RFC3339Nano) || seen.Get("to") != to.Format(time.RFC3339Nano) {
			t.Fatalf("agent received incorrect window %v", seen)
		}
		return body
	}
	wide := panel(start, end)
	if n := strings.Count(wide, `class="hit"`); n != 1728 ||
		!strings.Contains(wide, `data-interval-end="2026-10-01T00:00:50.123456789Z"`) ||
		!strings.Contains(wide, "max 10000<") || strings.Contains(wide, `data-value="10000.00"`) {
		t.Fatalf("day should show 1,728 fifty-second means with raw legend statistics, got %d points", n)
	}
	query.Set("p.A.from", zoomStart.Format(time.RFC3339Nano))
	query.Set("p.A.to", zoomEnd.Format(time.RFC3339Nano))
	for range 2 {
		detail := panel(zoomStart, zoomEnd)
		if n := strings.Count(detail, `class="hit"`); n != 300 {
			t.Fatalf("zoom showed %d samples, want 300", n)
		}
		for _, want := range []string{">min 10<", ">max 12<", ">current 12<", ">12</text>", `data-time="2026-10-01T10:00:01.123456789Z"`} {
			if !strings.Contains(detail, want) {
				t.Errorf("missing %q", want)
			}
		}
		if strings.Contains(detail, ">10000</text>") || strings.Contains(detail, `data-time-format="date-time"`) {
			t.Error("zoom retained day axis")
		}
	}
}

func TestZoomResetForExplicitPanelBounds(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Metric: config.MetricList{"a"}}, {Name: "B", Metric: config.MetricList{"b"}}})
	from, to := "2026-10-01T00:00:00Z", "2026-10-01T00:05:00Z"
	for _, tc := range []struct {
		name, query string
		visible     bool
	}{
		{"local fixed", "range=24h&p.B.range=3h&p.A.from=" + from + "&p.A.to=" + to, true},
		{"global fixed", "from=" + from + "&to=" + to, false},
		{"invalid override", "range=24h&p.A.from=" + to + "&p.A.to=" + from, false},
		{"local preset", "p.A.range=5m", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := get(t, ts.URL+"/?"+tc.query)
			buttons := regexp.MustCompile(`<button[^>]*class="zoom-reset"[^>]*>`).FindAllString(page, -1)
			if len(buttons) != 2 {
				t.Fatalf("Reset controls=%d, want two", len(buttons))
			}
			if strings.Contains(buttons[0], " hidden") == tc.visible || !strings.Contains(buttons[1], " hidden") {
				t.Error("incorrect scoped Reset visibility")
			}
			if tc.visible && (!strings.Contains(page, `value="24h" selected`) || !strings.Contains(page, `value="3h" selected`)) {
				t.Error("zoom disturbed dashboard or sibling range")
			}
		})
	}
}
