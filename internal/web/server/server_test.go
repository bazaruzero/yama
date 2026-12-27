package server

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestStaticAssetsServedFromOwnOrigin(t *testing.T) {
	h := staticHandler()
	ts := httptest.NewServer(h)
	defer ts.Close()

	for _, tc := range []struct {
		path        string
		contentType string
		contains    string
	}{
		{"/static/htmx.min.js", "text/javascript", "htmx"},
		{"/static/app.css", "text/css", "--space-"},
		{"/static/app.css", "text/css", ".chart .coverage-note"},
		{"/static/app.css", "text/css", ".legend-current"},
		{"/static/axis-labels.js", "text/javascript", "YamaAxis"},
		{"/static/area-smoothing.js", "text/javascript", "YamaAreaSmoothing"},
		{"/static/chart-layout.js?v=stacked-area-3", "text/javascript", "YamaChartLayout"},
		{"/static/column-paint.js", "text/javascript", "YamaColumnPaint"},
		{"/static/panel-description.js", "text/javascript", "aria-expanded"},
		{"/static/table.js", "text/javascript", "YamaTable"},
		{"/static/app.js", "text/javascript", "htmx:afterSwap"},
		{"/static/yama.svg?v=4", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg"`},
		{"/static/favicon.svg?v=2", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg"`},
	} {
		resp, err := http.Get(ts.URL + tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.path, err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200", tc.path, resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, tc.contentType) {
			t.Fatalf("GET %s: content-type = %q, want prefix %q", tc.path, ct, tc.contentType)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), tc.contains) {
			t.Fatalf("GET %s: body missing %q", tc.path, tc.contains)
		}
	}

	resp, err := http.Get(ts.URL + "/static/other.txt")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown asset: status = %d, want 404", resp.StatusCode)
	}
}

func newTestServer(t *testing.T, agentHandler http.HandlerFunc, graphs []config.Graph) *httptest.Server {
	t.Helper()
	desc := fixtureSource(t)
	return newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		if id := r.URL.Query().Get("source"); id != desc.ID {
			t.Errorf("metric request %s used source %q, want %q", r.URL.Path, id, desc.ID)
			http.Error(w, "incorrect source", http.StatusBadRequest)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		agentHandler(w, r)
	}, graphs)
}

func fixtureSource(t *testing.T) source.Descriptor {
	t.Helper()
	return testSource(t, "test-db", "test-metrics")
}

func boundFixtureURL(t *testing.T, address string) string {
	t.Helper()
	sep := "?"
	if strings.Contains(address, "?") {
		sep = "&"
	}
	return address + sep + "source=" + fixtureSource(t).ID
}

func getBound(t *testing.T, address string) string {
	t.Helper()
	return get(t, boundFixtureURL(t, address))
}

