package server

import (
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func postReport(ctx context.Context, h http.Handler, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// net/http's ordinary recorder has no socket deadlines. Check the deadline
// active when the handler actually writes, including a rejected request.
type exportResponse struct {
	*httptest.ResponseRecorder
	deadline time.Time
	bounded  bool
}

func (w *exportResponse) SetWriteDeadline(end time.Time) error {
	w.deadline = end
	return nil
}

func (w *exportResponse) Write(p []byte) (int, error) {
	w.bounded = time.Until(w.deadline) > 0
	return w.ResponseRecorder.Write(p)
}

func TestReportExportWriteDeadline(t *testing.T) {
	desc := fixtureSource(t)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(desc)
	})
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, nil)
	valid := fmt.Sprintf(`{"from":%q,"to":%q,"source":%q}`, chartTime(0).Format(time.RFC3339Nano), chartTime(30).Format(time.RFC3339Nano), desc.ID)
	for _, body := range []string{"{}", valid} {
		r := httptest.NewRequest(http.MethodPost, "/agents/east/export", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := &exportResponse{ResponseRecorder: httptest.NewRecorder()}
		h.ServeHTTP(w, r)
		if !w.bounded {
			t.Errorf("unbounded export write with status %d", w.Code)
		}
	}
}

func TestReportExport(t *testing.T) {
	desc := testSource(t, "2001:db8::42", "private-warehouse</code><img src=x>")
	from, to := chartTime(0).Format(time.RFC3339Nano), chartTime(90).Format(time.RFC3339Nano)
	inert := "</script><img src=x onerror=alert(1)>"
	fixture := chartFixture{metrics: map[string][]chartReading{
		"a": {{chartTime(1), "gauge", 42.0}}, "b": {{chartTime(3), "gauge", 77.0}},
		"role": {{chartTime(-1), "text", inert}},
	}}
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		w.Header().Set("Yama-OS-Metrics", "unsupported")
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		q := r.URL.Query()
		if q.Get("source") != desc.ID || q.Get("from") != from || q.Get("to") != to {
			t.Error("unbound report read")
		}
		fixture.serve(w, r)
	})
	cfg := config.SystemConfig{Agents: map[string]config.AgentConfig{"east": ep, "unrelated": ep}}
	d, err := NewDirectory(cfg, map[string]config.GraphsConfig{
		"east": {Categories: []string{"Activity"}, Graphs: []config.Graph{
			{Name: "Rate", Ungrouped: true, Metric: config.MetricList{"a", "b"}},
			{Name: "State", Category: "Closed", Table: true, Metric: config.MetricList{"role"}, Description: inert},
			{Name: "Host", Category: "Closed", OS: true, Metric: config.MetricList{"cpu.user"}},
		}},
		"unrelated": {Graphs: []config.Graph{{Name: "Other panel", Metric: config.MetricList{"private-metric"}}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := d.Handler()
	body := fmt.Sprintf(`{"from":%q,"to":%q,"source":%q,"query":"p.Rate.series=a&p.Rate.compact=1&p.Rate.range=1h&agent=private-db","open":["Activity","unrelated"],"legends":["Rate","unrelated"]}`, from, to, desc.ID)
	const route = "/agents/east/export"
	for _, tc := range []struct {
		label, body string
		status      int
	}{
		{"bad source", strings.Replace(body, desc.ID, "?", 1), 400},
		{"duplicate pin", strings.Replace(body, `"source"`, `"source":"bad","source"`, 1), 400},
		{"null host", strings.Replace(body, `"open"`, `"host_id":null,"open"`, 1), 400},
		{"non-string preference", strings.Replace(body, `["Activity","unrelated"]`, `[null]`, 1), 400},
		{"changed source", strings.Replace(body, desc.ID, chartHost, 1), 409},
		{"reversed range", strings.Replace(body, to, from, 1), 400},
		{"invalid OS", strings.Replace(body, `"open"`, `"host_id":"bad","open"`, 1), 400},
		{"changed OS", strings.Replace(body, `"open"`, `"host_id":"`+chartHost+`","open"`, 1), 409},
		{"extra field", strings.Replace(body, `"open"`, `"url":"https://invalid","open"`, 1), 400},
		{"trailing value", body + " {}", 400},
		{"oversized", strings.Replace(body, "private-db", strings.Repeat("x", 1<<20), 1), 413},
	} {
		t.Run(tc.label, func(t *testing.T) {
			w := postReport(t.Context(), h, route, tc.body)
			if w.Code != tc.status || w.Header().Get("Content-Disposition") != "" || w.Body.Len() > 512 ||
				strings.Contains(w.Body.String(), "private-db") || strings.Contains(w.Body.String(), desc.Host) || strings.Contains(w.Body.String(), "private-warehouse") {
				t.Fatalf("unsafe failure or wrong status %d, bytes %d", w.Code, w.Body.Len())
			}
		})
	}
	for _, path := range []string{"/export", "/agents/east/self-monitoring/export", "/agents/missing/export"} {
		if w := postReport(t.Context(), h, path, body); w.Code != 404 {
			t.Fatalf("unexpected export route %s returned %d", path, w.Code)
		}
	}
	if w := directoryRequest(h, route); w.Code != 405 {
		t.Errorf("unexpected GET status %d", w.Code)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if w := postReport(ctx, h, route, body); w.Code == 200 || w.Header().Get("Content-Disposition") != "" {
		t.Fatal("cancelled report returned a download")
	}
	w := postReport(t.Context(), h, route, body)
	if _, err := fs.Stat(reportFiles, "reader/yama-report.wasm.gz"); errors.Is(err, fs.ErrNotExist) {
		// Bare go test in a fresh checkout exercises the unbuilt-reader
		// error. make test also builds and checks the complete attachment.
		if w.Code != 503 || w.Header().Get("Content-Disposition") != "" || !strings.Contains(w.Body.String(), "make build") {
			t.Fatalf("missing reader was not reported safely: %d", w.Code)
		}
		t.Log("No generated reader. Run make test for full attachment verification.")
		return
	}
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment;") || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("not a complete attachment %d %v", w.Code, w.Header())
	}
	if got := w.Header().Get("Content-Disposition"); got != `attachment; filename="yama-east-15012027T0800UTC-15012027T0801UTC.html"` {
		t.Errorf("wrong UTC attachment name %q", got)
	}
	page := w.Body.String()
	beforeClosed, _, found := strings.Cut(page, "<summary>Closed</summary>")
	if !found || !strings.Contains(beforeClosed, "<summary>Activity</summary>") ||
		!strings.Contains(beforeClosed, "No graphs configured.") || strings.Count(page, `data-panel="`) != 3 {
		t.Error("offline report must retain the empty Activity section before Closed without adding panels")
	}
	for _, want := range []string{"Offline report", "east", `data-panel="Rate"`, `data-panel="State"`, `data-panel="Host"`, "connect-src 'none'", "</html>"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	const endpoint = "[2001:db8::42]:5432/private-warehouse&lt;/code&gt;&lt;img src=x&gt;"
	header, _, _ := strings.Cut(page, "</header>")
	if !strings.Contains(header, endpoint) {
		t.Error("header lacks the escaped, verified metrics source")
	}
	rest := strings.Replace(page, endpoint, "", 1)
	agentAddress := fmt.Sprintf("%s:%d", ep.Host, ep.Port)
	for _, bad := range []string{inert, "unrelated", "private-db", "Other panel", "private-warehouse", desc.Host, desc.ID, agentAddress,
		`id="connection-details"`, `id="connection-info"`, `hx-get=`, `<script src=`, `href="/`} {
		if strings.Contains(rest, bad) {
			t.Errorf("leaked %q", bad)
		}
	}

	data := reportAttachment(t, page, "report-data")
	if module := reportAttachment(t, page, "report-wasm"); !strings.HasPrefix(string(module[:4]), "\x00asm") {
		t.Fatal("missing local WebAssembly module")
	}
	for _, bad := range []string{"private-db", "private-warehouse", desc.Host, desc.ID, agentAddress, "unrelated", "Other panel", "private-metric", "p.Rate.range"} {
		if strings.Contains(string(data), bad) {
			t.Errorf("report data leaked %q", bad)
		}
	}
	reader, err := OpenReport(data)
	if err != nil {
		t.Fatal(err)
	}
	var state struct {
		From, To, Query, GeneratedAt string
		Open, Legends                []string
	}
	if err := json.Unmarshal([]byte(reader.State()), &state); err != nil {
		t.Fatal(err)
	}
	if state.From != from || state.To != to || state.GeneratedAt == "" || state.Query != "p.Rate.compact=1&p.Rate.series=a" || strings.Join(state.Open, ",") != "Activity" || strings.Join(state.Legends, ",") != "Rate" {
		t.Fatalf("saved state %+v", state)
	}
	bodyHTML := reader.Panel("Rate", from, to, state.Query)
	if !strings.Contains(bodyHTML, `data-value="42.00"`) || strings.Contains(bodyHTML, `data-value="77.00"`) {
		t.Fatal("hidden series appeared on opening")
	}
	if !strings.Contains(reader.Panel("Rate", from, to, ""), `data-value="77.00"`) {
		t.Fatal("missing hidden series")
	}
	if !strings.Contains(reader.Panel("Host", from, to, ""), "OS metrics unsupported.") {
		t.Fatal("unsupported OS state lost")
	}
	table := reader.Panel("State", from, to, "")
	if strings.Contains(table, inert) || !strings.Contains(table, "&lt;/script&gt;") {
		t.Fatal("unescaped or missing table value")
	}
	var history tableFixturePage
	err = json.Unmarshal([]byte(reader.History("State", "role", from, to, 0)), &history)
	if err != nil || history.Start == nil || history.Start.Value != inert {
		t.Fatal("missing opening value", err)
	}
	before := chartTime(-1).Format(time.RFC3339Nano)
	for _, got := range []string{
		reader.Panel("State", before, to, ""), reader.Panel("Rate", to, from, ""), reader.Panel("Other panel", from, to, ""),
		reader.History("State", "role", before, to, 0), reader.History("State", "role", from, to, -1), reader.History("Rate", "role", from, to, 0),
	} {
		if got != "" {
			t.Fatal("reader allowed an invalid selection")
		}
	}
}

func reportAttachment(t *testing.T, page, id string) []byte {
	t.Helper()
	_, tail, found := strings.Cut(page, `id="`+id+`" type="application/octet-stream">`)
	if !found {
		t.Fatalf("missing %s", id)
	}
	encoded, _, _ := strings.Cut(tail, "</script>")
	r, err := gzip.NewReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(encoded)))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	if err != nil || len(data) < 4 {
		t.Fatalf("invalid %s %v", id, err)
	}
	return data
}

func TestReportExportStopsOnFailure(t *testing.T) {
	desc := fixtureSource(t)
	from, to := chartTime(0).Format(time.RFC3339Nano), chartTime(30).Format(time.RFC3339Nano)
	body := fmt.Sprintf(`{"from":%q,"to":%q,"source":%q}`, from, to, desc.ID)
	for _, tc := range []struct{ status, want int }{
		{409, 409}, {422, 413}, {503, 502},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v1/source":
					json.NewEncoder(w).Encode(desc)
				case "/api/v1/metrics/a/data":
					sourcePoint(w, r, desc.ID, 1)
				case "/api/v1/metrics/b/data":
					w.Header().Set(source.IDHeader, chartHost)
					http.Error(w, "private-upstream-error", tc.status)
				default:
					t.Error("read after failure")
				}
			})
			h := directoryHandler(t, map[string]config.AgentConfig{"east": ep}, map[string][]config.Graph{
				"east": {{Name: "A", Metric: config.MetricList{"a"}}, {Name: "B", Metric: config.MetricList{"b"}}, {Name: "C", Metric: config.MetricList{"c"}}},
			})
			w := postReport(t.Context(), h, "/agents/east/export", body)
			if w.Code != tc.want || w.Header().Get("Content-Disposition") != "" || strings.Contains(w.Body.String(), "private-upstream-error") ||
				tc.want == 413 && !strings.Contains(w.Body.String(), "shorter") {
				t.Fatalf("wrong error %d, bytes %d", w.Code, w.Body.Len())
			}
		})
	}
}

