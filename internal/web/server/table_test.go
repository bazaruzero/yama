package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	settings "github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	tableFrom    = "2026-10-12T00:00:00.000000123Z"
	tableTo      = "2026-10-12T00:00:01.000000123Z"
	tableBounds  = "from=" + tableFrom + "&to=" + tableTo
	tableReading = `{"timestamp":"2025-01-01T00:00:00Z","type":"text","value":" <server> & SECRET "}`
	tablePage    = `{"at_start":` + tableReading + `,"at_end":` + tableReading + `,"records":[],"next":""}`
)

func TestTableOverviewAndFocusedView(t *testing.T) {
	desc := fixtureSource(t)
	const name = "db.<role>/A"
	g := config.Graph{
		Name: "State", Category: "Database", Description: "Inspect <state>", Table: true,
		Metric:       config.MetricList{name, "db.version", "db.count", "db.unknown"},
		MetricLabels: map[string]string{name: "<Role> & version"},
	}
	var calls atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		calls.Add(1)
		q := r.URL.Query()
		if len(q) != 2 || q.Get("to") != tableTo || q.Get("source") != desc.ID {
			t.Errorf("expected one exact cutoff and source: %s", r.URL)
		}
		w.Header().Set(source.IDHeader, desc.ID)
		switch r.URL.Path {
		case "/api/v1/metrics/" + name + "/latest":
			io.WriteString(w, tableReading)
		case "/api/v1/metrics/db.version/latest":
			io.WriteString(w, `{"timestamp":"`+tableTo+`","type":"text","value":""}`)
		case "/api/v1/metrics/db.count/latest":
			io.WriteString(w, `{"timestamp":"`+tableTo+`","type":"counter","value":0}`)
		case "/api/v1/metrics/db.unknown/latest":
			w.WriteHeader(404)
			io.WriteString(w, `{"error":"no stored value"}`)
		default:
			t.Errorf("unexpected overview read: %s", r.URL)
		}
	})
	h := directoryHandler(t, map[string]config.AgentConfig{"east": a}, map[string][]config.Graph{"east": {g}})
	const base = "/agents/east/"
	query := tableBounds + "&source=" + desc.ID + "&p.State.series=db.version"
	page := directoryRequest(h, base+"?"+query).Body.String()
	if calls.Load() != 0 || strings.Contains(page, "table-window") {
		t.Fatal("collapsed table loaded readings")
	}
	for _, want := range []string{`data-panel="State" data-table`, `<summary>Database</summary>`, `Inspect &lt;state&gt;`,
		`class="panel-range"`, `class="table-cutoff"`, `Open table State in a new tab`, `hx-get="/agents/east/panels/State?`} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q on dashboard", want)
		}
	}
	for _, path := range []string{base + "panels/State?" + query, renderedLink(t, page, "chart-open")} {
		resp := directoryRequest(h, path)
		body := resp.Body.String()
		if resp.Code != 200 || resp.Header().Get("Cache-Control") != "no-store" || calls.Swap(0) != 4 {
			t.Fatalf("expected four latest reads for %s, got status %d and headers %v", path, resp.Code, resp.Header())
		}
		if strings.Contains(path, "/panels/") {
			if resp.Header().Get(source.IDHeader) != desc.ID {
				t.Fatal("unbound table fragment")
			}
		} else if !strings.Contains(body, `data-panel="State" data-table`) || !strings.Contains(body, `class="focused-chart"`) {
			t.Error("missing focused table")
		}
		for _, want := range []string{
			`data-from="` + tableFrom + `"`, `data-to="` + tableTo + `"`, `data-updated-at="`,
			`>Metric</th>`, `>Value</th>`, `>Last updated</th>`, `datetime="2025-01-01T00:00:00Z"`,
			`aria-label="View history for &lt;Role&gt; &amp; version"`,
			`title="db.&lt;role&gt;/A"`, `>&lt;Role&gt; &amp; version</span>`, `> &lt;server&gt; &amp; SECRET </td>`,
			`>db.version</span>`, `>db.count</span>`, `>0</td>`, `class="table-empty"`, `class="table-missing"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("missing %s in %s", want, path)
			}
		}
		if strings.Count(body, `aria-haspopup="dialog"`) != 4 || strings.Count(body, `aria-controls="metric-history"`) != 4 {
			t.Error("expected four history triggers pointing to the history drawer")
		}
		last := -1
		for _, id := range []string{"db.%3Crole%3E%2FA", "db.version", "db.count", "db.unknown"} {
			i := strings.Index(body, `data-metric="`+id+`"`)
			if i <= last {
				t.Errorf("lost metric or position: %s", id)
			}
			last = i
		}
		for _, bad := range []string{"<role>", "<Role>", "<server>", "table-unavailable", "chart-tooltip", "compact-toggle", "zoom-reset", "empty-plot", "zoom-data", "class=\"legend"} {
			if strings.Contains(body, bad) {
				t.Errorf("unexpected %q in table", bad)
			}
		}
	}
}

func TestTableDetails(t *testing.T) {
	const description = "Inspect <state>\nRole & version"
	const escaped = "Inspect &lt;state&gt;\nRole &amp; version"
	for _, tc := range []struct {
		name, path, text string
		snapshot, hidden bool
	}{
		{"dashboard with description", "/?", description, false, false},
		{"dashboard awaiting data", "/?", " \t\n", false, true},
		{"standalone with description", "/chart?panel=State&", description, true, false},
		{"standalone cutoff only", "/chart?panel=State&", "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := config.Graph{Name: "State", Table: true, Description: tc.text, Metric: config.MetricList{"role"}}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, tableReading)
			}, []config.Graph{g})
			page := get(t, ts.URL+tc.path+tableBounds)
			_, header, _ := strings.Cut(page, `<h2>State</h2>`)
			header, _, _ = strings.Cut(header, `<div class="panel-controls">`)
			trigger, popup, ok := strings.Cut(header, `class="panel-description-popup"`)
			if !ok || strings.Count(header, `class="panel-description-button"`) != 1 ||
				!strings.Contains(trigger, `aria-label="Details for State"`) || !strings.Contains(trigger, `>i</span>`) ||
				strings.Contains(trigger, "<time") || strings.Contains(header, "<svg") {
				t.Fatalf("expected one information button next to the title, got %s", header)
			}
			if strings.Contains(trigger, `class="panel-description" hidden`) != tc.hidden {
				t.Errorf("details should be hidden only while both the snapshot and description are absent: %s", trigger)
			}
			match := regexp.MustCompile(`aria-controls="([^"]+)"`).FindStringSubmatch(trigger)
			if match == nil || !strings.Contains(popup, `id="`+match[1]+`"`) || strings.Count(page, `id="`+match[1]+`"`) != 1 {
				t.Errorf("expected a single associated details popup: %s", header)
			}
			if tc.snapshot {
				stamp := `<strong>As of</strong> <time datetime="` + tableTo + `" title="` + tableTo + `">` + tableTo + `</time>`
				if !strings.Contains(popup, stamp) || strings.Count(header, "<time") != 1 {
					t.Errorf("expected the exact server-rendered cutoff in the popup: %s", popup)
				}
			} else if strings.Contains(popup, "<time") {
				t.Errorf("no cutoff before the first snapshot: %s", popup)
			}
			if tc.text == description && strings.Index(popup, escaped) <= strings.Index(popup, "As of") {
				t.Errorf("expected escaped multiline text below the cutoff: %s", popup)
			}
		})
	}
}

