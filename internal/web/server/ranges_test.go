package server

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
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
		{"", 15 * time.Minute},
		{"range=wrong", 15 * time.Minute},
		{"range=1m", time.Minute},
		{"range=5m", 5 * time.Minute},
		{"range=3h&p.A.B.range=1m", time.Minute},
		{"range=3h", 3 * time.Hour},
		{"range=3h&p.A.B.range=15m", 15 * time.Minute},
		{"range=3h&p.A.B.range=wrong", 3 * time.Hour},
		{"range=3h&p.A.B.from=broken", 3 * time.Hour},
		{"range=12h&range=24h", 15 * time.Minute},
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
		page := getBound(t, ts.URL+path+"?"+q.Encode())
		if path == "/" {
			getPanelBody(t, ts.URL, page, "A.B")
		}
		seen := <-received
		if seen.Get("from") != q.Get("p.A.B.from") || seen.Get("to") != q.Get("p.A.B.to") {
			t.Errorf("%s lost fixed bounds: %v", path, seen)
		}
	}
}

func TestPanelRefreshKeepsExplicitHour(t *testing.T) {
	received := make(chan url.Values, 1)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		received <- r.URL.Query()
		_, _ = w.Write([]byte("[]"))
	}, []config.Graph{{Name: "A.B", Metric: config.MetricList{"m"}}})
	agentQuery := func(t *testing.T, request string) url.Values {
		t.Helper()
		select {
		case q := <-received:
			return q
		default:
			t.Fatalf("%s did not query the agent", request)
			return nil
		}
	}
	hxGet := regexp.MustCompile(`hx-get="(/panels/A\.B[^"]*)"`)
	for _, tc := range []struct{ name, query string }{
		{"global", "range=1h"},
		{"panel override", "range=30m&p.A.B.range=1h"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := get(t, ts.URL+"/?"+tc.query)
			if len(received) != 0 {
				t.Fatal("dashboard queried the agent before opening")
			}
			matches := hxGet.FindStringSubmatch(page)
			if matches == nil {
				t.Fatal("missing panel refresh URL")
			}
			target, err := url.Parse(html.UnescapeString(matches[1]))
			if err != nil {
				t.Fatal(err)
			}
			if target.Query().Get("range") != "1h" {
				t.Errorf("panel refresh URL %s missing range=1h", target)
			}
			get(t, ts.URL+target.String())
			q := agentQuery(t, "panel refresh")
			from, fromErr := time.Parse(time.RFC3339Nano, q.Get("from"))
			to, toErr := time.Parse(time.RFC3339Nano, q.Get("to"))
			if fromErr != nil || toErr != nil || to.Sub(from) != time.Hour {
				t.Errorf("refresh bounds %v, want a one-hour span", q)
			}
		})
	}
}
