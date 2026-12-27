package server

import (
	"encoding/json"
	"html"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

func testEndpoint(t *testing.T, handler http.HandlerFunc) config.AgentConfig {
	t.Helper()
	upstream := httptest.NewServer(handler)
	t.Cleanup(upstream.Close)
	addr := upstream.Listener.Addr().(*net.TCPAddr)
	return config.AgentConfig{Host: addr.IP.String(), Port: addr.Port, Group: "Default", Timeout: &config.Duration{Duration: time.Second}}
}

func directoryHandler(t *testing.T, agents map[string]config.AgentConfig, graphs map[string][]config.Graph) http.Handler {
	t.Helper()
	sets := make(map[string]config.GraphsConfig, len(graphs))
	for id, panels := range graphs {
		sets[id] = config.GraphsConfig{Graphs: panels}
	}
	srv, err := NewDirectory(config.SystemConfig{Agents: agents}, sets, nil)
	if err != nil {
		t.Fatal(err)
	}
	return srv.Handler()
}

func directoryRequest(handler http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestDirectoryRoutesIdenticalSourcesByAgent(t *testing.T) {
	desc := fixtureSource(t)
	endpoint := func(value int) config.AgentConfig {
		return testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v1/source" {
				json.NewEncoder(w).Encode(desc)
				return
			}
			if r.URL.Query().Get("source") != desc.ID {
				t.Errorf("wrong pin: %s", r.URL)
				w.WriteHeader(400)
				return
			}
			if strings.Contains(r.URL.Path, "/broken/") {
				w.WriteHeader(503)
				return
			}
			sourcePoint(w, r, desc.ID, value)
		})
	}
	shared := config.Graph{Name: "Rate/A + B", Metric: config.MetricList{"rate"}}
	h := directoryHandler(t, map[string]config.AgentConfig{"East.2": endpoint(8117), "west": endpoint(9321)}, map[string][]config.Graph{
		"East.2": {shared, {Name: "..", Metric: config.MetricList{"broken"}}},
		"west":   {shared, {Name: "West only", Metric: config.MetricList{"other"}}},
	})
	for _, tc := range []struct{ id, value, other string }{{"East.2", "8117.00", "West only"}, {"west", "9321.00", ".."}} {
		t.Run(tc.id, func(t *testing.T) {
			base := "/agents/" + tc.id + "/"
			page := directoryRequest(h, base+"?host=wrong&agent=other").Body.String()
			for _, want := range []string{`<h1><a href="/">`, `>` + tc.id + `<`, `hx-get="` + base + "banner?source=" + desc.ID, `hx-get="` + base + "panels/Rate%2FA%20+%20B?source=" + desc.ID} {
				if !strings.Contains(html.UnescapeString(page), want) {
					t.Errorf("missing %s", want)
				}
			}
			if strings.Contains(page, `data-panel="`+tc.other+`"`) {
				t.Error("wrong graph set")
			}
			if tc.id == "East.2" && !strings.Contains(html.UnescapeString(page), `hx-get="`+base+"chart?panel=..&source="+desc.ID) {
				t.Error("missing dot-segment fallback")
			}
			link := renderedLink(t, page, "chart-open")
			if link != base+"chart?panel=Rate%2FA+%2B+B&source="+desc.ID {
				t.Fatalf("chart link %s", link)
			}
			for _, path := range []string{link, base + "panels/Rate%2FA%20+%20B?source=" + desc.ID} {
				result := directoryRequest(h, path)
				if result.Code != 200 || !strings.Contains(result.Body.String(), `data-value="`+tc.value+`"`) {
					t.Errorf("%s didn't show %s", path, tc.value)
				}
			}
		})
	}
	req := httptest.NewRequest("GET", "/agents/East.2/chart?panel=..&source="+desc.ID, nil)
	req.Header.Set("HX-Request", "true")
	fragment := httptest.NewRecorder()
	h.ServeHTTP(fragment, req)
	if fragment.Header().Get(source.IDHeader) != desc.ID || !strings.Contains(fragment.Body.String(), "Data unavailable") {
		t.Error("dot panel fragment did not display its own error")
	}
	for _, id := range []string{"East.2", "west"} {
		r := directoryRequest(h, "/agents/"+id+"/banner?source="+desc.ID)
		if r.Header().Get(source.IDHeader) != desc.ID || strings.Contains(r.Body.String(), "banner-down") != (id == "East.2") {
			t.Errorf("incorrect connectivity for %s", id)
		}
	}
}

func TestDirectoryLegacyBookmarks(t *testing.T) {
	var calls atomic.Int32
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(503) })
	single := directoryHandler(t, map[string]config.AgentConfig{"default": a}, nil)
	multi := directoryHandler(t, map[string]config.AgentConfig{"a": a, "b": a}, nil)
	for _, h := range []http.Handler{single, multi} {
		page := directoryRequest(h, "/")
		if page.Code != 200 || !strings.Contains(page.Body.String(), `href="/agents/`) {
			t.Error("missing directory links")
		}
		for _, path := range []string{"/agents/missing/", "/agents/MISSING/chart?panel=Foo", "/agents/missing/banner", "/agents/missing/panels/X", "/agents/missing/status", "/agents/a/other"} {
			if got := directoryRequest(h, path).Code; got != 404 {
				t.Errorf("%s = %d, want 404", path, got)
			}
		}
	}
	for _, path := range []string{"/banner", "/panels/P"} {
		if got := directoryRequest(multi, path).Code; got != 404 {
			t.Errorf("ambiguous fragment %s = %d", path, got)
		}
	}
	query := `?panel=A%2fB+%26&p.A.series=b&p.A.series=a&notes=%2f(abc)&raw="><script>&source=` + fixtureSource(t).ID
	for _, path := range []string{"/" + query, "/chart" + query, "/chart"} {
		r := directoryRequest(single, path)
		if r.Code != http.StatusFound || r.Header().Get("Location") != "/agents/default"+path {
			t.Errorf("%s = %d %s", path, r.Code, r.Header().Get("Location"))
		}
		selection := directoryRequest(multi, path)
		if strings.Contains(selection.Body.String(), `raw="><script>`) {
			t.Error("bookmark escaped its link attribute")
		}
		for _, id := range []string{"a", "b"} {
			if !strings.Contains(html.UnescapeString(selection.Body.String()), `href="/agents/`+id+path+`"`) {
				t.Errorf("lost bookmark for %s on %s", id, path)
			}
		}
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("made %d unexpected upstream requests", n)
	}
}

func TestDirectorySourceTransitionKeepsAgent(t *testing.T) {
	current := testSource(t, "other", "new")
	a := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(current) })
	h := directoryHandler(t, map[string]config.AgentConfig{"replica": a}, map[string][]config.Graph{"replica": {{Name: "A/B", Metric: config.MetricList{"value"}}}})
	pin := "&source=" + fixtureSource(t).ID
	for _, path := range []string{"/agents/replica/?a=%2f(abc)&a=x", "/agents/replica/chart?panel=A%2fB&a=%2f&a=x"} {
		page := directoryRequest(h, path+pin+"&source-changed=1")
		if got := renderedLink(t, page.Body.String(), "use-current-source"); got != path {
			t.Errorf("recovery = %q, want %q", got, path)
		}
	}
	banner := directoryRequest(h, "/agents/replica/banner?range=5m"+pin)
	if banner.Code != 409 || banner.Header().Get(source.IDHeader) != current.ID {
		t.Error("missing source transition")
	}
}