func TestTableEscapedLineEndings(t *testing.T) {
	s := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"timestamp":"2025-01-01T00:00:00Z","type":"text","value":"build\r\n</td><img src=x>\r&#13;\n"}`)
	}, []config.Graph{{Name: "State", Table: true, Metric: config.MetricList{"version"}}})
	fragment := getBound(t, s.URL+"/panels/State")
	if !strings.Contains(fragment, ">build&#13;\n&lt;/td&gt;&lt;img src=x&gt;&#13;&amp;#13;\n</td>") ||
		strings.Count(fragment, "build") != 1 || strings.Contains(fragment, "<img") {
		t.Fatalf("expected one escaped value with preserved line endings, got %s", fragment)
	}
}

func TestTableMetricIdentity(t *testing.T) {
	// The HTML parser normalizes raw carriage returns and NUL. Keep the
	// query component intact also for spaces, literal plus signs and '%'.
	const id = "db.\r\n\x00 A+%/end"
	s := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/metrics/"+id+"/latest" {
			t.Errorf("metric lookup changed identity: %q", r.URL.Path)
		}
		io.WriteString(w, tableReading)
	}, []config.Graph{{Name: "State", Table: true, Metric: config.MetricList{id}}})
	fragment := getBound(t, s.URL+"/panels/State")
	if !strings.Contains(html.UnescapeString(fragment), `data-metric="db.%0D%0A%00+A%2B%25%2Fend"`) {
		t.Errorf("history trigger lost the metric identity: %q", fragment)
	}
}

func TestTablePartialRollingSnapshot(t *testing.T) {
	desc := fixtureSource(t)
	var mu sync.Mutex
	var cutoffs []string
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		cutoffs = append(cutoffs, r.URL.Query().Get("to"))
		mu.Unlock()
		switch r.URL.Path {
		case "/api/v1/metrics/db.role/latest":
			w.Header().Set(source.IDHeader, desc.ID)
			io.WriteString(w, tableReading)
		case "/api/v1/metrics/db.old/latest":
			http.NotFound(w, r)
		default:
			http.Error(w, "private failure", 503)
		}
	})
	g := config.Graph{Name: "State", Table: true, Metric: config.MetricList{"db.role", "db.old", "db.error"}}
	s, err := NewServer(config.SystemConfig{}, []config.Graph{g}, agent.NewClient(a.Host, a.Port, time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	var ticks atomic.Int64
	s.now = func() time.Time { return time.Date(2026, 10, 12, 1, 0, 0, int(ticks.Add(1)), time.UTC) }
	resp := directoryRequest(s.Handler(), "/panels/State?source="+desc.ID+"&range=1h")
	body := resp.Body.String()
	if resp.Code != 200 || !strings.Contains(body, "SECRET") || strings.Contains(body, "private failure") ||
		strings.Contains(body, "data-updated-at") || strings.Contains(body, "table-missing") ||
		strings.Count(body, "table-unavailable") != 2 || strings.Count(body, `aria-haspopup="dialog"`) != 3 {
		t.Fatalf("lost healthy row, failure, history access or freshness: %s", body)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(cutoffs) != 3 || cutoffs[0] != cutoffs[1] || cutoffs[1] != cutoffs[2] ||
		!strings.Contains(body, `data-to="`+cutoffs[0]+`"`) || !strings.Contains(body, `data-from="2026-10-12T00:00:00.000000001Z"`) {
		t.Errorf("rolling bounds do not match latest requests: %v", cutoffs)
	}
}

func TestTableConflictCancelsPeers(t *testing.T) {
	desc, other := fixtureSource(t), testSource(t, "other", "SECRET")
	ready, canceled := make(chan struct{}), make(chan struct{})
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/metrics/held/latest":
			close(ready)
			<-r.Context().Done()
			close(canceled)
		case "/api/v1/metrics/changed/latest":
			select {
			case <-ready:
			case <-r.Context().Done():
				return
			}
			w.Header().Set(source.IDHeader, other.ID)
			w.WriteHeader(409)
		default:
			w.Header().Set(source.IDHeader, desc.ID)
			io.WriteString(w, tableReading)
		}
	})
	a.Timeout = &config.Duration{Duration: 5 * time.Second}
	var out bytes.Buffer
	d := diagnosticDirectory(t, &out, "info", a, config.Graph{Name: "State", Table: true, Metric: config.MetricList{"held", "changed", "role"}})
	resp := directoryRequest(d.Handler(), "/agents/east/panels/State?source="+desc.ID)
	if resp.Code != 409 || resp.Header().Get(source.IDHeader) != other.ID || resp.Body.Len() != 0 {
		t.Fatalf("conflict returned %d, %v, %s", resp.Code, resp.Header(), resp.Body)
	}
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("source conflict left another read running")
	}
	checkDiagnostics(t, out.String())
}

func TestTableHistoryScope(t *testing.T) {
	desc := fixtureSource(t)
	var calls atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query()
		if r.URL.EscapedPath() != "/api/v1/metrics/db.role%2FA/history" || q.Get("source") != desc.ID ||
			q.Get("from") != tableFrom || q.Get("to") != tableTo || q.Get("cursor") != "opaque-SECRET" || len(q) != 4 {
			t.Errorf("wrong history request: %s", r.URL)
		}
		w.Header().Set(source.IDHeader, desc.ID)
		io.WriteString(w, tablePage)
	})
	g := config.Graph{Name: "State", Table: true, Metric: config.MetricList{"db.role/A"}, MetricLabels: map[string]string{"db.role/A": "Role"}}
	chart := config.Graph{Name: "Plot", Metric: g.Metric}
	h := directoryHandler(t, map[string]config.AgentConfig{"east": a, "west": a}, map[string][]config.Graph{"east": {g, chart}, "west": {chart}})
	const base = "/agents/east/table-history?"
	query := "panel=State&metric=db.role%2FA&source=" + desc.ID + "&" + tableBounds + "&cursor=opaque-SECRET"
	for _, tc := range []struct {
		path   string
		status int
	}{
		{"/agents/west/table-history?" + query, 404},
		{"/agents/other/table-history?" + query, 404},
		{base + strings.Replace(query, "State", "Plot", 1), 404},
		{base + strings.Replace(query, "db.role%2FA", "Role", 1), 404},
		{base + strings.Replace(query, "db.role%2FA", "private", 1), 404},
		{base + strings.Replace(query, desc.ID, "bad", 1), 400},
		{base + strings.Replace(query, "source="+desc.ID+"&", "", 1), 400},
		{base + strings.Replace(query, tableFrom, tableTo, 1), 400},
		{base + strings.Replace(query, tableFrom, "bad", 1), 400},
		{base + strings.Replace(query, tableFrom, "2026-10-12T00:00:00.0000001234Z", 1), 400},
		{base + strings.Replace(query, "opaque-SECRET", "", 1), 400},
		{base + query + "&panel=Plot", 400},
		{base + query + "&metric=%zz", 400},
		{base + query + "&cursor=x", 400},
		{base + query + "&host=private", 400},
	} {
		resp := directoryRequest(h, tc.path)
		if resp.Code != tc.status || resp.Header().Get(source.IDHeader) != "" || strings.Contains(resp.Body.String(), "SECRET") {
			t.Errorf("%s got %d and %s", tc.path, resp.Code, resp.Body)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid requests reached the agent %d times", calls.Load())
	}
	resp := directoryRequest(h, base+query)
	if calls.Load() != 1 || resp.Code != 200 || resp.Header().Get(source.IDHeader) != desc.ID || resp.Header().Get("Cache-Control") != "no-store" ||
		resp.Header().Get("Content-Type") != "application/json" || resp.Body.String() != tablePage {
		t.Fatalf("history got %d, %v, %s", resp.Code, resp.Header(), resp.Body)
	}
	post := httptest.NewRecorder()
	h.ServeHTTP(post, httptest.NewRequest("POST", base+query, nil))
	if post.Code != 405 || calls.Load() != 1 {
		t.Errorf("unexpected POST result: %d", post.Code)
	}
}

func TestTableHistoryFailures(t *testing.T) {
	desc, other := fixtureSource(t), testSource(t, "other", "SECRET")
	for _, tc := range []struct {
		status int
		id     string
		want   int
		proof  string
	}{
		{409, other.ID, 409, other.ID}, {409, desc.ID, 502, ""},
		{404, "", 501, ""}, {422, desc.ID, 422, desc.ID}, {422, "", 502, ""},
		{500, "", 502, ""}, {200, other.ID, 502, ""}, {200, desc.ID, 502, ""},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.id != "" {
					w.Header().Set(source.IDHeader, tc.id)
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, `{"error":"SECRET"}`)
			})
			var out bytes.Buffer
			d := diagnosticDirectory(t, &out, "info", a, config.Graph{Name: "State", Table: true, Metric: config.MetricList{"role"}})
			resp := directoryRequest(d.Handler(), "/agents/east/table-history?panel=State&metric=role&source="+desc.ID+"&"+tableBounds)
			if resp.Code != tc.want || resp.Header().Get(source.IDHeader) != tc.proof || strings.Contains(resp.Body.String(), "SECRET") {
				t.Errorf("history failure = %d %v %s", resp.Code, resp.Header(), resp.Body)
			}
			if tc.want == 409 {
				checkDiagnostics(t, out.String())
			}
		})
	}
}

func TestTableDiagnostics(t *testing.T) {
	desc := fixtureSource(t)
	var failed atomic.Bool
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		if failed.Load() {
			http.Error(w, "http://SECRET", 503)
		} else if strings.HasSuffix(r.URL.Path, "/latest") {
			w.WriteHeader(404)
			io.WriteString(w, `{"error":"no stored value"}`)
		} else {
			io.WriteString(w, tablePage)
		}
	})
	g := config.Graph{Name: "State", Table: true, Metric: config.MetricList{"role"}, MetricLabels: map[string]string{"role": "SECRET"}}
	latest := "/panels/State?source=" + desc.ID + "&token=SECRET"
	history := "/table-history?panel=State&metric=role&source=" + desc.ID + "&" + tableBounds + "&cursor=" + url.QueryEscape("SECRET")
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				var out bytes.Buffer
				log, _ := logging.New(settings.LogConfig{Level: level, Format: format}, "ops", &out)
				s, err := NewServer(config.SystemConfig{}, []config.Graph{g}, agent.NewClient(a.Host, a.Port, time.Second), log)
				if err != nil {
					t.Fatal(err)
				}
				now := time.Unix(1800000000, 0)
				s.now = func() time.Time { return now }
				h := s.Handler()
				var want []string
				const fields = "component=agent agent_id=default graph=State metric=role "
				const failure = "level=ERROR cause=http_status http_status=503 scope=operation "
				const recovery = "level=INFO event=agent_recovered scope=operation "
				read := func(path, operation, result string) {
					directoryRequest(h, path)
					if level == "debug" {
						want = append(want, fields+"operation="+operation+" event=agent_request level=DEBUG duration_ms=0 result="+result)
					}
				}
				failed.Store(true)
				read(latest, "latest", "failure")
				want = append(want, fields+failure+"operation=latest event=agent_request_failed")
				read(latest, "latest", "failure")
				read(history, "history", "failure")
				want = append(want, fields+failure+"operation=history event=agent_request_failed")
				now = now.Add(time.Minute)
				read(latest, "latest", "failure")
				want = append(want, fields+failure+"operation=latest event=agent_failure_repeated repeats=2")
				failed.Store(false)
				read(latest, "latest", "success")
				if level != "error" {
					want = append(want, fields+recovery+"operation=latest failed_attempts=3")
				}
				checkDiagnostics(t, out.String(), want...)
				read(history, "history", "success")
				if level != "error" {
					want = append(want, fields+recovery+"operation=history failed_attempts=1")
				}
				checkDiagnostics(t, out.String(), want...)
			})
		}
	}
}

func TestTableHistoryCancellationAndRedaction(t *testing.T) {
	desc := fixtureSource(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("cursor") {
			cancel()
			<-r.Context().Done()
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		if strings.HasSuffix(r.URL.Path, "/history") {
			io.WriteString(w, tablePage)
		} else {
			io.WriteString(w, tableReading)
		}
	})
	var out bytes.Buffer
	g := config.Graph{Name: "token=SECRET", Table: true, Metric: config.MetricList{"<SECRET>"}, MetricLabels: map[string]string{"<SECRET>": "SECRET"}}
	d := diagnosticDirectory(t, &out, "debug", a, g)
	directoryRequest(d.Handler(), "/agents/east/panels/token=SECRET?source="+desc.ID)
	path := "/agents/east/table-history?panel=" + url.QueryEscape(g.Name) + "&metric=" + url.QueryEscape(g.Metric[0]) + "&source=" + desc.ID + "&" + tableBounds
	d.Handler().ServeHTTP(failedResponse{httptest.NewRecorder()}, httptest.NewRequest("GET", path, nil))
	d.Handler().ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", path+"&cursor=SECRET", nil))
	checkDiagnostics(t, out.String(),
		"event=agent_request component=agent agent_id=east operation=latest result=success",
		"event=agent_request component=agent agent_id=east operation=history result=success",
		"event=response_failed level=ERROR component=http agent_id=east operation=history",
		"event=agent_request component=agent agent_id=east operation=history result=canceled")
}
