package store

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/selfmon"
	badger "github.com/dgraph-io/badger/v4"
)

// A complete checkpoint alone cannot describe changes to keys below its
// boundary. Exercise both sides of that boundary with an abrupt reopen.
func TestLogicalCrashTails(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenBadger(dir)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(err)
	defer func() { must(db.Close()) }()
	must(db.RestoreLogicalUsage())
	must(db.StartLogicalUsage(t.Context()))
	d := newTestSource(t, "old")
	s := requireSource(t, db, d)
	at := time.Unix(7, 0)
	point := Point{Name: "name", Type: "text", Timestamp: at, Text: "longer"}
	must(s.Write(point))
	for i := 0; i < 512; i++ {
		must(s.Write(Point{Name: "baseline", Type: "counter", Timestamp: time.Unix(int64(i), 0)}))
	}
	must(db.WriteSelfLaunch(selfmon.Launch{Started: at}))
	must(db.WriteSelfSample(at, nil))
	must(db.SaveLogicalUsage())
	point.Text = "x"
	must(s.Write(point))
	point.Timestamp = at.Add(-time.Second)
	must(s.Write(point))
	point.Timestamp = at.Add(time.Second)
	must(s.Write(point))
	point.Text = "new tail"
	must(s.Write(point))
	must(db.WriteSelfSample(at.Add(time.Second), nil))
	must(db.CleanSelf(t.Context(), at.Add(2*time.Second)))
	b := requireSource(t, db, newTestSource(t, "second"))
	must(b.Write(point))
	want := db.LogicalUsage()
	for i := 0; i < 2; i++ {
		must(db.Close())
		db, err = OpenBadger(dir)
		must(err)
		must(db.RestoreLogicalUsage())
		budget := &replayBudget{Context: t.Context(), remaining: 50}
		must(db.StartLogicalUsage(budget))
		if !maps.Equal(want, db.LogicalUsage()) {
			t.Fatalf("recovery %d: got %v, want %v", i, db.LogicalUsage(), want)
		}
	}
}

func TestLogicalOverlappingTails(t *testing.T) {
	for _, tc := range []struct {
		name, parent, child string
		first               time.Time
	}{
		{"long", "same", "same\x00longer7", time.Unix(1, 0)},
		{"suffix", "same", "same\x00suffix", time.Unix(1, 0)},
		{"short", "same", "same\x00a", time.Unix(1, 0)},
		// The first two timestamp bytes look like the legacy extension "a\x00".
		{"reverse", "same\x00a", "same", time.Unix(0, 0x6100000000100000)},
		{"empty", "", "scoped", time.Unix(1, 0)},
		{"overflow", "same", "same\x00\xff\xff\xff\xff\xff\xff\xff\xff", time.Unix(1, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, scoped := newAccountingStore(t)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			write := db.Write
			key := pointKey(keyPrefix(tc.child), tc.first, 0)
			if tc.parent == "" {
				write = scoped.Write
				key = []byte(scopedNamespace)
			}
			must(db.Write(Point{Name: tc.parent, Type: "gauge", Timestamp: time.Unix(1, 0)}))
			for i := int64(0); i < 128; i++ {
				must(write(Point{Name: tc.child, Type: "gauge", Timestamp: tc.first.Add(time.Duration(i) * time.Second)}))
			}
			must(db.SaveLogicalUsage())
			must(scoped.Write(Point{Name: "unrelated", Type: "gauge", Timestamp: time.Unix(500, 0)}))
			// Keep the next exact-length key even when it falls inside the child's range.
			var stamp [8]byte
			copy(stamp[:], key[len(keyPrefix(tc.parent)):])
			next := binary.BigEndian.Uint64(stamp[:]) + 1
			if next == 0 {
				next = uint64(2 * time.Second)
			}
			must(db.Write(Point{Name: tc.parent, Type: "gauge", Timestamp: time.Unix(0, int64(next))}))
			want := db.LogicalUsage()
			db.logical = logicalUsage{}
			must(db.RestoreLogicalUsage())
			must(db.StartLogicalUsage(&replayBudget{Context: t.Context(), remaining: 20}))
			if !maps.Equal(want, db.LogicalUsage()) {
				t.Fatalf("got %v, want %v", db.LogicalUsage(), want)
			}
		})
	}
}

// Reject replay that visits the pre-checkpoint baseline.
type replayBudget struct {
	context.Context
	remaining int
}

func (c *replayBudget) Err() error {
	c.remaining--
	if c.remaining < 0 {
		return errors.New("replayed old points")
	}
	return c.Context.Err()
}

func TestLogicalUntrusted(t *testing.T) {
	for _, bad := range []bool{false, true} {
		db, err := OpenBadgerInMemory()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if err := db.db.Update(func(tx *badger.Txn) error {
			if bad {
				return tx.Set([]byte(logicalCheckpointKey), []byte("damaged"))
			}
			return tx.Set([]byte("pre-existing history"), []byte("keep"))
		}); err != nil {
			t.Fatal(err)
		}
		if err := db.RestoreLogicalUsage(); err == nil {
			t.Fatal("trusted store lacking valid recovery data")
		}
		if db.LogicalUsage() != nil {
			t.Fatal("published incomplete totals")
		}
		if err := db.Write(Point{Name: "legacy", Type: "counter", Timestamp: time.Now()}); err != nil {
			t.Fatal(err)
		}
		if err := db.db.View(func(tx *badger.Txn) error {
			_, err := tx.Get([]byte("pre-existing history"))
			if bad && errors.Is(err, badger.ErrKeyNotFound) {
				return nil
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcurrentCheckpointRecovery(t *testing.T) {
	db, a := newAccountingStore(t)
	b := requireSource(t, db, newTestSource(t, "other"))
	at := time.Unix(123456, 0)
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			s := a
			if i%2 == 1 {
				s = b
			}
			name := fmt.Sprintf("group%d", i)
			for j := range 40 {
				now := at.Add(time.Duration(j) * time.Second)
				g := Group{
					Points: []GroupPoint{
						{Point: Point{Name: name, Timestamp: now, Type: "gauge"}},
						{Point: Point{Name: name, Timestamp: at, Type: "text", Text: fmt.Sprintf("revision-%d", j)}},
					},
					Snapshots: []GroupSnapshot{{Family: name, Snapshot: dynamic.Snapshot{Timestamp: now, ValueType: dynamic.Gauge}}},
				}
				if err := s.WriteGroup(t.Context(), g); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Go(func() {
		for j := range 20 {
			now := at.Add(time.Duration(j) * time.Minute)
			if err := db.CheckpointUsage(now, true); err != nil {
				t.Error(err)
				return
			}
			if err := db.CleanSelf(t.Context(), now); err != nil {
				t.Error(err)
				return
			}
		}
	})
	wg.Wait()
	checkLogical(t, db, a, b)
	db.logical = logicalUsage{}
	if err := db.RestoreLogicalUsage(); err != nil {
		t.Fatal(err)
	}
	if err := db.StartLogicalUsage(t.Context()); err != nil {
		t.Fatal(err)
	}
	checkLogical(t, db, a, b)
}
