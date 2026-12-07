package store

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

func newTestSource(t *testing.T, host string) source.Descriptor {
	t.Helper()
	desc, err := source.New(host, 5432, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	return desc
}

func requireSource(t *testing.T, db *BadgerStore, desc source.Descriptor) *ScopedStore {
	t.Helper()
	scoped, err := db.ForSource(desc)
	if err != nil {
		t.Fatal(err)
	}
	if scoped.Source() != desc {
		t.Fatalf("source = %+v, want %+v", scoped.Source(), desc)
	}
	return scoped
}

func TestScopedStoreLegacyCoexistence(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ts := time.Date(2026, 11, 16, 12, 0, 0, 123456789, time.UTC)
	legacy := Point{Name: "db\x00activity", Type: "gauge", Value: 10, Timestamp: ts}
	if err := db.Write(legacy); err != nil {
		t.Fatal(err)
	}
	a := requireSource(t, db, newTestSource(t, "db-a"))
	b := requireSource(t, db, newTestSource(t, "db-b"))

	for _, entry := range []struct {
		store *ScopedStore
		value float64
	}{{a, 20}, {b, 30}} {
		point := legacy
		point.Value = entry.value
		point.Type = "counter"
		if err := entry.store.Write(point); err != nil {
			t.Fatal(err)
		}
		// The longer metric shares delimiter bytes and the exact name prefix.
		other := point
		other.Name += "\x00extra"
		if err := entry.store.Write(other); err != nil {
			t.Fatal(err)
		}
		requirePoints(t, entry.store, legacy.Name, ts, ts, []Point{point})
	}
	requirePoints(t, db, legacy.Name, ts, ts, []Point{legacy})
	requirePoints(t, a, legacy.Name, ts, ts, []Point{{Name: legacy.Name, Type: "counter", Value: 20, Timestamp: ts}})
	requirePoints(t, b, legacy.Name, ts, ts, []Point{{Name: legacy.Name, Type: "counter", Value: 30, Timestamp: ts}})
	requirePoints(t, a, "db", ts, ts, nil)

	// Legacy records have a 0 at len(key)-9 regardless of the metric name.
	// Four points, four name mappings, and two descriptors carry a nonzero kind marker there.
	err = db.db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		var legacyKeys, scopedKeys int
		for it.Rewind(); it.Valid(); it.Next() {
			key := it.Item().Key()
			if key[len(key)-9] == 0 {
				legacyKeys++
			} else {
				scopedKeys++
			}
		}
		if legacyKeys != 1 || scopedKeys != 10 {
			t.Errorf("found %d legacy and %d scoped keys, want 1 and 10", legacyKeys, scopedKeys)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestScopedStoreReopen(t *testing.T) {
	dir := t.TempDir()
	descA := newTestSource(t, "db-a")
	descB := newTestSource(t, "db-b")

	base := time.Unix(0, 0).UTC()
	point := func(ns int) Point {
		return Point{Name: "backends", Type: "gauge", Value: float64(ns), Timestamp: base.Add(time.Duration(ns))}
	}
	withStore := func(run func(*BadgerStore)) {
		t.Helper()
		db, err := OpenBadger(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		run(db)
	}
	legacy := Point{Name: "backends", Type: "gauge", Value: 100, Timestamp: base}
	pointB := Point{Name: "backends", Type: "counter", Value: 30, Timestamp: base}
	withStore(func(db *BadgerStore) {
		if err := db.Write(legacy); err != nil {
			t.Fatal(err)
		}
	})
	withStore(func(db *BadgerStore) {
		a := requireSource(t, db, descA)
		for _, p := range []Point{point(1), point(-2), point(2), point(-1), point(0)} {
			if err := a.Write(p); err != nil {
				t.Fatal(err)
			}
		}
	})
	withStore(func(db *BadgerStore) {
		b := requireSource(t, db, descB)
		requirePoints(t, b, "backends", base, base, nil)
		if err := b.Write(pointB); err != nil {
			t.Fatal(err)
		}
		requirePoints(t, b, "backends", base, base, []Point{pointB})
	})
	db, err := OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Inspect the original descriptor before rebinding so a lost descriptor
	// cannot be silently recreated by the test setup.
	if err := db.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(descriptorKey(descA.ID))
		if err != nil {
			return err
		}
		return item.Value(func(value []byte) error {
			var got source.Descriptor
			if err := json.Unmarshal(value, &got); err != nil {
				return err
			}
			if got != descA {
				t.Errorf("stored descriptor = %+v, want %+v", got, descA)
			}
			return nil
		})
	}); err != nil {
		t.Fatalf("read persisted descriptor: %v", err)
	}
	a := requireSource(t, db, descA)
	requirePoints(t, a, "backends", point(-1).Timestamp, point(1).Timestamp, []Point{point(-1), point(0), point(1)})
	requirePoints(t, a, "backends", point(1).Timestamp, point(-1).Timestamp, nil)
	requirePoints(t, a, "backends", time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), []Point{point(-2), point(-1), point(0), point(1), point(2)})
	b := requireSource(t, db, descB)
	requirePoints(t, b, "backends", base, base, []Point{pointB})
	requirePoints(t, db, "backends", base, base, []Point{legacy})
}

func TestScopedStoreAcceptsLargestLegacyMetricName(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scoped := requireSource(t, db, newTestSource(t, "db-a"))
	// Badger's maximum key is 65,000 bytes. A legacy key adds nine bytes.
	name := strings.Repeat("n", 64_991)
	ts := time.Unix(0, 123).UTC()
	legacy := Point{Name: name, Type: "gauge", Value: 10, Timestamp: ts}
	if err := db.Write(legacy); err != nil {
		t.Fatalf("write %d-byte legacy metric: %v", len(name), err)
	}
	point := Point{Name: name, Type: "counter", Value: 20, Timestamp: ts}
	if err := scoped.Write(point); err != nil {
		// Badger's key-length error quotes a portion of the key.
		t.Fatalf("write %d-byte scoped metric: %.150s", len(name), err)
	}
	requirePoints(t, db, name, ts, ts, []Point{legacy})
	requirePoints(t, scoped, name, ts, ts, []Point{point})
}

func TestScopedStoreRejectsConflictingMetricName(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	desc := newTestSource(t, "db-a")
	scoped := requireSource(t, db, desc)
	other := requireSource(t, db, newTestSource(t, "db-b"))
	ts := time.Unix(0, 123).UTC()
	point := Point{Name: "backends\x00total", Type: "gauge", Value: 10, Timestamp: ts}
	if err := scoped.Write(point); err != nil {
		t.Fatal(err)
	}
	// Emulate a different name registered under this digest, including a
	// prior observation that would leak if the reader trusted only the digest.
	digest := sha256.Sum256([]byte(point.Name))
	key := append([]byte(scopedNamespace+desc.ID), digest[:]...)
	key = append(key, 3, 0, 0, 0, 0, 0, 0, 0, 0) // metric name record
	collision := "other\x00metric"
	if err := db.db.Update(func(txn *badger.Txn) error { return txn.Set(key, []byte(collision)) }); err != nil {
		t.Fatal(err)
	}
	if points, err := scoped.Query(point.Name, ts, ts); err == nil || len(points) != 0 {
		t.Errorf("query with conflicting mapping returned (%+v, %v)", points, err)
	}
	point.Value = 20
	if err := scoped.Write(point); err == nil {
		t.Error("write accepted a conflicting metric name mapping")
	}
	if err := db.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if err != nil {
			return err
		}
		return item.Value(func(value []byte) error {
			if string(value) != collision {
				t.Errorf("write replaced the existing metric name mapping with %q", value)
			}
			return nil
		})
	}); err != nil {
		t.Fatal(err)
	}
	if err := other.Write(point); err != nil {
		t.Fatal(err)
	}
	requirePoints(t, other, point.Name, ts, ts, []Point{point})
}

