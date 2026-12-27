package server

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	chartTestFrom = "2026-01-01T00:15:00.123456789Z"
	chartTestTo   = "2026-01-01T00:20:00.987654321Z"
)

func TestChartView(t *testing.T) {
	graphs := []config.Graph{
		{Name: "Queries", Metric: config.MetricList{"writes", "reads"}},
		{Name: "Transactions", Metric: config.MetricList{"commits"}},
	}
	fixed := "&p.Queries.from=" + chartTestFrom + "&p.Queries.to=" + chartTestTo
	for _, tc := range []struct {
		name, query       string
		hx                bool
		status, agentCode int
		duration          time.Duration
		fixed, empty      bool
	}{
		{name: "rolling override", query: "&p.Queries.range=15m", duration: 15 * time.Minute},
		{name: "rolling inheritance", duration: 3 * time.Hour},
		{name: "malformed range pairs retain inheritance", query: "&range=5m;invalid&range=%ZZ", duration: 3 * time.Hour},
		{name: "invalid override inherits", query: "&p.Queries.range=unknown", duration: 3 * time.Hour},
		{name: "fixed page", query: fixed, fixed: true},
		{name: "rolling fragment", query: "&p.Queries.range=15m", hx: true, duration: 15 * time.Minute},
		{name: "inherited fragment", hx: true, duration: 3 * time.Hour},
		{name: "fixed fragment", query: fixed, hx: true, fixed: true},
		{name: "no data", empty: true, duration: 3 * time.Hour},
		{name: "no data fragment", empty: true, hx: true, duration: 3 * time.Hour},
		{name: "backend down", agentCode: http.StatusServiceUnavailable, duration: 3 * time.Hour},
		{name: "backend down fragment", agentCode: http.StatusServiceUnavailable, hx: true, duration: 3 * time.Hour},
		{name: "missing", status: http.StatusBadRequest},
		{name: "empty", query: "panel=", status: http.StatusBadRequest},
		{name: "duplicate", query: "panel=Queries&panel=Queries", hx: true, status: http.StatusBadRequest},
		{name: "duplicate with malformed value", query: "panel=Queries&panel=%ZZ", status: http.StatusBadRequest},
		{name: "escaped duplicate with malformed value", query: "panel=Queries&%70anel=%ZZ", hx: true, status: http.StatusBadRequest},
		{name: "malformed identifier", query: "panel=%ZZ", status: http.StatusBadRequest},
		{name: "unknown", query: "panel=Unknown", status: http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type agentRequest struct{ path, from, to string }
			requests := make(chan agentRequest, 3)
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				requests <- agentRequest{r.URL.Path, q.Get("from"), q.Get("to")}
				switch {
				case tc.agentCode != 0:
					w.WriteHeader(tc.agentCode)
				case tc.empty:
					fmt.Fprint(w, "[]")
				default:
					to, err := time.Parse(time.RFC3339Nano, q.Get("to"))
					if err != nil {
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					fmt.Fprintf(w, `[{"timestamp":%q,"value":3}]`, to.Add(-time.Minute).Format(time.RFC3339Nano))
				}
			}, graphs)

			query, status := tc.query, tc.status
			if status == 0 {
				query = "panel=Queries&range=3h&p.Queries.series=reads" + query
				if tc.hx {
					query += "&source=" + fixtureSource(t).ID
				}
				status = http.StatusOK
			}
			gotStatus, header, body := requestChartView(t, ts.URL+"/chart?"+query, tc.hx)
			if gotStatus != status {
				t.Errorf("status = %d, want %d", gotStatus, status)
			}
			if status != http.StatusOK {
				if len(requests) != 0 || strings.Contains(body, `class="panel"`) {
					t.Errorf("invalid identifier loaded dashboard data: %d requests, panel body present: %t",
						len(requests), strings.Contains(body, `class="panel"`))
				}
				return
			}
			if header.Get("Vary") != "HX-Request" {
				t.Errorf("Vary = %q, want HX-Request", header.Get("Vary"))
			}
			if len(requests) != 1 {
				t.Fatalf("agent received %d metric requests, want one", len(requests))
			}
			req := <-requests
			if req.path != "/api/v1/metrics/reads/data" {
				t.Errorf("metric request path = %q, want reads", req.path)
			}
			if tc.fixed {
				if req.from != chartTestFrom || req.to != chartTestTo {
					t.Errorf("fixed metric bounds = %s to %s", req.from, req.to)
				}
			} else {
				from, errFrom := time.Parse(time.RFC3339Nano, req.from)
				to, errTo := time.Parse(time.RFC3339Nano, req.to)
				if errFrom != nil || errTo != nil || to.Sub(from) != tc.duration || time.Since(to).Abs() > 5*time.Second {
					t.Errorf("rolling metric bounds = %s to %s, want the last %s", req.from, req.to, tc.duration)
				}
			}
			if tc.hx {
				if strings.Contains(body, "<!doctype html>") || strings.Contains(body, "<h2>") {
					t.Error("HTMX request returned a full page")
				}
			} else if !strings.Contains(body, "<!doctype html>") ||
				!strings.Contains(body, "<title>Queries") || !strings.Contains(body, "<h2>Queries</h2>") ||
				strings.Count(body, `class="panel"`) != 1 || strings.Contains(body, "<h2>Transactions</h2>") {
				t.Error("expected a full page for Queries only")
			}
			switch {
			case tc.empty:
				assertEmptyFrame(t, body, req.from, req.to)
				if !strings.Contains(body, `class="state nodata"`) {
					t.Error("missing no-data state")
				}
			case tc.agentCode != 0:
				assertEmptyFrame(t, body, req.from, req.to)
				assertNoSourceReadings(t, body)
				if !strings.Contains(body, `class="state error"`) || (!tc.hx && !strings.Contains(body, `class="banner-down"`)) {
					t.Error("missing backend error state")
				}
			default:
				if !strings.Contains(body, "<svg") || !strings.Contains(body, `data-series="reads" data-series-index="1" style="--series-color:#3f72af"`) {
					t.Error("missing chart or the selected series' original palette color")
				}
			}
		})
	}
}

