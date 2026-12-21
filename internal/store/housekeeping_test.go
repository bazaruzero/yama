package store

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/selfmon"
)

func hkTime(i int) time.Time { return time.Unix(int64(i), 0).UTC() }

func hkFixture(t *testing.T, policy config.HousekeepingConfig, times ...int) (*Segments, *SegmentSource, *housekeeper) {
	t.Helper()
	db, err := OpenSegments(t.TempDir(), policy)
	mustSegment(t, err)
	t.Cleanup(func() { mustSegment(t, db.Close()) })
	db.now = func() time.Time { return hkTime(100) }
	a, err := db.ForSource(newTestSource(t, "alpha"))
	mustSegment(t, err)
	for _, i := range times {
		mustSegment(t, a.Write(Point{Name: "n", Timestamp: hkTime(i), Type: "gauge", Value: float64(i)}))
		mustSegment(t, db.rotate(t.Context()))
	}
	return db, a, db.housekeeper(slog.New(slog.DiscardHandler))
}

func TestHousekeeping(t *testing.T) {
	policy := config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1000}
	for _, tc := range []struct {
		name      string
		policy    config.HousekeepingConfig
		samples   []int64
		remaining []int
		wantErr   error
	}{
		{"high and low", policy, []int64{1019, 987, 955, 923}, []int{4}, nil},
		{"exact threshold", policy, []int64{1000, 950}, []int{2, 3, 4}, nil},
		{"under", policy, []int64{999}, []int{1, 2, 3, 4}, nil},
		{"disabled", config.HousekeepingConfig{RetentionMaxSize: 1, Retention: time.Second}, nil, []int{1, 2, 3, 4}, nil},
		{"no limits", config.HousekeepingConfig{Enabled: true}, nil, []int{1, 2, 3, 4}, nil},
		{"age first", config.HousekeepingConfig{Enabled: true, Retention: 98 * time.Second, RetentionMaxSize: 1000}, []int64{999}, []int{2, 3, 4}, nil},
		{"stalled", policy, []int64{1002, 1002}, []int{2, 3, 4}, errNoProgress},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, a, w := hkFixture(t, tc.policy, 3, 1, 4, 2)
			n := 0
			w.measure = func(context.Context, string) (int64, error) {
				if n == len(tc.samples) {
					t.Fatal("unexpected allocation scan")
				}
				if tc.name == "age first" && len(db.cat.Closed) != 3 {
					t.Fatal("size was checked before age")
				}
				n++
				return tc.samples[n-1], nil
			}
			err := w.check(t.Context(), db.now())
			if !errors.Is(err, tc.wantErr) || n != len(tc.samples) {
				t.Fatalf("%d scans: %v", n, err)
			}
			points, err := a.Query("n", minPointTime, maxPointTime)
			mustSegment(t, err)
			var got []int
			for _, p := range points {
				got = append(got, int(p.Value))
			}
			if !slices.Equal(got, tc.remaining) || db.cat.Pending != nil || len(db.cat.Closed) != len(got) {
				t.Fatalf("retained %v, want %v", got, tc.remaining)
			}
		})
	}
}

