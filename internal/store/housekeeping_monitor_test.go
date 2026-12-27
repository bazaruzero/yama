package store

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"maps"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/selfmon"
	badger "github.com/dgraph-io/badger/v4"
)

func TestHousekeepingSampleGuides(t *testing.T) {
	for _, tc := range []struct {
		name   string
		policy config.HousekeepingConfig
		guides map[string]float64
	}{
		{"disabled", config.HousekeepingConfig{Retention: time.Hour, RetentionMaxSize: 1}, nil},
		{"zero", config.HousekeepingConfig{Enabled: true}, nil},
		{"active", config.HousekeepingConfig{Enabled: true, Retention: 36 * time.Hour, RetentionMaxSize: 20 << 20}, map[string]float64{"hk_retention_days": 1.5, "hk_limit": 20, "hk_target": 19}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _, _ := hkFixture(t, tc.policy)
			db.EnableHousekeepingMonitoring()
			values, _ := db.HousekeepingSample(t.Context(), db.now())
			want := map[string]float64{"hk_active": 1, "hk_closed": 0, "hk_pending": 0, "hk_freed_age": 0, "hk_freed_size": 0, "hk_freed_both": 0}
			maps.Copy(want, tc.guides)
			if !maps.Equal(values, want) {
				t.Fatalf("empty store %v, want %v", values, want)
			}
		})
	}
}

func TestHousekeepingSampleDepth(t *testing.T) {
	ctx := t.Context()
	db, a, _ := hkFixture(t, config.HousekeepingConfig{Enabled: true, Retention: 90 * time.Second}, 5, 40)
	db.EnableHousekeepingMonitoring()
	b, err := db.ForSource(newTestSource(t, "beta"))
	mustSegment(t, err)
	write := func(s *SegmentSource, sec int) {
		mustSegment(t, s.Write(Point{Name: "n", Timestamp: hkTime(sec), Type: "gauge"}))
	}
	write(a, 9)
	write(a, 30)
	write(b, 18)
	write(b, 25)
	mustSegment(t, db.rotate(ctx))
	check := func(now, oldest int) {
		t.Helper()
		v, _ := db.HousekeepingSample(ctx, hkTime(now))
		days, ok := v["hk_history_days"]
		if !ok || days != float64(now-oldest)/86400 {
			t.Fatalf("at %d got %v, want first record %d", now, v, oldest)
		}
	}
	check(100, 18)
	before := db.pool.clock
	check(109, 25)
	if db.pool.clock != before {
		t.Fatal("reopened the same partial segment on the next tick")
	}
	write(a, 1)
	write(a, 17)
	check(100, 17)
	write(b, 12)
	check(100, 12)
	mustSegment(t, db.WriteSelfSample(hkTime(11), map[string]float64{"connected": 1}))
	check(100, 11)
	mustSegment(t, db.WriteSelfLaunch(selfmon.Launch{Started: hkTime(10)}))
	check(100, 10)
	check(101, 11)
	canceled, stop := context.WithCancel(ctx)
	stop()
	v, _ := db.HousekeepingSample(canceled, hkTime(102))
	if _, ok := v["hk_history_days"]; ok || len(db.pins) > 0 {
		t.Fatalf("canceled sample %v, pins %v", v, db.pins)
	}
}

func TestHousekeepingSampleEvents(t *testing.T) {
	ctx := t.Context()
	policy := config.HousekeepingConfig{Enabled: true, Retention: 98 * time.Second, RetentionMaxSize: 20 << 20}
	db, _, w := hkFixture(t, policy, 1, 2, 3, 4, 5, 6)
	db.EnableHousekeepingMonitoring()
	w.events.log = slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	failure := errors.New("secret/password")
	scans := []int64{25, 21, 18, 22, 19, 20, 18, 20, -1, 15}
	w.measure = func(context.Context, string) (int64, error) {
		if len(scans) == 0 {
			t.Fatal("extra allocation scan")
		}
		n := scans[0]
		scans = scans[1:]
		if n < 0 {
			return 0, failure
		}
		return n << 20, nil
	}
	now := db.now()
	mustSegment(t, w.check(ctx, now))
	status := db.HousekeepingStatus()
	if !status.Enabled || !status.LastCheck.Equal(now) || !status.LastCleanup.Equal(now) || status.Reason != "age_and_size" || status.RemovedSegments != 2 || status.FreedBytes == nil || *status.FreedBytes != 7<<20 || status.DurationMS <= 0 {
		t.Fatalf("mixed pass %+v", status)
	}
	*status.FreedBytes = -1
	if *db.HousekeepingStatus().FreedBytes != 7<<20 {
		t.Fatal("snapshot mutated live state")
	}
	first, retry := db.HousekeepingSample(ctx, now)
	if first["hk_freed_both"] != 7 || first["hk_check_ms"] != status.DurationMS {
		t.Fatalf("mixed pass %v", first)
	}
	mustSegment(t, w.check(ctx, now))
	next := db.HousekeepingStatus()
	mustSegment(t, w.check(ctx, now))
	latest := db.HousekeepingStatus()
	retry()
	second, _ := db.HousekeepingSample(ctx, now)
	if second["hk_freed_size"] != 5 || second["hk_freed_both"] != 7 || second["hk_check_ms"] != max(status.DurationMS, next.DurationMS, latest.DurationMS) {
		t.Fatalf("lost events %v", second)
	}
	if err := w.check(ctx, now); !errors.Is(err, failure) {
		t.Fatalf("missing measurement failure %v", err)
	}
	unknown, retry := db.HousekeepingSample(ctx, now)
	both, present := unknown["hk_freed_both"]
	if _, ok := unknown["hk_freed_size"]; ok || !present || both != 0 {
		t.Fatalf("stale amount %v", unknown)
	}
	mustSegment(t, w.check(ctx, now))
	retry()
	again, _ := db.HousekeepingSample(ctx, now)
	if _, ok := again["hk_freed_size"]; ok {
		t.Fatalf("restored unknown amount as zero %v", again)
	}
	status = db.HousekeepingStatus()
	if status.LastError != "measurement: storage_error" || !status.LastErrorAt.Equal(now) || status.FreedBytes != nil || status.Reason != "size" || len(scans) != 0 {
		t.Fatalf("after recovery %+v, scans left %v", status, scans)
	}
	idle, _ := db.HousekeepingSample(ctx, now)
	size, present := idle["hk_freed_size"]
	if _, ok := idle["hk_check_ms"]; ok || !present || size != 0 {
		t.Fatalf("stale events %v", idle)
	}
}

