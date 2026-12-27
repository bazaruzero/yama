package collect

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/postgres"
	recordset "github.com/bazaruzero/yama/internal/records"
	"github.com/bazaruzero/yama/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
)

type testGroupQuery struct {
	*fakeQuerier
	query func(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error)
}

func (q testGroupQuery) QueryGroup(ctx context.Context, sql string, outputs []config.MetricOutput) (map[string]postgres.GroupValue, error) {
	return q.query(ctx, sql, outputs)
}

type testGroupStore struct {
	store.Store
	write func(context.Context, store.Group) error
}

func (s testGroupStore) WriteGroup(ctx context.Context, group store.Group) error {
	return s.write(ctx, group)
}

func groupMetric() config.Metric {
	return config.Metric{
		Name: "activity", Type: config.MetricTypeGroup, Query: "SELECT secret_sql",
		Outputs: []config.MetricOutput{
			{Name: "usage", Type: "gauge", ChangesOnly: true},
			{Name: "commits", Type: "counter"},
			{Name: "role", Type: "text", ChangesOnly: true},
			{Name: "work", Type: "records", RecordKey: "id", Fields: []recordset.Field{{Name: "id", Type: "text"}}, ChangesOnly: true},
			{Name: "state", Type: "multi", Columns: map[string]config.MetricType{"active": "gauge", "total": "counter"}, ChangesOnly: true},
			{Name: "waits", Type: "dynamic", ValueType: dynamic.Gauge, ChangesOnly: true},
			{Name: "quiet", Type: "dynamic", ValueType: dynamic.Counter},
		},
	}
}

const workSnapshot = `{"format":"yama.records.v1","key":"id","fields":[{"name":"id","type":"text"}],"rows":[["secret_operation"],["secret_slot"]]}`

func groupRow() map[string]postgres.GroupValue {
	return map[string]postgres.GroupValue{
		"work":    {Text: workSnapshot},
		"role":    {Text: " secret_text "},
		"usage":   {Number: 0.25},
		"state":   {Values: map[string]float64{"active": 0, "total": 3}},
		"commits": {Number: 9876543},
		"waits":   {Values: map[string]float64{" secret_key ": 0}},
		"quiet":   {Values: map[string]float64{}},
	}
}

