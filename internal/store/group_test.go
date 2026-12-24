package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/records"
)

func TestRecordsGroupStorage(t *testing.T) {
	db, st := newSnapshotStore(t)
	first := time.Unix(0, 1).UTC()
	a, b := map[string]any{"id": "A", "n": 0.0}, map[string]any{"id": "B", "n": 1.0}
	fields := []records.Field{{Name: "id", Type: "text"}, {Name: "n", Type: "number"}}
	envelope := func(items []any) string {
		t.Helper()
		s, err := records.Encode("id", fields, items)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	active := envelope([]any{a, b})
	reordered := envelope([]any{b, a})
	b["n"] = 2.0
	changed := envelope([]any{a, b})
	less := envelope([]any{a})
	fields[0], fields[1] = fields[1], fields[0]
	schema := envelope([]any{a})
	done := envelope([]any{})
	other := requireSource(t, db, newTestSource(t, "other"))
	for i, value := range []string{active, reordered, changed, less, schema, done, done} {
		at := first.Add(time.Duration(i) * time.Second)
		p := Point{Name: "work", Type: "text", Timestamp: at, Text: value}
		group := Group{Points: []GroupPoint{{Point: p, ChangesOnly: true}, {Point: Point{Name: "n", Type: "gauge", Timestamp: at}}}}
		if n, err := st.WriteGroupCount(t.Context(), group); err != nil || n != map[bool]int{true: 1, false: 2}[i == 1 || i == 6] {
			t.Fatalf("poll %d stored %d, %v", i, n, err)
		}
		if i == 1 {
			if n, err := other.WriteGroupCount(t.Context(), group); err != nil || n != 2 {
				t.Fatalf("second source stored %d, %v", n, err)
			}
			requireLatest(t, other, p)
		}
		if i == 1 {
			p.Timestamp = first
		}
		if i == 6 {
			p.Timestamp = at.Add(-time.Second)
		}
		requireLatest(t, st, p)
	}
}

func TestGroupStorageRetriesBadgerConflict(t *testing.T) {
	db, s := newAccountingStore(t)
	first := time.Unix(0, 1).UTC()
	next := first.Add(time.Second)
	prior := Point{Name: "state.active", Type: "gauge", Value: 1, Timestamp: first}
	repeated := prior
	repeated.Timestamp = next
	commits := Point{Name: "commits", Type: "counter", Value: 7, Timestamp: next}
	waits := dynamic.Snapshot{
		Timestamp:    next,
		ValueType:    dynamic.Gauge,
		Observations: []dynamic.Observation{{Key: "CPU", Value: 1}},
	}

	attempts := 0
	err := s.updateWithRetry(t.Context(), func(txn *writeTxn) error {
		attempts++
		if attempts > 2 {
			t.Fatal("unexpected additional retry")
		}
		var count int
		if err := s.stagePoint(txn, repeated, true, &count); err != nil {
			return err
		}
		if err := s.stagePoint(txn, commits, false, &count); err != nil {
			return err
		}
		if err := s.stageSnapshot(txn, "waits", waits, false, &count); err != nil {
			return err
		}
		if count != 4-attempts {
			t.Fatalf("staged values on attempt %d: %d", attempts, count)
		}
		if attempts == 1 {
			// Register the same metric in a competing transaction before commit.
			// The retry must compare against this reading and skip the repeat.
			return s.Write(prior)
		}
		return nil
	})
	if err != nil || attempts != 2 {
		t.Fatalf("attempts = %d, error = %v, want success after one conflict", attempts, err)
	}
	requirePoints(t, s, prior.Name, first, next, []Point{prior})
	requirePoints(t, s, commits.Name, first, next, []Point{commits})
	requireSnapshots(t, s, "waits", first, next, []dynamic.Snapshot{waits})
	checkLogical(t, db, s)
}

func TestGroupStorage(t *testing.T) {
	first := time.Unix(0, 1).UTC()
	next := first.Add(time.Second)
	empty := dynamic.Snapshot{Timestamp: first, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{}}

	t.Run("late snapshot conflict rolls back points and name registrations", func(t *testing.T) {
		db, s := newSnapshotStore(t)
		writeSnapshot(t, s, "waits", empty)
		before := db.db.MaxVersion()
		point := Point{Name: "state.active", Type: "gauge", Value: 1, Timestamp: first}
		work := Point{Name: "work", Type: "text", Text: `{"format":"yama.records.v1","key":"id","fields":[{"name":"id","type":"text"}],"rows":[]}`, Timestamp: first}
		conflict := empty
		conflict.Observations = []dynamic.Observation{{Key: "CPU", Value: 1}}
		group := Group{
			Points: []GroupPoint{{Point: point}, {Point: work}},
			Snapshots: []GroupSnapshot{
				{Family: "users", Snapshot: empty},
				{Family: "waits", Snapshot: conflict, ChangesOnly: true},
			},
		}
		if count, err := s.WriteGroupCount(t.Context(), group); err == nil || count != 0 {
			t.Fatalf("conflicting snapshot committed %d values: %v", count, err)
		}
		if db.db.MaxVersion() != before {
			t.Error("failed group committed records or name registrations")
		}
		requirePoints(t, s, "state.active", first, first, nil)
		requirePoints(t, s, "work", first, first, nil)
		requireSnapshots(t, s, "users", first, first, nil)
		requireSnapshots(t, s, "waits", first, first, []dynamic.Snapshot{empty})

		group.Snapshots[1].Snapshot = empty
		if err := s.WriteGroup(t.Context(), group); err != nil {
			t.Fatalf("retry with identical snapshot: %v", err)
		}
		requirePoints(t, s, "state.active", first, first, []Point{point})
		requireLatest(t, s, work)
		requireSnapshots(t, s, "users", first, first, []dynamic.Snapshot{empty})
		requireSnapshots(t, s, "waits", first, first, []dynamic.Snapshot{empty})
	})

	t.Run("cancellation leaves no records", func(t *testing.T) {
		db, s := newSnapshotStore(t)
		before := db.db.MaxVersion()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		group := Group{
			Points:    []GroupPoint{{Point: Point{Name: "role", Type: "text", Text: "primary", Timestamp: first}}},
			Snapshots: []GroupSnapshot{{Family: "waits", Snapshot: empty}},
		}
		if err := s.WriteGroup(ctx, group); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled group: %v", err)
		}
		if db.db.MaxVersion() != before {
			t.Error("canceled group committed records or name registrations")
		}
	})

	t.Run("independent changes across restart and sources", func(t *testing.T) {
		dir := t.TempDir()
		desc := newTestSource(t, "db-a")
		readings := func(ts time.Time, active float64) Group {
			return Group{
				Points: []GroupPoint{
					{Point: Point{Name: "state.active", Type: "gauge", Value: active, Timestamp: ts}, ChangesOnly: true},
					{Point: Point{Name: "state.idle", Type: "gauge", Value: 3, Timestamp: ts}, ChangesOnly: true},
					{Point: Point{Name: "role", Type: "text", Text: " primary ", Timestamp: ts}, ChangesOnly: true},
					{Point: Point{Name: "commits", Type: "counter", Value: 7, Timestamp: ts}},
				},
				Snapshots: []GroupSnapshot{
					{Family: "waits", Snapshot: dynamic.Snapshot{Timestamp: ts, ValueType: dynamic.Gauge}, ChangesOnly: true},
					{Family: "users", Snapshot: dynamic.Snapshot{Timestamp: ts, ValueType: dynamic.Gauge}},
				},
			}
		}
		db, err := OpenBadger(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := requireSource(t, db, desc).WriteGroup(t.Context(), readings(first, 1)); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		db, err = OpenBadger(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		a := requireSource(t, db, desc)
		b := requireSource(t, db, newTestSource(t, "db-b"))
		for _, s := range []*ScopedStore{a, b} {
			if err := s.WriteGroup(t.Context(), readings(next, 2)); err != nil {
				t.Fatal(err)
			}
		}
		requirePoints(t, a, "state.active", first, next, []Point{
			{Name: "state.active", Type: "gauge", Value: 1, Timestamp: first},
			{Name: "state.active", Type: "gauge", Value: 2, Timestamp: next},
		})
		requirePoints(t, a, "state.idle", first, next, []Point{{Name: "state.idle", Type: "gauge", Value: 3, Timestamp: first}})
		requirePoints(t, a, "commits", first, next, []Point{
			{Name: "commits", Type: "counter", Value: 7, Timestamp: first},
			{Name: "commits", Type: "counter", Value: 7, Timestamp: next},
		})
		requireLatest(t, a, Point{Name: "role", Type: "text", Text: " primary ", Timestamp: first})
		repeated := dynamic.Snapshot{Timestamp: next, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{}}
		requireSnapshots(t, a, "waits", first, next, []dynamic.Snapshot{empty})
		requireSnapshots(t, a, "users", first, next, []dynamic.Snapshot{empty, repeated})
		requirePoints(t, b, "state.idle", first, next, []Point{{Name: "state.idle", Type: "gauge", Value: 3, Timestamp: next}})
		requireLatest(t, b, Point{Name: "role", Type: "text", Text: " primary ", Timestamp: next})
		requireSnapshots(t, b, "waits", first, next, []dynamic.Snapshot{repeated})
	})
}
