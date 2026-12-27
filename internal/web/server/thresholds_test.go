package server

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	gaugeBefore = `{"timestamp":"2025-12-31T23:30:00Z","type":"gauge","value":200000000}`
	gaugeAfter  = `{"timestamp":"2026-01-01T00:00:05Z","type":"gauge","value":400000000}`
	gaugePage   = `{"at_start":` + gaugeBefore + `,"at_end":` + gaugeAfter + `,"records":[` + gaugeAfter + `],"next":""}`
)

func writeAges(w http.ResponseWriter, family bool) {
	if family {
		fmt.Fprint(w, `{"family":"ages","snapshots":[{"timestamp":"2026-01-01T00:00:05Z","value_type":"gauge","observations":[{"key":"db","value":42}]}]}`)
	} else {
		fmt.Fprint(w, `[{"timestamp":"2026-01-01T00:00:05Z","value":42}]`)
	}
}

func TestSampledThresholdPanels(t *testing.T) {
	for _, family := range []bool{false, true} {
		graph := config.Graph{Name: "Ages", Metric: config.MetricList{"db"}, Unit: "XIDs", Thresholds: []config.Threshold{
			{Metric: "freeze", Label: "Freeze", ColorHex: "#FF1111", LineStyle: "solid"},
			{Metric: "failsafe", Label: "Failsafe"},
			{Metric: "wrong", Label: "Counter"},
			{Metric: "freeze", Label: "Also freeze"},
			{Value: 2147483647, Label: "Wraparound"},
		}}
		reading := `data-value="42.00"`
		if family {
			reading = `data-value="42"`
			graph.Metric = nil
			graph.Family = "ages"
			graph.FamilyLines = true
		}
		var histories atomic.Int32
		ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			if q := r.URL.Query(); q.Get("from") != rateFrom || q.Get("to") != rateTo {
				t.Errorf("wrong bounds %s", r.URL)
			}
			switch r.URL.Path {
			case "/api/v1/metrics/db/data", dynamicTestRoute:
				writeAges(w, family)
			case "/api/v1/metrics/freeze/history":
				histories.Add(1)
				fmt.Fprint(w, gaugePage)
			case "/api/v1/metrics/failsafe/history":
				fmt.Fprint(w, `{"at_start":null,"at_end":null,"records":[],"next":""}`)
			case "/api/v1/metrics/wrong/history":
				fmt.Fprint(w, strings.ReplaceAll(gaugePage, "gauge", "counter"))
			default:
				t.Errorf("unexpected request %s", r.URL)
			}
		}, []config.Graph{graph})
		for _, path := range []string{"/panels/Ages?", "/chart?panel=Ages&"} {
			body := getBound(t, ts.URL+path+rateQuery)
			for _, want := range []string{
				`data-threshold-caption="Freeze · 200000000"`, `data-threshold-caption="Freeze · 400000000"`,
				`data-threshold-caption="Also freeze · 400000000"`, `data-threshold-caption="Wraparound · 2147483647"`,
				`data-series="db"`, reading, `>XIDs<`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("family=%t %s missing %s", family, path, want)
				}
			}
			for _, bad := range []string{"zoom-data", `data-threshold-caption="Failsafe`, `data-threshold-caption="Counter`, `data-series="freeze"`, `class="graph-thresholds"`} {
				if strings.Contains(body, bad) {
					t.Errorf("family=%t %s unexpected %s", family, path, bad)
				}
			}
			if strings.Count(body, `class="legend-chip"`) != 1 {
				t.Errorf("family=%t %s wrong legend size", family, path)
			}
		}
		if histories.Load() != 2 {
			t.Errorf("got %d freeze reads, want one per panel", histories.Load())
		}
	}
}

