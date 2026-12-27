package collect

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/jackc/pgx/v5/pgconn"
)

func testReporter(cfg config.LogConfig) (*reporter, *bytes.Buffer) {
	var buf bytes.Buffer
	cfg.Format = "json"
	events, stats := logging.New(cfg, "test", &buf)
	return newReporter(cfg, events, stats, 2), &buf
}

func TestIncidents(t *testing.T) {
	a, b := metric("a", config.MetricTypeGauge), metric("b", config.MetricTypeGauge)
	denied := jobResult{err: &pgconn.PgError{Code: "42501", Message: "secret", Detail: "secret"}}
	timeout := jobResult{err: context.DeadlineExceeded}
	offline := jobResult{err: &pgconn.PgError{Code: "08006", Message: "secret"}}
	t.Run("changed cause and timed reminder without stats", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r, buf := testReporter(config.LogConfig{})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			go r.run(ctx)
			r.observe(a, timeout)
			time.Sleep(5 * time.Second)
			r.observe(a, denied)
			r.observe(a, denied)
			r.observe(a, denied)
			time.Sleep(time.Minute)
			synctest.Wait()
			checkRecords(t, records(t, buf),
				record{"event": "collection_failed", "cause": "query timeout"},
				record{"event": "collection_failed", "sqlstate": "42501"},
				record{"event": "collection_failure_repeated", "time": time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), "level": "ERROR", "sqlstate": "42501", "repeats": 2.0})
			r.observe(a, jobResult{})
			checkRecords(t, records(t, buf), record{"event": "collection_recovered", "metric": "a", "outage_ms": 65000.0, "failed_attempts": 4.0})
		})
	})
	t.Run("cross metric connection loss", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r, buf := testReporter(config.LogConfig{Stats: config.LogStatsConfig{Enabled: true}})
			r.observe(a, denied)
			offline.queryEnd = time.Now()
			r.observe(a, offline)
			r.observe(b, offline)
			r.observe(a, offline)
			time.Sleep(time.Minute)
			r.observe(b, jobResult{queryEnd: time.Now()})
			r.observe(a, jobResult{})
			r.report(true)
			if strings.Contains(buf.String(), "secret") {
				t.Fatal(buf.String())
			}
			checkRecords(t, records(t, buf),
				record{"event": "collection_failed", "metric": "a"},
				record{"event": "connection_lost", "component": "postgres", "affected_metrics": 1.0, "sqlstate": "08006"},
				record{"event": "connection_unavailable", "component": "postgres", "affected_metrics": 2.0, "repeats": 2.0},
				record{"event": "connection_restored", "component": "postgres", "affected_metrics": 2.0, "failed_attempts": 3.0, "outage_ms": 60000.0},
				record{"event": "collection_recovered", "metric": "a", "failed_attempts": 1.0},
				record{"event": "stats", "failed": 4.0, "success": 2.0})
		})
	})
	t.Run("ambiguous errors and timeouts stay metric specific at error", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r, buf := testReporter(config.LogConfig{Level: "error"})
			r.observe(a, jobResult{err: errors.New("connection refused: secret")})
			r.observe(b, timeout)
			time.Sleep(time.Minute)
			r.observe(b, timeout)
			r.observe(b, jobResult{})
			if strings.Contains(buf.String(), "secret") {
				t.Fatal(buf.String())
			}
			checkRecords(t, records(t, buf), record{"event": "collection_failed", "metric": "a"}, record{"event": "collection_failed", "metric": "b"}, record{"event": "collection_failure_repeated", "repeats": 1.0})
		})
	})
	t.Run("debug shows each occurrence", func(t *testing.T) {
		r, buf := testReporter(config.LogConfig{Level: "debug"})
		for range 3 {
			r.observe(a, denied)
		}
		if strings.Contains(buf.String(), "secret") {
			t.Fatal(buf.String())
		}
		checkRecords(t, records(t, buf), record{"event": "collection_failed"}, record{"event": "collection_failed"}, record{"event": "collection_failed"})
	})
	t.Run("column sets", func(t *testing.T) {
		r, buf := testReporter(config.LogConfig{})
		multi := metric("multi", config.MetricTypeMulti)
		multi.Columns = map[string]config.MetricType{"expected": config.MetricTypeGauge, "common": config.MetricTypeCounter}
		c := NewCollector(&fakeQuerier{rowResult: map[string]float64{"common": 1, "actual": 1234567}}, timedStore{}, time.Second)
		r.observe(multi, c.collect(t.Context(), multi, time.Now()))
		got := buf.String()
		if !strings.Contains(got, "expected") || !strings.Contains(got, "actual") || strings.Count(got, "common") != 2 || strings.Contains(got, "1234567") {
			t.Errorf("mismatch = %s", got)
		}
	})
}

