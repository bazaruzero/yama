package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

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
