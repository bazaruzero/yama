package server

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestDerivedScalarHistory(t *testing.T) {
	for _, tc := range []struct {
		name, opening, kind string
		valid               bool
	}{
		{"real opening", rateFrom, "counter", true},
		{"stale opening", "2025-12-31T23:59:59Z", "counter", false},
		{"wrong type", rateFrom, "gauge", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph := config.Graph{Name: "Flow", Metric: config.MetricList{"events"}, Rate: true, Derived: &config.Derived{Precision: new(2)}}
			ts := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.URL.Path != "/api/v1/metrics/events/history" || q.Get("from") != rateFrom || q.Get("to") != rateTo {
					t.Errorf("expected typed history on the panel bounds, got %s", r.URL)
					return
				}
				end := fmt.Sprintf(`{"timestamp":%q,"type":%q,"value":8}`, rateMid, tc.kind)
				fmt.Fprintf(w, `{"at_start":{"timestamp":%q,"type":%q,"value":3},"at_end":%s,"records":[%s],"next":""}`, tc.opening, tc.kind, end, end)
			}, []config.Graph{graph})
			body := getBound(t, ts.URL+"/panels/Flow?"+rateQuery)
			if strings.Contains(body, `class="chart"`) != tc.valid || strings.Contains(body, "zoom-data") || tc.valid && !strings.Contains(body, "current 1.00/s") {
				t.Errorf("expected calculated chart=%t without local zoom, got %s", tc.valid, body)
			}
		})
	}
}

func TestAutomaticComparisonHistory(t *testing.T) {
	desc, other := fixtureSource(t), testSource(t, "second", "replacement")
	g := config.Graph{Name: "Flow", Metric: config.MetricList{"io.read", "io.write"},
		MetricColors: map[string]string{"io.write": "#330099"}, Rate: true,
		Derived: &config.Derived{AutoByteStep: 1024, Unit: "B/s"}}
	for _, mode := range []string{"both", "hidden", "wrong type", "failure", "source"} {
		t.Run(mode, func(t *testing.T) {
			var reads, writes atomic.Int32
			endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(source.IDHeader, desc.ID)
				q := r.URL.Query()
				if q.Get("source") != desc.ID || q.Get("from") != rateFrom || q.Get("to") != rateTo {
					t.Error("unverified history or wrong bounds")
				}
				kind, value := "counter", 5242880
				switch r.URL.Path {
				case "/api/v1/metrics/io.read/history":
					reads.Add(1)
				case "/api/v1/metrics/io.write/history":
					writes.Add(1)
					value = 5120
					switch mode {
					case "source":
						w.Header().Set(source.IDHeader, other.ID)
						w.WriteHeader(409)
						return
					case "failure":
						http.Error(w, "SECRET", 500)
						return
					case "wrong type":
						kind = "gauge"
					}
				default:
					t.Error("unexpected history endpoint")
				}
				end := fmt.Sprintf(`{"timestamp":%q,"type":%q,"value":%d}`, rateMid, kind, value)
				fmt.Fprintf(w, `{"at_start":{"timestamp":%q,"type":%q,"value":0},"at_end":%s,"records":[%s],"next":""}`, rateFrom, kind, end, end)
			})
			var out bytes.Buffer
			d := diagnosticDirectory(t, &out, "info", endpoint, g)
			path := "/agents/east/panels/Flow?source=" + desc.ID + "&" + rateQuery
			wantReads := int32(1)
			if mode == "hidden" {
				path += "&p.Flow.series=io.write"
				wantReads = 0
			}
			response := httptest.NewRecorder()
			d.Handler().ServeHTTP(response, httptest.NewRequest("GET", path, nil))
			body := response.Body.String()
			if reads.Load() != wantReads || writes.Load() != 1 || strings.Contains(body, "zoom-data") {
				t.Errorf("incorrect coverage: reads=%d writes=%d", reads.Load(), writes.Load())
			}
			if mode == "source" {
				if response.Code != 409 || response.Header().Get(source.IDHeader) != other.ID {
					t.Error("missing conflict on second input")
				}
				checkDiagnostics(t, out.String())
				return
			}
			for _, part := range []string{`data-series="io.write" data-series-index="1" style="--series-color:#330099"`,
				`class="legend-name">write<`, fmt.Sprintf(`data-series="io.read" aria-pressed="%t"`, mode != "hidden")} {
				if !strings.Contains(body, part) {
					t.Errorf("missing control %s", part)
				}
			}
			if mode == "wrong type" || mode == "failure" {
				if strings.Contains(body, `class="chart"`) || strings.Contains(body, "MiB/s") || strings.Contains(body, "SECRET") ||
					mode == "wrong type" && !strings.Contains(body, "Incompatible metric type") {
					t.Error("expected safe error without partial results")
				}
				return
			}
			unit := "MiB/s"
			if mode == "hidden" {
				unit = "KiB/s"
			}
			if !strings.Contains(body, `data-derived-unit="`+unit+`"`) || strings.Count(body, `class="hit"`) != int(wantReads)+1 {
				t.Errorf("expected all visible results in %s", unit)
			}
		})
	}
}

