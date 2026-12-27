package monitor

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// The recovery worker is independent of sampling and HTTP access.
func (m *Monitor) runUsage(ctx context.Context) {
	if m.db.TrackingLogicalUsage() {
		if err := m.db.StartLogicalUsage(ctx); err != nil && ctx.Err() == nil {
			m.usageFailed.Store(true)
			m.report("usage_replay", time.Now(), err)
		}
	} else {
		// The startup diagnostic already identified the restore failure.
		m.usageFailed.Store(true)
	}
	publish := m.cfg.Enabled && m.cfg.StorageBySource
	recordUsage(ctx, m.cfg.CheckpointInterval, publish, m.saveUsage)
}

func (m *Monitor) saveUsage(at time.Time, checkpoint, sample bool) {
	// A rotation can replace an untrusted active store with a healthy one.
	if !m.db.TrackingLogicalUsage() {
		return
	}
	var err error
	if checkpoint {
		err = m.db.CheckpointUsage(at.UTC(), sample)
		m.report("usage_checkpoint", at, err)
	} else if totals := m.db.LogicalUsage(); totals != nil {
		err = m.db.WriteUsageSample(at.UTC(), totals)
	} else {
		// One untrusted sealed contribution makes the whole snapshot unavailable.
		err = errors.New("missing storage totals")
	}
	if sample {
		m.usageFailed.Store(err != nil)
		if err == nil {
			m.usageRecorded.Store(true)
		}
		if !checkpoint || err == nil {
			m.report("usage", at, err)
		}
	}
}

// ReportCheckpoint emits one sanitized diagnostic for a failed lifecycle operation.
func ReportCheckpoint(log *slog.Logger, operation string, err error) {
	if err != nil {
		log.Error("self_monitoring_failed", "component", "self_monitoring", "operation", operation, "cause", "self-monitoring storage operation failed")
	}
}

// Use a shared origin so coincident deadlines produce one Badger transaction.
// Slow writes skip missed ticks rather than backfilling synthetic measurements.
func recordUsage(ctx context.Context, interval time.Duration, publish bool, save func(time.Time, bool, bool)) {
	if interval == 0 {
		interval = time.Minute
	}
	nextSample := time.Now()
	nextCheckpoint := nextSample
	if !publish {
		nextCheckpoint = nextCheckpoint.Add(interval)
	}
	timer := time.NewTimer(time.Until(nextCheckpoint))
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if ctx.Err() != nil {
			return
		}
		now := time.Now()
		checkpoint := !now.Before(nextCheckpoint)
		sample := publish && !now.Before(nextSample)
		if checkpoint {
			nextCheckpoint = now.Add(interval - now.Sub(nextCheckpoint)%interval)
		}
		if sample {
			nextSample = now.Add(diskInterval - now.Sub(nextSample)%diskInterval)
		}
		save(now, checkpoint, sample)
		next := nextCheckpoint
		if publish && nextSample.Before(next) {
			next = nextSample
		}
		timer.Reset(time.Until(next))
	}
}
