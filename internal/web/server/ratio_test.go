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

func scalarPageJSON(kind string, records ...string) string {
	start, end := "null", "null"
	var inside []string
	for _, entry := range records {
		stamp, value, _ := strings.Cut(entry, "=")
		end = fmt.Sprintf(`{"timestamp":%q,"type":%q,"value":%s}`, stamp, kind, value)
		if stamp == rateFrom {
			start = end
		} else {
			inside = append([]string{end}, inside...)
		}
	}
	return fmt.Sprintf(`{"at_start":%s,"at_end":%s,"records":[%s],"next":""}`, start, end, strings.Join(inside, ","))
}

func TestDerivedRollback(t *testing.T) {
	for _, tc := range []struct {
		name, rb, tx string
		count        int
		current      bool
	}{
		{"two valid pairs", "6", "300", 2, true},
		{"zero denominator", "6", "200", 1, false},
		{"counter decrease", "1", "300", 1, false},
		{"denominator decrease", "6", "1", 1, false},
		{"missing numerator", "-", "300", 1, false},
		{"mismatched start", "6", "extra", 1, false},
		{"wrong type", "6", "gauge", 0, false},
		{"different starts", "6", "shifted", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := config.Graph{Name: "Rollback", Metric: config.MetricList{"rb"}, Unit: "%", Derived: &config.Derived{Denominator: "tx", Unit: "%"}}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				kind := "counter"
				rows := []string{rateFrom + "=2", rateMid + "=4"}
				switch r.URL.Path {
				case "/api/v1/metrics/rb/history":
					if tc.rb != "-" {
						rows = append(rows, rateTo+"="+tc.rb)
					}
				case "/api/v1/metrics/tx/history":
					rows = []string{rateFrom + "=100", rateMid + "=200", rateTo + "=300"}
					switch tc.tx {
					case "extra":
						rows = []string{rows[0], rows[1], "2026-01-01T00:00:09Z=250", rows[2]}
					case "shifted":
						rows[0] = "2026-01-01T00:00:01Z=100"
					case "gauge":
						kind = tc.tx
					default:
						rows[2] = rateTo + "=" + tc.tx
					}
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
				fmt.Fprint(w, scalarPageJSON(kind, rows...))
			}, []config.Graph{g})
			body := getBound(t, ts.URL+"/panels/Rollback?"+rateQuery)
			if strings.Count(body, `class="hit"`) != tc.count || strings.Contains(body, "current 2 %") != tc.current || tc.count > 0 && !strings.Contains(body, `data-value="2"`) || strings.Contains(body, "zoom-data") {
				t.Errorf("got %d hits, expected %d with current=%t", strings.Count(body, `class="hit"`), tc.count, tc.current)
			}
		})
	}
}

func TestDerivedCache(t *testing.T) {
	for _, tc := range []struct {
		name    string
		sum     bool
		count   int
		value   string
		partial bool
	}{
		{"weighted", true, 2, "10", false},
		{"inactive denominator", true, 2, "90", true},
		{"only hits", true, 2, "100", false},
		{"independent", false, 4, "90", false},
		{"reset", true, 2, "90", true},
		{"absent", true, 2, "90", true},
		{"generation", true, 2, "90", true},
		{"zero", true, 1, "10", false},
		{"decrease", true, 2, "90", true},
		{"shifted", true, 1, "10", false},
		{"type", true, 0, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := config.Graph{Name: "Cache", Family: "hits", FamilyLines: true, SumMembers: tc.sum, IdentityKeys: true, ResetFamily: "resets", Unit: "%", Derived: &config.Derived{Denominator: "reads", SumInputs: true, Unit: "%"}}
			if tc.name == "inactive denominator" {
				g.Derived.SumInputs = false
			}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				family := q.Get("family")
				if r.URL.Path != dynamicTestRoute {
					t.Errorf("unexpected path %s", r.URL.Path)
				}
				if family == "reads" && q.Get("from") == rateFrom && q.Get("to") == rateTo {
					refuseDynamicHistory(w)
					return
				}
				rows := []dynamic.Snapshot{}
				for i, stamp := range []string{rateFrom, rateMid, rateTo} {
					if tc.name == "shifted" && family == "reads" && i == 2 {
						stamp = "2026-01-01T00:00:09Z"
					}
					at, _ := time.Parse(time.RFC3339Nano, stamp)
					if q.Get("to") == rateMid && i == 2 || q.Get("from") == rateRight && i < 2 {
						continue
					}
					if family == "resets" {
						if i == 2 && tc.name == "reset" {
							rows = append(rows, dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "v1:2::renamed", Value: float64(at.Unix())}}})
						}
						continue
					}
					scale := float64(i)
					if tc.name == "zero" && i == 2 {
						scale = 1
					}
					kind := dynamic.Counter
					a, b := dynamic.Observation{Key: "v1:1::A", Value: 9 * scale}, dynamic.Observation{Key: "v1:2::B", Value: scale}
					if family == "reads" {
						a.Key = "v1:1::other label"
						a.Value, b.Value = scale, 89*scale
						if tc.name == "inactive denominator" {
							a.Value = 10 * scale
						}
						if i == 2 {
							switch tc.name {
							case "inactive denominator":
								b.Value = 89
							case "only hits":
								a.Value, b.Value = 1, 89
							case "generation":
								b.Key = "v1:2:new:B"
							case "decrease":
								b.Value = 0
							case "type":
								kind = dynamic.Gauge
							}
						}
					} else if family != "hits" {
						t.Errorf("unexpected family %s", family)
					}
					observations := []dynamic.Observation{a, b}
					if family == "reads" && i == 2 && tc.name == "absent" {
						observations = observations[:1]
					}
					rows = append(rows, dynamic.Snapshot{Timestamp: at, ValueType: kind, Observations: observations})
				}
				json.NewEncoder(w).Encode(map[string]any{"family": family, "snapshots": rows})
			}, []config.Graph{g})
			body := getBound(t, ts.URL+"/chart?panel=Cache&"+rateQuery)
			if strings.Count(body, `class="hit"`) != tc.count || tc.count > 0 && !strings.Contains(body, `data-value="`+tc.value+`"`) || strings.Contains(body, `data-partial="true"`) != tc.partial || strings.Contains(body, "dynamic-zoom-data") {
				t.Errorf("got %d hits, expected %d with value %q, partial=%t", strings.Count(body, `class="hit"`), tc.count, tc.value, tc.partial)
			}
			if tc.count == 1 && strings.Contains(body, "legend-current") {
				t.Error("stale current after unmatched or zero latest interval")
			}
			if tc.name == "independent" && (!strings.Contains(body, `data-series="v1:1::"`) || !strings.Contains(body, `data-series="v1:2::"`)) {
				t.Error("lost member identity")
			}
		})
	}
}

