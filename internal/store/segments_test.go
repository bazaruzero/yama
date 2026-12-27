package store

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

func mustSegment(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func openTemporary(t *testing.T, dir string) *Segments {
	t.Helper()
	s, err := OpenSegments(dir, config.HousekeepingConfig{})
	mustSegment(t, err)
	t.Cleanup(func() { mustSegment(t, s.Close()) })
	return s
}

func TestSegmentLifecycle(t *testing.T) {
	parent := t.TempDir()
	legacy := filepath.Join(parent, "MANIFEST")
	mustSegment(t, os.WriteFile(legacy, []byte("legacy"), 0600))
	reject := func(dir string) {
		t.Helper()
		if unexpected, err := OpenSegments(dir, config.HousekeepingConfig{}); err == nil {
			unexpected.Close()
			t.Errorf("opened unsafe or busy store %s", dir)
		}
	}
	reject(parent)
	dir := filepath.Join(parent, "child")
	db := openTemporary(t, dir)
	reject(dir)
	mustSegment(t, db.WriteSelfSample(time.Unix(1, 0), nil))
	mustSegment(t, db.rotate(t.Context()))
	reject(dir)
	mustSegment(t, db.Close())
	data, err := os.ReadFile(legacy)
	if err != nil || string(data) != "legacy" {
		t.Fatalf("flat data changed: %q %v", data, err)
	}
	link := filepath.Join(parent, "alias")
	if err := os.Symlink(dir, link); err == nil {
		reject(link)
	}
	extra := filepath.Join(db.segmentDir(1), "foreign")
	mustSegment(t, os.WriteFile(extra, []byte("keep"), 0600))
	reject(dir)
	mustSegment(t, os.Remove(extra))
	if err := os.Link(legacy, filepath.Join(db.segmentDir(1), "000032.sst")); err == nil {
		reject(dir)
		mustSegment(t, os.Remove(filepath.Join(db.segmentDir(1), "000032.sst")))
	}
	mustSegment(t, os.Rename(db.segmentDir(1), filepath.Join(parent, "moved")))
	reject(dir)
	if err := os.Symlink(filepath.Join(parent, "moved"), db.segmentDir(1)); err == nil {
		reject(dir)
	}
}

func TestSegmentRotation(t *testing.T) {
	dir := t.TempDir()
	db := openTemporary(t, dir)
	mustSegment(t, db.rotate(t.Context()))
	if db.cat.Active != 1 {
		t.Fatal("rotated an empty store")
	}
	mustSegment(t, db.WriteSelfSample(time.Unix(1, 0), nil))
	// Crash after preparing a successor but before publishing the catalog.
	next, err := db.prepare(2)
	mustSegment(t, err)
	mustSegment(t, next.WriteSelfSample(time.Unix(2, 0), nil))
	mustSegment(t, next.Close())
	mustSegment(t, db.Close())
	db = openTemporary(t, dir)
	mustSegment(t, db.StartLogicalUsage(t.Context()))
	if db.cat.Active != 1 || db.activeInfo.Max != 1e9 {
		t.Fatal("adopted unpublished generation")
	}
	mustSegment(t, db.rotate(t.Context()))
	if db.cat.Active != 2 || db.growth != 0 {
		t.Fatal("successor was not freshly initialized")
	}
	mustSegment(t, db.Close())
	mustSegment(t, os.WriteFile(filepath.Join(dir, "catalog"), []byte("bad"), 0600))
	if s, err := OpenSegments(dir, config.HousekeepingConfig{}); err == nil {
		s.Close()
		t.Fatal("accepted a corrupt catalog")
	}
}

func TestSegmentGroupSuppression(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	d := newTestSource(t, "test")
	a, err := db.ForSource(d)
	mustSegment(t, err)
	b, err := db.ForSource(newTestSource(t, "other"))
	mustSegment(t, err)
	at := time.Unix(10, 0)
	p := Point{Timestamp: at, Type: "gauge", Name: "v", Value: 1}
	snap := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "a", Value: 1}}}
	ctx := t.Context()
	mustSegment(t, a.Write(p))
	mustSegment(t, a.WriteSnapshot(ctx, "f", snap))
	mustSegment(t, db.rotate(ctx))
	before := db.LogicalUsage()
	mustSegment(t, a.WriteSnapshot(ctx, "f", snap))
	snap.Timestamp = at.Add(time.Second)
	mustSegment(t, a.WriteSnapshotIfChanged(ctx, "f", snap))
	mustSegment(t, a.WriteIfChanged(p))
	if !maps.Equal(before, db.LogicalUsage()) || db.growth != 0 {
		t.Fatal("identical writes increased accounting")
	}
	snap.Timestamp = at
	snap.Observations[0].Value = 2
	p.Type = "counter"
	group := Group{Points: []GroupPoint{{Point: p, ChangesOnly: true}}, Snapshots: []GroupSnapshot{{Family: "f", Snapshot: snap, ChangesOnly: true}}}
	if err := a.WriteGroup(ctx, group); err == nil || !maps.Equal(before, db.LogicalUsage()) {
		t.Fatalf("conflicting group published in part: %v", err)
	}
	count, err := b.WriteGroupCount(ctx, group)
	if err != nil || count != 2 {
		t.Fatalf("source conflict: n=%d %v", count, err)
	}
	count, err = a.WritePointCount(p, true)
	if err != nil || count != 1 {
		t.Fatalf("type change: n=%d %v", count, err)
	}
	mustSegment(t, db.rotate(ctx))
	late := p
	late.Timestamp = time.Unix(9, 0)
	late.Value = 99
	mustSegment(t, a.Write(late))
	count, err = a.WritePointCount(p, true)
	if err != nil || count != 0 {
		t.Fatalf("chose late write over newer value: n=%d %v", count, err)
	}
}

