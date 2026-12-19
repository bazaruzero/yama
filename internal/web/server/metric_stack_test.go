package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestAreaDisplayDataPreservesUnroundedValuesAndFallback(t *testing.T) {
	enabled, disabled := 11, 0
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"timestamp":"2026-01-01T00:01:00.123456789Z","value":1.23456789},{"timestamp":"2026-01-01T00:01:05Z","value":6}]`)
	}, []config.Graph{
		{Name: "Enabled", Metric: config.MetricList{"sessions"}, StackedArea: true, SmoothingPx: &enabled},
		{Name: "Disabled", Metric: config.MetricList{"sessions"}, StackedArea: true, SmoothingPx: &disabled},
	})
	for _, graph := range []string{"Enabled", "Disabled"} {
		for _, path := range []string{"/panels/" + graph + "?", "/chart?panel=" + graph + "&"} {
			body := getBound(t, ts.URL+path+"from=2026-01-01T00:00:00Z&to=2026-01-01T00:30:00Z")
			if !strings.Contains(body, `<path class="stack-layer"`) ||
				!strings.Contains(body, `aria-label="sessions 2026-01-01T00:01:00.123456789Z 1.23"`) {
				t.Errorf("%s missing the original area or its accessible reading", path)
			}
			base := regexp.MustCompile(`<metadata class="area-base">([^<]+)</metadata>`).FindStringSubmatch(body)
			if graph == "Disabled" {
				if base != nil {
					t.Errorf("%s disabled area received display data", path)
				}
				continue
			}
			var frames []struct {
				Time    string
				Samples [][2]float64
			}
			if base == nil || json.Unmarshal([]byte(base[1]), &frames) != nil || len(frames) != 2 ||
				frames[0].Time != "2026-01-01T00:01:00.123456789Z" || len(frames[0].Samples) != 1 ||
				frames[0].Samples[0] != [2]float64{0, 1.23456789} {
				t.Errorf("%s missing exact pre-formatting display data for smoothing", path)
			}
		}
	}
}

func TestNamedMultiColumns(t *testing.T) {
	const graphs = `
graphs:
  - name: Wait Event Types
    column_chart: true
    metric:
      - {name: we.CPU, color_hex: "#3EA31C"}
      - {name: we.IO, color_hex: "#264CC7"}
      - {name: we.Lock, color_hex: "#F72107"}
  - name: Dotted parent
    column_chart: true
    metric: [db.stats.first, db.stats.second]
  - name: Different parents
    column_chart: true
    metric: [we.CPU, db.stats.second]
  - name: Mixed
    column_chart: true
    metric: [we.CPU, active_sessions]
  - name: Single
    column_chart: true
    metric: we.CPU
  - name: Lines
    metric: [we.CPU, we.IO]
  - name: Signed
    column_chart: true
    metric: [signed.a, signed.b]
  - name: Signed area
    chart: stacked_area
    metric: [signed.a, signed.b]
  - name: Single area
    chart: stacked_area
    metric: we.IO
  - name: Mixed area
    chart: stacked_area
    metric: [we.CPU, {name: active_sessions, color_hex: "#164ABC"}]
    transparency: 0
  - name: Grouped area
    chart: stacked_area
    metric: [we.CPU, we.IO]