func newRawTestServer(t *testing.T, agentHandler http.HandlerFunc, graphs []config.Graph) *httptest.Server {
	t.Helper()
	agentTS := httptest.NewServer(agentHandler)
	t.Cleanup(agentTS.Close)

	u, err := url.Parse(agentTS.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}

	interval := &config.Duration{Duration: 3 * time.Second}
	cfg := config.SystemConfig{
		Agent:   config.AgentConfig{Host: u.Hostname(), Port: port},
		Refresh: config.RefreshConfig{Interval: interval},
	}
	srv, err := NewServer(cfg, graphs, agent.NewClient(u.Hostname(), port, cfg.Agent.EffectiveTimeout()), nil)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func get(t *testing.T, url string) string {
	t.Helper()
	body, err := getResponseBody(url)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func getResponseBody(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: status = %d, want 200", url, resp.StatusCode)
	}
	var sb strings.Builder
	if _, err := io.Copy(&sb, resp.Body); err != nil {
		return "", err
	}
	return sb.String(), nil
}

// getPanelBody follows the actual source-bound fragment URL from the shell.
func getPanelBody(t *testing.T, origin, page, name string) string {
	t.Helper()
	for _, match := range regexp.MustCompile(`class="panel-body" hx-get="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		target, err := url.Parse(html.UnescapeString(match[1]))
		if err != nil {
			t.Fatal(err)
		}
		if target.Path == "/panels/"+name {
			return get(t, origin+target.String())
		}
	}
	t.Fatalf("no fragment URL for %q", name)
	return ""
}

// okAgent serves two fresh data points for any metric, relative to the
// current time so they always fall inside the default window.
func okAgent(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	fmt.Fprintf(w, `[{"timestamp":%q,"value":1},{"timestamp":%q,"value":1}]`,
		now.Add(-2*time.Second).Format(time.RFC3339Nano), now.Add(-time.Second).Format(time.RFC3339Nano))
}

func TestSharedLogo(t *testing.T) {
	graphs := []config.Graph{
		{Name: "A", Metric: config.MetricList{"m"}},
		{Name: "State", Table: true, Metric: config.MetricList{"role"}},
	}
	directory := httptest.NewServer(directoryHandler(t, map[string]config.AgentConfig{
		"default": {Host: "localhost", Port: 8080, Group: "Default"},
	}, nil))
	t.Cleanup(directory.Close)
	online := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/metrics/role/latest" {
			io.WriteString(w, tableReading)
			return
		}
		okAgent(w, r)
	}, graphs)
	offline := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}, graphs)
	heading := regexp.MustCompile(`(?s)<h1\b[^>]*>(.*?)</h1>`)
	for _, tc := range []struct {
		name, origin, path, title, offlineState string
	}{
		{"directory", directory.URL, "/", "YAMA Agents", ""},
		{"dashboard", online.URL, "/", "YAMA Dashboard", ""},
		{"chart", online.URL, "/chart?panel=A", "A — YAMA", ""},
		{"table", online.URL, "/chart?panel=State", "State — YAMA", ""},
		{"dashboard offline", offline.URL, "/", "YAMA Dashboard", "banner-down"},
		{"chart offline", offline.URL, "/chart?panel=A", "A — YAMA", "Data unavailable"},
		{"table offline", offline.URL, "/chart?panel=State", "State — YAMA", "Data unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := get(t, tc.origin+tc.path)
			if !strings.Contains(page, `<link rel="icon" type="image/svg+xml" href="/static/favicon.svg?v=2">`) {
				t.Error("missing local SVG tab icon")
			}
			if !strings.Contains(page, "<title>"+tc.title+"</title>") {
				t.Errorf("missing tab title %q", tc.title)
			}
			if tc.offlineState != "" && !strings.Contains(page, tc.offlineState) {
				t.Errorf("missing offline state %q", tc.offlineState)
			}
			matches := heading.FindAllStringSubmatch(page, -1)
			if len(matches) != 1 || strings.Count(matches[0][1], `<a href="/"`) != 1 {
				t.Fatalf("expected one linked home heading, got %v", matches)
			}
			if strings.Count(matches[0][1], "<img ") != 1 || strings.Contains(matches[0][1], "<svg") {
				t.Error("expected one embedded image in the home link")
			}
			for _, want := range []string{
				`src="/static/yama.svg?v=4"`, `alt="YAMA — Yet Another Monitoring Agent"`, `width="101"`, `height="26"`,
			} {
				if !strings.Contains(matches[0][1], want) {
					t.Errorf("heading is missing %s", want)
				}
			}
			for path, artwork := range map[string]string{
				"/static/yama.svg?v=4":    `viewBox="0 0 101 26"`,
				"/static/favicon.svg?v=2": `fill="#2B2725"`,
			} {
				body := get(t, tc.origin+path)
				for _, want := range []string{artwork, `fill="#FFFFFF"`, `fill="#C56D3A"`} {
					if !strings.Contains(body, want) {
						t.Errorf("%s is missing %s", path, want)
					}
				}
			}
		})
	}
}

func TestDashboardCategories(t *testing.T) {
	const label = "Sessions <script> & I/O"
	graphs := []config.Graph{
		{Name: "A", Category: label, Description: "First", Metric: config.MetricList{"m"}},
		{Name: "B", Category: "Waits", Description: "Second", Family: dynamicTestFamily},
		{Name: "C", Description: "Third", Metric: config.MetricList{"n"}},
		{Name: "D", Category: label, Metric: config.MetricList{"p"}},
		{Name: "E", Category: "Default", Metric: config.MetricList{"q"}},
		{Name: "F", Category: "waits", Metric: config.MetricList{"r"}},
	}
	var histories atomic.Int32
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		histories.Add(1)
		okAgent(w, r)
	}, graphs)
	page := get(t, ts.URL+"/?refresh=off&range=1h&p.A.range=5m")
	if got := histories.Load(); got != 0 {
		t.Errorf("dashboard made %d history requests, want none", got)
	}
	assertNoSourceReadings(t, page)
	if strings.Count(page, `id="toggle-categories"`) != 1 {
		t.Error("expected one category button")
	}
	const refresh = `id="refresh-now"`
	controls := page
	for _, control := range []string{`id="dashboard-reset"`, `id="dashboard-range"`, `id="refresh-cadence"`, `id="last-updated"`, `id="toggle-categories"`, `aria-label="Show All"`, refresh} {
		var found bool
		_, controls, found = strings.Cut(controls, control)
		if !found {
			t.Fatalf("missing or out-of-order dashboard control %s", control)
		}
	}
	if got := len(regexp.MustCompile(`<div class="panel-body"[^>]*></div>`).FindAllString(page, -1)); got != len(graphs) {
		t.Errorf("empty panel bodies = %d, want %d", got, len(graphs))
	}
	for i := range 3 {
		id := fmt.Sprintf("panel-description-%d", i)
		if strings.Count(page, `id="`+id+`"`) != 1 || strings.Count(page, `aria-controls="`+id+`"`) != 1 {
			t.Errorf("missing or duplicate description binding %s", id)
		}
	}
	want := []struct{ label, panels string }{
		{"Default", "CE"}, {"Sessions &lt;script&gt; &amp; I/O", "AD"}, {"Waits", "B"}, {"waits", "F"},
	}
	groups := regexp.MustCompile(`(?s)<details class="category">\s*<summary>(.*?)</summary>\s*<div class="grid">(.*?)</details>`).FindAllStringSubmatch(page, -1)
	if len(groups) != len(want) || strings.Count(page, "<details") != len(want) || strings.Count(page, `class="grid"`) != len(want) {
		t.Fatalf("got %d closed categories with grids, want %d", len(groups), len(want))
	}
	for i, group := range groups {
		var panels string
		for _, panel := range regexp.MustCompile(`data-panel="([^"]+)"`).FindAllStringSubmatch(group[2], -1) {
			panels += panel[1]
		}
		if group[1] != want[i].label || panels != want[i].panels {
			t.Errorf("category %d = %q with %q, want %+v", i, group[1], panels, want[i])
		}
		for _, name := range want[i].panels {
			control := regexp.MustCompile(fmt.Sprintf(`<select class="panel-range"[^>]*aria-label="Time range for %c"[^>]*>`, name)).FindString(group[2])
			if !strings.Contains(control, `title="Panel range"`) {
				t.Errorf("category %q missing named range and hint for panel %c", group[1], name)
			}
		}
	}
	link := renderedLink(t, groups[1][2], "chart-open")
	if link != "/chart?p.A.range=5m&panel=A&range=1h&refresh=off&source="+fixtureSource(t).ID {
		t.Errorf("unfaithful chart link %s", link)
	}
	chart := get(t, ts.URL+link)
	if histories.Load() != 1 || !strings.Contains(chart, `class="legend"`) || !strings.Contains(chart, refresh) ||
		strings.Contains(chart, "<details") || strings.Contains(chart, "toggle-categories") {
		t.Error("native chart link must open an eager standalone view with summaries and Refresh only")
	}
}

