package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	settings "github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

type tableFixturePage struct {
	Start   *chartReading  `json:"at_start"`
	End     *chartReading  `json:"at_end"`
	Records []chartReading `json:"records"`
	Next    string         `json:"next"`
}

func firstTablePage() tableFixturePage {
	p := tableFixturePage{Start: &chartReading{chartTime(-1), "text", "<old>"}, Next: "secret-agent-cursor"}
	for i := 30; i >= 6; i-- {
		p.Records = append(p.Records, chartReading{chartTime(i), "gauge", 0.0})
	}
	p.End = &p.Records[0]
	return p
}

// Round-trip through the attachment. An offline renderer has no agent client.
func savedTable(t *testing.T, g config.Graph, serve http.HandlerFunc) *reportTable {
	t.Helper()
	s := chartServer(t, g, serve)
	captured, err := s.captureTable(t.Context(), g, chartTime(0), chartTime(30), fixtureSource(t).ID, chartHost)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(captured)
	if err != nil || strings.Contains(string(raw), "secret-agent-cursor") {
		t.Fatal("could not save history without agent cursor", err)
	}
	var saved reportTable
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	return &saved
}

func historyPageAt(t *testing.T, saved *reportTable, name string, from, to time.Time, page int) tableFixturePage {
	t.Helper()
	raw, err := saved.history(name, from, to, page)
	if err != nil {
		t.Fatal(err)
	}
	var got tableFixturePage
	if err := json.Unmarshal(raw, &got); err != nil || got.Records == nil {
		t.Fatalf("invalid history page %s: %v", raw, err)
	}
	return got
}

func TestReportTable(t *testing.T) {
	g := config.Graph{Name: "State", Table: true, Metric: config.MetricList{"role", "missing"}, MetricLabels: map[string]string{"role": "Role"}}
	first := firstTablePage()
	tie := chartReading{chartTime(6), "text", ""}
	last := chartReading{chartTime(2), "counter", 1.0}
	saved := savedTable(t, g, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("from") != chartTime(0).Format(time.RFC3339Nano) || q.Get("to") != chartTime(30).Format(time.RFC3339Nano) {
			t.Error("wrong history bounds")
		}
		p := first
		switch r.URL.Path {
		case "/api/v1/metrics/role/history":
			switch q.Get("cursor") {
			case "":
			case first.Next:
				p.Records, p.Next = []chartReading{tie, last}, ""
			default:
				t.Error("wrong agent cursor")
				w.WriteHeader(400)
				return
			}
		case "/api/v1/metrics/missing/history":
			p = tableFixturePage{Records: []chartReading{}}
		default:
			t.Error("unexpected read")
			w.WriteHeader(400)
			return
		}
		json.NewEncoder(w).Encode(p)
	})
	page := historyPageAt(t, saved, "role", chartTime(0), chartTime(30), 0)
	if len(page.Records) != 25 || *page.Start != *first.Start || *page.End != *first.End || page.Next != "1" || page.Records[24] != first.Records[24] {
		t.Fatalf("wrong first page %+v", page)
	}
	page = historyPageAt(t, saved, "role", chartTime(0), chartTime(30), 1)
	if len(page.Records) != 2 || page.Records[0] != tie || page.Records[1] != last || page.Next != "" || *page.Start != *first.Start || *page.End != *first.End {
		t.Fatalf("wrong final page %+v", page)
	}
	page = historyPageAt(t, saved, "role", chartTime(2), chartTime(6), 0)
	if *page.Start != last || *page.End != first.Records[24] || len(page.Records) != 2 || page.Records[1] != tie {
		t.Fatalf("lost tied values or exact cutoffs %+v", page)
	}
	page = historyPageAt(t, saved, "role", chartTime(6), chartTime(7).Add(-time.Nanosecond), 0)
	if *page.Start != first.Records[24] || *page.End != *page.Start || len(page.Records) != 0 {
		t.Fatalf("repeated or lost the opening value %+v", page)
	}
	reader := &Server{now: time.Now}
	view := reader.replayTable(saved, panelView{Graph: g, from: chartTime(0), to: chartTime(2).Add(-time.Nanosecond)})
	if view.State != stateTable || len(view.Table.Rows) != 2 || view.Table.Rows[0].Label != "Role" || view.Table.Rows[0].Reading.Value != "<old>" || view.Table.Rows[0].Timestamp != chartTime(-1).Format(time.RFC3339Nano) || view.Table.Rows[1].Reading != nil {
		t.Fatalf("wrong opening table %+v", view.Table)
	}
	page = historyPageAt(t, saved, "missing", chartTime(0), chartTime(30), 0)
	if page.Start != nil || page.End != nil || len(page.Records) != 0 {
		t.Fatalf("invented readings %+v", page)
	}
	for _, n := range []int{-1, 2, math.MaxInt} {
		if _, err := saved.history("role", chartTime(0), chartTime(30), n); err == nil {
			t.Errorf("accepted invalid page %d", n)
		}
	}
	if _, err := saved.history("other", chartTime(0), chartTime(30), 0); err == nil {
		t.Fatal("accepted unknown metric")
	}
	for _, bounds := range [][2]int{{-1, 10}, {0, 31}, {1, 1}, {2, 1}} {
		from, to := chartTime(bounds[0]), chartTime(bounds[1])
		_, err := saved.history("role", from, to, 0)
		got := reader.replayTable(saved, panelView{Graph: g, from: from, to: to})
		if err == nil || got.Table != nil {
			t.Errorf("accepted invalid selection %v", bounds)
		}
	}
}

