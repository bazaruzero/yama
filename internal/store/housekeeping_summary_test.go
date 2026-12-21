package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
)

func TestHousekeepingSummary(t *testing.T) {
	size := config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1000}
	age := config.HousekeepingConfig{Enabled: true, Retention: 98 * time.Second}
	mixed := age
	mixed.RetentionMaxSize = 1000
	failure := errors.New("postgres://secret SELECT sensitive_value")
	for _, tc := range []struct {
		name       string
		policy     config.HousekeepingConfig
		samples    []int64
		wantErr    error
		wantFields string
	}{
		{"size", size, []int64{1100, 980, 930}, nil, "size 2 1100 930 170 <nil>"},
		{"age and size", mixed, []int64{900, 1100, 930}, nil, "age_and_size 2 900 930 0 <nil>"},
		{"age scan failed", age, []int64{-1, 700}, nil, "age 1 <nil> 700 <nil> unavailable"},
		{"unsupported allocation", age, []int64{-1, -1}, nil, "age 1 <nil> <nil> <nil> unavailable"},
		{"remeasure failed", size, []int64{1100, -1}, failure, "size 1 1100 <nil> <nil> unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _, w := hkFixture(t, tc.policy, 1, 2, 3)
			var buf bytes.Buffer
			w.events.log, _ = logging.New(config.LogConfig{Level: "debug", Format: "json"}, "db", &buf)
			scans := 0
			w.measure = func(_ context.Context, dir string) (int64, error) {
				if dir != db.dir || scans >= len(tc.samples) {
					t.Fatalf("unexpected scan of %q", dir)
				}
				n := tc.samples[scans]
				scans++
				if n < 0 {
					return 1234, failure
				}
				return n, nil
			}
			err := w.check(t.Context(), db.now())
			if !errors.Is(err, tc.wantErr) || strings.Contains(buf.String(), "secret") {
				t.Fatalf("check error=%v, log=%s", err, buf.String())
			}
			wantFailures := 0
			if tc.wantErr != nil {
				wantFailures++
			}
			if strings.Count(buf.String(), "housekeeping_failed") != wantFailures ||
				strings.Count(buf.String(), "housekeeping_checked") != 1 ||
				strings.Count(buf.String(), "housekeeping_cleaned") != 1 {
				t.Fatalf("expected one summary alongside existing events, got %s", buf.String())
			}
			for line := range strings.Lines(buf.String()) {
				fields := housekeepingFields(t, "json", line)
				if fields["event"] == "housekeeping_cleaned" {
					got := fmt.Sprintln(fields["reason"], fields["removed_segments"], fields["before_bytes"],
						fields["after_bytes"], fields["freed_bytes"], fields["measurement"])
					if strings.TrimSpace(got) != tc.wantFields || scans != len(tc.samples) {
						t.Fatalf("want %q with %d scans, got %d scans and %s", tc.wantFields, len(tc.samples), scans, line)
					}
				}
			}
		})
	}
}

func TestHousekeepingSummaryLevels(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				db, _, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, Retention: 98 * time.Second}, 1, 2)
				var buf bytes.Buffer
				w.events.log, _ = logging.New(config.LogConfig{Level: level, Format: format}, "db", &buf)
				scans := 0
				w.measure = func(context.Context, string) (int64, error) {
					scans++
					return int64(100 * len(db.cat.Closed)), nil
				}
				mustSegment(t, w.check(t.Context(), db.now()))
				mustSegment(t, w.check(t.Context(), db.now()))
				if level == "error" {
					if scans != 0 || buf.Len() != 0 {
						t.Fatalf("unexpected diagnostics: %d scans, %s", scans, buf.String())
					}
					return
				}
				if scans != 2 || strings.Count(buf.String(), "housekeeping_cleaned") != 1 {
					t.Fatalf("want two scans and one summary across both passes, got %d scans and %q", scans, buf.String())
				}
				for line := range strings.Lines(buf.String()) {
					fields := housekeepingFields(t, format, line)
					if fields["event"] != "housekeeping_cleaned" {
						continue
					}
					elapsed, err := strconv.ParseInt(fmt.Sprint(fields["elapsed_ms"]), 10, 64)
					if fields["component"] != "housekeeping" || fields["level"] != "INFO" || fields["reason"] != "age" ||
						err != nil || elapsed < 0 || fmt.Sprint(fields["removed_segments"]) != "1" ||
						fmt.Sprint(fields["before_bytes"]) != "200" || fmt.Sprint(fields["after_bytes"]) != "100" ||
						fmt.Sprint(fields["freed_bytes"]) != "100" {
						t.Fatalf("unexpected summary: %s", line)
					}
				}
			})
		}
	}
}

