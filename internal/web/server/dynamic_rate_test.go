package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	rateFrom  = "2026-01-01T00:00:00Z"
	rateMid   = "2026-01-01T00:00:05Z"
	rateRight = "2026-01-01T00:00:05.000000001Z"
	rateTo    = "2026-01-01T00:00:10Z"
	rateQuery = "from=" + rateFrom + "&to=" + rateTo
)

// The first reset falls in the older half, after the last counter there.
// The second is tied with a counter in the newer half.
func writeRateWindow(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	q := r.URL.Query()
	family := q.Get("family")
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }
	counter := func(seconds int, a, b float64) dynamic.Snapshot {
		return dynamic.Snapshot{Timestamp: at(seconds), ValueType: dynamic.Counter,
			Observations: []dynamic.Observation{{Key: "A", Value: a}, {Key: "B", Value: b}}}
	}
	reset := func(seconds int, key string) dynamic.Snapshot {
		return dynamic.Snapshot{Timestamp: at(seconds), ValueType: dynamic.Gauge,
			Observations: []dynamic.Observation{{Key: key, Value: float64(at(seconds).Unix())}}}
	}
	var left, right []dynamic.Snapshot
	switch family {
	case "tx":
		left = []dynamic.Snapshot{counter(0, 100, 40)}
		right = []dynamic.Snapshot{counter(6, 130, 52), counter(10, 138, 56)}
	case "resets":
		left = []dynamic.Snapshot{reset(3, "A")}
		right = []dynamic.Snapshot{reset(6, "B")}
	case "empty":
		left = []dynamic.Snapshot{}
	case "wrong":
		right = []dynamic.Snapshot{counter(10, 1, 1)}
	default:
		t.Errorf("unexpected family %q", family)
	}
	var snapshots []dynamic.Snapshot
	switch [2]string{q.Get("from"), q.Get("to")} {
	case [2]string{rateFrom, rateTo}:
		snapshots = append(left, right...)
	case [2]string{rateFrom, rateMid}:
		snapshots = left
	case [2]string{rateRight, rateTo}:
		snapshots = right
	default:
		t.Errorf("unexpected bounds: %s", r.URL)
	}
	json.NewEncoder(w).Encode(struct {
		Family    string             `json:"family"`
		Snapshots []dynamic.Snapshot `json:"snapshots"`
	}{family, snapshots})
}

func TestDynamicRateStandalone(t *testing.T) {
	const plain = `"rates":[[null,null],[5,2],[2,1]]`
	const guarded = `"rates":[[null,null],[null,null],[2,1]]`
	for _, tc := range []struct {
		name, reset, refuse, want string
		calls                     int32
	}{
		{"counter only", "", "", plain, 1},
		{"empty gauge", "empty", "", plain, 2},
		{"both histories", "resets", "", guarded, 2},
		{"split counter", "resets", "tx", guarded, 5},
		{"split gauge", "resets", "resets", guarded, 6},
		{"wrong gauge type", "wrong", "", "Rates require a gauge reset family", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			graph := config.Graph{Name: "Rates", Family: "tx", Rate: true, ResetFamily: tc.reset}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				q := r.URL.Query()
				if r.URL.Path != dynamicTestRoute {
					t.Errorf("unexpected path %s", r.URL.Path)
				}
				if q.Get("family") == tc.refuse && q.Get("from") == rateFrom && q.Get("to") == rateTo {
					refuseDynamicHistory(w)
					return
				}
				writeRateWindow(t, w, r)
			}, []config.Graph{graph})
			body := getBound(t, ts.URL+"/chart?panel=Rates&"+rateQuery)
			if calls.Load() != tc.calls || !strings.Contains(body, tc.want) {
				t.Errorf("got %d requests, want %d and panel containing %s", calls.Load(), tc.calls, tc.want)
			}
			if tc.reset == "wrong" {
				if strings.Contains(body, "dynamic-zoom-data") || strings.Contains(body, "legend-current") {
					t.Error("incompatible gauge produced reusable data or rates")
				}
			} else if !strings.Contains(body, ">2.00/s<") || !strings.Contains(body, ">1.00/s<") {
				t.Error("missing latest per-key rates")
			}
		})
	}
}