func TestGroupCollection(t *testing.T) {
	t.Run("one query and one publication per cycle", func(t *testing.T) {
		m := groupMetric()
		st := newDynamicCollectionStore(t)
		var queries, writes int
		var deadline time.Time
		q := testGroupQuery{&fakeQuerier{}, func(ctx context.Context, sql string, outputs []config.MetricOutput) (map[string]postgres.GroupValue, error) {
			if sql != "SELECT secret_sql" || !reflect.DeepEqual(outputs, groupMetric().Outputs) {
				t.Fatalf("wrong group query %q, outputs %+v", sql, outputs)
			}
			deadline, _ = ctx.Deadline()
			queries++
			row := groupRow()
			if queries == 2 {
				row["state"].Values["total"] = 4
			}
			return row, nil
		}}
		writer := testGroupStore{st, func(ctx context.Context, g store.Group) error {
			writes++
			if d, ok := ctx.Deadline(); !ok || d != deadline {
				t.Fatalf("writer deadline = %v, query deadline = %v", d, deadline)
			}
			for _, p := range g.Points {
				if p.Point.Timestamp.Location() != time.UTC {
					t.Errorf("non-UTC point: %+v", p)
				}
			}
			for _, f := range g.Snapshots {
				if f.Snapshot.Timestamp.Location() != time.UTC {
					t.Errorf("non-UTC snapshot: %+v", f)
				}
			}
			return st.WriteGroup(ctx, g)
		}}
		c := NewCollector(q, writer, time.Second)
		ts := time.Date(2026, 12, 14, 15, 0, 0, 123, time.FixedZone("UTC+3", 3*60*60))
		for i := range 2 {
			if err := c.CollectOnce(t.Context(), m, ts.Add(time.Duration(i)*time.Second)); err != nil {
				t.Fatal(err)
			}
			if queries != i+1 || writes != i+1 || q.calls != 0 || q.rowCalls != 0 {
				t.Fatalf("cycle %d: queries=%d writes=%d scalar=%d multi=%d", i, queries, writes, q.calls, q.rowCalls)
			}
		}
		first := time.Date(2026, 12, 14, 12, 0, 0, 123, time.UTC)
		next := first.Add(time.Second)
		for _, want := range []store.Point{
			{Name: "usage", Type: "gauge", Value: 0.25, Timestamp: first},
			{Name: "commits", Type: "counter", Value: 9876543, Timestamp: next},
			{Name: "role", Type: "text", Text: " secret_text ", Timestamp: first},
			{Name: "work", Type: "text", Text: workSnapshot, Timestamp: first},
			{Name: "state.active", Type: "gauge", Value: 0, Timestamp: first},
			{Name: "state.total", Type: "counter", Value: 4, Timestamp: next},
		} {
			if got, ok, err := st.Latest(want.Name); err != nil || !ok || got != want {
				t.Errorf("latest = %+v, found=%v, err=%v, want %+v", got, ok, err, want)
			}
		}
		if _, found, err := st.Latest("activity"); found || err != nil {
			t.Errorf("unexpected parent series: found=%v, err=%v", found, err)
		}
		for family, want := range map[string][]dynamic.Snapshot{
			"waits": {{Timestamp: first, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: " secret_key ", Value: 0}}}},
			"quiet": {
				{Timestamp: first, ValueType: dynamic.Counter, Observations: []dynamic.Observation{}},
				{Timestamp: next, ValueType: dynamic.Counter, Observations: []dynamic.Observation{}},
			},
		} {
			if got := collectHistory(t, st, family, first, next); !reflect.DeepEqual(got, want) {
				t.Errorf("%s history = %+v, want %+v", family, got, want)
			}
		}
	})

	for _, tc := range []struct {
		name string
		err  error
	}{
		{"missing row", nil},
		{"cursor failed with data", errors.New("secret cursor error")},
		{"canceled after query", context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			q := testGroupQuery{&fakeQuerier{}, func(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error) {
				switch tc.err {
				case nil:
					return nil, nil
				case context.Canceled:
					cancel()
					return groupRow(), nil
				default:
					return groupRow(), tc.err
				}
			}}
			st := testGroupStore{timedStore{}, func(context.Context, store.Group) error {
				t.Error("attempted to publish a failed result")
				return nil
			}}
			err := NewCollector(q, st, time.Second).CollectOnce(ctx, groupMetric(), time.Now())
			if err == nil || !strings.Contains(err.Error(), "activity") || tc.err != nil && !errors.Is(err, tc.err) {
				t.Errorf("collection error = %v, want group failure wrapping %v", err, tc.err)
			}
		})
	}

	t.Run("overlap skips one job and retries after timeout", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			m := groupMetric()
			m.QueryTimeout = config.Duration{Duration: 10 * time.Millisecond}
			var queries, writes int
			q := testGroupQuery{&fakeQuerier{sleep: time.Millisecond}, func(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error) {
				queries++
				// Simulate a driver that returns a row after cancellation.
				if queries == 1 {
					time.Sleep(14 * time.Millisecond)
				} else {
					time.Sleep(2 * time.Millisecond)
				}
				return groupRow(), nil
			}}
			st := testGroupStore{timedStore{}, func(context.Context, store.Group) error {
				writes++
				time.Sleep(time.Millisecond)
				return nil
			}}
			var buf bytes.Buffer
			cfg := config.LogConfig{Level: "debug", Format: "json", Stats: config.LogStatsConfig{Enabled: true, ReportInterval: time.Minute}}
			events, stats := logging.New(cfg, "test", &buf)
			c := NewCollector(q, st, 7*time.Millisecond)
			s := NewScheduler(c, []config.Metric{m, metric("independent", "gauge")}, 10*time.Millisecond, 2, events)
			s.ConfigureLogging(cfg, stats)
			ctx, cancel := context.WithTimeout(t.Context(), 27*time.Millisecond)
			defer cancel()
			s.Run(ctx)
			if queries != 2 || writes != 1 || q.calls != 3 {
				t.Errorf("queries=%d writes=%d independent calls=%d", queries, writes, q.calls)
			}
			var got []record
			for _, rec := range records(t, &buf) {
				if rec["metric"] == "activity" || rec["event"] == "stats" {
					got = append(got, rec)
				}
			}
			checkRecords(t, got,
				record{"event": "collection_skipped", "component": "scheduler"},
				record{"event": "collection_failed", "cause": "query timeout", "query_timeout_ms": 10.0},
				record{"event": "collection_recovered", "failed_attempts": 1.0},
				record{"event": "collection_completed", "query_ms": 2.0, "collection_ms": 3.0},
				record{"event": "stats", "metrics_enabled": 2.0, "success": 4.0, "failed": 1.0, "skipped": 1.0,
					"timeouts": 1.0, "slowest_metric": "activity", "query_avg_ms": 1.25, "collection_avg_ms": 4.5})
		})
	})
}

