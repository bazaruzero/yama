package server

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestCompactAxisHTTPView(t *testing.T) {
	const name = "DB 查询/path\rName"
	key := url.QueryEscape("p." + name + ".compact")
	for _, tc := range []struct {
		name, query string
		values      []string
		active      bool
	}{
		{name: "missing"},
		{name: "one exact value", query: "&" + key + "=1", values: []string{"1"}, active: true},
		{name: "encoded value", query: "&" + key + "=%31", values: []string{"1"}, active: true},
		{name: "invalid value", query: "&" + key + "=true", values: []string{"true"}},
		{name: "empty value", query: "&" + key, values: []string{""}},
		{name: "repeated value", query: "&" + key + "=1&" + key + "=1", values: []string{"1", "1"}},
		{name: "malformed value", query: "&" + key + "=%ZZ&" + key + "=1;ignored"},
		{name: "one valid field after dropping malformed pairs", query: "&" + key + "=%ZZ&" + key + "=1", values: []string{"1"}, active: true},
		{name: "valid plus invalid UTF-8", query: "&" + key + "=1&" + key + "=%FF", values: []string{"1", "\xff"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := "p." + name + "."
			shared := url.Values{
				"from": {chartTestFrom}, "to": {chartTestTo}, "refresh": {"off"},
				prefix + "series": {"reads"}, "p.Other.compact": {"1"}, "note": {"ignored"},
			}
			type request struct{ path, from, to string }
			requests := make(chan request, 12)
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				requests <- request{r.URL.Path, q.Get("from"), q.Get("to")}
				fmt.Fprintf(w, `[{"timestamp":%q,"value":12000},{"timestamp":%q,"value":18000}]`, chartTestFrom, chartTestTo)
			}, []config.Graph{{Name: name, Metric: config.MetricList{"reads", "writes"}}, {Name: "Other", Metric: config.MetricList{"other"}}})

			read := request{"/api/v1/metrics/reads/data", chartTestFrom, chartTestTo}
			other := request{"/api/v1/metrics/other/data", chartTestFrom, chartTestTo}
			assertRequests := func(want ...request) {
				t.Helper()
				got := make(map[request]int)
				for len(requests) > 0 {
					got[<-requests]++
				}
				expected := make(map[request]int)
				for _, req := range want {
					expected[req]++
				}
				if !reflect.DeepEqual(got, expected) {
					t.Errorf("metric requests = %v, want %v", got, expected)
				}
			}
			assertMode := func(body string, fullPage bool) {
				t.Helper()
				want := strconv.FormatBool(tc.active)
				if !strings.Contains(body, `data-compact="`+want+`"`) {
					t.Errorf("SVG does not show compact=%s", want)
				}
				control := regexp.MustCompile(`<button[^>]*class="compact-toggle"[^>]*>`).FindString(body)
				if fullPage && !strings.Contains(control, `aria-pressed="`+want+`"`) {
					t.Errorf("persistent control = %q, want pressed=%s", control, want)
				}
				if !fullPage && control != "" {
					t.Error("fragment contains the persistent compact control")
				}
				if got := strings.Contains(body, `>12K</tspan>`); got != tc.active {
					t.Errorf("abbreviated caption present = %t, want %t", got, tc.active)
				}
			}

			query := "?" + shared.Encode() + tc.query
			page := get(t, ts.URL+"/"+query)
			assertRequests()
			firstPanel, _, _ := strings.Cut(page, `<section class="panel" data-panel="Other">`)
			control := regexp.MustCompile(`<button[^>]*class="compact-toggle"[^>]*>`).FindString(firstPanel)
			for _, attr := range []string{`aria-pressed="` + strconv.FormatBool(tc.active) + `"`, `aria-label="Compact Y-axis labels for ` + name + `"`, `title="Compact Y-axis labels"`} {
				if !strings.Contains(control, attr) {
					t.Errorf("compact button before expansion missing %q in %q", attr, control)
				}
			}
			getPanelBody(t, ts.URL, page, "Other")
			assertRequests(other)
			link := regexp.MustCompile(`<a class="chart-open" href="([^"]+)"`).FindStringSubmatch(firstPanel)
			if len(link) < 2 {
				t.Fatal("selected panel has no native link")
			}
			focusedURL := html.UnescapeString(link[1])
			u, err := url.Parse(focusedURL)
			if err != nil {
				t.Fatal(err)
			}
			wantLink := url.Values{"panel": {name}, "from": {chartTestFrom}, "to": {chartTestTo}, "refresh": {"off"}, prefix + "series": {"reads"}}
			wantLink.Set("source", fixtureSource(t).ID)
			if tc.values != nil {
				wantLink[prefix+"compact"] = tc.values
			}
			if u.Path != "/chart" || !reflect.DeepEqual(u.Query(), wantLink) {
				t.Errorf("native link = %s, want /chart?%s", focusedURL, wantLink.Encode())
			}
			assertMode(get(t, ts.URL+focusedURL), true)
			assertRequests(read)
			status, _, fragment := requestChartView(t, ts.URL+focusedURL, true)
			if status != http.StatusOK {
				t.Fatalf("focused fragment status = %d", status)
			}
			assertMode(fragment, false)
			assertRequests(read)
			assertMode(getBound(t, ts.URL+"/panels/"+url.PathEscape(name)+query), false)
			assertRequests(read)
		})
	}
}
