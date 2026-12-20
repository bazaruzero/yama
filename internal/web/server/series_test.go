package server

import (
	"html"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestNamedSeriesDisplayLabels(t *testing.T) {
	type entry struct{ name, label string }
	legendPattern := regexp.MustCompile(`<li class="legend-chip" data-series="([^"]+)"[^>]*>(?:<button[^>]*>)?<span class="legend-name">([^<]+)</span>`)
	hitPattern := regexp.MustCompile(`<rect class="hit"[^>]*data-series="([^"]+)" data-time="([^"]+)" data-value="([^"]+)" role="img" aria-label="([^"]+)"/>`)
	for _, tc := range []struct {
		title  string
		legend []entry
		hits   []entry
		query  string
		column bool
		empty  string
		failed string
	}{
		{
			title: "transaction lines", legend: []entry{{"tx.total", "total"}, {"tx.commits", "commits"}},
			hits: []entry{{"tx.total", "total"}, {"tx.commits", "commits"}},
		},
		{
			title: "stacked wait columns", legend: []entry{{"wet.CPU", "CPU"}, {"wet.IO", "IO"}},
			hits: []entry{{"wet.CPU", "CPU"}, {"wet.IO", "IO"}}, column: true,
		},
		{
			title: "dotted parent", legend: []entry{{"db.stats.CPU<&", "CPU<&"}, {"db.stats.IO", "IO"}},
			hits: []entry{{"db.stats.CPU<&", "CPU<&"}, {"db.stats.IO", "IO"}},
		},
		{
			title: "different parents", legend: []entry{{"tx.total", "tx.total"}, {"io.total", "io.total"}},
			hits: []entry{{"tx.total", "tx.total"}, {"io.total", "io.total"}}, column: true,
		},
		{
			title: "parents differ in case", legend: []entry{{"wet.CPU", "wet.CPU"}, {"Wet.IO", "Wet.IO"}},
			hits: []entry{{"wet.CPU", "wet.CPU"}, {"Wet.IO", "Wet.IO"}},
		},
		{
			title: "plain name", legend: []entry{{"wet.CPU", "wet.CPU"}, {"CPU", "CPU"}},
			hits: []entry{{"wet.CPU", "wet.CPU"}, {"CPU", "CPU"}},
		},
		{
			title: "single dotted name", legend: []entry{{"wet.CPU", "wet.CPU"}},
			hits: []entry{{"wet.CPU", "wet.CPU"}},
		},
		{
			title: "empty parent", legend: []entry{{".CPU", ".CPU"}, {".IO", ".IO"}},
			hits: []entry{{".CPU", ".CPU"}, {".IO", ".IO"}},
		},
		{
			title: "empty suffix", legend: []entry{{"wet.CPU", "wet.CPU"}, {"wet.", "wet."}},
			hits: []entry{{"wet.CPU", "wet.CPU"}, {"wet.", "wet."}},
		},
		{
			title: "isolated line", legend: []entry{{"tx.total", "total"}, {"tx.commits", "commits"}},
			hits: []entry{{"tx.total", "total"}}, query: "?p.Readings.series=tx.total",
		},
		{
			title: "empty series", legend: []entry{{"wet.CPU", "CPU"}, {"wet.IO", "IO"}},
			hits: []entry{{"wet.CPU", "CPU"}}, column: true, empty: "wet.IO",
		},
		{
			title: "failed series", legend: []entry{{"wet.CPU", "CPU"}, {"wet.IO", "IO"}}, failed: "wet.IO",
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			graph := config.Graph{Name: "Readings", ColumnChart: tc.column}
			for _, row := range tc.legend {
				graph.Metric = append(graph.Metric, row.name)
			}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				name := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/metrics/"), "/data")
				switch name {
				case tc.empty:
					w.Write([]byte("[]"))
				case tc.failed:
					http.Error(w, "unavailable", http.StatusServiceUnavailable)
				default:
					if !slices.Contains(graph.Metric, name) {
						t.Errorf("requested metric %q, want a configured identity", name)
					}
					okAgent(w, r)
				}
			}, []config.Graph{graph})
			page := getBound(t, ts.URL+"/panels/Readings"+tc.query)
			var legend []entry
			for _, row := range legendPattern.FindAllStringSubmatch(page, -1) {
				legend = append(legend, entry{html.UnescapeString(row[1]), html.UnescapeString(row[2])})
			}
			if !slices.Equal(legend, tc.legend) {
				t.Errorf("legend identities and labels = %v, want %v", legend, tc.legend)
			}
			if tc.failed != "" && !strings.Contains(page, `class="state error">Data unavailable`) {
				t.Error("expected unavailable error state")
			}
			wantLabels := make(map[string]string)
			for _, row := range tc.hits {
				wantLabels[row.name] = row.label
			}
			counts := make(map[string]int)
			for _, hit := range hitPattern.FindAllStringSubmatch(page, -1) {
				name, timestamp, value, description := html.UnescapeString(hit[1]), hit[2], hit[3], html.UnescapeString(hit[4])
				label, ok := wantLabels[name]
				if !ok {
					t.Errorf("unexpected reading for %q", name)
					continue
				}
				if want := label + " " + timestamp + " " + value; description != want {
					t.Errorf("%q reading description = %q, want %q", name, description, want)
				}
				counts[name]++
			}
			for name := range wantLabels {
				if counts[name] != 2 {
					t.Errorf("%q has %d reading descriptions, want 2", name, counts[name])
				}
			}
		})
	}
}

