package store

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

// Compare accounting to all visible records, including metadata and empty values.
func checkLogical(t *testing.T, db *BadgerStore, sources ...*ScopedStore) {
	t.Helper()
	want := map[string]int64{"self_monitoring": 0}
	err := db.db.View(func(tx *badger.Txn) error {
		it := tx.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := string(item.Key())
			if strings.HasPrefix(key, usageMetadata) {
				continue
			}
			owner := "unassigned"
			if strings.HasPrefix(key, "\x00yama-self-v1") {
				owner = "self_monitoring"
			}
			for _, s := range sources {
				if strings.HasPrefix(key, scopedNamespace+s.Source().ID) {
					owner = s.Source().ID
				}
			}
			value, err := item.ValueCopy(nil)
			if err != nil {
				return err
			}
			want[owner] += int64(len(key) + len(value))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := db.LogicalUsage(); got == nil || !maps.Equal(got, want) {
		t.Fatalf("usage %v, want %v", got, want)
	}
}

func newAccountingStore(t *testing.T) (*BadgerStore, *ScopedStore) {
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
	if err := db.RestoreLogicalUsage(); err != nil {
		t.Fatal(err)
	}
	return db, requireSource(t, db, newTestSource(t, "db-a"))
}

func TestLogicalUsage(t *testing.T) {
	db, a := newAccountingStore(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	at := time.Unix(1, 0)
	p := Point{Name: "x", Type: "gauge", Timestamp: at}
	must(db.Write(p))
	must(a.Write(p))
	must(db.WriteSelfSample(at, nil))
	// Tracking starts before the source registration and first reading.
	checkLogical(t, db, a)
	clear(db.LogicalUsage())
	checkLogical(t, db, a)
	b := requireSource(t, db, newTestSource(t, "db-b"))
	must(db.Write(p))
	p.Timestamp = at.Add(time.Second)
	must(a.WriteIfChanged(p))
	p.Type = "text"
	p.Text = "initial"
	snap := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge}
	group := Group{Points: []GroupPoint{{Point: p}}, Snapshots: []GroupSnapshot{{Family: "f", Snapshot: snap}}}
	must(b.WriteGroup(t.Context(), group))
	checkLogical(t, db, a, b)
	p.Text = "short"
	must(b.Write(p))
	must(b.WriteSnapshot(t.Context(), "f", snap))
	group.Points[0].Point.Name = "rollback"
	group.Snapshots[0].Snapshot.Observations = []dynamic.Observation{{Key: "cpu", Value: 1}}
	if b.WriteGroup(t.Context(), group) == nil {
		t.Fatal("expected conflicting snapshot")
	}
	must(db.writeSelf(launchPrefix, at, []byte("one")))
	must(db.writeSelf(launchPrefix, at, []byte("longer")))
	checkLogical(t, db, a, b)
	must(deleteTestRecords(db, p.Timestamp))
	checkLogical(t, db, a, b)
}

// On the first recovery cancellation check, interleave committed changes
// with the existing read snapshot.
type duringReplay struct {
	context.Context
	once  sync.Once
	write func()
}

func (c *duringReplay) Err() error {
	c.once.Do(c.write)
	return c.Context.Err()
}

func TestLogicalReplayOverlap(t *testing.T) {
	db, a := newAccountingStore(t)
	at := time.Unix(10, 0)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.WriteSelfSample(at, nil))
	must(db.SaveLogicalUsage())
	must(db.WriteSelfSample(at.Add(time.Second), nil))
	p := Point{Name: "test", Type: "text", Text: "old", Timestamp: at}
	must(a.Write(p))
	db.logical = logicalUsage{}
	must(db.RestoreLogicalUsage())
	ctx := &duringReplay{Context: t.Context(), write: func() {
		if db.LogicalUsage() != nil {
			t.Fatal("exposed partial totals")
		}
		must(deleteTestRecords(db, at.Add(time.Minute)))
		p.Text = "different"
		must(a.Write(p))
		must(a.Write(Point{Name: "new", Type: "counter", Timestamp: at}))
		if err := db.SaveLogicalUsage(); err == nil {
			t.Fatal("saved partial checkpoint")
		}
	}}
	must(db.StartLogicalUsage(ctx))
	checkLogical(t, db, a)
	db.logical = logicalUsage{}
	must(db.RestoreLogicalUsage())
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := db.StartLogicalUsage(canceled); !errors.Is(err, context.Canceled) || db.LogicalUsage() != nil {
		t.Fatalf("canceled restore: %v", err)
	}
	db.logical = logicalUsage{}
	must(db.RestoreLogicalUsage())
	must(db.StartLogicalUsage(t.Context()))
	checkLogical(t, db, a)
}

// Exercise negative accounting corrections in legacy single-store fixtures.
// Production housekeeping never deletes point keys.
func deleteTestRecords(db *BadgerStore, before time.Time) error {
	return db.update("self_monitoring", func(tx *writeTxn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = false
		for _, prefix := range []string{samplePrefix, launchPrefix, usagePrefix} {
			stop := pointKey([]byte(prefix), before, signedTimeMask)
			opts.Prefix = []byte(prefix)
			it := tx.NewIterator(opts)
			defer it.Close()
			for it.Seek(opts.Prefix); it.ValidForPrefix(opts.Prefix) && bytes.Compare(it.Item().Key(), stop) < 0; it.Next() {
				size, err := logicalBytes(it.Item())
				if err != nil {
					return err
				}
				key := it.Item().KeyCopy(nil)
				tx.recordPoint(key, -size)
				if err := tx.Delete(key); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
