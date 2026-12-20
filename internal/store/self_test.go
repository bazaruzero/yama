package store

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

func TestSelfHistory(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	old := now.Add(-48 * time.Hour)
	a, _ := source.New("a", 5432, "postgres")
	normal, err := db.ForSource(a)
	if err != nil {
		t.Fatal(err)
	}
	if err = normal.Write(Point{Name: "cpu_total", Type: "gauge", Timestamp: old, Value: 42}); err != nil {
		t.Fatal(err)
	}
	for _, ts := range []time.Time{old, now} {
		if err = db.WriteSelfLaunch(selfmon.Launch{Started: ts, Version: "0.14.0", Commit: "abc"}); err != nil {
			t.Fatal(err)
		}
		if err = db.WriteSelfSample(ts, map[string]float64{"connected": 0, "cpu_total": 1.125, "growth": -5}); err != nil {
			t.Fatal(err)
		}
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	b, _ := source.New("b", 5432, "other")
	if _, err = db.ForSource(b); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	read := func() selfmon.History {
		h, e := db.SelfHistory(ctx, old, now.Add(time.Second), old, []string{"cpu_total", "growth", "iops_read"})
		if e != nil {
			t.Fatal(e)
		}
		return h
	}
	h := read()
	if len(h.Times) != 2 || !h.Times[0].Equal(old) || !h.Times[1].Equal(now) || len(h.Launches) != 2 || *h.Series["cpu_total"][1] != 1.125 || *h.Series["growth"][0] != -5 || h.Series["iops_read"][1] != nil || len(h.Series) != 3 || len(h.Outages) != 1 {
		t.Fatalf("history: %+v", h)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if err = db.CleanSelf(cancelled, now); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if err = db.CleanSelf(ctx, now); err != nil {
		t.Fatal(err)
	}
	h = read()
	if len(h.Launches) != 1 || len(h.Times) != 1 || !h.Times[0].Equal(now) {
		t.Fatalf("retention: %+v", h)
	}
	normal, err = db.ForSource(a)
	if err != nil {
		t.Fatal(err)
	}
	points, err := normal.Query("cpu_total", old, now)
	if err != nil || len(points) != 1 || points[0].Value != 42 {
		t.Fatalf("normal data: %v %v", points, err)
	}
}

func TestSelfAllocatedDiskHistory(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Unix(100, 0).UTC()
	at := start.Add(time.Minute)
	// The original 71 slots included logical lengths, with an apparent 2 GiB value log.
	legacy := make([]byte, 71*8)
	for id, value := range map[int]float64{3: 0.125, 26: 1024, 68: 0, 69: 2048, 70: 2048, 71: 2048} {
		binary.LittleEndian.PutUint64(legacy[(id-1)*8:], math.Float64bits(value))
	}
	if err := db.writeSelf(samplePrefix, start, legacy); err != nil {
		t.Fatal(err)
	}
	allocated := map[string]float64{"lsm": 0, "vlog": 4.0 / 1024, "memtable_wal": 584.0 / 1024, "badger_other": 16.0 / 1024, "size": 604.0 / 1024, "growth": -2}
	if err := db.WriteSelfSample(at, allocated); err != nil {
		t.Fatal(err)
	}
	h, err := db.SelfHistory(t.Context(), start, at, start, []string{"cpu_total", "fs_total", "lsm", "vlog", "memtable_wal", "badger_other", "size", "growth"})
	if err != nil || len(h.Times) != 2 {
		t.Fatalf("history: %+v, %v", h, err)
	}
	for key, want := range allocated {
		v := h.Series[key]
		if v[0] != nil || v[1] == nil || *v[1] != want {
			t.Errorf("allocated %s = %v, want gap then %g", key, v, want)
		}
	}
	if *h.Series["cpu_total"][0] != 0.125 || *h.Series["fs_total"][0] != 1024 {
		t.Fatal("lost legacy process or filesystem readings")
	}
}

func TestSelfOutageAcrossShutdown(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Unix(100, 0).UTC()
	last := start.Add(time.Minute)
	restart := last.Add(time.Hour)
	gap := last.Add(time.Minute)
	end := gap.Add(time.Minute)
	for _, at := range []time.Time{start, last} {
		if err := db.WriteSelfSample(at, map[string]float64{"connected": 0}); err != nil {
			t.Fatal(err)
		}
	}
	check := func(from, to time.Time, want ...selfmon.Outage) {
		t.Helper()
		h, err := db.SelfHistory(t.Context(), from, to, start, nil)
		if err != nil || !slices.Equal(h.Outages, want) {
			t.Errorf("[%v, %v] got %v, %v, want %v", from, to, h.Outages, err, want)
		}
	}
	check(gap, end, selfmon.Outage{From: gap, To: end})
	if err := db.WriteSelfLaunch(selfmon.Launch{Started: restart}); err != nil {
		t.Fatal(err)
	}
	check(gap, end)
	if err := db.WriteSelfSample(restart, map[string]float64{"connected": 0}); err != nil {
		t.Fatal(err)
	}
	before := selfmon.Outage{From: start, To: last}
	check(start, restart, before)
	check(start, end, before)
	check(last, end)
	check(gap, end)
	check(gap, restart)
	mid := start.Add(30 * time.Second)
	check(start, mid, selfmon.Outage{From: start, To: mid})
	check(mid, end, selfmon.Outage{From: mid, To: last})
}

func TestSelfSweepBatches(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	for i := range 520 {
		if err := db.WriteSelfSample(now.Add(-time.Duration(i)*time.Second), map[string]float64{"connected": 1}); err != nil {
			t.Fatal(err)
		}
	}
	if err = db.CleanSelf(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	h, err := db.SelfHistory(context.Background(), now.Add(-time.Hour), now, time.Time{}, []string{"connected"})
	if err != nil || len(h.Times) != 1 || *h.Series["connected"][0] != 1 {
		t.Fatalf("%+v %v", h, err)
	}
}

func TestSelfClippedOutage(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Now().UTC()
	from, to := start.Add(2*time.Second), start.Add(6*time.Second)
	recovered := start.Add(5 * time.Second)
	if err = db.WriteSelfSample(start, map[string]float64{"connected": 0}); err != nil {
		t.Fatal(err)
	}
	if err = db.WriteSelfSample(recovered, map[string]float64{"connected": 1}); err != nil {
		t.Fatal(err)
	}
	check := func(cutoff time.Time, want int) {
		t.Helper()
		h, err := db.SelfHistory(t.Context(), from, to, cutoff, nil)
		if err != nil || len(h.Outages) != want || len(h.Times) != 1 || want == 1 && (!h.Outages[0].From.Equal(from) || !h.Outages[0].To.Equal(recovered)) {
			t.Fatalf("%+v %v", h, err)
		}
	}
	check(start, 1)
	check(from, 0)
	if err = db.WriteSelfLaunch(selfmon.Launch{Started: start.Add(time.Second)}); err != nil {
		t.Fatal(err)
	}
	check(start, 0)
}

func TestSelfOutageBeforeFirstSample(t *testing.T) {
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Unix(100, 0).UTC()
	last := start.Add(time.Second)
	for _, at := range []time.Time{start, last} {
		if err := db.WriteSelfSample(at, map[string]float64{"connected": 0}); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.WriteSelfLaunch(selfmon.Launch{Started: last.Add(time.Second)}); err != nil {
		t.Fatal(err)
	}
	h, err := db.SelfHistory(context.Background(), start, last.Add(2*time.Second), start, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Outages) != 1 || !h.Outages[0].From.Equal(start) || !h.Outages[0].To.Equal(last) {
		t.Fatalf("outages: %+v", h.Outages)
	}
}