func TestChartViewURL(t *testing.T) {
	for _, name := range []string{"Database activity", "db/queries?x", "..", "查询"} {
		t.Run(name, func(t *testing.T) {
			const offset = "2026-01-01T03:15:00.123456789+03:00"
			prefix := "p." + name + "."
			q := url.Values{
				"panel": {"unrelated", "extra"}, "range": {"3h", "15m"},
				"from": {offset}, "to": {chartTestTo}, "refresh": {"off"},
				prefix + "range": {"5m"}, prefix + "from": {offset}, prefix + "to": {chartTestTo},
				prefix + "series": {"reads", "writes"}, prefix + "zoomBack": {"5m"},
				"p.Other.from": {chartTestFrom}, "p.Other.series": {"commits"}, "note": {"ignored"},
			}
			want := url.Values{
				"panel": {name}, "range": {"3h", "15m"}, "from": {offset}, "to": {chartTestTo}, "refresh": {"off"},
				prefix + "range": {"5m"}, prefix + "from": {offset}, prefix + "to": {chartTestTo},
				prefix + "series": {"reads", "writes"}, prefix + "zoomBack": {"5m"},
			}
			original := q.Encode()
			if got := chartViewURL(name, q, "", nil); got != "/chart?"+want.Encode() {
				t.Errorf("chartViewURL = %q, want /chart?%s", got, want.Encode())
			}
			if q.Encode() != original {
				t.Errorf("chartViewURL mutated the input: %v", q)
			}
			ts := newTestServer(t, okAgent, []config.Graph{{Name: name, Metric: config.MetricList{"reads", "writes"}}})
			page := get(t, ts.URL+"/?"+q.Encode())
			want.Set("source", fixtureSource(t).ID)
			link := regexp.MustCompile(`<a class="chart-open" href="([^"]+)"[^>]*>`).FindStringSubmatch(page)
			if len(link) == 0 {
				t.Fatal("dashboard did not render the native chart link")
			}
			if !strings.Contains(link[0], `target="_blank"`) || !strings.Contains(link[0], `rel="noopener"`) ||
				!strings.Contains(html.UnescapeString(link[0]), "Open chart "+name+" in a new tab") {
				t.Errorf("link is missing native new-tab attributes: %s", link[0])
			}
			linkURL := html.UnescapeString(link[1])
			u, err := url.Parse(linkURL)
			if err != nil || u.Path != "/chart" || !reflect.DeepEqual(u.Query(), want) {
				t.Fatalf("native link = %q, want /chart?%s", linkURL, want.Encode())
			}
			focused := get(t, ts.URL+linkURL)
			if !strings.Contains(focused, `<h2>`+html.EscapeString(name)+`</h2>`) ||
				!strings.Contains(focused, `hx-get="`+link[1]+`"`) {
				t.Fatal("focused page did not preserve identity and query-addressed refresh")
			}
			status, _, fragment := requestChartView(t, ts.URL+linkURL, true)
			if status != http.StatusOK || !strings.Contains(fragment, "<svg") || strings.Contains(fragment, "<!doctype html>") {
				t.Errorf("encoded panel refresh returned status %d without a chart fragment", status)
			}
		})
	}
}