func TestDeclaredCategories(t *testing.T) {
	desc := fixtureSource(t)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(desc)
	})
	cfg := config.SystemConfig{Agents: map[string]config.AgentConfig{"mixed": ep, "empty": ep}}
	d, err := NewDirectory(cfg, map[string]config.GraphsConfig{
		"mixed": {Categories: []string{"Workload", "I/O & <events>"}, Graphs: []config.Graph{
			{Name: "A", Category: "WAL", Metric: config.MetricList{"a"}},
			{Name: "B", Category: "Workload", Metric: config.MetricList{"b"}},
			{Name: "C", Ungrouped: true, Metric: config.MetricList{"c"}},
			{Name: "D", Category: "Activity", Metric: config.MetricList{"d"}},
			{Name: "E", Metric: config.MetricList{"e"}},
			{Name: "F", Category: "Workload", Metric: config.MetricList{"f"}},
		}},
		"empty": {Categories: []string{"Queries", "Default"}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id                    string
		want                  []string
		panels, empty, groups int
	}{
		{"mixed", []string{`data-panel="C"`, "<summary>Default</summary>", `data-panel="E"`,
			"<summary>Workload</summary>", `data-panel="B"`, `data-panel="F"`,
			"<summary>I/O &amp; &lt;events&gt;</summary>", "No graphs configured.",
			"<summary>WAL</summary>", `data-panel="A"`, "<summary>Activity</summary>", `data-panel="D"`}, 6, 1, 5},
		{"empty", []string{"<summary>Default</summary>", "No graphs configured.",
			"<summary>Queries</summary>", "No graphs configured."}, 0, 2, 2},
	} {
		t.Run(tc.id, func(t *testing.T) {
			page := directoryRequest(d.Handler(), "/agents/"+tc.id+"/").Body.String()
			if got := strings.Count(page, `<details class="category">`); got != tc.groups {
				t.Errorf("got %d closed categories, want %d", got, tc.groups)
			}
			if strings.Count(page, `data-panel="`) != tc.panels || strings.Count(page, "No graphs configured.") != tc.empty ||
				strings.Count(page, `id="toggle-categories"`) != 1 {
				t.Error("unexpected panel, empty message or bulk control count")
			}
			for _, token := range tc.want {
				var found bool
				_, page, found = strings.Cut(page, token)
				if !found {
					t.Fatalf("missing or out of order %q", token)
				}
			}
		})
	}
	self := directoryRequest(d.Handler(), "/agents/mixed/self-monitoring").Body.String()
	if strings.Contains(self, "<summary>Workload</summary>") || !strings.Contains(self, "<summary>Process CPU</summary>") {
		t.Error("self-monitoring must use only its built-in categories")
	}
}

func TestDashboardCategoryWithoutDefault(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Category: "IO", Metric: config.MetricList{"m"}}})
	page := get(t, ts.URL+"/")
	if strings.Count(page, "<details") != 1 || !strings.Contains(page, "<summary>IO</summary>") {
		t.Error("expected only the populated IO category")
	}
}

