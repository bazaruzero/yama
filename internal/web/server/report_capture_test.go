package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	settings "github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func requestedWindow(r *http.Request) timeRange {
	q := r.URL.Query()
	a, _ := time.Parse(time.RFC3339Nano, q.Get("from"))
	b, _ := time.Parse(time.RFC3339Nano, q.Get("to"))
	return timeRange{from: a, to: b}
}

// Rows are in write order. Every cursor uses the same cutoffs, even when
// a numeric/text pair at one timestamp straddles two pages.
func walkPage(r *http.Request, rows []chartReading) tableFixturePage {
	window := requestedWindow(r)
	after := func(t time.Time) int {
		return sort.Search(len(rows), func(i int) bool { return rows[i].At.After(t) })
	}
	start, end := after(window.from), after(window.to)
	p := tableFixturePage{Records: []chartReading{}}
	if start > 0 {
		p.Start = &rows[start-1]
	}
	if end > 0 {
		p.End = &rows[end-1]
	}
	n, _ := strconv.Atoi(r.URL.Query().Get("cursor"))
	for i := end - 1 - n; i >= start; i-- {
		if len(p.Records) == 25 {
			p.Next = strconv.Itoa(n + 25)
			break
		}
		p.Records = append(p.Records, rows[i])
	}
	return p
}

func TestWalkReportPrecision(t *testing.T) {
	for _, want := range []int{3201, 5760} {
		t.Run(strconv.Itoa(want), func(t *testing.T) {
			g := config.Graph{Name: "Blocking", Metric: config.MetricList{"blocked"}, Derived: &config.Derived{Precision: new(0)}}
			rows := []chartReading{{chartTime(-1), "text", "before"}}
			for i := 1; i <= want; i++ {
				rows = append(rows, chartReading{chartTime(i * 15), "gauge", 0})
			}
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/metrics/blocked/history" {
					t.Errorf("precision-only chart requires typed history, got %s", r.URL.Path)
				}
				json.NewEncoder(w).Encode(walkPage(r, rows))
			})
			var log bytes.Buffer
			s.log, _ = logging.New(settings.LogConfig{Level: "debug", Format: "json"}, "ops", &log)
			full := timeRange{from: chartTime(0), to: chartTime(want * 15)}
			count, zeros, pieces := 0, 0, 0
			next := full.from
			meta, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(piece timeRange, e reportEvidence) error {
				pieces++
				if piece.from != next || piece.from.After(piece.to) {
					t.Fatalf("non-contiguous piece %+v, want start %s", piece, next)
				}
				next = piece.to.Add(time.Nanosecond)
				for _, pt := range e.Chart.Inputs["blocked"] {
					count++
					if pt.Timestamp != chartTime(count*15) || pt.Timestamp.Before(piece.from) || pt.Timestamp.After(piece.to) {
						t.Fatalf("point %d has wrong date %s in %+v", count, pt.Timestamp, piece)
					}
					if pt.Value == 0 {
						zeros++
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if count != want || zeros != want || pieces < 2 || next != full.to.Add(time.Nanosecond) {
				t.Fatalf("count=%d zeros=%d pieces=%d next=%s", count, zeros, pieces, next)
			}
			if meta == nil || len(meta.Inputs) != 0 {
				t.Fatal("retained chart history in metadata")
			}
			checkDiagnostics(t, log.String(), "event=agent_request operation=history metric=blocked result=success")
		})
	}
}

