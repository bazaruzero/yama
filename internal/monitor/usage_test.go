package monitor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

func TestUsageCadence(t *testing.T) {
	for _, tc := range []struct {
		interval time.Duration
		publish  bool
		want     string
	}{
		{time.Minute, true, "0:both 60:both 120:both "},
		{45 * time.Second, true, "0:both 45:checkpoint 60:sample 90:checkpoint 120:sample "},
		{2 * time.Minute, true, "0:both 60:sample 120:both "},
		{time.Minute, false, "60:checkpoint 120:checkpoint "},
	} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			start := time.Now()
			var got string
			go recordUsage(ctx, tc.interval, tc.publish, func(at time.Time, checkpoint, sample bool) {
				kind := "sample"
				if checkpoint && sample {
					kind = "both"
				} else if checkpoint {
					kind = "checkpoint"
				} else if !sample {
					t.Error("neither operation due")
				}
				got += fmt.Sprintf("%d:%s ", int(at.Sub(start).Seconds()), kind)
			})
			time.Sleep(121 * time.Second)
			cancel()
			synctest.Wait()
			if got != tc.want {
				t.Fatalf("cadence %s/%t: %s, want %s", tc.interval, tc.publish, got, tc.want)
			}
		})
	}
}

func TestUsageStartup(t *testing.T) {
	dir := t.TempDir()
	db, err := store.OpenSegments(dir, config.HousekeepingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RestoreLogicalUsage(); err != nil {
		t.Fatal(err)
	}
	d, _ := source.New("host", 5432, "app")
	if _, err := db.ForSource(d); err != nil {
		t.Fatal(err)
	}
	start := time.Now().UTC()
	cfg := config.SelfMonitoringConfig{Interval: time.Hour, CgroupIO: "disabled"}
	m := New(cfg, dir, "agent", db, offline{}, selfmon.Launch{Started: start}, slog.Default())
	if db.LogicalUsage()[d.ID] <= 0 {
		t.Fatal("missing registration while disabled")
	}
	m.cfg.Enabled = true
	m.cfg.StorageBySource = true
	ctx, stop := context.WithTimeout(t.Context(), 3*time.Second)
	done := make(chan struct{})
	go func() { m.Run(ctx); close(done) }()
	defer func() { stop(); <-done }()
	for {
		h, err := m.History(ctx, start, time.Now(), []string{selfmon.StorageBySource})
		if err != nil {
			t.Fatal(err)
		}
		if len(h.Times) > 0 {
			if len(h.Times) != 1 || len(h.Sources) != 1 || h.Sources[0] != d || *h.Series[d.ID][0] <= 0 || *h.Series[selfmon.SelfStorage][0] <= 0 {
				t.Fatalf("initial measurement: %+v", h)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("no logical storage measurement before first regular sample")
		case <-time.After(time.Millisecond):
		}
	}
}

// A healthy active store can keep tracking its own totals even when a
// sealed segment has no trusted accounting metadata.
type incompleteUsage struct{ *store.BadgerStore }

func (db incompleteUsage) LogicalUsage() map[string]int64 { return nil }

func (db incompleteUsage) CheckpointUsage(time.Time, bool) error {
	return errors.New("unavailable totals")
}

func TestUnavailableUsageNeverWritesPartialHistory(t *testing.T) {
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RestoreLogicalUsage(); err != nil {
		t.Fatal(err)
	}
	cfg := config.SelfMonitoringConfig{Enabled: true, StorageBySource: true, CheckpointInterval: 2 * time.Minute}
	m := New(cfg, t.TempDir(), "agent", incompleteUsage{db}, offline{}, selfmon.Launch{}, slog.Default())
	now := time.Now().UTC()
	m.saveUsage(now, true, true)
	m.saveUsage(now.Add(time.Minute), false, true)
	h, err := m.History(t.Context(), now, time.Now(), []string{selfmon.StorageBySource})
	if err != nil || h.StorageState != selfmon.StorageUnavailable {
		t.Fatalf("state = %q, err = %v", h.StorageState, err)
	}
	h, err = db.SelfHistory(t.Context(), now, now.Add(time.Minute), time.Time{}, []string{selfmon.StorageBySource})
	if err != nil || len(h.Times) != 0 {
		t.Fatalf("partial history: %+v, err = %v", h, err)
	}
	m.db = db
	m.saveUsage(now, false, true)
	h, err = m.History(t.Context(), now, time.Now(), []string{selfmon.StorageBySource})
	if err != nil || len(h.Times) != 1 {
		t.Fatalf("recovered history: %+v, err = %v", h, err)
	}
}

func TestUsageStates(t *testing.T) {
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RestoreLogicalUsage(); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err := db.WriteUsageSample(now, map[string]int64{selfmon.SelfStorage: 512}); err != nil {
		t.Fatal(err)
	}
	cfg := config.SelfMonitoringConfig{Enabled: true, Interval: time.Hour, CgroupIO: "disabled"}
	m := New(cfg, t.TempDir(), "agent", db, offline{}, selfmon.Launch{Started: now}, slog.Default())
	assertState := func(want string) {
		t.Helper()
		h, err := m.History(t.Context(), now, time.Now(), []string{selfmon.StorageBySource})
		if err != nil || h.StorageState != want || len(h.Times) != 0 || h.Times == nil || len(h.Sources) != 0 || len(h.Series) != 1 || h.Series[selfmon.SelfStorage] == nil || len(h.Series[selfmon.SelfStorage]) != 0 {
			t.Fatalf("%s: %+v %v", want, h, err)
		}
	}
	assertState("disabled")
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	done := make(chan struct{})
	go func() { m.Run(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	for {
		h, err := m.History(ctx, now, time.Now(), []string{"cpu_total"})
		if err != nil {
			t.Fatal(err)
		}
		if len(h.Launches) > 0 {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("no regular self launch")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
	if db.LogicalUsage()[selfmon.SelfStorage] <= 0 {
		t.Fatal("child switch suppressed internal accounting")
	}
	m.cfg.StorageBySource = true
	assertState("initializing")
	broken, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer broken.Close()
	if err := broken.WriteSelfSample(now, nil); err != nil {
		t.Fatal(err)
	}
	if broken.RestoreLogicalUsage() == nil {
		t.Fatal("expected missing metadata")
	}
	m.db = broken
	assertState("unavailable")
}

func TestMonitorResumesAfterUntrustedActiveStore(t *testing.T) {
	for _, replay := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			db := rotatingUsage{replay: replay, rotateAt: start.Add(90 * time.Second)}
			cfg := config.SelfMonitoringConfig{CheckpointInterval: time.Minute}
			m := &Monitor{cfg: cfg, db: &db, log: slog.New(slog.DiscardHandler)}
			ctx, cancel := context.WithCancel(t.Context())
			go m.runUsage(ctx)
			time.Sleep(150 * time.Second)
			cancel()
			synctest.Wait()
			if len(db.checkpoints) != 1 || db.checkpoints[0].Sub(start) != 2*time.Minute {
				t.Fatalf("replay=%v: expected a checkpoint only for healthy successor, got %v", replay, db.checkpoints)
			}
		})
	}
}

type rotatingUsage struct {
	selfStore
	replay      bool
	rotateAt    time.Time
	checkpoints []time.Time
}

func (db *rotatingUsage) TrackingLogicalUsage() bool {
	return db.replay || !time.Now().Before(db.rotateAt)
}
func (db *rotatingUsage) StartLogicalUsage(context.Context) error {
	db.replay = false
	return errors.New("replay failed")
}
func (db *rotatingUsage) CheckpointUsage(at time.Time, _ bool) error {
	db.checkpoints = append(db.checkpoints, at)
	return nil
}