func TestDashboardPanelsOutsideCategories(t *testing.T) {
	const yaml = `
graphs:
  - {name: First, category: no, metric: m}
  - {name: State, category: false, format: table, metric: role}
  - {name: Other, metric: n}
  - {name: Events, category: false, family: waits}
  - {name: Last, category: "false", metric: p}
`
	path := filepath.Join(t.TempDir(), "graphs.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	graphs := cfg.Graphs
	for _, tc := range []struct {
		name   string
		graphs []config.Graph
		groups int
	}{
		{"mixed", graphs, 3},
		{"ungrouped only", []config.Graph{graphs[1], graphs[3]}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := newTestServer(t, func(http.ResponseWriter, *http.Request) {
				t.Error("initial dashboard requested panel data")
			}, tc.graphs)
			page := get(t, ts.URL+"/?refresh=off")
			top, _, _ := strings.Cut(page, "<details")
			state, events := strings.Index(top, `data-panel="State" data-table`), strings.Index(top, `data-panel="Events"`)
			if state < 0 || events <= state || strings.Count(top, `data-panel="`) != 2 || strings.Count(page, `data-panel="`) != len(tc.graphs) {
				t.Fatal("expected State then Events exactly once above all categories")
			}
			if strings.Count(page, "<details") != tc.groups || strings.Contains(page, "toggle-categories") != (tc.groups > 0) {
				t.Fatalf("expected %d categories and a bulk button only for populated categories", tc.groups)
			}
			if tc.groups > 0 && !regexp.MustCompile(`(?s)<summary>Default</summary>.*<summary>no</summary>.*<summary>false</summary>`).MatchString(page) {
				t.Error("expected Default, no and false in order")
			}
			if link := renderedLink(t, top, "chart-open"); link != "/chart?panel=State&refresh=off&source="+fixtureSource(t).ID {
				t.Errorf("unexpected native table link %q", link)
			}
		})
	}
}

func TestPanelAreaSmoothing(t *testing.T) {
	panel := regexp.MustCompile(`<section [^>]*data-panel="Activity"[^>]*>`)
	for _, tc := range []struct {
		name, fields, want string
		zeroMissing        bool
	}{
		{"named default", "metric: sessions, chart: stacked_area", "11", false},
		{"named disabled", "metric: [cpu, io], chart: stacked_area, smoothing_px: 0", "0", false},
		{"family default", "family: waits", "11", false},
		{"family break", "family: waits, smoothing_missing: break", "11", false},
		{"family zero", "family: waits, smoothing_missing: zero", "11", true},
		{"family custom", "family: waits, chart: stacked_bar, column_chart: false, smoothing_px: 7, smoothing_missing: zero", "7", true},
		{"line", "metric: sessions", "", false},
		{"family line", "family: waits, chart: line", "", false},
		{"columns", "family: waits, chart: stacked_area, column_chart: true", "", false},
		{"table", "format: table, metric: role", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "graphs.yaml")
			if err := os.WriteFile(path, []byte("graphs:\n  - {name: Activity, "+tc.fields+"}\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.LoadGraphs(path)
			if err != nil {
				t.Fatal(err)
			}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case dynamicTestRoute:
					writeDynamicHistory(w, r, r.URL.Query().Get("source"), `[{"key":"CPU","value":1}]`)
				case "/api/v1/metrics/role/latest":
					io.WriteString(w, tableReading)
				default:
					okAgent(w, r)
				}
			}, cfg.Graphs)
			for _, route := range []string{"/", "/chart?panel=Activity"} {
				tag := panel.FindString(get(t, ts.URL+route))
				if tag == "" {
					t.Fatalf("%s missing persistent panel", route)
				}
				if strings.Contains(tag, `data-smoothing-missing="zero"`) != tc.zeroMissing {
					t.Errorf("%s want zero missing policy %t on %s", route, tc.zeroMissing, tag)
				}
				if tc.want == "" {
					if strings.Contains(tag, "data-smoothing-px") {
						t.Errorf("%s unexpected smoothing on %s", route, tag)
					}
				} else if !strings.Contains(tag, `data-smoothing-px="`+tc.want+`"`) {
					t.Errorf("%s want smoothing of %s pixels on %s", route, tc.want, tag)
				}
			}
		})
	}
}

func TestDashboardLegacyCategory(t *testing.T) {
	graphs := []config.Graph{
		{Name: "Zeta", Metric: config.MetricList{"m_z"}, Description: "last panel by config"},
		{Name: "Alpha", Metric: config.MetricList{"m_a"}, Description: "first panel by config"},
	}
	ts := newTestServer(t, okAgent, graphs)
	page := get(t, ts.URL+"/")

	if i, j := strings.Index(page, "<h2>Zeta</h2>"), strings.Index(page, "<h2>Alpha</h2>"); i > j || i < 0 || j < 0 {
		t.Errorf("panels not in config order (Zeta@%d, Alpha@%d)", i, j)
	}
	if !strings.Contains(page, `hx-get="`+boundFixtureURL(t, "/panels/Zeta")+`"`) ||
		!strings.Contains(page, `hx-get="`+boundFixtureURL(t, "/panels/Alpha")+`"`) {
		t.Errorf("missing panel polling URLs:\n%s", page)
	}
	if !strings.Contains(page, `data-refresh-seconds="3"`) || strings.Contains(page, `hx-trigger="every`) {
		t.Errorf("dashboard scheduler must own the configured interval:\n%s", page)
	}
	if strings.Count(page, "<details") != 1 || !strings.Contains(page, "<summary>Default</summary>") {
		t.Error("legacy graphs must share a Default category")
	}
	if strings.Contains(page, "banner-down") {
		t.Errorf("banner shown with healthy agent:\n%s", page)
	}
}