`
	path := filepath.Join(t.TempDir(), "graphs.yaml")
	if err := os.WriteFile(path, []byte(graphs), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	const before = "2026-01-01T00:10:00Z"
	const after = "2026-01-01T00:20:00Z"
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		first, second := 4, 1
		switch r.URL.Path {
		case "/api/v1/metrics/we.CPU/data":
			second = 0
		case "/api/v1/metrics/we.IO/data":
			first, second = 1, 3
		case "/api/v1/metrics/we.Lock/data":
			fmt.Fprintf(w, `[{"timestamp":%q,"value":8}]`, before)
			return
		case "/api/v1/metrics/signed.a/data":
			first = -2
		}
		fmt.Fprintf(w, `[{"timestamp":%q,"value":%d},{"timestamp":%q,"value":%d}]`, before, first, after, second)
	}, cfg.Graphs)
	query := url.Values{"from": {"2026-01-01T00:00:00Z"}, "to": {"2026-01-01T01:00:00Z"}}
	panel := func(t *testing.T, name string) string {
		t.Helper()
		return getBound(t, ts.URL+"/panels/"+url.PathEscape(name)+"?"+query.Encode())
	}
	t.Run("shared column, colors, and exact readings", func(t *testing.T) {
		body := panel(t, "Wait Event Types")
		if !strings.Contains(body, `"stackColumns":true`) {
			t.Error("zoom coverage did not select the stack mode")
		}
		// A stack column has only shape children. Hit regions follow as siblings.
		column := regexp.MustCompile(`<g class="chart-column stack-column" data-time="([^"]+)">(.*?)</g>`)
		groups := column.FindAllStringSubmatch(body, -1)
		if len(groups) != 2 || groups[0][1] != before || groups[1][1] != after {
			t.Fatalf("expected one column for each recorded timestamp, got %d", len(groups))
		}
		rect := regexp.MustCompile(`class="stack-layer stack-bar" data-series="([^"]+)" x="([^"]+)" y="[^"]+" width="([^"]+)" height="[^"]+" fill="([^"]+)"`)
		segments := rect.FindAllStringSubmatch(groups[0][2], -1)
		if len(segments) != 3 {
			t.Fatalf("expected three segments at the first timestamp, got %d", len(segments))
		}
		for i, expected := range [][2]string{{"we.CPU", "#3EA31C"}, {"we.IO", "#264CC7"}, {"we.Lock", "#F72107"}} {
			if segments[i][1] != expected[0] || segments[i][4] != expected[1] ||
				segments[i][2] != segments[0][2] || segments[i][3] != segments[0][3] {
				t.Errorf("segment %d has the wrong series, color, or width: %v", i, segments[i])
			}
		}
		if strings.Contains(groups[1][2], `data-series="we.CPU"`) ||
			strings.Contains(groups[1][2], `data-series="we.Lock"`) {
			t.Error("the zero CPU and missing Lock readings should have no visible shape")
		}
		if !strings.Contains(body, `data-series="we.CPU" data-time="`+after+`" data-value="0.00"`) {
			t.Error("the zero CPU reading should remain inspectable")
		}
	})
	t.Run("mode follows the whole configuration", func(t *testing.T) {
		for name, want := range map[string]string{
			"Dotted parent":     `class="chart-column stack-column"`,
			"Different parents": `class="metric-bar"`,
			"Mixed":             `class="metric-bar"`,
			"Single":            `class="metric-bar"`,
			"Lines":             `<path class="line"`,
			"Signed":            "Cannot stack negative values",
			"Signed area":       "Cannot stack negative values",
			"Single area":       `<path class="stack-layer" data-series="we.IO"`,
			"Mixed area":        `<path class="stack-layer" data-series="active_sessions" fill="#164ABC"`,
			"Grouped area":      `<path class="stack-layer" data-series="we.CPU"`,
		} {
			if !strings.Contains(panel(t, name), want) {
				t.Errorf("panel %q did not render %q", name, want)
			}
		}
	})
	t.Run("area labels and opacity", func(t *testing.T) {
		if !strings.Contains(panel(t, "Grouped area"), `aria-label="IO `+before+` 1.00"`) {
			t.Error("grouped area did not use short labels")
		}
		body := get(t, ts.URL+"/?"+query.Encode())
		if !strings.Contains(body, `data-panel="Mixed area" data-plot-opacity="0"`) ||
			!strings.Contains(panel(t, "Mixed area"), `aria-label="we.CPU `+before+` 4.00"`) {
			t.Error("transparent mixed area lost its explicit opacity or full reading labels")
		}
	})
}