func TestDerivedScalarPages(t *testing.T) {
	desc := fixtureSource(t)
	other := testSource(t, "second", "replacement")
	for _, tc := range []struct {
		mode  string
		pages int32
	}{
		{"overlap", 2}, {"source", 2}, {"cancel", 2}, {"queued", 0}, {"full", 128}, {"limit", 128},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls atomic.Int32
			endpoint := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set(source.IDHeader, desc.ID)
				if r.URL.Path != "/api/v1/metrics/x/history" {
					http.Error(w, "SECRET", 400)
					return
				}
				cursor := r.URL.Query().Get("cursor")
				page, _ := strconv.Atoi(cursor)
				if page > 0 {
					switch tc.mode {
					case "source":
						w.Header().Set(source.IDHeader, other.ID)
						w.WriteHeader(409)
						return
					case "cancel":
						cancel()
						<-r.Context().Done()
						return
					case "overlap":
						page = 0
					}
				}
				point := func(i int) string {
					return fmt.Sprintf(`{"timestamp":"2026-01-01T00:00:%02d.%03dZ","type":"gauge","value":%d}`, i/1000, i%1000, i)
				}
				var records []string
				for i := range 25 {
					records = append(records, point(3200-page*25-i))
				}
				next := strconv.Itoa(page + 1)
				if page == 127 && tc.mode == "full" {
					next = ""
				}
				fmt.Fprintf(w, `{"at_start":null,"at_end":%s,"records":[%s],"next":%q}`, point(3200), strings.Join(records, ","), next)
			})
			endpoint.Timeout = &config.Duration{Duration: 5 * time.Second}
			if tc.mode == "queued" {
				endpoint.Timeout.Duration = 20 * time.Millisecond
			}
			graph := config.Graph{Name: "Page", Metric: config.MetricList{"x"}, Derived: &config.Derived{Precision: new(0)}}
			var out bytes.Buffer
			d := diagnosticDirectory(t, &out, "info", endpoint, graph)
			if tc.mode == "queued" {
				for range cap(d.dynamicSlots) {
					d.dynamicSlots <- struct{}{}
				}
			}
			response := httptest.NewRecorder()
			path := "/agents/east/panels/Page?source=" + desc.ID + "&" + rateQuery
			d.Handler().ServeHTTP(response, httptest.NewRequestWithContext(ctx, "GET", path, nil))
			body := response.Body.String()
			if calls.Load() != tc.pages || strings.Contains(body, `class="chart"`) != (tc.mode == "full") {
				t.Errorf("got %d calls, chart=%t", calls.Load(), strings.Contains(body, `class="chart"`))
			}
			if tc.mode == "source" && (response.Code != 409 || response.Header().Get(source.IDHeader) != other.ID) {
				t.Error("did not invalidate source")
			}
			if tc.mode == "limit" && !strings.Contains(body, "shorter range") {
				t.Error("missing range notice")
			}
			if tc.mode == "full" && (!strings.Contains(body, "min 1<") || !strings.Contains(body, "current 3200<")) {
				t.Error("missing first or last value")
			}
			if tc.mode == "overlap" {
				checkDiagnostics(t, out.String(), "operation=history metric=x event=agent_request_failed cause=invalid_response")
			} else {
				checkDiagnostics(t, out.String())
			}
		})
	}
}