func TestDashboardEmptyGraphsHaveNoCategories(t *testing.T) {
	ts := newTestServer(t, okAgent, nil)
	page := get(t, ts.URL+"/")
	if strings.Contains(page, "<h2>") || strings.Contains(page, "<details") || strings.Contains(page, "toggle-categories") {
		t.Errorf("unexpected panel in empty dashboard:\n%s", page)
	}
}

func TestGraphDescriptionsRenderOnDemand(t *testing.T) {
	const description = "  x < y & y > 0\n\nSecond line.  "
	const escaped = "  x &lt; y &amp; y &gt; 0\n\nSecond line.  "
	graphs := []config.Graph{
		{Name: "A & B", Metric: config.MetricList{"m"}, Description: description},
		{Name: "Other", Metric: config.MetricList{"m"}, Description: "Another description"},
		{Name: "Omitted", Metric: config.MetricList{"m"}},
		{Name: "Empty", Metric: config.MetricList{"m"}, Description: ""},
		{Name: "Blank", Metric: config.MetricList{"m"}, Description: " \t\n\u00a0"},
	}
	ts := newTestServer(t, okAgent, graphs)
	chartPath := "/chart?panel=A+%26+B"
	assertDescription := func(t *testing.T, page, heading, text string) {
		t.Helper()
		pattern := `<h2>` + regexp.QuoteMeta(heading) + `</h2>\s*<div class="panel-description">\s*` +
			`<button type="button" class="panel-description-button" aria-label="Description for ` + regexp.QuoteMeta(heading) +
			`" aria-expanded="false" aria-controls="([^"]+)"[^>]*>.*?</button>\s*` +
			`<div class="panel-description-popup" id="([^"]+)" hidden>\s*<div class="panel-description-text">` + regexp.QuoteMeta(text) + `</div>`
		match := regexp.MustCompile(`(?s)` + pattern).FindStringSubmatch(page)
		if match == nil {
			t.Fatalf("%s: missing title-adjacent button or hidden popup with exact escaped description", heading)
		}
		button, _, _ := strings.Cut(match[0], "</button>")
		if strings.Contains(button, "aria-describedby") {
			t.Errorf("%s: collapsed trigger exposes the hidden description to assistive technology", heading)
		}
		if match[1] != match[2] || strings.Count(page, `id="`+match[2]+`"`) != 1 {
			t.Fatalf("%s: aria-controls %q must reference one unique popup, got %q", heading, match[1], match[2])
		}
	}

	t.Run("dashboard", func(t *testing.T) {
		page := get(t, ts.URL+"/")
		assertDescription(t, page, "A &amp; B", escaped)
		assertDescription(t, page, "Other", "Another description")
		for _, name := range []string{"Omitted", "Empty", "Blank"} {
			compactHeader := `<h2>` + name + `</h2>\s*</div>`
			if !regexp.MustCompile(compactHeader).MatchString(page) {
				t.Errorf("%s: expected the heading without a description or a trigger", name)
			}
		}
	})
	t.Run("standalone", func(t *testing.T) {
		assertDescription(t, get(t, ts.URL+chartPath), "A &amp; B", escaped)
	})
	t.Run("body refreshes", func(t *testing.T) {
		fragment := getBound(t, ts.URL+"/panels/A%20%26%20B")
		status, _, standaloneFragment := requestChartView(t, boundFixtureURL(t, ts.URL+chartPath), true)
		if status != http.StatusOK {
			t.Fatalf("standalone refresh: status = %d, want 200", status)
		}
		for _, body := range []string{fragment, standaloneFragment} {
			if !strings.Contains(body, "<svg") || strings.Contains(body, `<header`) || strings.Contains(body, escaped) {
				t.Error("refresh must include the chart and omit the description header")
			}
		}
	})
	t.Run("agent unavailable", func(t *testing.T) {
		offline := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "offline", http.StatusServiceUnavailable)
		}, graphs[:1])
		page := get(t, offline.URL+"/")
		if !strings.Contains(page, "banner-down") {
			t.Fatal("expected the backend-unreachable state")
		}
		assertDescription(t, page, "A &amp; B", escaped)
	})
}