func TestGroupCollectionLogging(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					cfg := config.LogConfig{Level: level, Format: format, IncludeSQL: true, Stats: config.LogStatsConfig{Enabled: true}}
					var buf bytes.Buffer
					events, stats := logging.New(cfg, "test", &buf)
					r := newReporter(cfg, events, stats, 1)
					defer r.alarm.Stop()
					var queryErr error = &pgconn.PgError{Code: "42501", Message: "secret error", Detail: "secret label"}
					storeErr := errors.New("secret storage error")
					q := testGroupQuery{&fakeQuerier{}, func(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error) {
						return groupRow(), queryErr
					}}
					writer := testGroupStore{timedStore{}, func(context.Context, store.Group) error { return storeErr }}
					s := NewScheduler(NewCollector(q, writer, time.Second), []config.Metric{groupMetric()}, time.Second, 1, events)
					poll := func() { s.collectAndLog(t.Context(), collectJob{metric: groupMetric(), ts: time.Now()}, r) }
					poll()
					poll()
					time.Sleep(time.Minute)
					queryErr = nil
					poll() // A successful query with a failed write cannot signal recovery.
					storeErr = nil
					poll()
					r.report(true)

					logs := buf.String()
					for _, private := range []string{"secret", "9876543", "commits", "waits", "state.active"} {
						if strings.Contains(logs, private) {
							t.Fatalf("group output or SQL in log: %s", logs)
						}
					}
					denied := record{"event": "collection_failed", "component": "collector", "metric": "activity", "level": "ERROR", "sqlstate": "42501"}
					want := []record{denied}
					if level == "debug" {
						want = append(want, denied)
					} else {
						want = append(want, record{"event": "collection_failure_repeated", "metric": "activity", "repeats": 1.0})
					}
					want = append(want, record{"event": "collection_failed", "metric": "activity", "cause": "storage write failed"})
					if level != "error" {
						want = append(want, record{"event": "collection_recovered", "metric": "activity", "level": "INFO", "failed_attempts": 3.0})
					}
					if level == "debug" {
						want = append(want, record{"event": "collection_completed", "metric": "activity", "query_source": "inline"})
					}
					want = append(want, record{"event": "stats", "success": 1.0, "failed": 3.0, "metrics_enabled": 1.0, "slowest_metric": "activity"})
					if format == "json" {
						checkRecords(t, records(t, &buf), want...)
						return
					}
					lines := strings.Split(strings.TrimSpace(logs), "\n")
					if len(lines) != len(want) {
						t.Fatalf("expected %d events, got %s", len(want), logs)
					}
					for i, rec := range want {
						if !strings.Contains(lines[i], "event="+rec["event"].(string)) || !strings.Contains(lines[i], "metric=activity") {
							t.Errorf("expected group event %v, got %s", rec, lines[i])
						}
					}
					for _, field := range []string{"sqlstate=42501", "storage write failed", "success=1", "failed=3"} {
						if !strings.Contains(logs, field) {
							t.Errorf("missing %q in %s", field, logs)
						}
					}
				})
			})
		}
	}
}
