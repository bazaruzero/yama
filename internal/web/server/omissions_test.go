package server

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	omissionBefore = `{"type":"gauge","timestamp":"2025-12-31T23:00:00Z","value":1}`
	omissionLater  = `{"type":"gauge","timestamp":"2026-01-01T00:00:05Z","value":7}`
	omissionZero   = `{"type":"gauge","timestamp":"2026-01-01T00:00:10Z","value":0}`
)

func TestFamilyOmissionRange(t *testing.T) {
	const unknown = "Omissions unknown"
	const zero = `{"type":"gauge","timestamp":"2026-01-01T00:00:00Z","value":0}`
	opening := func(raw string) string { return strings.Replace(omissionBefore, ":1}", ":"+raw+"}", 1) }
	for _, tc := range []struct {
		name, opening, closing, records, want, severity string
	}{
		{"opening survives recovery", omissionBefore, omissionZero, omissionZero, "Peak omissions per snapshot · 1", "Warning"},
		{"peak within range", omissionBefore, omissionZero, omissionZero + "," + omissionLater, "Peak omissions per snapshot · 7", "Warning"},
		{"only zero", zero, zero, "", "Peak omissions per snapshot · 0", "Information"},
		{"equivalent integers", opening("1.0"), opening("1000.00e-3"), "", "Peak omissions per snapshot · 1", "Warning"},
		{"positive exponent", opening("0.12E+2"), opening("12"), "", "Peak omissions per snapshot · 12", "Warning"},
		{"underflow", opening("1e-400"), opening("1e-400"), "", unknown, "Warning"},
		{"huge exponent", opening("1e-99999999999999999999"), opening("1e-99999999999999999999"), "", unknown, "Warning"},
		{"rounded closing", omissionBefore, opening("1.00000000000000001"), "", unknown, "Warning"},
		{"rounded record", zero, omissionZero, omissionZero + "," + strings.Replace(omissionLater, ":7}", ":6.9999999999999999}", 1), unknown, "Warning"},
		{"first report positive", "null", omissionLater, omissionLater, "Peak recorded omissions per snapshot · 7", "Warning"},
		{"first report zero", "null", omissionZero, omissionZero, "Peak recorded omissions per snapshot · 0", "Information"},
		{"absent", "null", "null", "", unknown, "Warning"},
		{"wrong type", strings.Replace(omissionBefore, "gauge", "counter", 1), omissionZero, omissionZero, unknown, "Warning"},
		{"negative", opening("-1"), omissionZero, omissionZero, unknown, "Warning"},
		{"fraction", zero, omissionZero, omissionZero + "," + strings.Replace(omissionLater, ":7}", ":0.5}", 1), unknown, "Warning"},
		{"unsafe integer", opening("9007199254740992"), omissionZero, omissionZero, unknown, "Warning"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph := config.Graph{Name: "Sizes", Family: "sizes", FamilyLines: true, OmittedMetric: "skipped"}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case dynamicTestRoute:
					writeDynamicHistory(w, r, r.URL.Query().Get("source"), `[{"key":"db","value":42}]`)
				case "/api/v1/metrics/skipped/history":
					if q := r.URL.Query(); q.Get("from") != rateFrom || q.Get("to") != rateTo {
						t.Errorf("wrong range %v", r.URL)
					}
					fmt.Fprintf(w, `{"at_start":%s,"at_end":%s,"records":[%s],"next":""}`, tc.opening, tc.closing, tc.records)
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
			}, []config.Graph{graph})
			for _, path := range []string{"/panels/Sizes?", "/chart?panel=Sizes&"} {
				body := getBound(t, ts.URL+path+rateQuery)
				checkChartDiagnostics(t, path, body, tc.severity, tc.want)
				late := tc.opening == "null" && tc.want != unknown
				if strings.Contains(body, "Opening count unknown") != late || strings.Contains(body, "dynamic-zoom-data") {
					t.Errorf("%s missing %q or unsafe zoom cache", path, tc.want)
				}
				if !strings.Contains(body, `data-value="42"`) || strings.Count(body, `class="legend-chip"`) != 1 || strings.Contains(body, `data-series="skipped"`) {
					t.Errorf("%s omission gauge changed measured values or legend", path)
				}
			}
		})
	}
}

func TestFamilyOmissionDiagnosticPriority(t *testing.T) {
	for _, tc := range []struct{ code, status, severity string }{
		{"ok", "Measurements available", "Warning"},
		{"partial_privileges", "Partial coverage", "Warning"},
		{"poll_failed", "Poll failed", "Error"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			graph := config.Graph{Name: "Sizes", Family: "sizes", FamilyLines: true, OmittedMetric: "skipped", StatusMetric: "state"}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case dynamicTestRoute:
					writeDynamicHistory(w, r, r.URL.Query().Get("source"), `[{"key":"db","value":42}]`)
				case "/api/v1/metrics/state/latest":
					fmt.Fprintf(w, `{"type":"text","timestamp":%q,"value":%q}`, rateTo, tc.code)
				case "/api/v1/metrics/skipped/history":
					fmt.Fprintf(w, `{"at_start":null,"at_end":%s,"records":[%s],"next":""}`, omissionLater, omissionLater)
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
			}, []config.Graph{graph})
			path := "/chart?panel=Sizes&"
			body := getBound(t, ts.URL+path+rateQuery)
			checkChartDiagnostics(t, path, body, tc.severity, tc.status)
			checkChartDiagnostics(t, path, body, tc.severity, "Peak recorded omissions per snapshot · 7")
			if !strings.Contains(body, `data-value="42"`) {
				t.Error("lost verified observations")
			}
		})
	}
}