func TestWalkReportSplitTypedAndTable(t *testing.T) {
	full := timeRange{from: chartTime(0), to: chartTime(60)}
	cut := chartTime(30)
	for _, table := range []bool{false, true} {
		for _, failure := range []string{"", "conflict", "cutoff", "type"} {
			if table && failure == "type" {
				continue
			}
			t.Run(fmt.Sprintf("table=%t/%s", table, failure), func(t *testing.T) {
				g := config.Graph{Name: "Readings", Table: table, Metric: config.MetricList{"reading"}}
				rows := []chartReading{{chartTime(-2), "gauge", 91.0}, {chartTime(0), "gauge", 92.0}}
				if table {
					rows = rows[:1]
				} else {
					g.Derived = &config.Derived{Precision: new(0)}
				}
				for i := 1; i <= 60; i++ {
					if table && (i == 6 || i == 30) {
						rows = append(rows, chartReading{chartTime(i), "text", "tied"})
					}
					kind := "gauge"
					if failure == "type" && i > 30 {
						kind = "counter"
					}
					rows = append(rows, chartReading{chartTime(i), kind, float64(i)})
				}
				var left, right, rejected atomic.Int32
				s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
					at := requestedWindow(r)
					first := r.URL.Query().Get("cursor") == ""
					p := walkPage(r, rows)
					switch {
					case at == full && !first:
						rejected.Add(1)
						w.WriteHeader(http.StatusUnprocessableEntity)
						return
					case at == full:
					case at.from == cut && at.to == full.to:
						right.Add(1)
						if failure == "cutoff" {
							p.Start = &chartReading{cut, "gauge", 3000}
						}
					case at.from == full.from && at.to == cut:
						left.Add(1)
					default:
						t.Errorf("incorrect split bounds %+v", at)
					}
					if failure == "conflict" && at != full && !first {
						w.Header().Set(source.IDHeader, chartHost)
						w.WriteHeader(http.StatusConflict)
						return
					}
					json.NewEncoder(w).Encode(p)
				})
				var got []chartReading
				_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(piece timeRange, e reportEvidence) error {
					if table {
						for _, pt := range e.Table.Metrics["reading"] {
							got = append(got, chartReading{pt.Timestamp, pt.Type, pt.Value})
						}
					} else {
						for _, pt := range e.Chart.Inputs["reading"] {
							got = append(got, chartReading{pt.Timestamp, "gauge", pt.Value})
						}
					}
					return nil
				})
				switch failure {
				case "conflict":
					if _, ok := errors.AsType[*agent.SourceConflict](err); !ok {
						t.Fatalf("lost late conflict: %v", err)
					}
				case "cutoff", "type":
					if err == nil || errors.Is(err, agent.ErrDynamicRange) {
						t.Fatalf("did not detect %s mismatch: %v", failure, err)
					}
				default:
					if err != nil {
						t.Fatal(err)
					}
					if table {
						slices.Reverse(got)
					} else {
						rows = rows[1:]
					}
					if !slices.Equal(got, rows) || rejected.Load() != 1 || left.Load() != 2 || right.Load() != 2 {
						t.Fatalf("lost or repeated readings across split: got %d want %d, retries %d/%d/%d", len(got), len(rows), rejected.Load(), left.Load(), right.Load())
					}
				}
			})
		}
	}
}

func TestWalkReportBoundsPlainSeriesBeforeRequest(t *testing.T) {
	full := timeRange{from: chartTime(0), to: chartTime(30 * 86400)}
	g := config.Graph{Name: "Load", Metric: config.MetricList{"a", "b"}, Thresholds: []config.Threshold{{Metric: "limit"}}}
	threshold := chartFixture{metrics: map[string][]chartReading{"limit": {{chartTime(-1), "gauge", 42}}}}
	var calls atomic.Int32
	s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/metrics/limit/history" {
			threshold.serve(w, r)
			return
		}
		n := calls.Add(1)
		bounds := requestedWindow(r)
		if !strings.HasSuffix(r.URL.Path, "/data") || bounds.to.Sub(bounds.from) > 8*time.Hour {
			t.Errorf("series request %d: %s, %s to %s", n, r.URL.Path, bounds.from, bounds.to)
		}
		// The agent accepts even an oversized request. Return readings at
		// both inclusive edges so a duplicate or gap is visible in the capture.
		json.NewEncoder(w).Encode([]agent.Point{{Timestamp: bounds.from, Value: 1}, {Timestamp: bounds.to, Value: 2}})
	})
	next, pieces := full.from, 0
	_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(piece timeRange, e reportEvidence) error {
		if piece.from != next || piece.to.Before(piece.from) {
			t.Fatalf("piece %+v, expected start %s", piece, next)
		}
		for _, name := range g.Metric {
			points := e.Chart.Inputs[name]
			if len(points) != 2 || points[0].Timestamp != piece.from || points[1].Timestamp != piece.to {
				t.Fatalf("%s lost a boundary in %+v: %v", name, piece, points)
			}
		}
		if limit := e.Chart.Gauges["limit"]; len(limit) != 1 || limit[0].Value != 42 {
			t.Fatalf("lost sampled threshold in %+v: %v", piece, limit)
		}
		next = piece.to.Add(time.Nanosecond)
		pieces++
		return nil
	})
	if err != nil || next != full.to.Add(time.Nanosecond) || int(calls.Load()) != pieces*len(g.Metric) {
		t.Fatalf("requests=%d pieces=%d next=%s err=%v", calls.Load(), pieces, next, err)
	}
}