func TestReportTableRecords(t *testing.T) {
	g := recordsGraph()
	done := strings.Replace(recordDone, "<state>", "changed", 1)
	f := chartFixture{metrics: map[string][]chartReading{"work": {{chartTime(-1), "text", recordCurrent}, {chartTime(10), "text", done}}}}
	saved := savedTable(t, g, f.serve)
	reader := &Server{now: time.Now}
	view := panelView{Graph: g, from: chartTime(0), to: chartTime(9)}
	before := reader.replayTable(saved, view).Table.Rows[0]
	view.to = chartTime(10)
	after := reader.replayTable(saved, view).Table.Rows[0]
	if len(before.Records.Rows) != 2 || before.Records.Fields[2].Name != "<state>" || len(after.Records.Rows) != 0 || after.Records.Fields[2].Name != "changed" || after.Timestamp != chartTime(10).Format(time.RFC3339Nano) {
		t.Fatal("did not replay the snapshot's own schema or recorded time")
	}
	page := historyPageAt(t, saved, "work", chartTime(5), chartTime(15), 0)
	if page.Start.Value != recordCurrent || page.End.Value != done || len(page.Records) != 1 || page.Records[0].Value != done {
		t.Fatal("saved snapshots lost their typed envelopes")
	}
	f.metrics["work"] = []chartReading{{chartTime(3), "text", "malformed"}, {chartTime(10), "text", done}}
	s := chartServer(t, g, f.serve)
	if data, err := s.captureTable(t.Context(), g, chartTime(0), chartTime(30), fixtureSource(t).ID, chartHost); data != nil || err == nil {
		t.Fatal("accepted an invalid intermediate snapshot")
	}
}

func TestReportTableOS(t *testing.T) {
	g := config.Graph{Name: "Host", Table: true, OS: true, Metric: config.MetricList{"host.memory", "host.fqdn"}}
	saved := savedTable(t, g, func(w http.ResponseWriter, r *http.Request) {
		p := &chartReading{chartTime(-1), "gauge", 2048.0}
		switch r.URL.Path {
		case "/api/v1/os/info/host.memory/history":
		case "/api/v1/os/info/host.fqdn/history":
			p.Type, p.Value = "text", "db"
		default:
			t.Error("unexpected OS route")
		}
		json.NewEncoder(w).Encode(tableFixturePage{Start: p, End: p, Records: []chartReading{}})
	})
	reader := &Server{now: time.Now}
	view := panelView{Graph: g, from: chartTime(0), to: chartTime(10)}
	rows := reader.replayTable(saved, view).Table.Rows
	if rows[0].Reading.Value != "2 KiB" || rows[1].Reading.Value != "db (short hostname)" {
		t.Fatalf("wrong OS display %+v", rows)
	}
	page := historyPageAt(t, saved, "host.memory", chartTime(1), chartTime(8), 0)
	if page.End.Value != 2048.0 {
		t.Fatal("formatting mutated the stored OS value")
	}
	disabled := savedTable(t, g, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) })
	if got := reader.replayTable(disabled, view); got.State != stateDynamicUnavailable || got.Message != "OS metric group disabled." || got.Table != nil {
		t.Fatal("disabled OS group appeared as an empty table")
	}
}

