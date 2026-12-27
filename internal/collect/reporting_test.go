package collect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
)

type record = map[string]any

func records(t *testing.T, buf *bytes.Buffer) []record {
	t.Helper()
	var out []record
	dec := json.NewDecoder(buf)
	for dec.More() {
		var rec record
		if err := dec.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		out = append(out, rec)
	}
	return out
}

func checkRecords(t *testing.T, got []record, want ...record) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("records = %v, want %v", got, want)
	}
	for i, w := range want {
		for k, v := range w {
			if got[i][k] != v {
				t.Errorf("record %d: %s = %v, want %v (%v)", i, k, got[i][k], v, got[i])
			}
		}
	}
}

func TestStatsWindows(t *testing.T) {
	cfg := config.LogConfig{Format: "json", Level: "error", Stats: config.LogStatsConfig{Enabled: true, ReportInterval: time.Minute}}
	t.Run("mixed and empty", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var buf bytes.Buffer
			events, stats := logging.New(cfg, "test", &buf)
			r := newReporter(cfg, events, stats, 3)
			multi := metric("multi", config.MetricTypeMulti)
			r.observe(multi, jobResult{query: 1900 * time.Microsecond, total: 2900 * time.Microsecond})
			r.observe(dynamicCollectionMetric(), jobResult{query: 2900 * time.Microsecond, total: 4900 * time.Microsecond})
			r.observe(multi, jobResult{err: context.DeadlineExceeded, query: time.Second})
			r.observe(multi, jobResult{err: errors.New("failed"), query: time.Second})
			r.skip(multi)
			time.Sleep(time.Minute)
			r.report(false)
			time.Sleep(4 * time.Second)
			r.report(true)
			var windows []record
			for _, rec := range records(t, &buf) {
				if rec["event"] == "stats" {
					windows = append(windows, rec)
				}
			}
			checkRecords(t, windows,
				record{"level": "INFO", "interval": "1m0s", "final": false, "metrics_enabled": 3.0, "success": 2.0, "failed": 2.0, "skipped": 1.0, "timeouts": 1.0, "slow_queries": 0.0, "query_avg_ms": 2.4, "query_max_ms": 2.9, "slowest_metric": "Wait.Activité", "collection_avg_ms": 3.9},
				record{"interval": "4s", "final": true, "success": 0.0, "failed": 0.0, "skipped": 0.0, "timeouts": 0.0, "slow_queries": 0.0, "query_avg_ms": nil, "query_max_ms": nil, "slowest_metric": nil, "collection_avg_ms": nil})
		})
	})
	t.Run("concurrent workers", func(t *testing.T) {
		var buf bytes.Buffer
		events, stats := logging.New(cfg, "test", &buf)
		r := newReporter(cfg, events, stats, 1)
		var wg sync.WaitGroup
		for range 50 {
			wg.Go(func() {
				m := metric("counter", config.MetricTypeCounter)
				r.observe(m, jobResult{})
				r.skip(m)
			})
		}
		wg.Wait()
		r.report(true)
		checkRecords(t, records(t, &buf), record{"success": 50.0, "skipped": 50.0, "slowest_metric": "counter", "query_avg_ms": 0.0})
	})
	for _, enabled := range []bool{true, false} {
		t.Run("idle", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var buf bytes.Buffer
				cfg.Stats.Enabled = enabled
				events, stats := logging.New(cfg, "test", &buf)
				s := NewScheduler(NewCollector(&fakeQuerier{}, timedStore{}, time.Second), nil, time.Minute, 1, events)
				s.ConfigureLogging(cfg, stats)
				ctx, cancel := context.WithTimeout(t.Context(), 65*time.Second)
				defer cancel()
				s.Run(ctx)
				got := records(t, &buf)
				if enabled {
					checkRecords(t, got, record{"event": "stats", "metrics_enabled": 0.0, "final": false, "success": 0.0}, record{"event": "stats", "final": true, "interval": "5s"})
				} else if len(got) != 0 {
					t.Errorf("stats disabled: %v", got)
				}
			})
		})
	}
}