func TestDashboardOnlySameOriginAssets(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	page := get(t, ts.URL+"/")

	attrRe := regexp.MustCompile(`(?:src|href)="([^"]+)"`)
	for _, match := range attrRe.FindAllStringSubmatch(page, -1) {
		v := match[1]
		if !strings.HasPrefix(v, "/") {
			t.Errorf("external asset reference %q; all src/href must be same-origin paths", v)
		}
	}
	for _, want := range []string{`src="/static/htmx.min.js"`, `src="/static/app.js?v=categories-1"`, `href="/static/app.css?v=categories-1"`} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestChartScriptOrder(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	for path, scripts := range map[string][]string{
		"/":              {"axis-labels", "zoom", "area-smoothing", "stacked", "column-paint", "panel-description", "table", "app"},
		"/chart?panel=A": {"axis-labels", "zoom", "area-smoothing", "stacked", "chart-layout", "column-paint", "panel-description", "table", "app"},
	} {
		page := get(t, ts.URL+path)
		last := -1
		for _, script := range scripts {
			asset := script + ".js"
			switch script {
			case "app":
				asset += "?v=categories-1"
			case "stacked":
				asset += "?v=thresholds-1"
			case "table":
				asset += "?v=records-1"
			case "panel-description":
				asset += "?v=chart-details-1"
			case "area-smoothing":
				asset += "?v=stacked-area-4"
			case "axis-labels", "chart-layout":
				asset += "?v=stacked-area-3"
			case "zoom":
				asset += "?v=housekeeping-1"
			case "column-paint":
				asset += "?v=1"
			}
			index := strings.Index(page, `src="/static/`+asset+`" defer`)
			if index <= last {
				t.Errorf("%s: missing or out-of-order script %s", path, script)
			}
			last = index
		}
	}
}

func TestChartUnitFragment(t *testing.T) {
	graphs := []config.Graph{
		{Name: "Percent", Metric: config.MetricList{"m"}, Unit: "<b>&</b>"},
		{Name: "Plain", Metric: config.MetricList{"m"}},
	}
	var empty atomic.Bool
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if empty.Load() {
			fmt.Fprint(w, "[]")
			return
		}
		okAgent(w, r)
	}, graphs)
	body := getBound(t, ts.URL+"/panels/Percent")
	if strings.Count(body, `class="chart-unit"`) != 1 || !strings.Contains(body, `>&lt;b&gt;&amp;&lt;/b&gt;</span>`) {
		t.Error("expected one escaped unit on the populated chart")
	}
	if strings.Contains(getBound(t, ts.URL+"/panels/Plain"), `class="chart-unit"`) {
		t.Error("unexpected unit on unlabeled chart")
	}
	empty.Store(true)
	if strings.Contains(getBound(t, ts.URL+"/panels/Percent"), `class="chart-unit"`) {
		t.Error("unexpected unit on empty frame")
	}
}

func TestPanelFragmentChart(t *testing.T) {
	graphs := []config.Graph{{Name: "My Panel", Metric: config.MetricList{"m1"}}}
	ts := newTestServer(t, okAgent, graphs)

	frag := getBound(t, ts.URL+"/panels/My%20Panel")
	if !strings.Contains(frag, "<svg") || !strings.Contains(frag, `class="line"`) {
		t.Errorf("fragment missing chart:\n%s", frag)
	}
	page := get(t, ts.URL+"/")
	for _, want := range []string{`hx-get="` + boundFixtureURL(t, "/panels/My%20Panel") + `"`, `hx-trigger="refreshTick, rangeChanged"`, `hx-swap="innerHTML"`, `role="tooltip"`} {
		if !strings.Contains(page, want) {
			t.Errorf("initial page missing %s", want)
		}
	}
	if strings.Contains(frag, "hx-get") || strings.Contains(frag, `role="tooltip"`) {
		t.Error("a refresh must preserve the existing polling element and tooltip")
	}
}

func assertEmptyFrame(t *testing.T, body, from, to string) {
	t.Helper()
	start := strings.Index(body, `<svg class="empty-chart"`)
	if start < 0 || strings.Count(body, `class="empty-plot"`) != 1 || strings.Contains(body, `class="chart"`) {
		t.Fatal("expected a single empty plot instead of an interactive chart")
	}
	frame, rest, ok := strings.Cut(body[start:], "</svg>")
	if !ok || !strings.Contains(rest, `class="state `) || strings.Contains(body[:start], `class="legend"`) {
		t.Fatal("empty frame must precede the panel state and any legend")
	}
	for _, forbidden := range []string{"label-y", "data-value=", "tabindex=", "crosshair", "threshold-line", `class="hit"`, "<path", "<rect"} {
		if strings.Contains(frame, forbidden) {
			t.Errorf("empty frame contains %q", forbidden)
		}
	}
	if strings.Count(frame, `class="grid"`) < 2 || !strings.Contains(frame, `viewBox="0 0 800 260"`) {
		t.Error("empty plot is missing the normal canvas or grid")
	}
	for _, want := range []string{`data-from="` + from + `"`, `data-to="` + to + `"`, `data-time="` + from + `"`, `data-time="` + to + `"`} {
		if !strings.Contains(frame, want) {
			t.Errorf("empty time axis missing %q", want)
		}
	}
}

func TestPanelFragmentNoData(t *testing.T) {
	bounds := make(chan url.Values, 2)
	agentHandler := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "empty_metric") {
			bounds <- r.URL.Query()
			fmt.Fprint(w, "[]")
			return
		}
		okAgent(w, r)
	}
	ts := newTestServer(t, agentHandler, []config.Graph{{Name: "Empty", Metric: config.MetricList{"empty_metric"}}, {Name: "Full", Metric: config.MetricList{"m"}}})

	frag := getBound(t, ts.URL+"/panels/Empty")
	if len(bounds) != 1 {
		t.Fatalf("empty panel made %d history requests, want one", len(bounds))
	}
	q := <-bounds
	assertEmptyFrame(t, frag, q.Get("from"), q.Get("to"))
	if strings.Count(frag, `class="label label-x"`) != 7 || strings.Contains(frag, "data-time-format") {
		t.Error("short window must retain the ordinary time ticks")
	}
	for _, want := range []string{`data-updated-at="`, `class="zoom-data"`, `class="legend-name">empty_metric<`, ">mean —<"} {
		if !strings.Contains(frag, want) {
			t.Errorf("successful empty fragment missing %q", want)
		}
	}
	if !strings.Contains(frag, "No data in the last 15m") {
		t.Errorf("missing no-data state:\n%s", frag)
	}
	// A no-data panel is not a backend failure: the banner must stay clear.
	if banner := getBound(t, ts.URL+"/banner"); strings.Contains(banner, "unreachable") {
		t.Errorf("banner down for no-data metric:\n%s", banner)
	}
}