func TestReportExportAdmissionAndCancellation(t *testing.T) {
	desc := fixtureSource(t)
	body := fmt.Sprintf(`{"from":%q,"to":%q,"source":%q}`, chartTime(0).Format(time.RFC3339Nano), chartTime(30).Format(time.RFC3339Nano), desc.ID)
	started := make(chan struct{}, 3)
	stopped := make(chan struct{}, 3)
	ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		started <- struct{}{}
		<-r.Context().Done()
		stopped <- struct{}{}
	})
	g := []config.Graph{{Name: "A", Metric: config.MetricList{"a"}}}
	h := directoryHandler(t, map[string]config.AgentConfig{"east": ep, "west": ep}, map[string][]config.Graph{"east": g, "west": g})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { results <- postReport(ctx, h, "/agents/east/export", body) }()
		select {
		case <-started:
		case w := <-results:
			t.Fatalf("unexpected early result %d", w.Code)
		case <-time.After(3 * time.Second):
			t.Fatal("missing read")
		}
	}
	w := postReport(t.Context(), h, "/agents/west/export", body)
	if w.Code != 503 || w.Header().Get("Content-Disposition") != "" {
		t.Fatalf("concurrent export accepted %d", w.Code)
	}
	cancel()
	for range 2 {
		select {
		case <-stopped:
		case <-time.After(2 * time.Second):
			t.Fatal("upstream request was not canceled")
		}
		if result := <-results; result.Code == 200 || result.Header().Get("Content-Disposition") != "" {
			t.Fatal("cancelled download")
		}
	}
}