func TestHousekeepingSamplePendingAndRestart(t *testing.T) {
	ctx := t.Context()
	db, a, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, Retention: 90 * time.Second}, 8)
	db.EnableHousekeepingMonitoring()
	for _, sec := range []int{5, 8, 9, 14} {
		mustSegment(t, a.Write(Point{Name: "late", Type: "gauge", Timestamp: hkTime(sec)}))
	}
	w.measure = func(context.Context, string) (int64, error) {
		if db.cat.Pending != nil || len(db.cat.Closed) > 0 {
			return 2 << 20, nil
		}
		return 1 << 20, nil
	}
	held, err := db.snapshot(ctx)
	mustSegment(t, err)
	err = w.check(ctx, db.now())
	pending, _ := db.HousekeepingSample(ctx, db.now())
	held.close()
	if !errors.Is(err, errSegmentPinned) || pending["hk_pending"] != 1 || pending["hk_closed"] != 0 || !db.HousekeepingStatus().LastCleanup.IsZero() {
		t.Fatalf("pinned %v, %v", err, pending)
	}
	mustSegment(t, w.check(ctx, db.now()))
	done, _ := db.HousekeepingSample(ctx, db.now())
	if done["hk_pending"] != 0 || done["hk_freed_age"] != 1 || done["hk_history_days"] != 86./86400 {
		t.Fatalf("after release %v", done)
	}
	mustSegment(t, db.Close())
	db, err = OpenSegments(db.dir, config.HousekeepingConfig{})
	mustSegment(t, err)
	t.Cleanup(func() { mustSegment(t, db.Close()) })
	db.EnableHousekeepingMonitoring()
	v, _ := db.HousekeepingSample(ctx, hkTime(100))
	if v["hk_history_days"] != 91./86400 || db.HousekeepingStatus() != (selfmon.HousekeepingStatus{}) {
		t.Fatalf("restart %v, %+v", v, db.HousekeepingStatus())
	}
}

func TestHousekeepingSampleWorker(t *testing.T) {
	db, a, w := hkFixture(t, config.HousekeepingConfig{Retention: time.Second, CheckInterval: time.Hour})
	db.EnableHousekeepingMonitoring()
	db.now = time.Now
	mustSegment(t, a.Write(Point{Name: "n", Type: "gauge", Timestamp: hkTime(3)}))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	done := make(chan struct{})
	go func() { defer close(done); w.run(ctx) }()
	defer func() { cancel(); <-done }()
	for ctx.Err() == nil {
		v, _ := db.HousekeepingSample(ctx, db.now())
		if v["hk_rotation_ms"] > 0 {
			if v["hk_closed"] != 1 || db.HousekeepingStatus().Enabled {
				t.Fatalf("rotation under disabled policy %v", v)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("missing rotation observation")
}

func TestHousekeepingSampleBusyReaders(t *testing.T) {
	db, a, _ := hkFixture(t, config.HousekeepingConfig{Enabled: true, Retention: 90 * time.Second}, 30, 40)
	db.EnableHousekeepingMonitoring()
	write := func(sec int) {
		mustSegment(t, a.Write(Point{Name: "n", Type: "gauge", Timestamp: hkTime(sec)}))
	}
	write(9)
	write(17)
	mustSegment(t, db.rotate(t.Context()))
	for _, id := range []uint64{1, 2} {
		h, err := db.pool.borrow(t.Context(), id, func() (*badger.DB, error) { return db.openHistorical(id) })
		mustSegment(t, err)
		defer db.pool.release(h)
	}
	// Occupy both historical handles so the boundary lookup must wait.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan map[string]float64, 1)
	go func() {
		values, _ := db.HousekeepingSample(ctx, db.now())
		done <- values
	}()
	for {
		db.pool.mu.Lock()
		waiting := db.pool.changed != nil
		db.pool.mu.Unlock()
		if waiting {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("expected a boundary seek on the third segment")
		}
		time.Sleep(time.Millisecond)
	}
	write(12)
	if ctx.Err() != nil {
		t.Fatal("writer blocked by boundary seek")
	}
	cancel()
	v := <-done
	if _, ok := v["hk_history_days"]; ok || v["hk_closed"] != 3 || len(db.pins) > 0 {
		t.Fatalf("blocked seek returned partial results %v, pins %v", v, db.pins)
	}
}