func TestFamilyOmissionFailureAndRecovery(t *testing.T) {
	desc := fixtureSource(t)
	next := testSource(t, "other", "replacement")
	var attempt atomic.Int32
	endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		switch r.URL.Path {
		case dynamicTestRoute:
			writeDynamicHistory(w, r, desc.ID, `[{"key":"db","value":42}]`)
		case "/api/v1/metrics/state/latest":
			fmt.Fprintf(w, `{"type":"text","timestamp":%q,"value":"partial_privileges"}`, rateTo)
		case "/api/v1/metrics/skipped/history":
			switch attempt.Load() {
			case 0, 1:
				http.Error(w, "SECRET", 502)
			case 2:
				fmt.Fprint(w, strings.ReplaceAll(gaugePage, "400000000", "-197845"))
			case 3:
				<-r.Context().Done()
			case 4:
				w.Header().Set(source.IDHeader, next.ID)
				w.WriteHeader(409)
			default:
				fmt.Fprint(w, gaugePage)
			}
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	endpoint.Timeout = &config.Duration{Duration: 400 * time.Millisecond}
	var logs bytes.Buffer
	graph := config.Graph{Name: "Sizes", Family: "sizes", OmittedMetric: "skipped", StatusMetric: "state"}
	h := diagnosticDirectory(t, &logs, "info", endpoint, graph).Handler()
	for i := int32(0); i <= 5; i++ {
		attempt.Store(i)
		response := directoryRequest(h, "/agents/east/panels/Sizes?source="+desc.ID+"&"+rateQuery)
		body := response.Body.String()
		if i == 4 {
			if response.Code != 409 || response.Header().Get(source.IDHeader) != next.ID || strings.Contains(body, `data-series="db"`) || strings.Contains(body, "Partial coverage") || strings.Contains(body, "data-severity") {
				t.Error("source conflict retained previous source")
			}
			continue
		}
		checkChartDiagnostics(t, "/panels/Sizes", body, "Warning", "Partial coverage")
		if response.Code != 200 || !strings.Contains(body, `data-series="db"`) || !strings.Contains(body, "Partial coverage") ||
			strings.Contains(body, "SECRET") || strings.Contains(body, "197845") ||
			strings.Contains(body, "Omissions unknown") != (i < 5) || strings.Contains(body, "Peak omissions per snapshot · 400000000") != (i == 5) {
			t.Errorf("attempt %d lost data, privilege state or omission evidence", i)
		}
	}
	const base = "component=agent agent_id=east operation=history graph=Sizes metric=skipped scope=operation "
	checkDiagnostics(t, logs.String(), base+"event=agent_request_failed cause=http_status http_status=502",
		base+"event=agent_request_failed cause=invalid_response", base+"event=agent_request_failed cause=timeout",
		base+"event=agent_recovered failed_attempts=4")
}

func TestFamilyOmissionSharesThresholdBudget(t *testing.T) {
	graph := config.Graph{Name: "Ages", Family: "ages", FamilyLines: true, OmittedMetric: "skipped",
		Thresholds: []config.Threshold{{Metric: "freeze"}, {Metric: "failsafe"}}}
	var requests atomic.Int32
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == dynamicTestRoute {
			writeAges(w, true)
			return
		}
		requests.Add(1)
		var page int
		if cursor := r.URL.Query().Get("cursor"); cursor != "" {
			if _, err := fmt.Sscanf(cursor, "page%d", &page); err != nil {
				t.Error(err)
			}
		}
		// Two settings cost 63 pages. A count requiring two pages must
		// discard the first one and leave the verified chart intact.
		pages := map[string]int{"/api/v1/metrics/freeze/history": 32, "/api/v1/metrics/failsafe/history": 31, "/api/v1/metrics/skipped/history": 2}
		next := ""
		if page+1 < pages[r.URL.Path] {
			next = fmt.Sprintf("page%d", page+1)
		}
		const point = `{"type":"gauge","timestamp":"2026-01-01T00:00:05.%03dZ","value":197845}`
		records := make([]string, 25)
		for i := range records {
			records[i] = fmt.Sprintf(point, 999-page*25-i)
		}
		fmt.Fprintf(w, `{"at_start":null,"at_end":%s,"records":[%s],"next":%q}`, fmt.Sprintf(point, 999), strings.Join(records, ","), next)
	}, []config.Graph{graph})
	body := getBound(t, ts.URL+"/panels/Ages?"+rateQuery)
	if requests.Load() != 64 || !strings.Contains(body, "Omissions unknown") || !strings.Contains(body, `data-series="db"`) {
		t.Errorf("unexpected shared budget result after %d reads", requests.Load())
	}
}