func TestSeriesSelectionFetchesOnlyVisible(t *testing.T) {
	var mu sync.Mutex
	var fetched []string
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		fetched = append(fetched, r.URL.Path)
		mu.Unlock()
		okAgent(w, r)
	}, []config.Graph{{Name: "DB", Metric: config.MetricList{"db.commits", "db.reads"}}})
	for _, tc := range []struct {
		query string
		count int
	}{
		{"", 2}, {"p.DB.series=db.reads", 1}, {"p.DB.series=db.reads&p.DB.series=db.commits", 2},
		{"p.DB.series=unknown", 2}, {"p.DB.series=", 2}, {"p.DB.series=db.reads&p.DB.series=db.reads", 2},
	} {
		mu.Lock()
		fetched = nil
		mu.Unlock()
		page := getBound(t, ts.URL+"/panels/DB?"+tc.query)
		mu.Lock()
		n := len(fetched)
		onlyReads := n == 1 && strings.Contains(fetched[0], "/db.reads/data")
		mu.Unlock()
		if n != tc.count {
			t.Errorf("%s fetched %d want %d", tc.query, n, tc.count)
		}
		if tc.count == 1 && (!strings.Contains(page, `style="stroke:#3f72af"`) || strings.Contains(page, `style="stroke:#d97d45"`) || !strings.Contains(page, ">min ")) {
			t.Error("isolated plot lost identity or summary")
		}
		if tc.count == 1 && !onlyReads {
			t.Error("selection fetched the wrong metric")
		}
		// A hidden series stays in the detailed legend. Each plotted key
		// inherits the corresponding label and original palette position.
		rows := regexp.MustCompile(`<li class="legend-chip"[^>]*style="--series-color:([^"]+)"><button[^>]*aria-pressed="([^"]+)"><span class="legend-name">([^<]*)</span>`).FindAllStringSubmatch(page, -1)
		if len(rows) != 2 || rows[0][1] != "#d97d45" || rows[0][2] != strconv.FormatBool(tc.count == 2) || rows[0][3] != "commits" ||
			rows[1][1] != "#3f72af" || rows[1][2] != "true" || rows[1][3] != "reads" {
			t.Errorf("%s lost ordered legend labels, colors or selection: %v", tc.query, rows)
		}
	}
}
