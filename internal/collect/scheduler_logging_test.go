package collect

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
)

func TestSchedulerLogging(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.yaml")
	if err := os.WriteFile(path, []byte(`metrics:
  - {name: a, query: "SELECT secret", type: gauge}
  - {name: b, query: {file: sample.sql}, type: counter}
  - {name: disabled, query: "SELECT secret", type: gauge, enabled: false}
`), 0600); err != nil {
		t.Fatal(err)
	}
	metrics, err := config.LoadMetrics(path)
	if err != nil {
		t.Fatal(err)
	}
	metrics.Metrics[1].Query = "SELECT secret FROM file"
	run := func(t *testing.T, level string, q *fakeQuerier, interval, duration time.Duration) []record {
		cfg := config.LogConfig{Level: level, Format: "json", IncludeSQL: true, Stats: config.LogStatsConfig{Enabled: true, ReportInterval: time.Minute}}
		var buf bytes.Buffer
		events, stats := logging.New(cfg, "test", &buf)
		s := NewScheduler(NewCollector(q, timedStore{}, time.Second), metrics.Metrics, interval, 1, events)
		s.ConfigureLogging(cfg, stats)
		ctx, cancel := context.WithTimeout(t.Context(), duration)
		defer cancel()
		s.Run(ctx)
		if strings.Contains(buf.String(), "secret") {
			t.Fatalf("sensitive output: %s", buf.String())
		}
		got := records(t, &buf)
		for _, rec := range got {
			want := "collector"
			if rec["event"] == "cycle_started" || rec["event"] == "collection_skipped" {
				want = "scheduler"
			}
			if rec["component"] != want {
				t.Errorf("want %s component: %v", want, rec)
			}
		}
		return got
	}
	t.Run("quiet info", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			got := run(t, "info", &fakeQuerier{}, time.Second, 20*time.Millisecond)
			checkRecords(t, got, record{"event": "stats", "success": 2.0, "metrics_enabled": 2.0, "final": true})
		})
	})
	t.Run("debug success", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			got := run(t, "debug", &fakeQuerier{sleep: 3 * time.Millisecond}, time.Second, 20*time.Millisecond)
			checkRecords(t, got, record{"event": "cycle_started", "level": "DEBUG", "enqueued": 2.0},
				record{"event": "collection_completed", "level": "DEBUG", "metric": "a", "query_source": "inline", "query_ms": 3.0, "collection_ms": 7.0, "query_timeout_ms": 1000.0},
				record{"event": "collection_completed", "metric": "b", "query_source": "file", "file": "sample.sql"},
				record{"event": "stats", "success": 2.0, "query_avg_ms": 3.0, "collection_avg_ms": 7.0})
		})
	})
	t.Run("debug failure", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			got := run(t, "debug", &fakeQuerier{sleep: 3 * time.Millisecond, err: errors.New("secret")}, time.Second, 20*time.Millisecond)
			checkRecords(t, got, record{"event": "cycle_started"},
				record{"event": "collection_failed", "level": "ERROR", "query_source": "inline", "query_ms": 3.0, "collection_ms": 3.0},
				record{"event": "collection_failed", "file": "sample.sql", "query_ms": 3.0},
				record{"event": "stats", "failed": 2.0})
		})
	})
	t.Run("skips and shutdown", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			got := run(t, "debug", &fakeQuerier{sleep: time.Second}, 10*time.Millisecond, 15*time.Millisecond)
			var skips []record
			for _, rec := range got {
				if rec["event"] != "cycle_started" {
					skips = append(skips, rec)
				}
			}
			checkRecords(t, skips, record{"event": "collection_skipped", "metric": "a", "level": "DEBUG"}, record{"event": "collection_skipped", "metric": "b"}, record{"event": "stats", "success": 0.0, "failed": 0.0, "skipped": 2.0, "timeouts": 0.0, "final": true})
		})
	})
	t.Run("wait for storage before final report", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			got := run(t, "error", &fakeQuerier{}, time.Second, time.Millisecond)
			checkRecords(t, got, record{"event": "stats", "success": 1.0, "failed": 0.0, "interval": "4ms", "final": true})
		})
	})
}
