package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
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

func TestDynamicPanelSourceConflict(t *testing.T) {
	for _, conflictRoute := range []string{dynamicTestRoute, "/api/v1/metrics/named/data"} {
		t.Run(conflictRoute, func(t *testing.T) {
			a := testSource(t, "db-a", "before")
			b := testSource(t, "db-b", "after")
			var discoveries, replacementReads atomic.Int32
			held, canceled := make(chan struct{}), make(chan struct{})
			ts := newRawTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v1/source":
					if discoveries.Add(1) == 1 {
						json.NewEncoder(w).Encode(a)
					} else {
						json.NewEncoder(w).Encode(b)
					}
					return
				case dynamicTestRoute, "/api/v1/metrics/named/data":
				default:
					t.Errorf("unexpected agent path %s", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				if discoveries.Load() == 1 {
					if id := r.URL.Query().Get("source"); id != a.ID {
						t.Errorf("initial read used source %q", id)
					}
					if r.URL.Path == conflictRoute {
						select {
						case <-held:
						case <-r.Context().Done():
							return
						}
						w.Header().Set(source.IDHeader, b.ID)
						w.WriteHeader(http.StatusConflict)
					} else {
						close(held)
						<-r.Context().Done()
						close(canceled)
					}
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
			page := get(t, ts.URL+"/?refresh=off")
			if discoveries.Load() != 2 || replacementReads.Load() != 2 {
				t.Fatalf("got %d discovery calls and %d replacement reads, want 2 of each", discoveries.Load(), replacementReads.Load())
			}
			select {
			case <-canceled:
			case <-time.After(time.Second):
				t.Fatal("the overlapping request for A was not canceled")
			}
			if !strings.Contains(page, "data-source-id=\""+b.ID+"\"") ||
				!strings.Contains(page, "data-series=\"replacement\"") || !strings.Contains(page, "data-value=\"7282.00\"") ||
				strings.Contains(page, a.ID) {
				t.Error("the page did not replace the entire batch with B's readings")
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

func TestDynamicPanelErrors(t *testing.T) {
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
			page := get(t, ts.URL+"/?refresh=off")
			if !strings.Contains(page, tc.want) || !strings.Contains(page, "data-value=\"7282.00\"") || strings.Contains(page, "banner-down") {
				t.Error("the dynamic state did not stay local alongside verified ordinary data")
			}
			status, headers, body := requestChartView(t, ts.URL+"/panels/Waits?source="+desc.ID, true)
			if status != 200 || headers.Get(source.IDHeader) != desc.ID || !strings.Contains(body, tc.want) ||
				strings.Contains(body, "dynamic-zoom-data") || (tc.want == "Data unavailable" && strings.Contains(body, "Select a shorter range")) {
				t.Errorf("missing scoped error fragment: %d, %s", status, body)
			}
			assertNoSourceReadings(t, body)
			if banner := get(t, ts.URL+"/banner?source="+desc.ID); strings.TrimSpace(banner) != "" {
				t.Errorf("dynamic refusal marked the verified backend down: %s", banner)
			}
			if reads.Load() != 2 {
				t.Errorf("got %d history requests for two renders", reads.Load())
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
			if got := strings.Contains(page, "class=\"dynamic-show-all\""); got != tc.showAll {
				t.Errorf("Show all action present = %t, want %t", got, tc.showAll)
			}
			if got := strings.Contains(page, "data-series=\"a,b./+\" aria-pressed=\"true\""); got != (tc.projected == "") {
				t.Error("category visibility differs from the validated native filter")
			}
			if tc.showAll && !strings.Contains(page, "No selected categories") {
				t.Error("missing empty-selection state")
			}
			coverage := regexp.MustCompile("<div data-updated-at=\"[^\"]+\"><script class=\"dynamic-zoom-data\" type=\"application/json\">([^<]+)</script>").FindStringSubmatch(page)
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
