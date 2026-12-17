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

func TestDashboardAbsoluteRangeControls(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "Queries", Metric: config.MetricList{"q"}}})
	for _, tc := range []struct{ name, query, initial string }{
		{"rolling", "?range=1h", ""},
		{"invalid fixed falls back", "?from=2026-01-01T09:00:01Z", ""},
		{"fixed canonical bounds", "?from=2026-01-01T12:00:01.123456789%2B03:00&to=2026-01-03T14:00:02%2B03:00",
			`data-from="2026-01-01T09:00:01.123456789Z" data-to="2026-01-03T11:00:02Z"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := get(t, ts.URL+"/"+tc.query)
			dashboardRange := regexp.MustCompile(`(?s)<select\b[^>]*id="dashboard-range"[^>]*>.*?</select>`).FindString(page)
			if !regexp.MustCompile(`>Last 24h</option>\s*<option value="custom">Custom period</option>\s*</select>`).MatchString(dashboardRange) {
				t.Error("dashboard range must end with the enabled Custom period action after Last 24h")
			}
			panelRange := regexp.MustCompile(`(?s)<select\b[^>]*class="panel-range"[^>]*>.*?</select>`).FindString(page)
			if panelRange == "" || strings.Contains(panelRange, `value="custom"`) {
				t.Error("Custom period must be available only in the dashboard range")
			}
			if regexp.MustCompile(`<button\b[^>]*>\s*(Absolute|Custom) period\s*</button>`).MatchString(page) {
				t.Error("dashboard still has a standalone calendar button")
			}
			form := regexp.MustCompile(`(?s)<form\b[^>]*id="absolute-range"[^>]*>.*?</form>`).FindString(page)
			if form == "" {
				t.Fatal("dashboard has no absolute-period form")
			}
			if tc.initial == "" && (strings.Contains(form, "data-from=") || strings.Contains(form, "data-to=")) {
				t.Error("rolling dashboard supplies fixed initial bounds")
			}
			if tc.initial != "" && !strings.Contains(form, tc.initial) {
				t.Errorf("fixed dashboard does not expose canonical initial bounds %s", tc.initial)
			}
			for _, markup := range []string{
				`aria-label="Custom period"`, `id="absolute-timezone"`, `id="absolute-feedback" role="status"`,
				`<label for="absolute-from">Start</label>`, `<label for="absolute-to">End</label>`,
				`<button type="submit" class="load-button"><span>Apply</span>`, `<svg aria-hidden="true"`,
			} {
				if !strings.Contains(form, markup) {
					t.Errorf("absolute-period form missing %s", markup)
				}
			}
			for _, bound := range []string{"absolute-from", "absolute-to"} {
				input := regexp.MustCompile(`<input\b[^>]*id="` + bound + `"[^>]*>`).FindString(form)
				for _, attr := range []string{`type="datetime-local"`, `step="1"`, `aria-describedby="absolute-timezone absolute-feedback"`} {
					if !strings.Contains(input, attr) {
						t.Errorf("%s missing %s", bound, attr)
					}
				}
				if strings.Contains(input, ` name=`) {
					t.Errorf("%s is a successful form field and could submit a local time to the server", bound)
				}
			}
		})
	}
}

func TestAbsoluteDashboardRequestBounds(t *testing.T) {
	received := make(chan url.Values, 1)
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case received <- r.URL.Query():
		default:
			t.Error("received an unexpected additional agent request")
		}
		_, _ = w.Write([]byte("[]"))
	}, []config.Graph{{Name: "Queries", Metric: config.MetricList{"q"}}})
	base := "?from=2026-01-01T09:00:01Z&to=2026-01-03T11:00:02Z"
	for _, tc := range []struct {
		name, params string
		from, to     string
		span         time.Duration
	}{
		{"inherited", "", "2026-01-01T09:00:01Z", "2026-01-03T11:00:02Z", 0},
		{"fixed override", "&p.Queries.from=2026-01-02T12:00:00Z&p.Queries.to=2026-01-02T13:00:00Z", "2026-01-02T12:00:00Z", "2026-01-02T13:00:00Z", 0},
		{"rolling override", "&p.Queries.range=15m", "", "", 15 * time.Minute},
	} {
		for _, path := range []string{"/", "/panels/Queries"} {
			t.Run(tc.name+path, func(t *testing.T) {
				page := getBound(t, ts.URL+path+base+tc.params)
				if path == "/" {
					getPanelBody(t, ts.URL, page, "Queries")
				}
				var query url.Values
				select {
				case query = <-received:
				default:
					t.Fatal("dashboard did not query the agent")
				}
				from, to := query.Get("from"), query.Get("to")
				if tc.span == 0 {
					if from != tc.from || to != tc.to {
						t.Errorf("agent bounds = %s / %s, want %s / %s", from, to, tc.from, tc.to)
					}
					return
				}
				start, startErr := time.Parse(time.RFC3339Nano, from)
				end, endErr := time.Parse(time.RFC3339Nano, to)
				if startErr != nil || endErr != nil || end.Sub(start) != tc.span {
					t.Errorf("agent bounds = %s / %s, want span %s", from, to, tc.span)
				}
			})
		}
	}
}