func TestSampledThresholdFailureAndRecovery(t *testing.T) {
	desc := fixtureSource(t)
	replacement := testSource(t, "other", "replacement")
	var attempt atomic.Int32
	var records []string
	for i := 49; i >= 25; i-- {
		records = append(records, fmt.Sprintf(`{"timestamp":"2026-01-01T00:00:04.%02dZ","type":"gauge","value":197845}`, i))
	}
	first := fmt.Sprintf(`{"at_start":%s,"at_end":%s,"records":[%s],"next":"SECRET"}`, gaugeBefore, records[0], strings.Join(records, ","))
	last := fmt.Sprintf(`{"at_start":%s,"at_end":%s,"records":[{"timestamp":"2026-01-01T00:00:04Z","type":"gauge","value":1}],"next":""}`, gaugeBefore, records[0])
	endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		switch r.URL.Path {
		case "/api/v1/metrics/db/data":
			writeAges(w, false)
		case "/api/v1/metrics/freeze/history":
			if r.URL.Query().Get("cursor") == "" {
				fmt.Fprint(w, first)
				return
			}
			if r.URL.Query().Get("cursor") != "SECRET" {
				t.Errorf("unexpected cursor %s", r.URL)
			}
			switch attempt.Load() {
			case 1, 2:
				http.Error(w, "SECRET", 502)
			case 3:
				w.Header().Set(source.IDHeader, replacement.ID)
				w.WriteHeader(409)
			default:
				fmt.Fprint(w, last)
			}
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	var out bytes.Buffer
	graph := config.Graph{Name: "Ages", Metric: config.MetricList{"db"}, Thresholds: []config.Threshold{{Metric: "freeze", Label: "SECRET"}, {Value: 80}}}
	h := diagnosticDirectory(t, &out, "info", endpoint, graph).Handler()
	for i := int32(1); i <= 4; i++ {
		attempt.Store(i)
		response := directoryRequest(h, "/agents/east/panels/Ages?source="+desc.ID+"&"+rateQuery)
		body := response.Body.String()
		if i == 3 {
			if response.Code != 409 || response.Header().Get(source.IDHeader) != replacement.ID || strings.Contains(body, `class="chart"`) {
				t.Error("source conflict did not invalidate the chart")
			}
			continue
		}
		if response.Code != 200 || !strings.Contains(body, `data-series="db"`) || !strings.Contains(body, `data-threshold-caption="80"`) {
			t.Error("lost verified observations or literal")
		}
		if strings.Contains(body, "197845") != (i == 4) || strings.Contains(body, "SECRET") != (i == 4) {
			t.Errorf("partial or missing history on attempt %d", i)
		}
	}
	const base = "component=agent agent_id=east operation=history graph=Ages metric=freeze scope=operation "
	checkDiagnostics(t, out.String(), base+"event=agent_request_failed cause=http_status http_status=502", base+"event=agent_recovered failed_attempts=2")
}

func TestSampledThresholdAdmissionAndCancellation(t *testing.T) {
	desc := fixtureSource(t)
	for _, scenario := range []string{"queued", "timeout", "canceled"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var requests atomic.Int32
			endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(source.IDHeader, desc.ID)
				if r.URL.Path == "/api/v1/metrics/freeze/history" {
					requests.Add(1)
					if scenario == "canceled" {
						cancel()
					}
					<-r.Context().Done()
					return
				}
				writeAges(w, r.URL.Path == dynamicTestRoute)
			})
			endpoint.Timeout = &config.Duration{Duration: 300 * time.Millisecond}
			var out bytes.Buffer
			graph := config.Graph{Name: "Ages", Metric: config.MetricList{"db"}, Thresholds: []config.Threshold{{Metric: "freeze"}, {Value: 100}}}
			if scenario == "timeout" {
				graph.Metric = nil
				graph.Family = "ages"
			}
			d := diagnosticDirectory(t, &out, "info", endpoint, graph)
			if scenario == "queued" {
				for range cap(d.dynamicSlots) {
					d.dynamicSlots <- struct{}{}
				}
			}
			path := "/agents/east/panels/Ages?source=" + desc.ID + "&" + rateQuery
			w := httptest.NewRecorder()
			d.Handler().ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", path, nil))
			if (requests.Load() > 0) != (scenario != "queued") {
				t.Errorf("history requests=%d", requests.Load())
			}
			if scenario != "canceled" && (!strings.Contains(w.Body.String(), `data-series="db"`) || !strings.Contains(w.Body.String(), `data-threshold-caption="100"`)) {
				t.Error("slow setting hid a valid reading")
			}
			if scenario == "timeout" {
				checkDiagnostics(t, out.String(), "operation=history metric=freeze event=agent_request_failed cause=timeout")
			} else {
				checkDiagnostics(t, out.String())
			}
		})
	}
}