func TestSlowQuery(t *testing.T) {
	m := metric("one", config.MetricTypeCounter)
	m.QueryTimeout = config.Duration{Duration: time.Second}
	long := metric("three", config.MetricTypeGauge)
	run := func(t *testing.T, r *reporter, m config.Metric, d time.Duration, writeErr error) {
		c := NewCollector(&fakeQuerier{sleep: d}, timedStore{err: writeErr}, 3*time.Second)
		r.observe(m, c.collect(t.Context(), m, time.Now()))
	}
	t.Run("threshold and recovery", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r, buf := testReporter(config.LogConfig{SlowQueryThresholdPct: 80, Stats: config.LogStatsConfig{Enabled: true}})
			run(t, r, long, 800*time.Millisecond, nil)
			run(t, r, m, 800*time.Millisecond, nil)
			run(t, r, m, 800*time.Millisecond, nil)
			time.Sleep(time.Minute)
			run(t, r, m, 800*time.Millisecond-time.Nanosecond, nil)
			r.report(true)
			checkRecords(t, records(t, buf),
				record{"event": "slow_query", "metric": "one", "level": "INFO", "query_ms": 800.0, "query_timeout_ms": 1000.0, "threshold_pct": 80.0},
				record{"event": "slow_query", "metric": "one", "repeats": 1.0},
				record{"event": "query_performance_recovered", "metric": "one"},
				record{"event": "stats", "slow_queries": 2.0, "success": 4.0, "timeouts": 0.0, "query_avg_ms": 800.0, "collection_avg_ms": 804.0})
		})
	})
	t.Run("failed storage", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r, buf := testReporter(config.LogConfig{SlowQueryThresholdPct: 80, Stats: config.LogStatsConfig{Enabled: true}})
			run(t, r, m, 800*time.Millisecond, syscall.ECONNRESET)
			r.report(true)
			checkRecords(t, records(t, buf), record{"event": "collection_failed", "cause": "storage write failed"}, record{"event": "stats", "slow_queries": 0.0, "failed": 1.0, "query_avg_ms": nil})
		})
	})
	t.Run("disabled", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r, buf := testReporter(config.LogConfig{Stats: config.LogStatsConfig{Enabled: true}})
			run(t, r, m, 800*time.Millisecond, nil)
			r.report(true)
			checkRecords(t, records(t, buf), record{"event": "stats", "slow_queries": 0.0})
		})
	})
	t.Run("debug", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r, buf := testReporter(config.LogConfig{Level: "debug", SlowQueryThresholdPct: 80})
			run(t, r, m, 800*time.Millisecond, nil)
			run(t, r, m, 801*time.Millisecond, nil)
			checkRecords(t, records(t, buf), record{"event": "slow_query", "query_ms": 800.0}, record{"event": "slow_query", "query_ms": 801.0})
		})
	})
}

func TestIncidentsDelayedPersistence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Two workers. The scalar query succeeds at 2ms, between connection
		// failures at 1ms and 3ms. Its write at 6ms cannot confirm recovery.
		q := collectionDynamicQuery{fakeQuerier: &fakeQuerier{sleep: 2 * time.Millisecond},
			query: func(_ context.Context, sql, _, _ string) ([]dynamic.Observation, error) {
				if sql == "first" {
					time.Sleep(time.Millisecond)
				} else {
					time.Sleep(2 * time.Millisecond)
				}
				return nil, syscall.ECONNREFUSED
			}}
		first, second := dynamicCollectionMetric(), dynamicCollectionMetric()
		first.Name, first.Query = "first", "first"
		second.Name, second.Query = "second", "second"
		scalar := metric("ok", config.MetricTypeGauge)
		scalar.Interval = config.Duration{Duration: 10 * time.Millisecond}
		scalar.QueryTimeout = config.Duration{Duration: 8 * time.Millisecond}
		var buf bytes.Buffer
		cfg := config.LogConfig{Format: "json", Stats: config.LogStatsConfig{Enabled: true, ReportInterval: time.Minute}}
		events, stats := logging.New(cfg, "test", &buf)
		s := NewScheduler(NewCollector(q, timedStore{}, time.Second), []config.Metric{first, scalar, second}, time.Second, 2, events)
		s.ConfigureLogging(cfg, stats)
		ctx, cancel := context.WithTimeout(t.Context(), 19*time.Millisecond)
		defer cancel()
		s.Run(ctx)
		// The next scalar query at 12ms confirms recovery once stored at 16ms.
		checkRecords(t, records(t, &buf), record{"event": "connection_lost"}, record{"event": "connection_restored", "failed_attempts": 2.0, "affected_metrics": 2.0, "outage_ms": 15.0}, record{"event": "stats", "success": 2.0, "failed": 2.0})
	})
}

func TestIncidentsTimeoutBudget(t *testing.T) {
	for _, level := range []string{"error", "info", "debug"} {
		t.Run(level, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r, buf := testReporter(config.LogConfig{Level: level})
				m := metric("slow", config.MetricTypeGauge)
				m.QueryTimeout = config.Duration{Duration: 125 * time.Millisecond}
				c := NewCollector(&fakeQuerier{sleep: time.Second}, timedStore{}, 3*time.Second)
				for range 2 {
					r.observe(m, c.collect(t.Context(), m, time.Now()))
					time.Sleep(time.Minute)
				}
				if got := strings.Count(buf.String(), `"query_timeout_ms"`); got != 2 {
					t.Errorf("timeout field count = %d, want one per event: %s", got, buf.String())
				}
				second := "collection_failure_repeated"
				if level == "debug" {
					second = "collection_failed"
				}
				checkRecords(t, records(t, buf), record{"event": "collection_failed", "query_timeout_ms": 125.0}, record{"event": second, "query_timeout_ms": 125.0})
			})
		})
	}
}