func TestHousekeepingSummaryPending(t *testing.T) {
	ctx := t.Context()
	db, _, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1000}, 1)
	var buf bytes.Buffer
	log, _ := logging.New(config.LogConfig{Level: "debug", Format: "text"}, "db", &buf)
	w.events.log = log
	scans := 0
	w.measure = func(context.Context, string) (int64, error) {
		scans++
		return 1000, nil
	}
	held, err := db.snapshot(ctx)
	mustSegment(t, err)
	err = w.check(ctx, db.now())
	retry := w.check(ctx, db.now())
	held.close()
	if !errors.Is(err, errSegmentPinned) || !errors.Is(retry, errSegmentPinned) ||
		scans != 1 || strings.Contains(buf.String(), "housekeeping_cleaned") {
		t.Fatalf("pinned retirement: %v, %v, %d scans, %s", err, retry, scans, buf.String())
	}
	mustSegment(t, db.Close())
	db, err = OpenSegments(db.dir, config.HousekeepingConfig{})
	mustSegment(t, err)
	t.Cleanup(func() { mustSegment(t, db.Close()) })
	w = db.housekeeper(log)
	w.measure = func(context.Context, string) (int64, error) {
		if _, err := os.Lstat(db.segmentDir(1)); os.IsNotExist(err) {
			return 800, nil
		}
		return 1200, nil
	}
	// Fail publication after the unlink, leaving the pending marker on disk.
	mustSegment(t, os.WriteFile(db.stagePath(), nil, 0600))
	buf.Reset()
	if err := w.check(ctx, hkTime(100)); err == nil || db.cat.Pending == nil {
		t.Fatalf("expected catalog failure: %v", err)
	}
	for _, field := range []string{"housekeeping_failed", "housekeeping_cleaned", "reason=size", "before_bytes=1200", "after_bytes=800", "freed_bytes=400"} {
		if !strings.Contains(buf.String(), field) {
			t.Errorf("missing %s in %s", field, buf.String())
		}
	}
	mustSegment(t, os.Remove(db.stagePath()))
	buf.Reset()
	mustSegment(t, w.check(ctx, hkTime(100)))
	if db.cat.Pending != nil || strings.Contains(buf.String(), "housekeeping_cleaned") ||
		!strings.Contains(buf.String(), "removed_segments=0") || !strings.Contains(buf.String(), "housekeeping_recovered") {
		t.Fatalf("retry should only clear the pending marker: %s", buf.String())
	}
}

func TestHousekeepingSummaryPartialUnlink(t *testing.T) {
	db, _, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1000}, 1, 2)
	var buf bytes.Buffer
	w.events.log, _ = logging.New(config.LogConfig{Level: "info", Format: "text"}, "db", &buf)
	w.measure = func(context.Context, string) (int64, error) {
		if db.cat.Pending != nil {
			return 850, nil
		}
		return int64(860 + 120*len(db.cat.Closed)), nil
	}
	w.remove = func(id uint64) error {
		if id == 2 {
			return os.ErrPermission
		}
		return db.removeSegment(id)
	}
	if err := w.check(t.Context(), db.now()); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected failed second removal: %v", err)
	}
	for _, field := range []string{"housekeeping_failed", "housekeeping_cleaned", "removed_segments=1", "before_bytes=1100", "after_bytes=850", "freed_bytes=250"} {
		if !strings.Contains(buf.String(), field) {
			t.Fatalf("missing %s in %s", field, buf.String())
		}
	}
}
