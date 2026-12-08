package server

import (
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
		} {
			if !strings.Contains(panel(t, name), want) {
				t.Errorf("panel %q did not render %q", name, want)
			}
		}
	})
}