func TestDerivedRatioDense(t *testing.T) {
	g := config.Graph{Name: "Ratio", Family: "rb", FamilyLines: true, SumMembers: true, Derived: &config.Derived{Denominator: "tx", Unit: "%"}}
	ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		family := r.URL.Query().Get("family")
		start, _ := time.Parse(time.RFC3339Nano, rateFrom)
		rows := make([]dynamic.Snapshot, 3001)
		for i := range rows {
			rows[i] = dynamic.Snapshot{Timestamp: start.Add(time.Duration(i) * time.Millisecond), ValueType: dynamic.Counter, Observations: []dynamic.Observation{}}
			if i < 4 {
				value := []float64{0, 2, 2, 0}[i]
				if family == "tx" {
					value = []float64{0, 100, 110, 120}[i]
				}
				rows[i].Observations = []dynamic.Observation{{Key: "db", Value: value}}
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"family": family, "snapshots": rows})
	}, []config.Graph{g})
	body := getBound(t, ts.URL+"/panels/Ratio?"+rateQuery)
	// A 5 ms bucket holds two valid ratios, 2 and 0, plus a reset.
	if strings.Count(body, `class="hit"`) != 1 || !strings.Contains(body, `data-partial="true"`) || !strings.Contains(body, "partial mean 1,") || !strings.Contains(body, ">max 2 %<") {
		t.Error("expected one partial mean and original-scale maximum")
	}
}

func TestDerivedRatioFailureRecovery(t *testing.T) {
	desc := fixtureSource(t)
	other := testSource(t, "elsewhere", "replacement")
	for _, family := range []bool{false, true} {
		var attempt atomic.Int32
		endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(source.IDHeader, desc.ID)
			name := r.URL.Query().Get("family")
			if name == "tx" || r.URL.Path == "/api/v1/metrics/tx/history" {
				switch attempt.Load() {
				case 1, 2:
					http.Error(w, "SECRET", 502)
					return
				case 3:
					w.Header().Set(source.IDHeader, other.ID)
					w.WriteHeader(409)
					return
				}
			}
			if family {
				fmt.Fprintf(w, `{"family":%q,"snapshots":[{"timestamp":%q,"value_type":"counter","observations":[{"key":"db","value":0}]},{"timestamp":%q,"value_type":"counter","observations":[{"key":"db","value":197845}]}]}`, name, rateFrom, rateTo)
			} else {
				fmt.Fprint(w, scalarPageJSON("counter", rateFrom+"=0", rateTo+"=197845"))
			}
		})
		g := config.Graph{Name: "Ratio", Metric: config.MetricList{"rb"}, Derived: &config.Derived{Denominator: "tx", Unit: "%"}}
		op := "operation=history metric=tx "
		if family {
			g.Metric = nil
			g.Family = "rb"
			g.FamilyLines = true
			op = "operation=family family=tx "
		}
		var out bytes.Buffer
		handler := diagnosticDirectory(t, &out, "info", endpoint, g).Handler()
		for i := int32(1); i <= 4; i++ {
			attempt.Store(i)
			response := directoryRequest(handler, "/agents/east/panels/Ratio?source="+desc.ID+"&"+rateQuery)
			if strings.Contains(response.Body.String(), `class="chart"`) != (i == 4) || (response.Code == 409) != (i == 3) {
				t.Errorf("family=%t attempt=%d invalid partial result or source state", family, i)
			}
		}
		checkDiagnostics(t, out.String(), op+"event=agent_request_failed cause=http_status http_status=502", op+"event=agent_recovered failed_attempts=2")
	}
}