func TestFocusedChartDashboardLink(t *testing.T) {
	desc := fixtureSource(t)
	stale := testSource(t, "old-db", "archive")
	agent := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/source" {
			json.NewEncoder(w).Encode(desc)
			return
		}
		sourcePoint(w, r, desc.ID, 1)
	})
	const name = "Reads / +? 東京"
	const prefix = "p." + name + "."
	h := directoryHandler(t, map[string]config.AgentConfig{"east.2": agent}, map[string][]config.Graph{
		"east.2": {{Name: name, Metric: config.MetricList{"reads", "writes"}}},
	})
	for _, tc := range []struct {
		mode, pin, expected string
		hidden              bool
	}{
		{"follow", "", desc.ID, false},
		{"pinned", desc.ID, desc.ID, false},
		{"blocked", stale.ID, stale.ID, true},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			query := url.Values{
				"panel": {name}, "range": {"3h"}, "refresh": {"47m"},
				prefix + "from": {chartTestFrom}, prefix + "to": {chartTestTo},
				prefix + "series": {"reads"}, prefix + "compact": {"1"}, prefix + "zoomBack": {"range=15m"},
				"p.Other.range": {"1h"}, "note": {"ignored"}, "zoom.from": {zoomFrom}, "zoom.to": {zoomTo},
			}
			if tc.pin != "" {
				query.Set("source", tc.pin)
			}
			page := directoryRequest(h, "/agents/east.2/chart?"+query.Encode()).Body.String()
			tag := regexp.MustCompile(`<a id="dashboard-link" href="([^"]+)"[^>]*>Dashboard</a>`).FindStringSubmatch(page)
			if tag == nil || strings.Contains(tag[0], " hidden") != tc.hidden {
				t.Fatalf("missing Dashboard link or wrong source availability for %s", tc.mode)
			}
			want := url.Values{
				"range": {"3h"}, "refresh": {"47m"}, "source": {tc.expected},
				prefix + "from": {chartTestFrom}, prefix + "to": {chartTestTo},
				prefix + "series": {"reads"}, prefix + "compact": {"1"}, prefix + "zoomBack": {"range=15m"},
			}
			if got := html.UnescapeString(tag[1]); got != "/agents/east.2/?"+want.Encode() {
				t.Errorf("Dashboard link = %q, want selected state %s", got, want.Encode())
			}
		})
	}
}

func requestChartView(t *testing.T, address string, hx bool) (int, http.Header, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hx {
		req.Header.Set("HX-Request", "true")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, resp.Header, string(body)
}