func TestWalkReportOSAndSeries(t *testing.T) {
	full := timeRange{from: chartTime(0), to: chartTime(10)}
	cut := chartTime(5)
	after := cut.Add(time.Nanosecond)
	for _, scenario := range []string{"series", "OS", "host change", "group change", "unverified rejection"} {
		t.Run(scenario, func(t *testing.T) {
			os := scenario != "series" && scenario != "unverified rejection"
			g := config.Graph{Name: "Memory", OS: os, Metric: config.MetricList{"memory.used"}}
			f := chartFixture{metrics: map[string][]chartReading{}}
			want := []time.Time{full.from, cut, after, full.to}
			for _, at := range want {
				f.os = append(f.os, osmetrics.Sample{Timestamp: at, Values: map[string]float64{"memory.used": 0}})
				f.metrics["memory.used"] = append(f.metrics["memory.used"], chartReading{at, "gauge", 0})
			}
			var calls atomic.Int32
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				switch at := requestedWindow(r); at {
				case full:
					if scenario == "unverified rejection" {
						w.Header().Del(source.IDHeader)
					}
					w.WriteHeader(http.StatusUnprocessableEntity)
					return
				case timeRange{from: full.from, to: cut}:
				case timeRange{from: after, to: full.to}:
					if scenario == "host change" {
						w.Header().Set("Yama-OS-Host-ID", strings.Repeat("a", 64))
						w.WriteHeader(http.StatusConflict)
						return
					}
					if scenario == "group change" {
						w.WriteHeader(http.StatusNotFound)
						return
					}
				default:
					t.Errorf("unexpected bounds %+v", at)
				}
				f.serve(w, r)
			})
			var times []time.Time
			_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{State: "enabled", HostID: chartHost}, func(piece timeRange, e reportEvidence) error {
				for _, pt := range e.Chart.OS {
					times = append(times, pt.Timestamp)
				}
				for _, pt := range e.Chart.Inputs["memory.used"] {
					times = append(times, pt.Timestamp)
				}
				return nil
			})
			switch scenario {
			case "unverified rejection":
				if !errors.Is(err, agent.ErrSourceMismatch) || calls.Load() != 1 {
					t.Fatalf("unverified source retried or misclassified: %v", err)
				}
			case "host change":
				if _, ok := errors.AsType[*agent.HostConflict](err); !ok {
					t.Fatalf("lost host conflict: %v", err)
				}
			case "group change":
				if !errors.Is(err, agent.HTTPStatusError(404)) {
					t.Fatalf("lost inconsistent OS state: %v", err)
				}
			default:
				if err != nil || !slices.Equal(times, want) || calls.Load() != 3 {
					t.Fatalf("times=%v calls=%d err=%v", times, calls.Load(), err)
				}
			}
		})
	}
}

