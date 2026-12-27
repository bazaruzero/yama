package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

func TestStructuredLogging(t *testing.T) {
	when := time.Date(2026, 12, 15, 12, 34, 56, 0, time.FixedZone("east", 2*60*60))
	const sql = "SELECT 'one'\r\nUNION ALL SELECT 'two'"
	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			var out bytes.Buffer
			events, stats := New(config.LogConfig{Level: "error", Format: format}, "ingest-east", &out)
			events = events.With("component", "collector")
			stats = stats.With("component", "collector")
			fixedLog(t, events, when, slog.LevelInfo, "query_recovered")
			fixedLog(t, events, when, slog.LevelError, "query_failed", slog.String("query", sql))
			fixedLog(t, stats, when, slog.LevelDebug, "stats_detail")
			fixedLog(t, stats, when.Add(123456789*time.Nanosecond), slog.LevelInfo, "stats", slog.Int("elapsed_ms", 123))

			lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
			if len(lines) != 2 || !strings.HasSuffix(out.String(), "\n") {
				t.Fatalf("want two terminated records, got %q", out.String())
			}
			if format == "json" {
				want := []map[string]any{
					{"time": "2026-12-15T10:34:56.000Z", "level": "ERROR", "event": "query_failed", "instance": "ingest-east", "component": "collector", "query": sql},
					{"time": "2026-12-15T10:34:56.123Z", "level": "INFO", "event": "stats", "instance": "ingest-east", "component": "collector", "elapsed_ms": float64(123)},
				}
				for i, line := range lines {
					var got map[string]any
					if err := json.Unmarshal([]byte(line), &got); err != nil {
						t.Fatalf("invalid JSON record %q: %v", line, err)
					}
					if len(got) != len(want[i]) {
						t.Errorf("record fields = %v, want %v", got, want[i])
					}
					for key, value := range want[i] {
						if got[key] != value {
							t.Errorf("record %d %s = %v, want %v", i, key, got[key], value)
						}
					}
				}
				return
			}
			want := []string{
				`time=2026-12-15T10:34:56.000Z level=ERROR event=query_failed instance=ingest-east component=collector query="SELECT 'one'\r\nUNION ALL SELECT 'two'"`,
				`time=2026-12-15T10:34:56.123Z level=INFO event=stats instance=ingest-east component=collector elapsed_ms=123`,
			}
			for i, line := range lines {
				if line != want[i] {
					t.Errorf("record %d = %q, want %q", i, line, want[i])
				}
			}
		})
	}
}

func TestStructuredLoggingEventLevels(t *testing.T) {
	for _, tt := range []struct {
		level string
		want  []string
	}{
		{"error", []string{"error_event"}},
		{"info", []string{"info_event", "error_event"}},
		{"debug", []string{"debug_event", "info_event", "error_event"}},
	} {
		t.Run(tt.level, func(t *testing.T) {
			var out bytes.Buffer
			events, _ := New(config.LogConfig{Level: tt.level}, "ingest-east", &out)
			events = events.With("component", "collector")
			events.Debug("debug_event")
			events.Info("info_event")
			events.Error("error_event")
			lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
			if len(lines) != len(tt.want) {
				t.Fatalf("got %q, want events %v", out.String(), tt.want)
			}
			for i, event := range tt.want {
				if !strings.Contains(lines[i], " event="+event+" ") {
					t.Errorf("line %q does not contain event %s", lines[i], event)
				}
			}
		})
	}
}

func TestStructuredLoggingParallelRecords(t *testing.T) {
	var first, second bytes.Buffer
	events, stats := New(config.LogConfig{Level: "error", Format: "json"}, "ingest-east", io.MultiWriter(&first, &second))
	events = events.With("component", "collector")
	stats = stats.With("component", "collector")
	const parallel = 40
	var wg sync.WaitGroup
	for i := range parallel {
		wg.Go(func() { events.Error("query_failed", "record_id", i) })
		wg.Go(func() { stats.Info("stats", "record_id", parallel+i) })
	}
	wg.Wait()
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("parallel logs differ between destinations")
	}
	lines := bytes.Split(bytes.TrimSuffix(first.Bytes(), []byte("\n")), []byte("\n"))
	if len(lines) != 2*parallel {
		t.Fatalf("got %d records, want %d", len(lines), 2*parallel)
	}
	seen := make(map[int]bool, 2*parallel)
	for _, line := range lines {
		var record struct {
			ID    int    `json:"record_id"`
			Event string `json:"event"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("invalid JSON record %q: %v", line, err)
		}
		if record.ID < 0 || record.ID >= 2*parallel || seen[record.ID] {
			t.Errorf("invalid or duplicate record ID %d", record.ID)
		}
		seen[record.ID] = true
		if record.ID < parallel && record.Event != "query_failed" || record.ID >= parallel && record.Event != "stats" {
			t.Errorf("unexpected event for record %d: %q", record.ID, record.Event)
		}
	}
}

func fixedLog(t *testing.T, logger *slog.Logger, when time.Time, level slog.Level, event string, attrs ...slog.Attr) {
	t.Helper()
	ctx := context.Background()
	if logger.Enabled(ctx, level) {
		record := slog.NewRecord(when, level, event, 0)
		record.AddAttrs(attrs...)
		if err := logger.Handler().Handle(ctx, record); err != nil {
			t.Fatal(err)
		}
	}
}