func TestReportTableLaterPageFailure(t *testing.T) {
	for _, failure := range []string{"source", "host", "disabled", "failed", "limit", "too large", "opening", "closing", "overlap", "reversal", "third tie"} {
		t.Run(failure, func(t *testing.T) {
			g := config.Graph{Name: "State", Table: true, Metric: config.MetricList{"m"}}
			if failure == "host" || failure == "disabled" {
				g.OS, g.Metric[0] = true, "host.memory"
			}
			first := firstTablePage()
			first.Start = nil
			s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
				if failure == "limit" && requestedWindow(r).from.After(chartTime(0)) {
					// Even the smallest subrange containing the last write fails.
					w.WriteHeader(http.StatusUnprocessableEntity)
					return
				}
				p := first
				if r.URL.Query().Get("cursor") != "" {
					p.Records, p.Next = []chartReading{{chartTime(5), "gauge", 1}}, ""
					switch failure {
					case "source":
						w.Header().Set(source.IDHeader, strings.Repeat("f", 64))
						w.WriteHeader(409)
						return
					case "host":
						w.Header().Set("Yama-OS-Host-ID", strings.Repeat("a", 64))
						w.WriteHeader(409)
						return
					case "disabled":
						w.WriteHeader(404)
						return
					case "failed":
						w.WriteHeader(500)
						return
					case "limit":
						w.WriteHeader(422)
						return
					case "too large":
						w.Header().Set("Content-Length", "33554433")
						w.WriteHeader(200)
						return
					case "opening":
						p.Start = &chartReading{chartTime(-2), "gauge", 1}
					case "closing":
						p.End = &chartReading{chartTime(30), "gauge", 2}
					case "overlap":
						p.Records[0] = first.Records[24]
					case "reversal":
						p.Records[0].At = chartTime(7)
					case "third tie":
						p.Records = []chartReading{{chartTime(6), "text", "late"}, {chartTime(6), "gauge", 1}}
					}
				}
				json.NewEncoder(w).Encode(p)
			})
			data, err := s.captureTable(t.Context(), g, chartTime(0), chartTime(30), fixtureSource(t).ID, chartHost)
			var sc *agent.SourceConflict
			var hc *agent.HostConflict
			if data != nil || err == nil || failure == "source" && !errors.As(err, &sc) || failure == "host" && !errors.As(err, &hc) ||
				(failure == "limit" || failure == "too large") && !errors.Is(err, agent.ErrDynamicRange) {
				t.Fatalf("published partial data or lost error: %v", err)
			}
		})
	}
}

func TestReportTableAdmissionAndRecovery(t *testing.T) {
	g := config.Graph{Name: "State", Table: true, Metric: config.MetricList{"m"}}
	var calls atomic.Int32
	first := firstTablePage()
	first.Next = "SECRET"
	s := chartServer(t, g, func(w http.ResponseWriter, r *http.Request) {
		page := first
		switch n := calls.Add(1); n {
		case 1, 4:
		case 2, 3:
			page.Records = nil
			for i := 25; i > 0; i-- {
				page.Records = append(page.Records, chartReading{chartTime(6 - int(n)).Add(time.Duration(i) * time.Nanosecond), "text", "SECRET"})
			}
			if n == 2 {
				page.Next = "SECRET2"
			}
		case 5:
			page.Records, page.Next = []chartReading{{chartTime(1), "text", "SECRET"}}, ""
		default:
			t.Error("unexpected extra page")
			w.WriteHeader(500)
			return
		}
		json.NewEncoder(w).Encode(page)
	})
	var out bytes.Buffer
	s.log, _ = logging.New(settings.LogConfig{Level: "debug", Format: "json"}, "ops", &out)
	capture := func(ctx context.Context) error {
		_, err := s.captureTable(ctx, g, chartTime(0), chartTime(30), fixtureSource(t).ID, chartHost)
		return err
	}
	for range cap(s.dynamicSlots) {
		s.dynamicSlots <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if err := capture(ctx); !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 0 || out.Len() != 0 {
		t.Fatalf("contacted agent before admission: %v, %s", err, &out)
	}
	<-s.dynamicSlots
	if err := capture(t.Context()); err == nil || calls.Load() != 3 {
		t.Fatal("followed an earlier cursor twice")
	}
	if err := capture(t.Context()); err != nil || calls.Load() != 5 {
		t.Fatalf("failed to release admission or fetch the full history: %v", err)
	}
	checkDiagnostics(t, out.String(),
		"event=agent_request operation=history metric=m result=failure",
		"event=agent_request_failed cause=invalid_response",
		"event=agent_request operation=history metric=m result=success",
		"event=agent_recovered failed_attempts=1")
}
