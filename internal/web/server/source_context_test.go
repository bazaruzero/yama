package server

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

func testSource(t *testing.T, host, db string) source.Descriptor {
	t.Helper()
	desc, err := source.New(host, 5432, db)
	if err != nil {
		t.Fatal(err)
	}
	return desc
}

func sourcePoint(w http.ResponseWriter, r *http.Request, id string, value int) {
	w.Header().Set(source.IDHeader, id)
	to, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("to"))
	if err != nil {
		http.Error(w, "missing bounds", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, `[{"timestamp":%q,"value":%d}]`, to.Add(-time.Second).Format(time.RFC3339Nano), value)
}

func TestSourceConflictDuringStandaloneRender(t *testing.T) {
	a := testSource(t, "db-a", "before")
	b := testSource(t, "db-b", "after")
	for _, tc := range []struct {
		name            string
		rediscovery     source.Descriptor
		pin             bool
		secondConflict  bool
		wantID          string
		wantBlocked     bool
		wantSecondBatch bool
	}{
		{name: "A to B", rediscovery: b, wantID: b.ID, wantSecondBatch: true},
		{name: "A to B to A", rediscovery: a, wantID: a.ID, wantSecondBatch: true},
		{name: "pin A with B current", rediscovery: b, pin: true, wantBlocked: true},
		{name: "pin A with A current again", rediscovery: a, pin: true, wantID: a.ID, wantSecondBatch: true},
		{name: "second conflict", rediscovery: b, secondConflict: true, wantSecondBatch: true},
		{name: "failed rediscovery"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var discovered atomic.Int32
			var mu sync.Mutex
			selectors := make(map[int32][]string)
			held := make(chan struct{})
			canceled := make(chan struct{})
			arrived := map[int32]chan struct{}{1: make(chan struct{}), 2: make(chan struct{})}
			ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/source" {
					if discovered.Add(1) == 1 {
						json.NewEncoder(w).Encode(a)
					} else if tc.rediscovery.ID != "" {
						json.NewEncoder(w).Encode(tc.rediscovery)
					} else {
						http.Error(w, "rediscovery failed", http.StatusServiceUnavailable)
					}
					return
				}
				n := discovered.Load()
				id := r.URL.Query().Get("source")
				mu.Lock()
				selectors[n] = append(selectors[n], id)
				if len(selectors[n]) == 3 && arrived[n] != nil {
					close(arrived[n])
				}
				mu.Unlock()
				switch {
				case n == 1 && strings.Contains(r.URL.Path, "/held/"):
					close(held)
					<-r.Context().Done()
					close(canceled)
				case n == 1 && strings.Contains(r.URL.Path, "/changed/"):
					select {
					case <-held:
					case <-r.Context().Done():
						return
					}
					select {
					case <-arrived[n]:
					case <-r.Context().Done():
						return
					}
					w.Header().Set(source.IDHeader, b.ID)
					w.WriteHeader(http.StatusConflict)
				case n <= 1:
					sourcePoint(w, r, a.ID, 8117)
				case tc.secondConflict && strings.Contains(r.URL.Path, "/changed/"):
					select {
					case <-arrived[n]:
					case <-r.Context().Done():
						return
					}
					w.Header().Set(source.IDHeader, a.ID)
					w.WriteHeader(http.StatusConflict)
				default:
					sourcePoint(w, r, tc.rediscovery.ID, 8229)
				}
			}, []config.Graph{
				{Name: "First", Metric: config.MetricList{"held", "changed", "independent"}},
			})
			path := "/chart?panel=First&refresh=off"
			if tc.pin {
				path += "&source=" + a.ID
			}
			page := get(t, ts.URL+path)
			select {
			case <-canceled:
			case <-time.After(time.Second):
				t.Fatal("source conflict did not cancel the overlapping history request")
			}
			if got := discovered.Load(); got != 2 {
				t.Errorf("discovered %d times, want one initial discovery and one retry", got)
			}
			mu.Lock()
			defer mu.Unlock()
			for n, want := range map[int32]string{1: a.ID, 2: tc.rediscovery.ID} {
				count := 3
				if n == 2 && !tc.wantSecondBatch {
					count = 0
				}
				if len(selectors[n]) != count {
					t.Errorf("load %d requested %v, want %d source-bound series", n, selectors[n], count)
				}
				for _, id := range selectors[n] {
					if id != want {
						t.Errorf("load %d used selector %q, want %q", n, id, want)
					}
				}
			}
			if strings.Contains(page, `data-value="8117.00"`) || strings.Contains(page, `"value":8117`) {
				t.Error("an observation from the discarded first load survived")
			}
			if !strings.Contains(page, `data-source-id="`+tc.wantID+`"`) ||
				!strings.Contains(page, fmt.Sprintf(`data-source-blocked="%t"`, tc.wantBlocked)) {
				t.Errorf("wrong render ownership or blocked state for source %q", tc.wantID)
			}
			if tc.wantID == "" {
				assertNoSourceReadings(t, page)
			} else if strings.Count(page, `data-value="8229.00" role="img"`) != 3 {
				t.Error("the replacement page must contain fresh observations for all three series")
			}
		})
	}
}

