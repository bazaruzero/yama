package server

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/config"
)

func TestDerivedGaugeLeadIn(t *testing.T) {
	const before = "2025-12-31T21:55:00Z"
	for _, family := range []bool{false, true} {
		graph := config.Graph{Name: "Storage", Metric: config.MetricList{"size"}, Unit: "GB/h", Derived: &config.Derived{
			Lookback: 2 * time.Hour, Tolerance: 5 * time.Minute, Per: time.Hour, ByteDivisor: 1e9, Unit: "GB/h", Precision: new(2)}}
		if family {
			graph.Family = "size"
			graph.FamilyLines = true
			graph.Metric = nil
		}
		ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("from") != before || q.Get("to") != rateTo {
				t.Errorf("wrong lead-in bounds %s", r.URL)
			}
			if family {
				fmt.Fprintf(w, `{"family":"size","snapshots":[{"timestamp":%q,"value_type":"gauge","observations":[{"key":"db","value":10000000000}]},{"timestamp":%q,"value_type":"gauge","observations":[{"key":"db","value":9000000000}]},{"timestamp":%q,"value_type":"gauge","observations":[{"key":"db","value":8900000000}]}]}`, before, rateFrom, rateTo)
			} else {
				fmt.Fprintf(w, `{"at_start":{"timestamp":%q,"type":"gauge","value":10000000000},"at_end":{"timestamp":%q,"type":"gauge","value":8900000000},"records":[{"timestamp":%q,"type":"gauge","value":8900000000},{"timestamp":%q,"type":"gauge","value":9000000000}],"next":""}`, before, rateTo, rateTo, rateFrom)
			}
		}, []config.Graph{graph})
		body := getBound(t, ts.URL+"/panels/Storage?"+rateQuery)
		if strings.Count(body, `class="hit"`) != 1 || !strings.Contains(body, `data-value="-0.48"`) || strings.Contains(body, "zoom-data") || strings.Contains(body, before) || strings.Contains(body, "current -0.48") {
			t.Errorf("family=%t expected a single signed change and no current value", family)
		}
	}
}