func TestHousekeepingCutoffAndState(t *testing.T) {
	db, a, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, Retention: 90 * time.Second})
	ctx := t.Context()
	p := Point{Name: "role", Timestamp: hkTime(5), Type: "text", Text: "primary"}
	snap := dynamic.Snapshot{Timestamp: p.Timestamp, ValueType: dynamic.Gauge}
	mustSegment(t, a.Write(p))
	mustSegment(t, a.WriteSnapshot(ctx, "waits", snap))
	mustSegment(t, db.WriteSelfLaunch(selfmon.Launch{Started: p.Timestamp}))
	mustSegment(t, db.WriteSelfSample(p.Timestamp, map[string]float64{"connected": 0}))
	mustSegment(t, db.WriteUsageSample(p.Timestamp, db.LogicalUsage()))
	mustSegment(t, db.rotate(ctx))
	for _, i := range []int{9, 10, 15} {
		mustSegment(t, a.Write(Point{Name: "n", Timestamp: hkTime(i), Type: "gauge", Value: float64(i)}))
	}
	mustSegment(t, db.rotate(ctx))
	mustSegment(t, w.check(ctx, db.now()))
	if len(db.cat.Closed) != 1 || *db.cat.Through != hkTime(5).UnixNano() {
		t.Fatal("retired a partial segment")
	}
	got, err := a.Query("n", minPointTime, maxPointTime)
	mustSegment(t, err)
	if len(got) != 2 || got[0].Value != 10 {
		t.Fatalf("cutoff: %v", got)
	}
	for _, name := range []string{"connected", selfmon.StorageBySource} {
		h, err := db.SelfHistory(ctx, hkTime(1), hkTime(100), time.Time{}, []string{name})
		mustSegment(t, err)
		if len(h.Times)+len(h.Launches)+len(h.Outages) != 0 {
			t.Fatal("expired self records visible")
		}
	}
	cursor := &HistoryCursor{Timestamp: hkTime(9)}
	if _, err := a.ScalarHistory(ctx, "n", hkTime(1), hkTime(100), cursor); !errors.Is(err, ErrHistoryCursor) {
		t.Fatalf("stale cursor: %v", err)
	}
	if _, ok, err := a.LatestAt("role", hkTime(9)); err != nil || ok {
		t.Fatal("state returned for an expired instant")
	}
	page, err := a.ScalarHistory(ctx, "role", hkTime(10), hkTime(100), nil)
	mustSegment(t, err)
	if page.AtStart == nil || *page.AtStart != p || page.AtEnd == nil || *page.AtEnd != p || len(page.Records) != 0 {
		t.Fatalf("state: %+v", page)
	}
	totals := db.LogicalUsage()
	mustSegment(t, db.Close())
	db = openTemporary(t, db.dir)
	mustSegment(t, db.StartLogicalUsage(ctx))
	if !maps.Equal(db.LogicalUsage(), totals) {
		t.Fatalf("retirement charged twice: %v vs %v", db.LogicalUsage(), totals)
	}
	a, err = db.ForSource(a.Source())
	mustSegment(t, err)
	got, err = a.Query("n", minPointTime, maxPointTime)
	mustSegment(t, err)
	if len(got) != 3 || got[0].Value != 9 {
		t.Fatalf("still-present record should be visible: %v", got)
	}
	if _, found, err := a.LatestAt("role", hkTime(5)); err != nil || found {
		t.Fatal("retired instant reappeared")
	}
	p.Timestamp = hkTime(101)
	snap.Timestamp = p.Timestamp
	mustSegment(t, a.WriteIfChanged(p))
	mustSegment(t, a.WriteSnapshotIfChanged(ctx, "waits", snap))
	if db.growth != 0 {
		t.Fatal("state not used for change filtering")
	}
	mustSegment(t, a.VisitSnapshots(ctx, "waits", minPointTime, maxPointTime, func(dynamic.Snapshot) error { return errors.New("state leaked into raw records") }))
	p.Timestamp = hkTime(102)
	p.Text = "standby"
	mustSegment(t, a.WriteIfChanged(p))
	if latest, ok, err := a.Latest(p.Name); err != nil || !ok || latest != p {
		t.Fatalf("lost transition: %+v %v", latest, err)
	}
}

func TestHousekeepingOverlappingReader(t *testing.T) {
	db, a, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1}, 10)
	w.measure = func(context.Context, string) (int64, error) { return 2, nil }
	ctx := t.Context()
	add := func(i int) {
		mustSegment(t, a.Write(Point{Name: "n", Timestamp: hkTime(i), Type: "gauge", Value: float64(i)}))
	}
	add(8)
	add(15)
	view, err := db.snapshot(ctx)
	mustSegment(t, err)
	closed := false
	defer func() {
		if !closed {
			view.close()
		}
	}()
	if err := w.check(ctx, db.now()); !errors.Is(err, errSegmentPinned) {
		t.Fatalf("expected pinned files, got %v", err)
	}
	if db.cat.Pending == nil {
		t.Fatal("retirement not committed")
	}
	add(9)
	pts, err := a.Query("n", minPointTime, maxPointTime)
	mustSegment(t, err)
	if len(pts) != 1 || pts[0].Value != 15 {
		t.Fatalf("late records became visible: %v", pts)
	}
	if got, ok, err := a.LatestAt("n", hkTime(11)); err != nil || !ok || got.Value != 10 {
		t.Fatalf("lost predecessor: %v %v", got, err)
	}
	n := 0
	mustSegment(t, view.walk(ctx, "n", [][]byte{a.prefix("n", pointKind)}, minPointTime, maxPointTime, false, 1, func(r rangeRow) error { n++; return nil }))
	if n != 3 {
		t.Fatalf("in-flight view changed: %d", n)
	}
	view.close()
	closed = true
	db.policy.Enabled = false
	mustSegment(t, w.check(ctx, db.now()))
	if _, err := os.Stat(db.segmentDir(1)); !os.IsNotExist(err) {
		t.Fatalf("pending files not released: %v", err)
	}
}