func TestWalkReportThresholdStatusAndOmissions(t *testing.T) {
	full := timeRange{from: chartTime(0), to: chartTime(1000)}
	g := config.Graph{Name: "Family", Family: "items", StatusMetric: "status", OmittedMetric: "omitted", Thresholds: []config.Threshold{{Metric: "limit"}, {Metric: "limit"}}}
	for _, lateFailure := range []bool{false, true} {
		t.Run(fmt.Sprintf("late failure=%t", lateFailure), func(t *testing.T) {
			rows := map[string][]chartReading{
				"status":  {{chartTime(-3), "text", dynamic.StatusPartialPrivileges}, {chartTime(751), "text", "SECRET"}},
				"omitted": {{chartTime(-3), "gauge", 13}},
				"limit":   {{chartTime(-3), "gauge", 42}},
			}
			for i := 1; i <= 1000; i++ {
				rows["omitted"] = append(rows["omitted"], chartReading{chartTime(i), "gauge", 0})
				rows["limit"] = append(rows["limit"], chartReading{chartTime(i), "gauge", i})
			}
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == dynamicTestRoute {
					chartFixture{}.serve(w, r)
					return
				}
				name, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/v1/metrics/"), "/")
				if name == "omitted" && lateFailure && requestedWindow(r).from.After(full.from) {
					http.Error(w, "SECRET", 500)
					return
				}
				json.NewEncoder(w).Encode(walkPage(r, rows[name]))
			})
			var counts, limits, pieces int
			var status []reportStatus
			_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(piece timeRange, e reportEvidence) error {
				d := e.Chart
				if pieces == 0 && (len(d.Gauges["limit"]) == 0 || d.Gauges["limit"][0] != (agent.Point{Timestamp: full.from, Value: 42})) {
					t.Fatal("lost setting opening")
				}
				pieces++
				for _, p := range d.Gauges["limit"] {
					if p.Value == float64(limits+1) && p.Timestamp == chartTime(limits+1) {
						limits++
					}
				}
				for _, p := range d.Omissions {
					if lateFailure {
						t.Fatal("retained a partially failed omission history")
					}
					if p.Value == 0 && p.Timestamp == chartTime(counts+1) {
						counts++
					}
				}
				for _, p := range d.Status {
					if len(status) == 0 || p != status[len(status)-1] {
						status = append(status, p)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(status, []reportStatus{{chartTime(-3), dynamic.StatusPartialPrivileges}, {chartTime(751), ""}}) || pieces < 2 || limits != 1000 || !lateFailure && counts != 1000 {
				t.Fatalf("counts=%d limits=%d pieces=%d status=%v", counts, limits, pieces, status)
			}
		})
	}
}

func TestWalkReportFamilyPrivacy(t *testing.T) {
	full := timeRange{from: chartTime(0), to: chartTime(10)}
	for _, test := range []string{"rank", "total", "change", "named"} {
		t.Run(test, func(t *testing.T) {
			g := config.Graph{Name: "Series", Family: "items", FamilyLines: true, IdentityKeys: true}
			f := chartFixture{metrics: map[string][]chartReading{}, families: map[string][]dynamic.Snapshot{}}
			if test == "change" || test == "named" {
				g.Derived = &config.Derived{Lookback: 5 * time.Second}
				if test == "named" {
					g.Family = ""
					g.Metric = config.MetricList{"items"}
				}
				for i, sec := range []int{-5, 0, 5, 7, 10} {
					v := float64(9898912 + i)
					f.families["items"] = append(f.families["items"], dynamic.Snapshot{Timestamp: chartTime(sec), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "db", Value: v}}})
					f.metrics["items"] = append(f.metrics["items"], chartReading{chartTime(sec), "gauge", v})
				}
			} else {
				g.Delta = true
				g.SumMembers = test == "total"
				g.ResetFamily = "reset"
				if test == "rank" {
					g.Rank = &config.FamilyRank{By: "max", Limit: 1, Contains: "public"}
				}
				for i, sec := range []int{0, 5, 10} {
					label := "early"
					if sec == 10 {
						label = "public"
					}
					f.families["items"] = append(f.families["items"], dynamic.Snapshot{Timestamp: chartTime(sec), ValueType: dynamic.Counter, Observations: []dynamic.Observation{
						{Key: "v1:a::" + label, Value: float64(9812345 + i*2)},
						{Key: "v1:b::SECRET", Value: float64(777888 + i*5)},
					}})
				}
				f.families["reset"] = []dynamic.Snapshot{{Timestamp: chartTime(10), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "v1:b::SECRET", Value: 1800000009}}}}
			}
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if piece := requestedWindow(r); piece.from.Before(chartTime(5)) && piece.to.After(chartTime(5)) {
					if test == "named" {
						w.WriteHeader(422)
					} else {
						refuseDynamicHistory(w)
					}
					return
				}
				f.serve(w, r)
			})
			var raw bytes.Buffer
			pieces := 0
			var values []float64
			var gaps []time.Time
			meta, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(piece timeRange, e reportEvidence) error {
				pieces++
				if piece.from.Before(full.from) || piece.to.After(full.to) {
					t.Fatal("leaked lead-in period")
				}
				d := e.Chart
				switch test {
				case "named":
					for _, pt := range d.Changes["items"].Values {
						values = append(values, pt.Value)
					}
					gaps = append(gaps, d.Changes["items"].Missing...)
				case "total":
					for _, pt := range d.Family.Totals {
						if pt.Valid {
							values = append(values, pt.Value)
						}
						if pt.At == full.to && (!pt.Reset || !pt.Partial) {
							t.Fatal("missed a tied reset in second block")
						}
					}
				default:
					for _, frame := range d.Family.Frames {
						if frame.Reset {
							continue
						}
						if len(frame.Missing) > 0 {
							gaps = append(gaps, frame.Sample.Timestamp)
							continue
						}
						for _, obs := range frame.Sample.Observations {
							values = append(values, obs.Value)
						}
					}
				}
				return json.NewEncoder(&raw).Encode(d)
			})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(raw.String(), "SECRET") || strings.Contains(raw.String(), "777888") || strings.Contains(raw.String(), "989891") || strings.Contains(raw.String(), chartTime(-5).Format(time.RFC3339Nano)) {
				t.Fatalf("leaked private inputs: %s", &raw)
			}
			if pieces < 2 || meta == nil || meta.Family != nil {
				t.Fatal("retained whole history")
			}
			switch test {
			case "rank":
				if !meta.keys["v1:a::"] || len(meta.keys) != 1 || !slices.Equal(values, []float64{9812345, 9812347, 9812349}) || !strings.Contains(raw.String(), "early") {
					t.Fatalf("lost eligible identity across blocks: %s", &raw)
				}
			case "total":
				if !meta.keys["Total"] || !slices.Equal(values, []float64{7, 2}) || strings.Contains(raw.String(), "v1:") {
					t.Fatalf("invalid totals: %s", &raw)
				}
			default:
				if !slices.Equal(values, []float64{1, 1, 2}) || !slices.Equal(gaps, []time.Time{chartTime(7)}) {
					t.Fatalf("invalid changes: %s", &raw)
				}
			}
		})
	}
}

