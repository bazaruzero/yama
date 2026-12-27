package store

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

func TestScopedSnapshotsReopen(t *testing.T) {
	dir := t.TempDir()
	a := newTestSource(t, "db-a")
	b := newTestSource(t, "db-b")
	family := " We?分/Lock\x00 %+ " + strings.Repeat("x", 65_000)
	standardFamily := "wait.activity /%+? #名\x00"
	otherFamily := "wait.activity /%+? #名\x00 "
	before := time.Unix(0, -1).UTC()
	after := time.Unix(0, 1).UTC()
	old := dynamic.Snapshot{Timestamp: before, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{}}
	zero := dynamic.Snapshot{Timestamp: after, ValueType: dynamic.Counter, Observations: []dynamic.Observation{{Key: "CPU", Value: 0}}}
	other := dynamic.Snapshot{Timestamp: after, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "CPU", Value: 8}}}
	legacy := Point{Name: standardFamily, Type: "gauge", Value: 75, Timestamp: after}
	pointA := Point{Name: standardFamily, Type: "counter", Value: 3, Timestamp: after}
	pointB := Point{Name: standardFamily, Type: "gauge", Value: 7, Timestamp: after}

	withStore := func(check func(*BadgerStore)) {
		t.Helper()
		db, err := OpenBadger(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := db.Close(); err != nil {
				t.Error(err)
			}
		}()
		check(db)
	}
	withStore(func(db *BadgerStore) {
		scoped := requireSource(t, db, a)
		if err := db.Write(legacy); err != nil {
			t.Fatal(err)
		}
		if err := scoped.Write(pointA); err != nil {
			t.Fatal(err)
		}
		writeSnapshot(t, scoped, standardFamily, zero)
		writeSnapshot(t, scoped, standardFamily, dynamic.Snapshot{Timestamp: before, ValueType: dynamic.Gauge})
		writeSnapshot(t, scoped, otherFamily, other)
		writeSnapshot(t, scoped, family, other)
	})
	withStore(func(db *BadgerStore) {
		scoped := requireSource(t, db, b)
		requireSnapshots(t, scoped, standardFamily, before, after, nil)
		requirePoints(t, scoped, standardFamily, before, after, nil)
		writeSnapshot(t, scoped, standardFamily, other)
		if err := scoped.Write(pointB); err != nil {
			t.Fatal(err)
		}
	})
	withStore(func(db *BadgerStore) {
		scoped := requireSource(t, db, a)
		requireSnapshots(t, scoped, standardFamily, before, after, []dynamic.Snapshot{old, zero})
		requireSnapshots(t, scoped, standardFamily, after, after, []dynamic.Snapshot{zero})
		requireSnapshots(t, scoped, standardFamily, after, before, nil)
		requireSnapshots(t, scoped, otherFamily, before, after, []dynamic.Snapshot{other})
		requireSnapshots(t, scoped, family, before, after, []dynamic.Snapshot{other})
		requireSnapshots(t, scoped, strings.ToUpper(standardFamily), before, after, nil)
		requirePoints(t, scoped, standardFamily, before, after, []Point{pointA})
		otherSource := requireSource(t, db, b)
		requireSnapshots(t, otherSource, standardFamily, before, after, []dynamic.Snapshot{other})
		requirePoints(t, otherSource, standardFamily, before, after, []Point{pointB})
		requirePoints(t, db, standardFamily, after, after, []Point{legacy})
	})
}