func TestScopedStoreRegistrationFailure(t *testing.T) {
	t.Run("conflicting persisted tuple", func(t *testing.T) {
		db, err := OpenBadgerInMemory()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		desc := newTestSource(t, "db-a")
		conflicting := desc
		conflicting.Database = "other"
		value, err := json.Marshal(conflicting)
		if err != nil {
			t.Fatal(err)
		}
		key := descriptorKey(desc.ID)
		if err := db.db.Update(func(txn *badger.Txn) error { return txn.Set(key, value) }); err != nil {
			t.Fatal(err)
		}
		scoped, err := db.ForSource(desc)
		if scoped != nil || err == nil || !strings.Contains(err.Error(), "source registration") {
			t.Fatalf("binding returned (%v, %v), want a source registration error", scoped, err)
		}
		if err := db.db.View(func(txn *badger.Txn) error {
			item, err := txn.Get(key)
			if err != nil {
				return err
			}
			return item.Value(func(got []byte) error {
				if !slices.Equal(got, value) {
					t.Errorf("registration replaced conflicting descriptor with %s", got)
				}
				return nil
			})
		}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("closed store", func(t *testing.T) {
		db, err := OpenBadgerInMemory()
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		scoped, err := db.ForSource(newTestSource(t, "db-a"))
		if scoped != nil || !errors.Is(err, badger.ErrDBClosed) {
			t.Fatalf("binding returned (%v, %v), want closed database error", scoped, err)
		}
	})
}

func requirePoints(t *testing.T, st Store, name string, from, to time.Time, want []Point) {
	t.Helper()
	got, err := st.Query(name, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !slices.Equal(got, want) {
		t.Errorf("Query(%q, %s, %s) = %#v, want %#v", name, from, to, got, want)
	}
}