func TestWalkReportStopsAtCallback(t *testing.T) {
	full := timeRange{from: chartTime(0), to: chartTime(10)}
	g := config.Graph{Name: "Series", Metric: config.MetricList{"value"}}
	s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		at := requestedWindow(r)
		switch {
		case at == full:
			w.WriteHeader(422)
		case at.from == full.from:
			fmt.Fprint(w, "[]")
		default:
			t.Error("continued after failed callback")
		}
	})
	var log bytes.Buffer
	s.log, _ = logging.New(settings.LogConfig{Level: "debug", Format: "text"}, "ops", &log)
	_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(timeRange, reportEvidence) error { return agent.ErrDynamicRange })
	if !errors.Is(err, agent.ErrDynamicRange) {
		t.Fatalf("lost callback error: %v", err)
	}
	checkDiagnostics(t, log.String(), "event=agent_request operation=series metric=value result=canceled")
}

func TestWalkReportSeparateSettingAndMetric(t *testing.T) {
	// The same name can be a required counter and an incompatible optional
	// threshold. Failure of the setting must not erase later observations.
	g := config.Graph{Name: "Count", Metric: config.MetricList{"load"}, Derived: &config.Derived{Precision: new(0)}, Thresholds: []config.Threshold{{Metric: "load"}}}
	full := timeRange{from: chartTime(0), to: chartTime(10)}
	f := chartFixture{metrics: map[string][]chartReading{"load": {{chartTime(0), "counter", 10}, {chartTime(6), "counter", 17}}}}
	s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		if requestedWindow(r) == full {
			w.WriteHeader(422)
			return
		}
		f.serve(w, r)
	})
	var values []float64
	_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(piece timeRange, e reportEvidence) error {
		if len(e.Chart.Gauges["load"]) != 0 {
			t.Fatal("accepted a counter as a sampled setting")
		}
		for _, p := range e.Chart.Inputs["load"] {
			values = append(values, p.Value)
		}
		return nil
	})
	if err != nil || !slices.Equal(values, []float64{10, 17}) {
		t.Fatalf("counter values=%v, err=%v", values, err)
	}
}