func TestScopedSnapshotReplay(t *testing.T) {
	_, scoped := newSnapshotStore(t)
	ts := time.Unix(0, 4).UTC()
	unsorted := []dynamic.Observation{{Key: "á", Value: 1}, {Key: "a", Value: 2}, {Key: " A ", Value: 0}}
	sorted := []dynamic.Observation{{Key: " A ", Value: 0}, {Key: "a", Value: 2}, {Key: "á", Value: 1}}
	writeSnapshot(t, scoped, "family", dynamic.Snapshot{Timestamp: ts.In(time.FixedZone("offset", -3600)), ValueType: dynamic.Gauge, Observations: unsorted})
	if unsorted[0].Key != "á" {
		t.Fatal("write reordered caller's observations")
	}
	want := dynamic.Snapshot{Timestamp: ts, ValueType: dynamic.Gauge, Observations: sorted}
	writeSnapshot(t, scoped, "family", want)
	for _, conflict := range []dynamic.Snapshot{
		{Timestamp: ts, ValueType: dynamic.Counter, Observations: sorted},
		{Timestamp: ts, ValueType: dynamic.Gauge, Observations: sorted[:2]},
		{Timestamp: ts, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: " A ", Value: 7}, sorted[1], sorted[2]}},
	} {
		if err := scoped.WriteSnapshot(t.Context(), "family", conflict); err == nil {
			t.Errorf("accepted conflicting replay %+v", conflict)
		}
	}
	requireSnapshots(t, scoped, "family", ts, ts, []dynamic.Snapshot{want})
}

func TestScopedSnapshotRejectsDigestCollision(t *testing.T) {
	db, scoped := newSnapshotStore(t)
	family := "family/名\x00"
	ts := time.Unix(0, 4).UTC()
	snapshot := dynamic.Snapshot{Timestamp: ts, ValueType: dynamic.Gauge}
	writeSnapshot(t, scoped, family, snapshot)
	nameKey := testSnapshotKindKey(scoped, family, dynamicFamilyNameKind, time.Time{})
	const different = "family/名\x00 "
	if err := db.db.Update(func(txn *badger.Txn) error { return txn.Set(nameKey, []byte(different)) }); err != nil {
		t.Fatal(err)
	}
	if err := scoped.VisitSnapshots(t.Context(), family, ts, ts, func(dynamic.Snapshot) error {
		t.Error("visitor received a snapshot under a conflicting digest")
		return nil
	}); err == nil {
		t.Error("read accepted a conflicting digest")
	}
	if err := scoped.WriteSnapshot(t.Context(), family, snapshot); err == nil {
		t.Error("write accepted a conflicting digest")
	}
	if err := db.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(nameKey)
		if err != nil {
			return err
		}
		return item.Value(func(value []byte) error {
			if string(value) != different {
				t.Errorf("write changed name mapping to %q", value)
			}
			return nil
		})
	}); err != nil {
		t.Fatal(err)
	}
}

