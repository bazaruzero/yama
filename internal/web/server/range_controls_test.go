package server

import (
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestDashboardRangeControls(t *testing.T) {
	ts := newTestServer(t, okAgent, []config.Graph{{Name: "Queries", Metric: config.MetricList{"q"}}})
	for _, tc := range []struct {
		query, global, panel, inherited string
	}{
		{"", "15m", "inherit", "Dashboard · 15m"},
		{"?range=wrong", "15m", "inherit", "Dashboard · 15m"},
		{"?range=3h&p.Queries.range=24h", "3h", "24h", "Dashboard · 3h"},
		{"?from=2026-10-20T10:00:00Z&to=2026-10-21T10:00:00Z", "fixed", "inherit", "Dashboard · Fixed"},
	} {
		page := get(t, ts.URL+"/"+tc.query)
		for _, control := range []struct{ attr, selected string }{
			{`id="dashboard-range"`, tc.global},
			{`class="panel-range"`, tc.panel},
		} {
			_, options, found := strings.Cut(page, control.attr)
			options, _, _ = strings.Cut(options, "</select>")
			if !found || !strings.Contains(options, `value="`+control.selected+`" selected`) {
				t.Errorf("query %q: %s missing selected %s", tc.query, control.attr, control.selected)
			}
			if control.attr == `class="panel-range"` && !strings.Contains(options, ">"+tc.inherited+"</option>") {
				t.Errorf("query %q: panel menu missing %s", tc.query, tc.inherited)
			}
			for _, preset := range []string{"1m", "5m", "15m", "30m", "1h", "3h", "6h", "12h", "24h"} {
				if !strings.Contains(options, `value="`+preset+`"`) || !strings.Contains(options, ">"+preset+"</option>") {
					t.Errorf("%s missing preset %s", control.attr, preset)
				}
			}
		}
	}
}