func TestReportExportTableCumulativeBudget(t *testing.T) {
	g := config.Graph{Name: "State", Table: true, Metric: config.MetricList{"a", "b"}}
	data := reportTable{From: chartTime(0), To: chartTime(30), Metrics: make(map[string]reportReadings)}
	raw := `{"at_start":null,"at_end":null,"records":[],"next":""}`
	s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, raw) })
	remaining := len(raw) + 1
	id := fixtureSource(t).ID
	if err := s.captureTableMetric(t.Context(), &data, g, "a", id, "", &remaining); err != nil {
		t.Fatal(err)
	}
	if err := s.captureTableMetric(t.Context(), &data, g, "b", id, "", &remaining); !errors.Is(err, agent.ErrDynamicRange) || data.Metrics["b"] != nil {
		t.Fatal("second history ignored cumulative budget", err)
	}
}

func TestReportExportReaderBoundsAndPreferences(t *testing.T) {
	g := config.Graph{Name: "Family", Family: "sizes"}
	q := url.Values{"p.Family.dynamic_series": {"exclude.c2l6ZXM.YQ,cHJpdmF0ZQ"}}
	panel := reportChart{keys: map[string]bool{"a": true}}
	out := url.Values{}
	reportPreferences(out, q, q.Encode(), g, &panel)
	if out.Get("p.Family.dynamic_series") != "exclude.c2l6ZXM.YQ" {
		t.Fatal("unrelated identity in saved selection", out)
	}
	q.Set("p.Family.dynamic_series", "include.c2l6ZXM.cHJpdmF0ZQ")
	reportPreferences(out, q, q.Encode(), g, &panel)
	if readDynamicFilter(out, out.Encode(), g.Name, g.Family).visible("a") || strings.Contains(out.Encode(), "cHJpdmF0ZQ") {
		t.Fatal("missing inclusion disclosed a stale identity or exposed a hidden series")
	}
}

func TestReportExportCumulativeOutputLimit(t *testing.T) {
	var b strings.Builder
	out := reportWriter{ctx: t.Context(), dst: &b, remaining: 6}
	if _, err := io.WriteString(&out, "first"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(&out, "second"); !errors.Is(err, agent.ErrDynamicRange) || b.String() != "first" {
		t.Fatal("output exceeded the remaining budget", err)
	}
}