func TestScopedSnapshotAtomicVisibility(t *testing.T) {
	db, scoped := newSnapshotStore(t)
	const family = "family"
	first := dynamic.Snapshot{Timestamp: time.Unix(0, 1).UTC(), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{}}
	second := dynamic.Snapshot{Timestamp: time.Unix(0, 2).UTC(), ValueType: dynamic.Counter, Observations: []dynamic.Observation{{Key: "A", Value: 1}, {Key: "B", Value: 2}}}
	third := second
	third.Timestamp = time.Unix(0, 3).UTC()
	writeSnapshot(t, scoped, family, first)

	invalid := third
	invalid.Observations = []dynamic.Observation{{Key: "valid", Value: 1}, {Key: "invalid", Value: math.Inf(1)}}
	if err := scoped.WriteSnapshot(t.Context(), "unregistered", invalid); err == nil {
		t.Error("write accepted an invalid final observation")
	}
	if err := db.db.View(func(txn *badger.Txn) error {
		for _, kind := range []byte{dynamicFamilyNameKind, dynamicSnapshotKind} {
			_, err := txn.Get(testSnapshotKindKey(scoped, "unregistered", kind, third.Timestamp))
			if !errors.Is(err, badger.ErrKeyNotFound) {
				t.Errorf("failed write left record kind %d, Get error = %v", kind, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, snapshot := range []dynamic.Snapshot{
		{Timestamp: third.Timestamp, ValueType: "invalid"},
		{Timestamp: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), ValueType: dynamic.Gauge},
	} {
		if err := scoped.WriteSnapshot(t.Context(), family, snapshot); err == nil {
			t.Errorf("write accepted invalid snapshot %+v", snapshot)
		}
	}

	var observed []dynamic.Snapshot
	err := scoped.VisitSnapshots(t.Context(), family, first.Timestamp, third.Timestamp, func(snapshot dynamic.Snapshot) error {
		observed = append(observed, snapshot)
		if len(observed) != 1 {
			return nil
		}
		// Hold this read transaction open while a racing writer commits both rows.
		written := make(chan error, 1)
		go func() { written <- scoped.WriteSnapshot(t.Context(), family, second) }()
		return <-written
	})
	if err != nil || !reflect.DeepEqual(observed, []dynamic.Snapshot{first}) {
		t.Fatalf("overlapping read observed %+v, error %v, want original read view", observed, err)
	}
	requireSnapshots(t, scoped, family, first.Timestamp, third.Timestamp, []dynamic.Snapshot{first, second})
}

func TestScopedSnapshotConcurrentReplay(t *testing.T) {
	_, scoped := newSnapshotStore(t)
	const family = "new family"
	ts := time.Unix(0, 1).UTC()
	snapshot := dynamic.Snapshot{Timestamp: ts, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "CPU", Value: 0}}}
	start := make(chan struct{})
	results := make(chan error, 8)
	for range cap(results) {
		go func() {
			<-start
			results <- scoped.WriteSnapshot(t.Context(), family, snapshot)
		}()
	}
	close(start)
	for range cap(results) {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	requireSnapshots(t, scoped, family, ts, ts, []dynamic.Snapshot{snapshot})
}

func TestScopedSnapshotCancellation(t *testing.T) {
	_, scoped := newSnapshotStore(t)
	first := dynamic.Snapshot{Timestamp: time.Unix(0, 1).UTC(), ValueType: dynamic.Gauge}
	second := dynamic.Snapshot{Timestamp: time.Unix(0, 2).UTC(), ValueType: dynamic.Counter}
	writeSnapshot(t, scoped, "family", first)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := scoped.WriteSnapshot(ctx, "family", second); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled write = %v", err)
	}
	requireSnapshots(t, scoped, "family", second.Timestamp, second.Timestamp, nil)
	if err := scoped.VisitSnapshots(ctx, "unknown", first.Timestamp, second.Timestamp, func(dynamic.Snapshot) error {
		t.Error("canceled read called visitor")
		return nil
	}); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled read = %v", err)
	}
	writeSnapshot(t, scoped, "family", second)
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	visits := 0
	err := scoped.VisitSnapshots(ctx, "family", first.Timestamp, second.Timestamp, func(dynamic.Snapshot) error {
		visits++
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || visits != 1 {
		t.Errorf("canceled visitor returned %v after %d visits, want cancellation after one visit", err, visits)
	}
	visitorErr := errors.New("stop visiting")
	visits = 0
	err = scoped.VisitSnapshots(t.Context(), "family", first.Timestamp, second.Timestamp, func(dynamic.Snapshot) error {
		visits++
		return visitorErr
	})
	if !errors.Is(err, visitorErr) || visits != 1 {
		t.Errorf("visitor error = %v after %d visits, want original error after one visit", err, visits)
	}
}

func TestScopedSnapshotLimits(t *testing.T) {
	_, scoped := newSnapshotStore(t)
	observations := func(start int, count int) []dynamic.Observation {
		out := make([]dynamic.Observation, count)
		for i := range out {
			out[i].Key = fmt.Sprintf("k%03d", start+i)
		}
		return out
	}
	for i, keys := range [][]dynamic.Observation{observations(0, 256), observations(256, 256), observations(0, 1), observations(512, 1)} {
		writeSnapshot(t, scoped, "family", dynamic.Snapshot{Timestamp: time.Unix(0, int64(i)).UTC(), ValueType: dynamic.Gauge, Observations: keys})
	}
	for _, tc := range []struct {
		name       string
		end        int64
		wantVisits int
		wantLimit  bool
	}{
		{"inclusive category boundary and repeat", 2, 3, false},
		{"excess category", 3, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			visits := 0
			err := scoped.VisitSnapshots(t.Context(), "family", time.Unix(0, 0), time.Unix(0, tc.end), func(dynamic.Snapshot) error {
				visits++
				return nil
			})
			if (tc.wantLimit && !errors.Is(err, dynamic.ErrRangeLimit)) || (!tc.wantLimit && err != nil) || visits != tc.wantVisits {
				t.Errorf("visited %d snapshots, error %v, want %d visits and limit error=%v", visits, err, tc.wantVisits, tc.wantLimit)
			}
		})
	}
	t.Run("snapshot count boundary", func(t *testing.T) {
		budget := snapshotReadBudget{snapshots: 99_999}
		if err := budget.add(nil); err != nil {
			t.Fatalf("100000th snapshot failed: %v", err)
		}
		if err := budget.add(nil); !errors.Is(err, dynamic.ErrRangeLimit) {
			t.Errorf("100001st snapshot returned %v, want range limit", err)
		}
	})
	t.Run("observation count boundary", func(t *testing.T) {
		budget := snapshotReadBudget{observations: 499_999}
		keys := observations(0, 1)
		if err := budget.add(keys); err != nil {
			t.Fatalf("500000th observation failed: %v", err)
		}
		if err := budget.add(keys); !errors.Is(err, dynamic.ErrRangeLimit) {
			t.Errorf("500001st observation returned %v, want range limit", err)
		}
	})
}

func TestScopedSnapshotRejectsCorruptRecord(t *testing.T) {
	db, scoped := newSnapshotStore(t)
	const family = "family"
	ts := time.Unix(0, 4).UTC()
	writeSnapshot(t, scoped, family, dynamic.Snapshot{Timestamp: ts, ValueType: dynamic.Gauge})
	key := testSnapshotKindKey(scoped, family, dynamicSnapshotKind, ts)
	for _, tc := range []struct {
		name  string
		value []byte
	}{
		{"unknown format version", []byte{2, 'g', 0, 0}},
		{"unknown base type", []byte{1, 'X', 0, 0}},
		{"excess observation count", []byte{1, 'g', 0xff, 0xff}},
		{"truncated row", []byte{1, 'g', 0, 1, 0, 1, 'A'}},
		{"invalid category", []byte{1, 'g', 0, 1, 0, 1, 0xff, 0, 0, 0, 0, 0, 0, 0, 0}},
		{"non-finite value", []byte{1, 'g', 0, 1, 0, 1, 'A', 0x7f, 0xf0, 0, 0, 0, 0, 0, 0}},
		{"trailing bytes", []byte{1, 'g', 0, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := db.db.Update(func(txn *badger.Txn) error { return txn.Set(key, tc.value) }); err != nil {
				t.Fatal(err)
			}
			if err := scoped.VisitSnapshots(t.Context(), family, ts, ts, func(dynamic.Snapshot) error {
				t.Error("visitor received corrupt snapshot")
				return nil
			}); err == nil {
				t.Error("read accepted corrupt snapshot")
			}
		})
	}
}

func TestScopedSnapshotMissingNameMapping(t *testing.T) {
	db, scoped := newSnapshotStore(t)
	const family = "family"
	ts := time.Unix(0, 4).UTC()
	snapshot := dynamic.Snapshot{Timestamp: ts, ValueType: dynamic.Gauge}
	writeSnapshot(t, scoped, family, snapshot)
	nameKey := testSnapshotKindKey(scoped, family, dynamicFamilyNameKind, time.Time{})
	if err := db.db.Update(func(txn *badger.Txn) error { return txn.Delete(nameKey) }); err != nil {
		t.Fatal(err)
	}
	if err := scoped.VisitSnapshots(t.Context(), family, ts, ts, func(dynamic.Snapshot) error {
		t.Error("visitor received snapshot with missing name mapping")
		return nil
	}); err == nil {
		t.Error("read accepted missing name mapping")
	}
	snapshot.Timestamp = ts.Add(time.Nanosecond)
	if err := scoped.WriteSnapshot(t.Context(), family, snapshot); err == nil {
		t.Error("write registered an unverified name for existing records")
	}
}

func testSnapshotKindKey(scoped *ScopedStore, family string, kind byte, ts time.Time) []byte {
	digest := sha256.Sum256([]byte(family))
	prefix := append([]byte(scopedNamespace+scoped.Source().ID), digest[:]...)
	if kind == dynamicFamilyNameKind {
		return scopedRecordKey(prefix, kind)
	}
	return pointKey(append(prefix, kind), ts, signedTimeMask)
}

func newSnapshotStore(t *testing.T) (*BadgerStore, *ScopedStore) {
	t.Helper()
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db, requireSource(t, db, newTestSource(t, "db-a"))
}

func writeSnapshot(t *testing.T, scoped *ScopedStore, family string, snapshot dynamic.Snapshot) {
	t.Helper()
	if err := scoped.WriteSnapshot(t.Context(), family, snapshot); err != nil {
		t.Fatal(err)
	}
}

func requireSnapshots(t *testing.T, scoped *ScopedStore, family string, from, to time.Time, want []dynamic.Snapshot) {
	t.Helper()
	var got []dynamic.Snapshot
	err := scoped.VisitSnapshots(t.Context(), family, from, to, func(snapshot dynamic.Snapshot) error {
		got = append(got, snapshot)
		return nil
	})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("VisitSnapshots(%.120q, %s, %s) = %+v, %v, want %+v", family, from, to, got, err, want)
	}
}

func TestSnapshotIfChangedKeepsWholeTransitionsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	desc := newTestSource(t, "db-a")
	db, err := OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := dynamic.Snapshot{Timestamp: time.Unix(0, -1).UTC(), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "a"}, {Key: "b", Value: 1}}}
	writeSnapshot(t, requireSource(t, db, desc), "f", first)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := requireSource(t, db, desc)
	other := requireSource(t, db, newTestSource(t, "db-b"))
	if err := other.WriteSnapshotIfChanged(t.Context(), "f", first); err != nil {
		t.Fatal(err)
	}
	requireSnapshots(t, other, "f", minPointTime, maxPointTime, []dynamic.Snapshot{first})

	write := func(n int64, typ dynamic.ValueType, rows ...dynamic.Observation) dynamic.Snapshot {
		t.Helper()
		snap := dynamic.Snapshot{Timestamp: time.Unix(0, n).UTC(), ValueType: typ, Observations: rows}
		if err := s.WriteSnapshotIfChanged(t.Context(), "f", snap); err != nil {
			t.Fatal(err)
		}
		return snap
	}
	a := dynamic.Observation{Key: "a"}
	b := dynamic.Observation{Key: "b", Value: 2}
	before := db.db.MaxVersion()
	write(0, dynamic.Gauge, first.Observations[1], a)
	if db.db.MaxVersion() != before {
		t.Fatal("reordered snapshot committed a write")
	}
	write(1, dynamic.Gauge, dynamic.Observation{Key: "a", Value: math.Copysign(0, -1)}, first.Observations[1])
	changed := write(2, dynamic.Gauge, a, b)
	typed := write(3, dynamic.Counter, a, b)
	removed := write(4, dynamic.Counter, a)
	empty := write(5, dynamic.Counter, []dynamic.Observation{}...)
	write(6, dynamic.Counter)
	zero := write(7, dynamic.Counter, a)
	if err := s.WriteSnapshotIfChanged(t.Context(), "f", first); err != nil {
		t.Fatal(err)
	}
	conflict := zero
	conflict.Timestamp = first.Timestamp
	if err := s.WriteSnapshotIfChanged(t.Context(), "f", conflict); err == nil {
		t.Fatal("accepted conflicting replay matching latest")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := s.WriteSnapshotIfChanged(ctx, "f", zero); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled replay: %v", err)
	}
	requireSnapshots(t, s, "f", minPointTime, maxPointTime, []dynamic.Snapshot{first, changed, typed, removed, empty, zero})
}

func TestSnapshotIfChangedFailsOnCorruptLatest(t *testing.T) {
	db, s := newSnapshotStore(t)
	snap := dynamic.Snapshot{Timestamp: time.Unix(0, 1).UTC(), ValueType: dynamic.Gauge}
	writeSnapshot(t, s, "f", snap)
	key := pointKey(append(s.metricPrefix("f"), dynamicSnapshotKind), snap.Timestamp, signedTimeMask)
	if err := db.db.Update(func(txn *badger.Txn) error { return txn.Set(key, []byte("bad")) }); err != nil {
		t.Fatal(err)
	}
	snap.Timestamp = snap.Timestamp.Add(time.Second)
	if err := s.WriteSnapshotIfChanged(t.Context(), "f", snap); err == nil {
		t.Fatal("ignored corrupt snapshot")
	}
	requireSnapshots(t, s, "f", snap.Timestamp, maxPointTime, nil)
}