func TestSegmentAccounting(t *testing.T) {
	dir := t.TempDir()
	db := openTemporary(t, dir)
	a, err := db.ForSource(newTestSource(t, "a"))
	mustSegment(t, err)
	p := Point{Timestamp: time.Unix(1, 0), Type: "text", Name: "v", Text: "one"}
	mustSegment(t, a.Write(p))
	first := db.LogicalUsage()
	mustSegment(t, db.rotate(t.Context()))
	p.Timestamp = time.Unix(2, 0)
	mustSegment(t, a.Write(p))
	want := db.LogicalUsage()
	if want[a.Source().ID] != 2*first[a.Source().ID] || want[a.Source().ID] == 0 {
		t.Fatalf("incorrect totals %v %v", first, want)
	}
	// Bypass the orderly checkpoint to leave a partially covered active generation.
	mustSegment(t, db.active.Close())
	mustSegment(t, db.lock.Close())
	db.closed = true
	db = openTemporary(t, dir)
	if db.LogicalUsage() != nil {
		t.Fatal("published partial totals")
	}
	mustSegment(t, db.StartLogicalUsage(t.Context()))
	if !maps.Equal(want, db.LogicalUsage()) {
		t.Fatalf("replayed %v want %v", db.LogicalUsage(), want)
	}
	mustSegment(t, db.CheckpointUsage(time.Now(), true))
	mustSegment(t, db.active.db.Update(func(tx *badger.Txn) error { return tx.Delete([]byte(adjustmentKey)) }))
	mustSegment(t, db.active.Close())
	mustSegment(t, db.lock.Close())
	db.closed = true
	db = openTemporary(t, dir)
	if !errors.Is(db.RestoreLogicalUsage(), badger.ErrKeyNotFound) || db.LogicalUsage() != nil {
		t.Fatal("trusted broken accounting")
	}
	a, err = db.ForSource(a.Source())
	mustSegment(t, err)
	mustSegment(t, a.Write(p))
	mustSegment(t, db.rotate(t.Context()))
	if db.LogicalUsage() != nil {
		t.Fatal("published partial sealed accounting")
	}
}
func TestSegmentFailedPublication(t *testing.T) {
	dir := t.TempDir()
	db := openTemporary(t, dir)
	src, err := db.ForSource(newTestSource(t, "a"))
	mustSegment(t, err)
	p := Point{Timestamp: time.Unix(1, 0), Name: "n", Type: "counter"}
	mustSegment(t, src.Write(p))
	mustSegment(t, os.Mkdir(db.segmentDir(2), 0700))
	if err := db.rotate(t.Context()); err == nil {
		t.Fatal("adopted unmarked preparation")
	}
	mustSegment(t, os.Remove(db.segmentDir(2)))
	// Force catalog publication to fail after the predecessor was closed.
	mustSegment(t, os.Mkdir(db.stagePath(), 0700))
	if err := db.rotate(t.Context()); err == nil {
		t.Fatal("published an incomplete handoff")
	}
	mustSegment(t, os.Remove(db.stagePath()))
	p.Timestamp = time.Unix(2, 0)
	mustSegment(t, src.Write(p))
	if db.cat.Active != 1 || db.LogicalUsage() == nil {
		t.Fatal("lost the authoritative writer")
	}
	mustSegment(t, db.rotate(t.Context()))
	values, err := src.Query("n", time.Unix(0, 0), time.Unix(3, 0))
	if err != nil || len(values) != 2 {
		t.Fatalf("lost writes after retry: %v %v", values, err)
	}
	mustSegment(t, db.Close())
	db = openTemporary(t, dir)
	mustSegment(t, db.StartLogicalUsage(t.Context()))
	if db.cat.Active != 2 {
		t.Fatal("did not preserve the published generation")
	}
}