func TestBoundChartLinkSourceMismatch(t *testing.T) {
	a := testSource(t, "db-a", "first")
	b := testSource(t, "db-b", "second")
	var current atomic.Pointer[source.Descriptor]
	current.Store(&a)
	var discoveries, metrics atomic.Int32
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		desc := *current.Load()
		if r.URL.Path == "/api/v1/source" {
			discoveries.Add(1)
			json.NewEncoder(w).Encode(desc)
			return
		}
		metrics.Add(1)
		if r.URL.Query().Get("source") != desc.ID {
			w.Header().Set(source.IDHeader, desc.ID)
			w.WriteHeader(http.StatusConflict)
			return
		}
		sourcePoint(w, r, desc.ID, 3927)
	}, []config.Graph{{Name: "A", Metric: config.MetricList{"m", "n"}}})

	page := get(t, ts.URL+"/?range=15m&refresh=off&p.A.series=m&p.A.compact=1&source-changed=1")
	if discoveries.Load() != 1 || metrics.Load() != 0 || !strings.Contains(page, `data-follow-source="true"`) ||
		!strings.Contains(page, "Metrics source changed") {
		t.Errorf("initial live load made %d discoveries and %d metric requests or lacked the live flag or notice", discoveries.Load(), metrics.Load())
	}
	link := renderedLink(t, page, "chart-open")
	want := "/chart?p.A.compact=1&p.A.series=m&panel=A&range=15m&refresh=off&source=" + a.ID
	if link != want {
		t.Errorf("native link = %q, want %q", link, want)
	}
	if chart := get(t, ts.URL+link); metrics.Load() != 1 || !strings.Contains(chart, `data-value="3927.00"`) {
		t.Error("native link did not fetch the selected series from its verified source")
	}
	current.Store(&b)
	status, header, body := requestChartView(t, ts.URL+"/panels/A?p.A.series=m&source="+a.ID, true)
	if status != http.StatusConflict || header.Get(source.IDHeader) != b.ID || body != "" {
		t.Error("first panel fetch did not reject a source change after discovery")
	}
	for _, rawSource := range []string{"source=" + a.ID, "source=", "source=" + b.ID + "&%73ource=%ZZ"} {
		query := "panel=A&range=15m&refresh=off&p.A.series=m&p.A.compact=1&notes=%2f&" + rawSource + "&source-changed=1"
		page := get(t, ts.URL+"/chart?"+query)
		if metrics.Load() != 2 {
			t.Error("a blocked document requested metric data")
		}
		assertNoSourceReadings(t, page)
		for _, want := range []string{`data-source-id=""`, `data-source-blocked="true"`, `data-follow-source="false"`, `data-refresh-seconds="0"`} {
			if !strings.Contains(page, want) {
				t.Errorf("blocked view lacks %s", want)
			}
		}
		if strings.Contains(page, "Metrics source changed") {
			t.Error("blocked view shows a successful source transition")
		}
		wantPin := ""
		if rawSource == "source="+a.ID {
			wantPin = a.ID
		}
		assertUnverifiedNativeChart(t, page, wantPin)
		if got := renderedLink(t, page, "use-current-source"); got != "/chart?panel=A&range=15m&refresh=off&p.A.series=m&p.A.compact=1&notes=%2f" {
			t.Errorf("recovery link lost or changed view parameters: %q", got)
		}
	}
}