func TestIdentityKeysSumMembersAcrossSplit(t *testing.T) {
	graph := config.Graph{Name: "Events", Family: "tx", Delta: true, ResetFamily: "resets", IdentityKeys: true, SumMembers: true}
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("from") == rateFrom && q.Get("to") == rateTo {
			refuseDynamicHistory(w)
			return
		}
		family := q.Get("family")
		rows := "[]"
		switch {
		case family == "resets" && q.Get("to") == rateMid:
			rows = `[{"timestamp":"2026-01-01T00:00:03Z","value_type":"gauge","observations":[{"key":"v1:1::marker","value":1767225603}]}]`
		case family == "tx" && q.Get("to") == rateMid:
			rows = `[{"timestamp":"2026-01-01T00:00:00Z","value_type":"counter","observations":[{"key":"v1:1::a","value":100},{"key":"v1:2::b","value":40}]}]`
		case family == "tx":
			rows = `[{"timestamp":"2026-01-01T00:00:10Z","value_type":"counter","observations":[{"key":"v1:1::new","value":130},{"key":"v1:2::other","value":42}]}]`
		}
		fmt.Fprintf(w, `{"family":%q,"snapshots":%s}`, family, rows)
	}, []config.Graph{graph})
	body := getBound(t, ts.URL+"/chart?panel=Events&"+rateQuery)
	for _, want := range []string{`data-series="Total"`, `data-partial="true"`, `data-value="2"`, `"deltas":[[null,null],[null,2]]`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in split member total", want)
		}
	}
}

func TestDynamicRateSplitFailures(t *testing.T) {
	desc := fixtureSource(t)
	replacement := testSource(t, "db-b", "replacement")
	var attempt atomic.Int32
	endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != dynamicTestRoute || q.Get("source") != desc.ID {
			t.Errorf("unexpected request %s", r.URL)
		}
		w.Header().Set(source.IDHeader, desc.ID)
		if q.Get("to") == rateTo {
			family := q.Get("family")
			if q.Get("from") == rateFrom && family == "resets" {
				refuseDynamicHistory(w)
				return
			}
			if q.Get("from") == rateRight {
				switch {
				case attempt.Load() <= 2 && family == "resets":
					w.WriteHeader(http.StatusServiceUnavailable)
					fmt.Fprint(w, `{"code":"dynamic_history_busy","error":"SECRET"}`)
					return
				case attempt.Load() == 3 && family == "tx":
					http.Error(w, "SECRET", http.StatusBadGateway)
					return
				case attempt.Load() == 4 && family == "resets":
					w.Header().Set(source.IDHeader, replacement.ID)
					w.WriteHeader(http.StatusConflict)
					return
				}
			}
		}
		writeRateWindow(t, w, r)
	})
	var out bytes.Buffer
	graph := config.Graph{Name: "Rates", Family: "tx", Rate: true, ResetFamily: "resets"}
	h := diagnosticDirectory(t, &out, "debug", endpoint, graph).Handler()
	path := "/agents/east/panels/Rates?source=" + desc.ID + "&" + rateQuery
	const base = "component=agent agent_id=east operation=family graph=Rates "
	const counter = base + "family=tx "
	const reset = base + "family=resets "
	const busy = "cause=dynamic_busy http_status=503"
	const unavailable = "cause=http_status http_status=502"
	for i := int32(1); i <= 5; i++ {
		attempt.Store(i)
		response := directoryRequest(h, path)
		body := response.Body.String()
		if i < 5 {
			assertNoSourceReadings(t, body)
			if strings.Contains(body, "dynamic-zoom-data") || strings.Contains(body, "SECRET") {
				t.Error("failed request published partial coverage or agent error")
			}
		}
		switch i {
		case 1, 2:
			if !strings.Contains(body, "Dynamic history is busy") {
				t.Error("expected busy notice on companion failure")
			}
			want := []string{counter + "result=canceled", reset + "result=failure " + busy}
			if i == 1 {
				want = append(want, reset+"event=agent_request_failed "+busy)
			}
			checkDiagnostics(t, out.String(), want...)
		case 3:
			if !strings.Contains(body, "Data unavailable") {
				t.Error("expected unavailable panel")
			}
			checkDiagnostics(t, out.String(), counter+"result=failure "+unavailable,
				counter+"event=agent_request_failed "+unavailable, reset+"result=canceled")
		case 4:
			if response.Code != http.StatusConflict || response.Header().Get(source.IDHeader) != replacement.ID || body != "" {
				t.Error("companion conflict did not invalidate the old source")
			}
			checkDiagnostics(t, out.String(), counter+"result=canceled", reset+"result=source_changed")
		case 5:
			if !strings.Contains(body, `"rates":[[null,null],[null,null],[2,1]]`) {
				t.Error("missing verified rates after recovery")
			}
			checkDiagnostics(t, out.String(), counter+"result=success", counter+"event=agent_recovered failed_attempts=1",
				reset+"result=success", reset+"event=agent_recovered failed_attempts=2")
		}
		out.Reset()
	}
}