func TestHousekeepingInterrupted(t *testing.T) {
	db, _, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1}, 1, 2, 3)
	w.measure = func(context.Context, string) (int64, error) { return 2, nil }
	ctx := t.Context()
	w.remove = func(id uint64) error { return os.ErrPermission }
	if err := w.check(ctx, db.now()); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("remove: %v", err)
	}
	if db.cat.Pending == nil || db.cat.Pending.ID != 1 || len(db.cat.Closed) != 2 {
		t.Fatal("unexpected additional retirements")
	}
	totals := db.LogicalUsage()
	file := filepath.Join(db.segmentDir(1), "MANIFEST")
	mustSegment(t, db.Close())
	mustSegment(t, os.Remove(file))
	db = openTemporary(t, db.dir)
	mustSegment(t, db.StartLogicalUsage(ctx))
	if !maps.Equal(db.LogicalUsage(), totals) {
		t.Fatal("double charge for pending retirement")
	}
	mustSegment(t, db.housekeeper(slog.New(slog.DiscardHandler)).check(ctx, db.now()))
	if db.cat.Pending != nil || len(db.cat.Closed) != 2 {
		t.Fatal("pending removal not recovered")
	}
}

func TestHousekeepingIncompleteOrUnsafe(t *testing.T) {
	db, _, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, Retention: 98 * time.Second, RetentionMaxSize: 1}, 1, 2, 3)
	w.measure = func(context.Context, string) (int64, error) { return 5, errors.ErrUnsupported }
	if err := w.check(t.Context(), db.now()); !errors.Is(err, errors.ErrUnsupported) || len(db.cat.Closed) != 2 {
		t.Fatalf("age with incomplete scan: %v", err)
	}
	w.measure = selfmon.AllocatedBytes
	foreign := filepath.Join(db.segmentDir(2), "extra")
	mustSegment(t, os.WriteFile(foreign, []byte("protected"), 0600))
	if err := w.check(t.Context(), db.now()); err == nil || db.cat.Pending != nil || len(db.cat.Closed) != 2 {
		t.Fatalf("unowned file: %v", err)
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Fatal(err)
	}
}

func TestHousekeepingFailedRemeasurement(t *testing.T) {
	db, _, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1}, 1, 2)
	var log bytes.Buffer
	w.events.log = slog.New(slog.NewJSONHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	n := 0
	w.measure = func(context.Context, string) (int64, error) {
		n++
		if n == 1 {
			return 2000, nil
		}
		return 1000, os.ErrPermission
	}
	if err := w.check(t.Context(), db.now()); !errors.Is(err, os.ErrPermission) || len(db.cat.Closed) != 1 {
		t.Fatalf("remeasurement: %v", err)
	}
	if strings.Contains(log.String(), "measured_bytes") {
		t.Fatalf("reported stale pre-removal allocation: %s", log.String())
	}
}

func TestHousekeepingUntrustedReplay(t *testing.T) {
	db, _, _ := hkFixture(t, config.HousekeepingConfig{})
	mustSegment(t, db.WriteSelfSample(time.Now(), nil))
	// Reopen the committed tail without a final accounting checkpoint.
	mustSegment(t, db.active.Close())
	mustSegment(t, db.lock.Close())
	db.closed = true
	db = openTemporary(t, db.dir)
	if err := db.rotate(t.Context()); !errors.Is(err, errSegmentPinned) {
		t.Errorf("rotation must defer to replay: %v", err)
	}
	// Simulate an unavailable snapshot after a valid checkpoint restore.
	if db.active.logical.snapshot == nil {
		t.Fatal("no replay snapshot")
	}
	db.active.logical.snapshot.Discard()
	db.active.logical.snapshot = nil
	if err := db.StartLogicalUsage(t.Context()); err == nil {
		t.Fatal("unexpected successful replay")
	}
	if db.TrackingLogicalUsage() {
		t.Error("failed replay exposed active tracking")
	}
	mustSegment(t, db.rotate(t.Context()))
	if !db.TrackingLogicalUsage() || db.LogicalUsage() != nil {
		t.Fatal("new active must track without exposing partial history")
	}
}

func TestFinalUsageSaveFailure(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	mustSegment(t, db.active.db.Close())
	if err := db.Close(); !errors.Is(err, ErrUsageSave) {
		t.Fatalf("checkpoint failure was not identified: %v", err)
	}
}

func TestRotationSignalExactTarget(t *testing.T) {
	db, _, _ := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1_000_000_000})
	db.growth = 31_200_000
	db.committed([]usagePoint{{prefix: []byte(samplePrefix), size: 100_000}})
	select {
	case <-db.wake:
	default:
		t.Fatal("crossing the 31.25 MB target did not notify the worker")
	}
}

