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

func TestFamilyAvailabilityCutoff(t *testing.T) {
	const earlier = "2025-12-31T23:59:59.123456789Z"
	graph := config.Graph{Name: "Sizes", Family: "sizes", StatusMetric: "state", FamilyLines: true}
	for _, tc := range []struct {
		code, label string
		readings    bool
	}{
		{"ok", "Measurements available", true},
		{"partial_privileges", "Partial coverage", true},
		{"empty", "Successful empty snapshot", false},
		{"checksums_disabled", "Checksums disabled", false},
		{"insufficient_privileges", "Insufficient privileges", false},
		{"unavailable", "Feature unavailable", false},
		{"unsupported_version", "Unsupported PostgreSQL version", false},
		{"unknown_version", "PostgreSQL version unknown", false},
		{"excluded_role", "Server role excluded", false},
		{"unknown_role", "Server role unknown", false},
		{"missing_extension", "Required PostgreSQL extension missing", false},
		{"poll_failed", "Poll failed", true},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var calls atomic.Int32
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case dynamicTestRoute:
					if tc.readings {
						writeDynamicHistory(w, r, r.URL.Query().Get("source"), `[{"key":"db","value":0}]`)
					} else {
						fmt.Fprint(w, `{"family":"sizes","snapshots":[]}`)
					}
				case "/api/v1/metrics/state/latest":
					calls.Add(1)
					if q := r.URL.Query(); q.Get("to") != rateTo || q.Has("from") {
						t.Errorf("wrong cutoff %s", r.URL)
					}
					fmt.Fprintf(w, `{"type":"text","timestamp":%q,"value":%q}`, earlier, tc.code)
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
			}, []config.Graph{graph})
			for _, path := range []string{"/panels/Sizes?", "/chart?panel=Sizes&"} {
				body := getBound(t, ts.URL+path+rateQuery)
				if strings.Contains(body, "missing_extension") {
					t.Errorf("%s emitted raw status", path)
				}
				if !strings.Contains(body, tc.label) || !strings.Contains(body, `datetime="`+earlier+`"`) || strings.Contains(body, "dynamic-zoom-data") {
					t.Errorf("%s missing dated %q or unsafe zoom cache", path, tc.label)
				}
				if strings.Contains(body, `data-value="0"`) != tc.readings || strings.Contains(body, `class="empty-chart"`) == tc.readings {
					t.Errorf("%s status changed the plotted observations", path)
				}
			}
			if calls.Load() != 2 {
				t.Errorf("latest reads = %d", calls.Load())
			}
		})
	}
}

func TestFamilyAvailabilityFailureAndRecovery(t *testing.T) {
	desc := fixtureSource(t)
	replacement := testSource(t, "other", "replacement")
	var attempt atomic.Int32
	endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(source.IDHeader, desc.ID)
		switch r.URL.Path {
		case dynamicTestRoute:
			writeDynamicHistory(w, r, desc.ID, `[{"key":"db","value":7}]`)
		case "/api/v1/metrics/state/latest":
			switch attempt.Load() {
			case 0:
				w.WriteHeader(404)
				fmt.Fprint(w, `{"error":"no stored value"}`)
			case 1:
				fmt.Fprintf(w, `{"type":"text","timestamp":%q,"value":"SECRET<script>"}`, rateTo)
			case 2:
				fmt.Fprintf(w, `{"type":"gauge","timestamp":%q,"value":42}`, rateTo)
			case 3:
				fmt.Fprint(w, `{"type":"text","timestamp":"2026-01-01T00:00:11Z","value":"poll_failed"}`)
			case 4:
				http.Error(w, "SECRET", 502)
			case 5:
				<-r.Context().Done()
			case 6:
				w.Header().Set(source.IDHeader, replacement.ID)
				w.WriteHeader(409)
			case 7:
				fmt.Fprintf(w, `{"type":"text","timestamp":%q,"value":"ok"}`, rateTo)
			}
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	endpoint.Timeout = &config.Duration{Duration: 400 * time.Millisecond}
	var logs bytes.Buffer
	graph := config.Graph{Name: "Sizes", Family: "sizes", StatusMetric: "state"}
	h := diagnosticDirectory(t, &logs, "info", endpoint, graph).Handler()
	for i := int32(0); i <= 7; i++ {
		attempt.Store(i)
		response := directoryRequest(h, "/agents/east/panels/Sizes?source="+desc.ID+"&"+rateQuery)
		body := response.Body.String()
		if i == 6 {
			if response.Code != 409 || response.Header().Get(source.IDHeader) != replacement.ID || strings.Contains(body, `data-series="db"`) {
				t.Error("source conflict retained previous source")
			}
			continue
		}
		if response.Code != 200 || !strings.Contains(body, `data-series="db"`) || strings.Contains(body, "SECRET") || strings.Contains(body, "Poll failed") ||
			strings.Contains(body, "No confirmed status") != (i < 7) || strings.Contains(body, "Measurements available") != (i == 7) {
			t.Errorf("attempt %d: lost data, leaked status or incorrect recovery", i)
		}
	}
	const base = "component=agent agent_id=east operation=latest graph=Sizes metric=state scope=operation "
	checkDiagnostics(t, logs.String(), base+"event=agent_request_failed cause=invalid_response", base+"event=agent_request_failed cause=http_status http_status=502", base+"event=agent_request_failed cause=timeout", base+"event=agent_recovered failed_attempts=5")
}
