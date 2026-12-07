package server

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestPanelRequestBounds(t *testing.T) {
	received := make(chan url.Values, 1)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		received <- r.URL.Query()
		_, _ = w.Write([]byte("[]"))
	}, []config.Graph{{Name: "A.B", Metric: config.MetricList{"m"}}})
	for _, tc := range []struct {
		query string
		span  time.Duration
	}{
		{"", time.Hour},
		{"range=1m", time.Minute},
		{"range=5m", 5 * time.Minute},
		{"range=3h&p.A.B.range=1m", time.Minute},
		{"range=3h", 3 * time.Hour},
		{"range=3h&p.A.B.range=15m", 15 * time.Minute},
		{"range=3h&p.A.B.range=wrong", 3 * time.Hour},
		{"range=3h&p.A.B.from=broken", 3 * time.Hour},
		{"range=12h&range=24h", time.Hour},
		{"range=3h&p.A.B.range=15m&p.A.B.from=x", 3 * time.Hour},
		{"range=24h&p.A.B.from=2026-10-02T00:00:00Z&p.A.B.to=2026-10-01T00:00:00Z", 24 * time.Hour},
	} {
		getBound(t, ts.URL+"/panels/A.B?"+tc.query)
		q := <-received
		from, e1 := time.Parse(time.RFC3339Nano, q.Get("from"))
		to, e2 := time.Parse(time.RFC3339Nano, q.Get("to"))
		if e1 != nil || e2 != nil || to.Sub(from) != tc.span {
			t.Errorf("%s: bounds %v, want span %s", tc.query, q, tc.span)
		}
	}
	q := url.Values{"range": {"3h"}, "p.A.B.from": {"2026-10-01T00:00:00.123456789Z"}, "p.A.B.to": {"2026-10-02T00:00:00.987654321Z"}}
	for _, path := range []string{"/", "/panels/A.B"} {
		getBound(t, ts.URL+path+"?"+q.Encode())
		seen := <-received
		if seen.Get("from") != q.Get("p.A.B.from") || seen.Get("to") != q.Get("p.A.B.to") {
			t.Errorf("%s lost fixed bounds: %v", path, seen)
		}
	}
}