func TestRotationWaitsForLastReader(t *testing.T) {
	db, a, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1_000_000_000, CheckInterval: time.Hour}, 1)
	db.now = time.Now
	write := func(i int) {
		mustSegment(t, a.Write(Point{Name: "n", Timestamp: hkTime(i), Type: "gauge", Value: float64(i)}))
	}
	write(2)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	held, err := db.snapshot(ctx)
	mustSegment(t, err)
	defer func() {
		if held != nil {
			held.close()
		}
	}()
	scans := make(chan struct{}, 20)
	w.measure = func(context.Context, string) (int64, error) { scans <- struct{}{}; return 500, nil }
	target, _ := db.rotationTargets()
	db.growth = target - 1
	write(3)
	done := make(chan struct{})
	go func() { defer close(done); w.run(ctx) }()
	defer func() { cancel(); <-done }()
	wait := func() {
		t.Helper()
		select {
		case <-scans:
		case <-time.After(time.Second):
			t.Fatal("missing allocation check")
		}
	}
	wait()
	write(4)
	short, stop := context.WithTimeout(ctx, 50*time.Millisecond)
	defer stop()
	if _, _, err := a.LatestContext(short, "n", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("active read bypassed a waiting rotation or ignored its deadline: %v", err)
	}
	for range 10 {
		history, stop := context.WithTimeout(ctx, time.Second)
		at := hkTime(1)
		p, found, err := a.LatestContext(history, "n", &at)
		stop()
		mustSegment(t, err)
		if !found || p.Value != 1 {
			t.Fatalf("missing unrelated historical reading: %+v", p)
		}
	}
	latest := make(chan error, 1)
	go func() {
		p, found, err := a.LatestContext(ctx, "n", nil)
		if err == nil && (!found || p.Value != 4) {
			err = errors.New("lost write during rotation")
		}
		latest <- err
	}()
	select {
	case err := <-latest:
		t.Fatalf("new reader entered before rotation: %v", err)
	case <-scans:
		t.Fatal("unrelated short reader caused another scan")
	case <-time.After(50 * time.Millisecond):
	}
	held.close()
	held = nil
	wait()
	select {
	case err := <-latest:
		mustSegment(t, err)
	case <-time.After(time.Second):
		t.Fatal("active read did not resume after rotation")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.cat.Active != 3 {
		t.Fatalf("rotation did not resume: %d", db.cat.Active)
	}
}

func TestHousekeepingWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	db, a, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1_000_000_000, CheckInterval: time.Hour})
	db.now = time.Now
	if n, d := db.rotationTargets(); n != 31_250_000 || d != 24*time.Hour {
		t.Fatalf("targets: %d %v", n, d)
	}
	db.policy.RetentionMaxSize = 100_000_000
	var mu sync.Mutex
	n := 0
	ready := make(chan struct{}, 10)
	w.measure = func(ctx context.Context, dir string) (int64, error) {
		mu.Lock()
		n++
		mu.Unlock()
		ready <- struct{}{}
		return selfmon.AllocatedBytes(ctx, dir)
	}
	done := make(chan struct{})
	go func() { defer close(done); w.run(ctx) }()
	defer func() { cancel(); <-done }()
	wait := func() {
		t.Helper()
		select {
		case <-ready:
		case <-time.After(5 * time.Second):
			t.Fatal("worker did not check storage")
		}
	}
	wait()
	// A final large write crosses the internal target between periodic checks.
	text := strings.Repeat("v", 1<<20)
	for i := 0; i < 16; i++ {
		mustSegment(t, a.Write(Point{Name: "payload", Type: "text", Text: text, Timestamp: hkTime(i + 5)}))
	}
	wait()
	db.mu.Lock()
	active := db.cat.Active
	db.mu.Unlock()
	if active != 2 {
		t.Fatalf("no seal on growth: %d", active)
	}
	for i := 0; i < 1000; i++ {
		db.signal()
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("uncancellable worker")
	}
	mu.Lock()
	defer mu.Unlock()
	if n != 2 {
		t.Fatalf("coalesced signals triggered %d scans", n)
	}
}
func TestHousekeepingDeadlineAndCancellation(t *testing.T) {
	db, a, _ := hkFixture(t, config.HousekeepingConfig{Enabled: false, Retention: 320 * time.Millisecond, CheckInterval: time.Hour})
	db.now = time.Now
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); db.Run(ctx, slog.New(slog.DiscardHandler)) }()
	defer func() { cancel(); <-done }()
	mustSegment(t, a.Write(Point{Name: "n", Timestamp: hkTime(1), Type: "gauge"}))
	limit := time.Now().Add(3 * time.Second)
	for {
		db.mu.Lock()
		sealed := len(db.cat.Closed) > 0
		db.mu.Unlock()
		if sealed {
			break
		}
		if time.Now().After(limit) {
			t.Fatal("age deadline missed with housekeeping disabled")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	pts, err := a.Query("n", minPointTime, maxPointTime)
	if err != nil || len(pts) != 1 {
		t.Fatalf("disabled policy erased data: %v %v", pts, err)
	}
	if err := db.housekeeper(slog.New(slog.DiscardHandler)).check(ctx, db.now()); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}
