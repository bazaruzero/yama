package monitor

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestDiskSampling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var cache diskCache
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var scans atomic.Int32
		go cache.run(ctx, "data", func(ctx context.Context, dir string) (map[string]float64, error) {
			n := scans.Add(1)
			if dir != "data" || ctx.Err() != nil {
				t.Errorf("unexpected scan of %q: %v", dir, ctx.Err())
			}
			if n == 3 {
				return nil, errors.New("incomplete scan")
			}
			return map[string]float64{"size": float64(n)}, nil
		})
		read := func() (map[string]float64, map[string]string) {
			synctest.Wait()
			values, missing := map[string]float64{"jobs": 1}, map[string]string{}
			cache.sample(values, missing)
			return values, missing
		}
		for second := range 60 {
			values, missing := read()
			if scans.Load() != 1 || values["size"] != 1 || missing["growth"] != "hour_baseline" {
				t.Fatalf("second %d: %d scans, %v %v", second, scans.Load(), values, missing)
			}
			values["size"] = 0
			time.Sleep(time.Second)
		}
		if values, _ := read(); scans.Load() != 2 || values["size"] != 2 {
			t.Fatalf("minute 1: %d scans, %v", scans.Load(), values)
		}
		time.Sleep(time.Minute)
		values, missing := read()
		if len(values) != 1 || values["jobs"] != 1 {
			t.Fatalf("incomplete scan: %v", values)
		}
		for _, key := range []string{"lsm", "vlog", "memtable_wal", "badger_other", "size", "growth"} {
			if missing[key] != "unavailable" {
				t.Errorf("missing reason for %s: %v", key, missing)
			}
		}
		// The disk worker must advance even when no snapshots are taken.
		time.Sleep(58 * time.Minute)
		values, missing = read()
		if scans.Load() != 61 || values["size"] != 61 || values["growth"] != 60 || len(missing) != 0 {
			t.Fatalf("hour 1: %d scans, %v %v", scans.Load(), values, missing)
		}
		cancel()
		synctest.Wait()
		time.Sleep(time.Minute)
		if scans.Load() != 61 {
			t.Fatalf("scan after shutdown: %d", scans.Load())
		}
	})
}

func TestDiskGrowthWithScanJitter(t *testing.T) {
	var w sizeWindow
	now := time.Now()
	// The scan one hour ago started a few milliseconds late. Use the
	// previous scan and its actual elapsed time, without a false gap.
	previous := now.Add(-61*time.Minute - time.Millisecond)
	w.observe(previous, map[string]float64{"size": 10})
	w.observe(now.Add(-time.Hour+time.Millisecond), map[string]float64{"size": 20})
	values := map[string]float64{"size": 16}
	w.observe(now, values)
	if values["growth"] != 6/now.Sub(previous).Hours() {
		t.Fatalf("unexpected growth: %v", values)
	}
}

func TestDiskGrowthNeedsRecentAnchor(t *testing.T) {
	var w sizeWindow
	now := time.Now()
	w.observe(now.Add(-3*time.Hour), map[string]float64{"size": 100})
	values := map[string]float64{"size": 50}
	w.observe(now, values)
	if _, ok := values["growth"]; ok {
		t.Fatal("stale measurement used for trailing hour")
	}
}