func TestWalkReportNanosecondOpening(t *testing.T) {
	start := chartTime(0)
	full := timeRange{from: start, to: start.Add(time.Nanosecond)}
	g := config.Graph{Name: "Lines", Metric: config.MetricList{"load"}, Thresholds: []config.Threshold{{Metric: "threshold"}}}
	for _, scenario := range []string{"opening", "stale", "mismatch"} {
		t.Run(scenario, func(t *testing.T) {
			rows := []chartReading{{chartTime(-1), "gauge", 20}}
			if scenario != "stale" {
				rows = append(rows, chartReading{start, "gauge", 25})
			}
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/data") {
					if requestedWindow(r) == full {
						w.WriteHeader(422)
						return
					}
					fmt.Fprint(w, "[]")
					return
				}
				p := walkPage(r, rows)
				if scenario == "mismatch" && requestedWindow(r) == full {
					p.Start = &chartReading{start, "gauge", 77}
					p.End = p.Start
				}
				json.NewEncoder(w).Encode(p)
			})
			var n int
			_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(piece timeRange, e reportEvidence) error {
				n++
				points := e.Chart.Gauges["threshold"]
				if scenario == "mismatch" {
					if len(points) != 0 {
						t.Errorf("retained inconsistent setting: %v", points)
					}
					return nil
				}
				want := 25.0
				if scenario == "stale" {
					want = 20
				}
				if len(points) != 1 || points[0] != (agent.Point{Timestamp: start, Value: want}) {
					t.Errorf("opening for %+v: %v", piece, points)
				}
				return nil
			})
			if err != nil || n != 2 {
				t.Fatalf("pieces=%d err=%v", n, err)
			}
		})
	}
}

func TestWalkReportScratchLimit(t *testing.T) {
	dir := t.TempDir()
	reportTemp(t, dir)
	g := config.Graph{Name: "Rank", Family: "items", Rank: &config.FamilyRank{By: "max", Limit: 1, Contains: "keep"}}
	full := timeRange{from: chartTime(0), to: chartTime(10)}
	f := chartFixture{families: map[string][]dynamic.Snapshot{"items": {
		{Timestamp: chartTime(4), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "keep", Value: 42}}},
		{Timestamp: chartTime(8), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "keep", Value: 43}}},
	}}}
	s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		if requestedWindow(r) == full {
			refuseDynamicHistory(w)
			return
		}
		f.serve(w, r)
	})
	var out bytes.Buffer
	s.log, _ = logging.New(settings.LogConfig{Level: "debug", Format: "json"}, "ops", &out)
	s.cfg.Export.MaxSize = 1
	published := 0
	_, err := s.walkReport(t.Context(), g, full, fixtureSource(t).ID, agent.OSState{}, func(timeRange, reportEvidence) error {
		published++
		return nil
	})
	if !errors.Is(err, errReportScratch) || errors.Is(err, errReportSize) || published != 0 {
		t.Fatalf("expected independent scratch refusal before publication, got %v, blocks=%d", err, published)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("scratch files remained: %v %v", files, err)
	}
	checkDiagnostics(t, out.String(), "event=agent_request operation=family result=canceled")
}

func TestReportSourceDeadlineDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name          string
		export, agent time.Duration
		message       string
		records       []string
	}{
		{"export first", 100 * time.Millisecond, 5 * time.Second, "export.timeout", []string{
			"event=agent_request operation=source result=canceled",
		}},
		{"agent first", 5 * time.Second, 100 * time.Millisecond, "agent request timed out", []string{
			"event=agent_request operation=source result=failure cause=timeout",
			"event=agent_request_failed operation=source cause=timeout",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ep := testEndpoint(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/source" {
					t.Errorf("unexpected request %s", r.URL.Path)
				}
				<-r.Context().Done()
			})
			ep.Timeout = &config.Duration{Duration: tc.agent}
			cfg := config.SystemConfig{Agents: map[string]config.AgentConfig{"east": ep}}
			cfg.Export.Timeout = &config.Duration{Duration: tc.export}
			var out bytes.Buffer
			log, _ := logging.New(settings.LogConfig{Level: "debug", Format: "json"}, "ops", &out)
			d, err := NewDirectory(cfg, nil, log)
			if err != nil {
				t.Fatal(err)
			}
			w := postReport(t.Context(), d.Handler(), comparisonRoute, comparisonRequest(fixtureSource(t).ID, endA, endB))
			if w.Code != http.StatusGatewayTimeout || !strings.Contains(w.Body.String(), tc.message) || w.Header().Get("Content-Disposition") != "" {
				t.Fatalf("expected 504 with %q and no attachment, got %d %s", tc.message, w.Code, w.Body.String())
			}
			checkDiagnostics(t, out.String(), tc.records...)
		})
	}
}

func TestWalkReportDeadlineDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		operation    string
		agentTimeout bool
	}{
		{"family", false}, {"series", false}, {"os_history", false}, {"series", true},
	} {
		t.Run(fmt.Sprintf("%s/agent_timeout=%t", tc.operation, tc.agentTimeout), func(t *testing.T) {
			g := config.Graph{Name: "Load", Metric: config.MetricList{"memory.used"}, OS: tc.operation == "os_history"}
			if tc.operation == "family" {
				g.Metric = nil
				g.Family = "items"
			}
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
			var out bytes.Buffer
			s.log, _ = logging.New(settings.LogConfig{Level: "debug", Format: "json"}, "ops", &out)
			ctx := t.Context()
			if tc.agentTimeout {
				s.cfg.Agent.Timeout = &config.Duration{Duration: 50 * time.Millisecond}
			} else {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 50*time.Millisecond)
				defer cancel()
			}
			_, err := s.walkReport(ctx, g, timeRange{from: chartTime(0), to: chartTime(10)}, fixtureSource(t).ID, agent.OSState{State: "enabled", HostID: chartHost}, func(timeRange, reportEvidence) error {
				t.Fatal("published unverified evidence")
				return nil
			})
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected timeout, got %v", err)
			}
			if tc.agentTimeout {
				checkDiagnostics(t, out.String(), "event=agent_request operation=series result=failure cause=timeout", "event=agent_request_failed operation=series cause=timeout")
			} else {
				checkDiagnostics(t, out.String(), "event=agent_request operation="+tc.operation+" result=canceled")
			}
		})
	}
}