func TestEmptyFixedRateAndMeasuredZero(t *testing.T) {
	const to = "2026-01-02T13:25:00.987654321Z"
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `[{"timestamp":%q,"value":0}]`, to)
	}, []config.Graph{
		{Name: "Rate", Metric: config.MetricList{"writes"}, Rate: true, Thresholds: []config.Threshold{{Value: 5, ColorHex: "#123abc"}}},
		{Name: "Total", Metric: config.MetricList{"writes"}},
	})
	body := get(t, ts.URL+"/chart?panel=Rate&range=5m&p.Rate.from="+chartTestFrom+"&p.Rate.to="+to)
	assertEmptyFrame(t, body, chartTestFrom, to)
	for _, want := range []string{"No data in the selected period", ">01-01 00:15<", ">01-02 13:25<", `class="legend-name">writes<`, ">current —<", `"value":0`} {
		if !strings.Contains(body, want) {
			t.Errorf("standalone baseline missing %q", want)
		}
	}
	if strings.Count(body, `data-time-format="date-time"`) != 3 {
		t.Error("long window must show date-aware time labels")
	}
	total := getBound(t, ts.URL+"/panels/Total?from="+chartTestFrom+"&to="+to)
	if strings.Contains(total, "empty-plot") || !strings.Contains(total, `class="hit"`) || !strings.Contains(total, ">current 0<") {
		t.Error("a measured zero must keep its plot and summary")
	}
}

func TestEmptyStandaloneDiscoveryFailure(t *testing.T) {
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/source" {
			t.Errorf("unexpected history request %s", r.URL)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	page := get(t, ts.URL+"/chart?panel=A&from="+chartTestFrom+"&to="+chartTestTo)
	assertEmptyFrame(t, page, chartTestFrom, chartTestTo)
	assertNoSourceReadings(t, page)
	if !strings.Contains(page, `class="state error">Data unavailable`) {
		t.Error("missing discovery error")
	}
}

func TestUnknownPanelIs404(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	resp, err := http.Get(ts.URL + "/panels/Nope")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

func TestEmptyPanelRecoversOnNextPoll(t *testing.T) {
	var populated atomic.Bool
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if populated.Load() {
			okAgent(w, r)
			return
		}
		fmt.Fprint(w, "[]")
	}, []config.Graph{{Name: "Recover", Metric: config.MetricList{"m"}}})
	page := get(t, ts.URL+"/")
	if !strings.Contains(getPanelBody(t, ts.URL, page, "Recover"), "No data in the last 15m") ||
		!strings.Contains(page, `hx-get="`+boundFixtureURL(t, "/panels/Recover")+`"`) {
		t.Fatal("empty panel must keep polling")
	}
	populated.Store(true)
	frag := getBound(t, ts.URL+"/panels/Recover")
	if !strings.Contains(frag, `class="hit"`) || strings.Contains(frag, "No data in the last 15m") {
		t.Fatal("next poll must restore the inspectable chart")
	}
}

// TestMultiSeriesGraphRendersOnePanel verifies a graph listing several
// series renders a single panel with one line per series.
func TestMultiSeriesGraphRendersOnePanel(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{
		{Name: "DB activity", Metric: config.MetricList{"db_stats.commits", "db_stats.reads"}},
	})
	page := get(t, ts.URL+"/")

	fragment := getPanelBody(t, ts.URL, page, "DB activity")
	if got := strings.Count(fragment, `<path class="line"`); got != 2 {
		t.Errorf("line paths = %d, want 2 (one per series, one panel):\n%s", got, fragment)
	}
	if strings.Count(page, "<h2>") != 1 {
		t.Errorf("panels = %d, want 1", strings.Count(page, "<h2>"))
	}
	if !strings.Contains(fragment, `data-series="db_stats.commits"`) || !strings.Contains(fragment, `data-series="db_stats.reads"`) || !strings.Contains(fragment, `class="legend"`) {
		t.Errorf("missing per-series legend:\n%s", fragment)
	}
}

