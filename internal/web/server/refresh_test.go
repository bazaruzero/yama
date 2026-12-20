package server

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestRefreshLoadButton(t *testing.T) {
	h := directoryHandler(t, map[string]config.AgentConfig{"primary": testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	})}, map[string][]config.Graph{"primary": {{Name: "A", Metric: config.MetricList{"m"}}}})
	for _, tc := range []struct{ view, path, id string }{
		{"directory", "/", "refresh"},
		{"dashboard", "/agents/primary/", "refresh-now"},
		{"chart", "/agents/primary/chart?panel=A", "refresh-now"},
	} {
		t.Run(tc.view, func(t *testing.T) {
			page := directoryRequest(h, tc.path).Body.String()
			button := regexp.MustCompile(`(?s)<button [^>]*id="` + tc.id + `"[^>]*>.*?</button>`).FindString(page)
			for _, want := range []string{`aria-label="Refresh"`, `title="Refresh"`, `<svg aria-hidden="true"`} {
				if !strings.Contains(button, want) {
					t.Errorf("Refresh lacks %s", want)
				}
			}
			if strings.Contains(button, ">Refresh<") || strings.Contains(button, "aria-busy") {
				t.Error("Refresh should start as an idle icon")
			}
			if tc.path != "/" && !strings.Contains(page, `<span>Apply</span>`) {
				t.Error("missing custom period Apply label")
			}
		})
	}
}

func TestRefreshPageAndSuccessfulTimestamp(t *testing.T) {
	fail := false
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if fail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("[]"))
	}, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	page := get(t, ts.URL+"/?refresh=off")
	if !strings.Contains(page, `data-refresh-seconds="0"`) {
		t.Error("Off cadence not exposed")
	}
	success := getBound(t, ts.URL+"/panels/A")
	if !strings.Contains(success, `data-updated-at="20`) {
		t.Error("missing successful update")
	}
	fail = true
	failure := getBound(t, ts.URL+"/panels/A")
	if strings.Contains(failure, `data-updated-at="20`) {
		t.Error("failure advances timestamp")
	}
}

func TestRefreshMenu(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Metric: config.MetricList{"q"}}})
	for _, tc := range []struct{ value, label string }{
		{"off", "Off"}, {"5s", "5s"}, {"5m", "5m"}, {"47m", "47m"}, {"24h", "24h"},
	} {
		page := get(t, ts.URL+"/?refresh="+tc.value)
		menu := regexp.MustCompile(`(?s)<select [^>]*id="refresh-cadence"[^>]*>.*?</select>`).FindString(page)
		if !strings.Contains(menu, `value="`+tc.value+`" selected>`+tc.label+`</option>`) ||
			!strings.Contains(menu, `value="custom">Custom</option>`) {
			t.Errorf("expected %s selected and a Custom choice", tc.label)
		}
	}
}

func TestRefreshSelection(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  time.Duration
	}{
		{"", 5 * time.Second}, {"refresh=off", 0},
		{"refresh=10s", 10 * time.Second}, {"refresh=30s", 30 * time.Second},
		{"refresh=15m", 15 * time.Minute}, {"refresh=2h", 2 * time.Hour},
		{"refresh=1s", 5 * time.Second}, {"refresh=0m", 5 * time.Second},
		{"refresh=25h", 5 * time.Second}, {"refresh=1.5m", 5 * time.Second},
		{"refresh=off&refresh=10s", 5 * time.Second},
	} {
		q, _ := url.ParseQuery(tc.query)
		if got := refreshInterval(q, 5*time.Second); got != tc.want {
			t.Errorf("%s: %s want %s", tc.query, got, tc.want)
		}
	}
}
