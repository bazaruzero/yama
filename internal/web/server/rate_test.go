package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestRateGraphHTTPViews(t *testing.T) {
	const from, to = "2026-12-10T12:00:00Z", "2026-12-10T12:00:05Z"
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/metrics/db.commits/data" || r.URL.Query().Get("from") != from || r.URL.Query().Get("to") != to {
			t.Errorf("unexpected retrieval: %s", r.URL)
			http.Error(w, "unexpected retrieval", http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "[{\"timestamp\":%q,\"value\":1000},{\"timestamp\":%q,\"value\":1050}]", from, to)
	}, []config.Graph{
		{Name: "Totals", Metric: config.MetricList{"db.commits"}},
		{Name: "Rates", Metric: config.MetricList{"db.commits"}, Rate: true},
	})
	for _, tc := range []struct {
		name, route string
		dashboard   bool
	}{
		{"dashboard", "/", true},
		{"standalone", "/chart", false},
		{"panel refresh", "/panels/Rates", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"from": {from}, "to": {to}, "panel": {"Rates"}}
			body := getBound(t, ts.URL+tc.route+"?"+query.Encode())
			if tc.dashboard {
				body = getPanelBody(t, ts.URL, body, "Totals") + getPanelBody(t, ts.URL, body, "Rates")
			}
			if !strings.Contains(body, ">current 10.00/s<") {
				t.Error("rate panel did not display a per-second value")
			}
			if strings.Contains(body, ">current 1050<") != tc.dashboard {
				t.Error("totals were absent from the dashboard or leaked into the rate-only view")
			}
			zoomScripts := regexp.MustCompile("<script class=\"zoom-data\" type=\"application/json\">(.*?)</script>").FindAllStringSubmatch(body, -1)
			for _, script := range zoomScripts {
				var coverage struct {
					Rate     bool
					Panel    string
					SourceID string
					Series   []struct {
						Complete bool
						Points   []struct {
							Timestamp string
							Value     float64
						}
					}
				}
				if err := json.Unmarshal([]byte(script[1]), &coverage); err != nil {
					t.Fatal(err)
				}
				if coverage.Panel != "Rates" {
					if coverage.Rate {
						t.Error("totals panel opted into rate zoom")
					}
					continue
				}
				if !coverage.Rate || coverage.SourceID != fixtureSource(t).ID ||
					len(coverage.Series) != 1 || !coverage.Series[0].Complete {
					t.Fatalf("incorrect rate zoom coverage: %+v", coverage)
				}
				points := coverage.Series[0].Points
				if len(points) != 2 || points[0].Timestamp != from || points[0].Value != 1000 ||
					points[1].Timestamp != to || points[1].Value != 1050 {
					t.Errorf("rate coverage must retain original readings: %v", points)
				}
				return
			}
			t.Error("rate panel has no zoom coverage")
		})
	}
}
