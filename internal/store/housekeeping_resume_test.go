package store

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

func TestHousekeepingResumeSizePressure(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		reopen, age, disabled bool
		limit                 int64
		samples               []int64
		remaining             int
		wantErr               error
	}{
		{"reader released", false, false, false, 1000, []int64{980, 950}, 1, nil},
		{"restart", true, false, false, 1000, []int64{980, 950}, 1, nil},
		{"no progress", true, false, false, 1000, []int64{1000}, 2, errNoProgress},
		{"age retirement", true, true, false, 1000, []int64{980}, 2, nil},
		{"raised limit", true, false, false, 1020, []int64{980}, 2, nil},
		{"disabled size", true, false, false, 0, nil, 2, nil},
		{"disabled worker", true, false, true, 1000, nil, 2, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			policy := config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1000}
			if tc.age {
				policy.Retention = 98 * time.Second
			}
			db, _, w := hkFixture(t, policy, 1, 2, 3)
			w.measure = func(context.Context, string) (int64, error) { return 1000, nil }
			held, err := db.snapshot(ctx)
			mustSegment(t, err)
			err = w.check(ctx, hkTime(100))
			held.close()
			if !errors.Is(err, errSegmentPinned) {
				t.Fatalf("first retirement: %v", err)
			}
			if tc.reopen {
				mustSegment(t, db.Close())
				policy.Enabled = !tc.disabled
				policy.RetentionMaxSize = tc.limit
				db, err = OpenSegments(db.dir, policy)
				mustSegment(t, err)
				t.Cleanup(func() { mustSegment(t, db.Close()) })
				w = db.housekeeper(slog.New(slog.DiscardHandler))
			}
			scans := 0
			w.measure = func(context.Context, string) (int64, error) {
				if scans == len(tc.samples) {
					t.Fatal("unexpected allocation check after resuming")
				}
				scans++
				return tc.samples[scans-1], nil
			}
			err = w.check(ctx, hkTime(100))
			if !errors.Is(err, tc.wantErr) || scans != len(tc.samples) || db.cat.Pending != nil || len(db.cat.Closed) != tc.remaining {
				t.Fatalf("resumed with %d scans, %d remaining, err=%v", scans, len(db.cat.Closed), err)
			}
		})
	}
}