// Request a root sync at publication, after successor preparation.
type syncBeforePublish struct {
	context.Context
	db *Segments
}

func (ctx syncBeforePublish) Err() error {
	if _, err := os.Stat(ctx.db.segmentDir(ctx.db.cat.Active + 1)); err == nil {
		ctx.db.needsSync = true
	}
	return ctx.Context.Err()
}

func TestSegmentFailedRollbackDrainsHistory(t *testing.T) {
	ctx := t.Context()
	db, a, _ := hkFixture(t, config.HousekeepingConfig{}, 1)
	mustSegment(t, a.Write(Point{Name: "n", Timestamp: hkTime(2), Type: "gauge", Value: 2}))
	prefixes := a.scalarPrefixes("n")
	view, err := db.snapshotFor(ctx, prefixes, minPointTime, hkTime(1), true)
	mustSegment(t, err)
	defer func() {
		if view != nil {
			view.close()
		}
	}()

	// Fail publication and prevent reopening the closed predecessor.
	attempted := make(chan struct{})
	failure := errors.New("publication failed")
	db.syncRoot = func(string) error {
		close(attempted)
		if err := os.Remove(filepath.Join(db.segmentDir(2), "OWNER")); err != nil {
			return err
		}
		return failure
	}
	done := make(chan error, 1)
	go func() { done <- db.rotate(syncBeforePublish{ctx, db}) }()
	select {
	case <-attempted:
	case err := <-done:
		t.Fatalf("rotation exited before publication: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("rotation stalled before publication")
	}
	// Rotation holds mu from publication until it starts draining views.
	db.mu.Lock()
	closed := db.closed
	db.mu.Unlock()
	if !closed {
		t.Fatal("failed rollback still admits new requests")
	}
	probe, err := os.OpenFile(filepath.Join(db.dir, "LOCK"), os.O_RDWR, 0)
	mustSegment(t, err)
	defer probe.Close()
	if lockStore(probe) == nil {
		t.Fatal("released root lock while a historical view remained pinned")
	}
	p, found, err := view.latest(ctx, "n", prefixes, hkTime(1), 1024)
	if err != nil || !found || p.Value != 1 {
		t.Fatalf("historical read during shutdown: %+v %v", p, err)
	}
	view.close()
	view = nil
	select {
	case err := <-done:
		if !errors.Is(err, failure) || !errors.Is(err, errOwnership) {
			t.Fatalf("lost publication or reopen failure: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("last historical release did not unblock shutdown")
	}
	mustSegment(t, lockStore(probe))
}

func TestSegmentRejectLinkedCatalogOnPublication(t *testing.T) {
	dir := t.TempDir()
	db := openTemporary(t, dir)
	mustSegment(t, db.WriteSelfSample(time.Unix(1, 0), nil))
	catalog := filepath.Join(dir, "catalog")
	alias := filepath.Join(t.TempDir(), "copy")
	if err := os.Link(catalog, alias); err != nil {
		t.Skip(err)
	}
	if err := db.rotate(t.Context()); err == nil {
		t.Fatal("overwrote linked catalog")
	}
	a, err := os.Stat(alias)
	mustSegment(t, err)
	b, err := os.Stat(catalog)
	mustSegment(t, err)
	if !os.SameFile(a, b) {
		t.Fatal("unlinked shared catalog")
	}
}
func TestSegmentInterruptedStaging(t *testing.T) {
	dir := t.TempDir()
	db := openTemporary(t, dir)
	mustSegment(t, db.WriteSelfSample(time.Unix(1, 0), nil))
	stage := filepath.Join(dir, "segments", ".prepare-"+db.identity)
	mustSegment(t, os.Mkdir(stage, 0700))
	mustSegment(t, db.Close())
	db = openTemporary(t, dir)
	mustSegment(t, db.rotate(t.Context()))
	mustSegment(t, db.WriteSelfSample(time.Unix(2, 0), nil))
	mustSegment(t, os.Mkdir(stage, 0700))
	mustSegment(t, os.WriteFile(filepath.Join(stage, "OWNER"), []byte(db.marker(3)[:4]), 0600))
	mustSegment(t, db.rotate(t.Context()))
	mustSegment(t, db.Close())
	mustSegment(t, os.Mkdir(stage, 0700))
	mustSegment(t, os.WriteFile(filepath.Join(stage, "foreign"), []byte("preserve"), 0600))
	if s, err := OpenSegments(dir, config.HousekeepingConfig{}); err == nil {
		s.Close()
		t.Fatal("adopted foreign files")
	}
	content, err := os.ReadFile(filepath.Join(stage, "foreign"))
	if err != nil || string(content) != "preserve" {
		t.Fatal("changed unrelated file")
	}
}

func TestSegmentReopenChecksPredecessor(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	mustSegment(t, db.active.Close())
	db.closed = true
	defer db.lock.Close()
	dir := db.segmentDir(1)
	target := t.TempDir()
	mustSegment(t, os.Rename(dir, dir+"-replaced"))
	if err := os.Symlink(target, dir); err != nil {
		t.Skip(err)
	}
	if current, err := db.openActive(); err == nil {
		current.Close()
		t.Fatal("writable reopen followed replacement link")
	}
}

func TestSegmentInitialPreparation(t *testing.T) {
	dir := t.TempDir()
	db := &Segments{dir: dir, now: time.Now}
	fresh, err := db.acquire()
	mustSegment(t, err)
	if !fresh {
		t.Fatal("expected new root")
	}
	pending, err := db.prepare(1)
	mustSegment(t, err)
	mustSegment(t, pending.Close())
	mustSegment(t, db.lock.Close())
	db = openTemporary(t, dir)
	mustSegment(t, db.WriteSelfSample(time.Unix(1, 0), nil))
	mustSegment(t, db.Close())
	mustSegment(t, os.Remove(filepath.Join(dir, "catalog")))
	if s, err := OpenSegments(dir, config.HousekeepingConfig{}); err == nil {
		s.Close()
		t.Fatal("reset a previously published root")
	}
}

func TestSegmentDirectorySyncFailure(t *testing.T) {
	dir := t.TempDir()
	db := openTemporary(t, dir)
	s, err := db.ForSource(newTestSource(t, "alpha"))
	mustSegment(t, err)
	p := Point{Timestamp: time.Unix(1, 0), Name: "x", Type: "gauge"}
	mustSegment(t, s.Write(p))
	failure := errors.New("root sync failed")
	fail := func(string) error { return failure }
	db.syncRoot = fail
	if err := db.rotate(t.Context()); !errors.Is(err, failure) {
		t.Fatalf("rotation error %v", err)
	}
	p.Timestamp = time.Unix(2, 0)
	if err := s.Write(p); !errors.Is(err, failure) {
		t.Fatalf("accepted successor write: %v", err)
	}
	if err := db.WriteSelfSample(p.Timestamp, nil); !errors.Is(err, failure) {
		t.Fatalf("accepted sample: %v", err)
	}
	if err := db.CheckpointUsage(p.Timestamp, true); !errors.Is(err, failure) {
		t.Fatalf("accepted checkpoint sample: %v", err)
	}
	db.syncRoot = syncDir
	mustSegment(t, s.Write(p))
	next := db.cat
	part := next.Closed[0]
	next.Closed = nil
	next.Pending = &part
	next.Through = &part.Max
	db.syncRoot = fail
	if err := db.publish(next); !errors.Is(err, failure) {
		t.Fatalf("retirement error %v", err)
	}
	if err := db.removeSegment(1); !errors.Is(err, failure) {
		t.Fatalf("removal error %v", err)
	}
	if _, err := os.Stat(filepath.Join(db.segmentDir(1), "MANIFEST")); err != nil {
		t.Fatal("unlinked before durable publication")
	}
	db.syncRoot = syncDir
	mustSegment(t, db.removeSegment(1))
	mustSegment(t, db.Close())
	db = openTemporary(t, dir)
	s, err = db.ForSource(s.Source())
	mustSegment(t, err)
	got, ok, err := s.Latest("x")
	if err != nil || !ok || !got.Timestamp.Equal(p.Timestamp) {
		t.Fatalf("lost acknowledged successor write %+v %v", got, err)
	}
}