func TestSourceHeaderRoles(t *testing.T) {
	desc := testSource(t, "[2001:db8::5]", `metrics/<&>`)
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		w.Header().Set(source.IDHeader, desc.ID)
		fmt.Fprint(w, "[]")
	}, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "Unknown"
	}
	port := strconv.Itoa(ts.Listener.Addr().(*net.TCPAddr).Port)
	webEndpoint := html.EscapeString(net.JoinHostPort(host, port))
	contextMarkup := regexp.MustCompile(`(?s)<dl id="connection-details"[^>]*>(.*?)</dl>`)
	roleMarkup := regexp.MustCompile(`(?s)<dt>([^<]+)</dt>\s*<dd[^>]*>(?:<time>)?([^<]*)(?:</time>)?</dd>`)
	roles := []struct{ label, endpointPattern string }{
		{"Agent", `127\.0\.0\.1:[0-9]+`},
		{"Metrics source", regexp.QuoteMeta(`[2001:db8::5]:5432/metrics/&lt;&amp;&gt;`)},
		{"Web UI", regexp.QuoteMeta(webEndpoint)},
		{"Last updated", `—|Awaiting data`},
	}
	for _, path := range []string{"/", "/chart?panel=A&p.A.compact=1"} {
		req, err := http.NewRequest(http.MethodGet, ts.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if req.URL.Path == "/chart" {
			req.Host = "proxy.example.test:443"
			req.Header.Set("X-Forwarded-Port", "443")
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200", path, resp.StatusCode)
		}
		page := string(body)
		for _, want := range []string{`href="/">Agents</a>`, `id="metrics-source"`, `popovertarget="connection-details"`, `aria-label="Connection details"`} {
			if !strings.Contains(page, want) {
				t.Errorf("GET %s: missing %s", path, want)
			}
		}
		rows := roleMarkup.FindAllStringSubmatch(contextMarkup.FindString(page), -1)
		if len(rows) != len(roles) {
			t.Fatalf("GET %s: found %d deployment rows, want %d", path, len(rows), len(roles))
		}
		for i, want := range roles {
			label, endpoint := rows[i][1], rows[i][2]
			if label != want.label || !regexp.MustCompile(`^`+want.endpointPattern+`$`).MatchString(endpoint) {
				t.Errorf("GET %s: row %d = %q %q, want %q matching %s", path, i+1, label, endpoint, want.label, want.endpointPattern)
			}
		}
		if path == "/" {
			page = getPanelBody(t, ts.URL, page, "A")
		}
		if !strings.Contains(page, "No data in the last 15m") {
			t.Errorf("%s lost no-data view", path)
		}
	}
}

func TestSourceFragmentOwnershipAndRecovery(t *testing.T) {
	a := testSource(t, "db-a", "primary")
	b := testSource(t, "db-b", "primary")
	var legacy, badPoints, malformedConflict atomic.Bool
	var current atomic.Pointer[source.Descriptor]
	current.Store(&a)
	legacy.Store(true)
	var metrics, discoveries atomic.Int32
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		desc := *current.Load()
		if r.URL.Path == "/api/v1/source" {
			discoveries.Add(1)
			if legacy.Load() {
				http.NotFound(w, r)
			} else {
				json.NewEncoder(w).Encode(desc)
			}
			return
		}
		metrics.Add(1)
		switch {
		case legacy.Load() || badPoints.Load():
			okAgent(w, r)
		case r.URL.Query().Get("source") != desc.ID:
			w.Header().Set(source.IDHeader, desc.ID)
			if malformedConflict.Load() {
				w.Header().Add(source.IDHeader, desc.ID)
			}
			w.WriteHeader(http.StatusConflict)
		default:
			sourcePoint(w, r, desc.ID, 5501)
		}
	}, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})

	status, header, page := requestChartView(t, ts.URL+"/?source="+a.ID, false)
	assertNoSourceReadings(t, page)
	if status != http.StatusOK || header.Get("Cache-Control") != "no-store" || metrics.Load() != 0 ||
		!strings.Contains(page, `data-source-id=""`) || !strings.Contains(page, `data-source-blocked="false"`) ||
		!strings.Contains(page, `data-follow-source="false"`) || !strings.Contains(page, "Unavailable") {
		t.Errorf("initial legacy page should stay unbound, recoverable, and pinned: status=%d headers=%v metrics=%d", status, header, metrics.Load())
	}
	assertUnverifiedNativeChart(t, page, a.ID)
	chart := get(t, ts.URL+"/chart?panel=A&source="+a.ID)
	assertUnverifiedNativeChart(t, chart, a.ID)
	if !strings.Contains(chart, `hx-get="/chart?panel=A"`) {
		t.Error("unverified standalone chart cannot probe discovery without its navigation pin")
	}
	for _, path := range []string{"/banner", "/panels/A", "/chart?panel=A"} {
		status, header, body := requestChartView(t, ts.URL+path, true)
		if status != http.StatusServiceUnavailable || header.Get(source.IDHeader) != "" {
			t.Errorf("unverified %s returned %d and %v", path, status, header)
		}
		assertNoSourceReadings(t, body)
	}
	legacy.Store(false)
	for _, path := range []string{"/banner", "/panels/A", "/chart?panel=A"} {
		status, header, body := requestChartView(t, ts.URL+path, true)
		if status != http.StatusConflict || header.Get(source.IDHeader) != a.ID || body != "" || metrics.Load() != 0 {
			t.Errorf("unbound %s must ask for a full reload: status=%d headers=%v body size=%d metrics=%d", path, status, header, len(body), metrics.Load())
		}
	}

	for _, path := range []string{"/panels/A?source=", "/chart?panel=A&source=", "/banner?source="} {
		status, header, body := requestChartView(t, ts.URL+path, true)
		if status != http.StatusBadRequest || header.Get(source.IDHeader) != "" {
			t.Errorf("invalid %s returned %d and %v", path, status, header)
		}
		assertNoSourceReadings(t, body)
	}
	agentChecks := discoveries.Load()
	chartRoutes := []string{"/panels/A?source=" + a.ID, "/chart?panel=A&source=" + a.ID}
	for _, path := range chartRoutes {
		status, header, body := requestChartView(t, ts.URL+path, true)
		if status != http.StatusOK || header.Get(source.IDHeader) != a.ID || header.Get("Cache-Control") != "no-store" || !strings.Contains(body, `data-value="5501.00" role="img"`) {
			t.Errorf("bound chart %s returned %d and %v or lacked its verified reading", path, status, header)
		}
	}
	if discoveries.Load() != agentChecks {
		t.Error("bound panel fragments should rely on verified point responses")
	}
	badPoints.Store(true)
	status, header, body := requestChartView(t, ts.URL+chartRoutes[0], true)
	if status != http.StatusOK || header.Get(source.IDHeader) != a.ID || !strings.Contains(body, "Data unavailable") {
		t.Errorf("unverified points must display scoped error markup: status=%d headers=%v", status, header)
	}
	assertNoSourceReadings(t, body)
	badPoints.Store(false)
	status, header, body = requestChartView(t, ts.URL+chartRoutes[0], true)
	if status != http.StatusOK || header.Get(source.IDHeader) != a.ID || !strings.Contains(body, `data-updated-at="`) {
		t.Errorf("same-source panel did not recover in place: %d %v", status, header)
	}
	status, header, body = requestChartView(t, ts.URL+"/banner?source="+a.ID, true)
	if status != http.StatusOK || header.Get(source.IDHeader) != a.ID || strings.TrimSpace(body) != "" {
		t.Errorf("same-source banner did not recover in place: %d %v %q", status, header, body)
	}
	current.Store(&b)
	malformedConflict.Store(true)
	status, header, body = requestChartView(t, ts.URL+chartRoutes[0], true)
	if status != http.StatusOK || header.Get(source.IDHeader) != a.ID || !strings.Contains(body, "Data unavailable") {
		t.Errorf("malformed conflict must be a scoped provenance error: %d %v", status, header)
	}
	assertNoSourceReadings(t, body)
	malformedConflict.Store(false)
	for _, path := range append(chartRoutes, "/banner?source="+a.ID) {
		status, header, body := requestChartView(t, ts.URL+path, true)
		if status != http.StatusConflict || header.Get(source.IDHeader) != b.ID || header.Get("Cache-Control") != "no-store" || body != "" {
			t.Errorf("changed source on %s failed to signal conflict: status=%d headers=%v body size=%d", path, status, header, len(body))
		}
	}
}