// TestMultiSeriesGraphWithEmptySeriesStillRenders verifies a series with no
// data keeps the panel in chart state with the other series drawn.
func TestMultiSeriesGraphWithEmptySeriesStillRenders(t *testing.T) {
	agentHandler := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "empty_metric") {
			fmt.Fprint(w, "[]")
			return
		}
		okAgent(w, r)
	}
	ts := newTestServer(t, agentHandler, []config.Graph{
		{Name: "Mixed", Metric: config.MetricList{"m", "empty_metric"}},
	})

	frag := getBound(t, ts.URL+"/panels/Mixed")
	if !strings.Contains(frag, "<svg") {
		t.Errorf("panel must render a chart when any series has data:\n%s", frag)
	}
	if got := strings.Count(frag, `<path class="line"`); got != 1 {
		t.Errorf("line paths = %d, want 1 (only the populated series):\n%s", got, frag)
	}
	if !strings.Contains(frag, `data-series="m"`) || !strings.Contains(frag, `data-series="empty_metric"`) || !strings.Contains(frag, "—") {
		t.Errorf("legend must name both series:\n%s", frag)
	}
	if strings.Contains(frag, "No data in the last 15m") {
		t.Errorf("panel with partial data must not show the no-data state:\n%s", frag)
	}
}

// TestMultiSeriesOneSeriesFailureIsErrorState verifies a failing series
// fetch (agent error on one name) fails the whole panel, never a
// half-rendered chart.
func TestMultiSeriesOneSeriesFailureIsErrorState(t *testing.T) {
	agentHandler := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "bad_metric") {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		okAgent(w, r)
	}
	ts := newTestServer(t, agentHandler, []config.Graph{
		{Name: "Frag", Metric: config.MetricList{"m", "bad_metric"}},
	})

	frag := getBound(t, ts.URL+"/panels/Frag")
	if !strings.Contains(frag, "Data unavailable") {
		t.Errorf("panel must show error state when any series fetch fails:\n%s", frag)
	}
	assertNoSourceReadings(t, frag)
	if banner := getBound(t, ts.URL+"/banner"); !strings.Contains(banner, "unreachable") {
		t.Errorf("banner must be down when a series fetch fails:\n%s", banner)
	}
}

func TestCanceledHistoryDoesNotShowFailureBanner(t *testing.T) {
	for _, path := range []string{"/panels/A", "/chart?panel=A"} {
		t.Run(path, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				// Cancel the browser request only once the history read is in flight.
				cancel()
				<-r.Context().Done()
			}, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})

			req := httptest.NewRequestWithContext(ctx, http.MethodGet, boundFixtureURL(t, path), nil)
			ts.Config.Handler.ServeHTTP(httptest.NewRecorder(), req)
			if ctx.Err() == nil {
				t.Fatal("history read never started")
			}
			for _, next := range []string{"/banner", "/"} {
				if strings.Contains(getBound(t, ts.URL+next), "banner-down") {
					t.Errorf("%s reported a backend failure after cancellation", next)
				}
			}
		})
	}
}

func TestBannerShowsAndClearsOnAgentFailureAndRecovery(t *testing.T) {
	var healthy atomic.Bool
	healthy.Store(true)
	agentHandler := func(w http.ResponseWriter, r *http.Request) {
		if !healthy.Load() {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		okAgent(w, r)
	}
	ts := newTestServer(t, agentHandler, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})

	if frag := getBound(t, ts.URL+"/panels/A"); !strings.Contains(frag, "<svg") {
		t.Fatalf("healthy agent: fragment missing chart:\n%s", frag)
	}
	if banner := getBound(t, ts.URL+"/banner"); strings.Contains(banner, "unreachable") {
		t.Fatalf("banner down while healthy:\n%s", banner)
	}

	// Agent goes down: panel fragment errors and the banner appears.
	healthy.Store(false)
	frag := getBound(t, ts.URL+"/panels/A")
	if !strings.Contains(frag, "Data unavailable") {
		t.Errorf("missing error state:\n%s", frag)
	}
	banner := getBound(t, ts.URL+"/banner")
	if !strings.Contains(banner, "unreachable") {
		t.Errorf("missing down banner:\n%s", banner)
	}

	// Agent recovers: without restarting the frontend, data resumes and the
	// banner clears.
	healthy.Store(true)
	if frag := getBound(t, ts.URL+"/panels/A"); !strings.Contains(frag, "<svg") {
		t.Errorf("recovered fragment missing chart:\n%s", frag)
	}
	if banner := getBound(t, ts.URL+"/banner"); strings.Contains(banner, "unreachable") {
		t.Errorf("banner still down after recovery:\n%s", banner)
	}
}

func TestDashboardWithAgentDownStillServesPage(t *testing.T) {
	agentTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer agentTS.Close()
	u, _ := url.Parse(agentTS.URL)
	port, _ := strconv.Atoi(u.Port())

	cfg := config.SystemConfig{Agent: config.AgentConfig{Host: u.Hostname(), Port: port}}
	srv, err := NewServer(cfg, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}}, agent.NewClient(u.Hostname(), port, 500*time.Millisecond), nil)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	page := get(t, ts.URL+"/")
	if !strings.Contains(page, "<h2>A</h2>") {
		t.Errorf("page missing panel header while agent down:\n%s", page)
	}
	assertNoSourceReadings(t, page)
	if !strings.Contains(get(t, ts.URL+"/chart?panel=A"), "Data unavailable") {
		t.Error("standalone chart missing error state while agent down")
	}
	if !strings.Contains(page, "unreachable") {
		t.Errorf("page missing down banner while agent down:\n%s", page)
	}
}
