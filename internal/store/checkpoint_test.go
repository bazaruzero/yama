package store

import (
	"bytes"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	badger "github.com/dgraph-io/badger/v4"
)

func TestUsageCheckpointRestart(t *testing.T) {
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
	if u := db.LogicalUsage(); len(u) != 1 || u[selfmon.SelfStorage] != 0 {
		t.Fatalf("empty store: %v", u)
	}
	a := requireSource(t, db, newTestSource(t, "a"))
	p := Point{Name: "load", Type: "gauge", Timestamp: time.Unix(-1, 0)}
	must(a.Write(p))
	metadata := func() map[string]uint64 {
		versions := map[string]uint64{}
		must(db.db.View(func(tx *badger.Txn) error {
			opts := badger.DefaultIteratorOptions
			opts.Prefix = []byte(usageMetadata)
			it := tx.NewIterator(opts)
			defer it.Close()
			for it.Seek(opts.Prefix); it.ValidForPrefix(opts.Prefix); it.Next() {
				versions[string(it.Item().Key())] = it.Item().Version()
			}
			return nil
		}))
		return versions
	}
	initial := metadata()
	version := db.db.MaxVersion()
	for i := 0; i < 100; i++ {
		p.Timestamp = time.Unix(int64(i), 0)
		must(a.Write(p))
	}
	if db.db.MaxVersion()-version != 100 || !maps.Equal(initial, metadata()) {
		t.Fatal("append rewrote recovery metadata or required another transaction")
	}
	must(db.WriteSelfSample(time.Unix(1, 0), map[string]float64{"jobs": 1}))
	version = db.db.MaxVersion()
	before := db.LogicalUsage()
	at := time.Unix(2, 0)
	must(db.CheckpointUsage(at, true))
	if db.db.MaxVersion() != version+1 {
		t.Fatal("minute sample and checkpoint should share one transaction")
	}
	want := db.LogicalUsage()
	if want[selfmon.SelfStorage] <= before[selfmon.SelfStorage] {
		t.Fatal("checkpoint missed its history sample")
	}
	h, err := db.SelfHistory(t.Context(), at, at, at, []string{selfmon.StorageBySource})
	must(err)
	if len(h.Times) != 1 || *h.Series[selfmon.SelfStorage][0] != float64(before[selfmon.SelfStorage])/(1<<20) {
		t.Fatalf("sample %+v", h)
	}
	must(db.Close())
	db, err = OpenBadger(dir)
	must(err)
	must(db.RestoreLogicalUsage())
	if !maps.Equal(db.LogicalUsage(), want) {
		t.Fatal("clean restart required replay")
	}
	b := requireSource(t, db, newTestSource(t, "second"))
	checkLogical(t, db, a, b)
	must(db.WriteSelfSample(at, nil))
	must(db.Close())
	db, err = OpenBadger(dir)
	must(err)
	must(db.RestoreLogicalUsage())
	must(db.StartLogicalUsage(t.Context()))
	checkLogical(t, db, a, b)
}

func TestUsageMetadataDamage(t *testing.T) {
	for _, kind := range []string{logicalCheckpointKey, adjustmentKey, catalogPrefix} {
		db, a := newAccountingStore(t)
		if err := a.Write(Point{Name: "x", Type: "counter", Timestamp: time.Now()}); err != nil {
			t.Fatal(err)
		}
		if err := db.SaveLogicalUsage(); err != nil {
			t.Fatal(err)
		}
		err := db.db.Update(func(tx *badger.Txn) error {
			it := tx.NewIterator(badger.DefaultIteratorOptions)
			defer it.Close()
			it.Seek([]byte(kind))
			if !it.ValidForPrefix([]byte(kind)) {
				t.Fatal("missing metadata")
			}
			item := it.Item()
			value, err := item.ValueCopy(nil)
			if err != nil {
				return err
			}
			value[len(value)-1] ^= 1
			return tx.Set(item.KeyCopy(nil), value)
		})
		if err != nil {
			t.Fatal(err)
		}
		db.logical = logicalUsage{}
		if err := db.RestoreLogicalUsage(); err == nil || db.LogicalUsage() != nil {
			t.Fatal("accepted corrupt recovery state")
		}
	}
}

func TestRecoveryMixedRecords(t *testing.T) {
	db, err := OpenBadger(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RestoreLogicalUsage(); err != nil {
		t.Fatal(err)
	}
	a := requireSource(t, db, newTestSource(t, "text"))
	at := time.Unix(-1, 0)
	p := Point{Name: "same", Timestamp: at, Type: "text", Text: strings.Repeat("a", 2<<20)}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(a.Write(p))
	must(db.SaveLogicalUsage())
	p.Text = "smaller"
	must(a.Write(p))
	p.Timestamp = at.Add(time.Second)
	p.Text = strings.Repeat("b", 2<<20)
	must(a.Write(p))
	p.Type = "counter"
	must(a.Write(p))
	must(db.Write(p))
	must(db.Write(Point{Name: "same\x00suffix", Timestamp: at, Type: "gauge"}))
	db.logical = logicalUsage{}
	must(db.RestoreLogicalUsage())
	must(db.StartLogicalUsage(t.Context()))
	checkLogical(t, db, a)
	must(db.SaveLogicalUsage())
	// Replacing a value with the same size should leave the total unchanged.
	p.Type = "text"
	p.Text = string(bytes.Repeat([]byte{'c'}, 2<<20))
	must(a.Write(p))
	checkLogical(t, db, a)
}