func TestSourceRecoveryWithoutPanels(t *testing.T) {
	desc := testSource(t, "db-a", "primary")
	var available atomic.Bool
	ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/source" {
			t.Error("empty dashboard requested metric data")
		}
		if !available.Load() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		json.NewEncoder(w).Encode(desc)
	}, nil)
	page := get(t, ts.URL+"/")
	if !strings.Contains(page, "Unavailable") || !strings.Contains(page, `data-follow-source="true"`) {
		t.Error("empty page hid its unavailable live source")
	}
	available.Store(true)
	status, header, body := requestChartView(t, ts.URL+"/banner", true)
	if status != http.StatusConflict || header.Get(source.IDHeader) != desc.ID || body != "" {
		t.Errorf("empty dashboard did not discover the recovered source: %d %v %q", status, header, body)
	}
}

func renderedLink(t *testing.T, page, class string) string {
	t.Helper()
	match := regexp.MustCompile(`<a class="` + class + `" href="([^"]+)"`).FindStringSubmatch(page)
	if len(match) == 0 {
		t.Fatalf("no %s link in the page", class)
	}
	return html.UnescapeString(match[1])
}

func assertUnverifiedNativeChart(t *testing.T, body, expectedID string) {
	t.Helper()
	link := renderedLink(t, body, "chart-open")
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Query().Has("source") || parsed.Query().Get("source") != expectedID {
		t.Errorf("unverified chart link %q must preserve the explicit pin %q", link, expectedID)
	}
	if opening := regexp.MustCompile(`<a class="chart-open"[^>]*>`).FindString(body); !strings.Contains(opening, " hidden ") {
		t.Error("unverified chart link is actionable")
	}
}

func assertNoSourceReadings(t *testing.T, body string) {
	t.Helper()
	for _, unexpected := range []string{`class="chart"`, `class="zoom-data"`, `data-updated-at=`, `class="legend-current">current `, `class="legend-mean"`} {
		if strings.Contains(body, unexpected) {
			t.Errorf("unverified response contains observations or freshness markup: %q", unexpected)
		}
	}
}
