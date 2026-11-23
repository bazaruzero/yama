package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

// Drive the real frontend and its HTTP agent client. The fake agent returns
// only observations inside the requested window, including both endpoints.
func TestZoomRefetchesDetailAndRefitsAxis(t *testing.T) {
	start := time.Date(2026, 10, 1, 0, 0, 0, 123456789, time.UTC)
	end := start.Add(24 * time.Hour)
	zoomStart := start.Add(10 * time.Hour)
	zoomEnd := zoomStart.Add(299 * time.Second)
	type observation struct {
		Timestamp time.Time `json:"timestamp"`
		Value     int       `json:"value"`
	}
	samples := make([]observation, 86400)
	for i := range samples {
		samples[i] = observation{start.Add(time.Duration(i) * time.Second), 10 + i%3}
	}
	samples[0].Value = 10000
	requests := make(chan url.Values, 1)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		requests <- query
		from, _ := time.Parse(time.RFC3339Nano, query.Get("from"))
		to, _ := time.Parse(time.RFC3339Nano, query.Get("to"))
		first, last := 0, len(samples)
		for first < last && samples[first].Timestamp.Before(from) {
			first++
		}
		for last > first && samples[last-1].Timestamp.After(to) {
			last--
		}
		if err := json.NewEncoder(w).Encode(samples[first:last]); err != nil {
			t.Error(err)
		}
	}, []config.Graph{{Name: "A", Metric: config.MetricList{"m"}}})
	query := url.Values{"from": {start.Format(time.RFC3339Nano)}, "to": {end.Format(time.RFC3339Nano)}, "refresh": {"off"}}
	panel := func(from, to time.Time) string {
		t.Helper()
		body := get(t, ts.URL+"/panels/A?"+query.Encode())
		seen := <-requests
		if seen.Get("from") != from.Format(time.RFC3339Nano) || seen.Get("to") != to.Format(time.RFC3339Nano) {
			t.Fatalf("agent received incorrect window %v", seen)
		}
		return body
	}
	wide := panel(start, end)
	if n := strings.Count(wide, `class="hit"`); n == 0 || n > 1000 || !strings.Contains(wide, ">10000</text>") {
		t.Fatalf("parent did not decimate day and include spike: %d points", n)
	}
	query.Set("p.A.from", zoomStart.Format(time.RFC3339Nano))
	query.Set("p.A.to", zoomEnd.Format(time.RFC3339Nano))
	for range 2 {
		detail := panel(zoomStart, zoomEnd)
		if n := strings.Count(detail, `class="hit"`); n != 300 {
			t.Fatalf("zoom showed %d samples, want 300", n)
		}
		for _, want := range []string{">min 10<", ">max 12<", ">current 12<", ">12</text>", `data-time="2026-10-01T10:00:01.123456789Z"`} {
			if !strings.Contains(detail, want) {
				t.Errorf("missing %q", want)
			}
		}
		if strings.Contains(detail, ">10000</text>") || strings.Contains(detail, `data-time-format="date-time"`) {
			t.Error("zoom retained day axis")
		}
	}
}

func TestZoomResetForExplicitPanelBounds(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "A", Metric: config.MetricList{"a"}}, {Name: "B", Metric: config.MetricList{"b"}}})
	from, to := "2026-10-01T00:00:00Z", "2026-10-01T00:05:00Z"
	for _, tc := range []struct {
		name, query string
		visible     bool
	}{
		{"local fixed", "range=24h&p.B.range=3h&p.A.from=" + from + "&p.A.to=" + to, true},
		{"global fixed", "from=" + from + "&to=" + to, false},
		{"invalid override", "range=24h&p.A.from=" + to + "&p.A.to=" + from, false},
		{"local preset", "p.A.range=5m", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := get(t, ts.URL+"/?"+tc.query)
			buttons := regexp.MustCompile(`<button[^>]*class="zoom-reset"[^>]*>`).FindAllString(page, -1)
			if len(buttons) != 2 {
				t.Fatalf("Reset controls=%d, want two", len(buttons))
			}
			if strings.Contains(buttons[0], " hidden") == tc.visible || !strings.Contains(buttons[1], " hidden") {
				t.Error("incorrect scoped Reset visibility")
			}
			if tc.visible && (!strings.Contains(page, `value="24h" selected`) || !strings.Contains(page, `value="3h" selected`)) {
				t.Error("zoom disturbed dashboard or sibling range")
			}
		})
	}
}
