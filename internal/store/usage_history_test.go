package store

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

func TestUsageHistory(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := source.New("east", 5432, "orders")
	b, _ := source.New("west", 5432, "orders")
	first := time.Now().UTC().Add(-time.Hour)
	last := first.Add(time.Minute)
	for i, d := range []source.Descriptor{a, b} {
		if _, err := db.ForSource(d); err != nil {
			t.Fatal(err)
		}
		at := []time.Time{first, last}[i]
		if err := db.WriteSelfLaunch(selfmon.Launch{Started: at}); err != nil {
			t.Fatal(err)
		}
		if err := db.WriteSelfSample(at, map[string]float64{"cpu_total": 1, "connected": 1}); err != nil {
			t.Fatal(err)
		}
		sizes := map[string]int64{"self_monitoring": 512, "unassigned": 123, a.ID: 2 << 20}
		if i == 1 {
			sizes[b.ID] = 4 << 20
		}
		if err := db.WriteUsageSample(at, sizes); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			db, err = OpenBadger(dir)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	defer db.Close()
	read := func(start time.Time) selfmon.History {
		t.Helper()
		h, err := db.SelfHistory(t.Context(), start, last, start, []string{"storage_by_source"})
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	h := read(first)
	if len(h.Times) != 2 || len(h.Launches) != 2 || len(h.Series) != 4 || len(h.Sources) != 2 || !slices.Contains(h.Sources, a) || !slices.Contains(h.Sources, b) {
		t.Fatalf("wrong aligned history: %+v", h)
	}
	if h.Series[b.ID][0] != nil || *h.Series[b.ID][1] != 4 || *h.Series[a.ID][0] != 2 || *h.Series["self_monitoring"][1] != 512.0/(1<<20) || *h.Series["unassigned"][0] != 123.0/(1<<20) {
		t.Fatalf("wrong units or invented value: %+v", h)
	}
	if len(read(last).Times) != 1 {
		t.Fatal("bounds must be inclusive")
	}
	normal, err := db.SelfHistory(t.Context(), first, last, first, []string{"cpu_total"})
	if err != nil || len(normal.Sources) != 0 || len(normal.Series) != 1 || len(normal.Times) != 2 {
		t.Fatalf("regular history: %+v, %v", normal, err)
	}
	if err := db.CleanSelf(t.Context(), last); err != nil {
		t.Fatal(err)
	}
	if got := read(first); len(got.Times) != 1 || !got.Times[0].Equal(last) || len(got.Sources) != 2 {
		t.Fatalf("after sweep: %+v", got)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := db.SelfHistory(ctx, first, last, first, []string{"storage_by_source"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}
