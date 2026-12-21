package store

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
)

type housekeepingMonitor struct {
	mu       sync.Mutex
	status   selfmon.HousekeepingStatus
	interval housekeepingInterval
	window   historyWindow // protected by Segments.mu alongside committed observations
}

// EnableHousekeepingMonitoring opts into observations before starting the worker.
func (s *Segments) EnableHousekeepingMonitoring() {
	s.observations = &housekeepingMonitor{status: selfmon.HousekeepingStatus{Enabled: s.policy.Enabled}}
}

// HousekeepingStatus returns a detached snapshot of this run.
func (s *Segments) HousekeepingStatus() selfmon.HousekeepingStatus {
	m := s.observations
	if m == nil {
		return selfmon.HousekeepingStatus{Enabled: s.policy.Enabled}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	status := m.status
	if status.FreedBytes != nil {
		bytes := *status.FreedBytes
		status.FreedBytes = &bytes
	}
	return status
}

func (w *housekeeper) report(ctx context.Context, op string, err error) {
	now := w.db.now()
	if m := w.db.observations; m != nil && err != nil && ctx.Err() == nil && !errors.Is(err, context.Canceled) {
		m.mu.Lock()
		m.status.LastError = op + ": " + housekeepingCause(err)
		m.status.LastErrorAt = now.UTC()
		m.mu.Unlock()
	}
	w.events.report(ctx, now, op, err)
}

const mib = 1 << 20

type housekeepingInterval struct {
	check, rotation  time.Duration
	checked, rotated bool
	freed            [3]float64 // MiB by reason. Negative marks a missing measurement.
}

func (i *housekeepingInterval) add(index int, amount float64) {
	if i.freed[index] < 0 || amount < 0 {
		i.freed[index] = -1
		return
	}
	i.freed[index] += amount
}

func (m *housekeepingMonitor) checked(now time.Time, elapsed time.Duration, result cleanupSummary) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := &m.interval
	i.checked = true
	i.check = max(i.check, elapsed)
	m.status.LastCheck = now.UTC()
	if result.removed == 0 {
		return
	}
	status := &m.status
	status.LastCleanup = status.LastCheck
	status.Reason = result.reason()
	status.FreedBytes = result.freedBytes()
	status.RemovedSegments = result.removed
	status.DurationMS = float64(elapsed) / float64(time.Millisecond)
	amount := -1.
	if status.FreedBytes != nil {
		amount = float64(*status.FreedBytes) / mib
	}
	switch status.Reason {
	case "age":
		i.add(0, amount)
	case "size":
		i.add(1, amount)
	case "age_and_size":
		i.add(2, amount)
	}
}

func (m *housekeepingMonitor) rotated(elapsed time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.interval.rotated = true
	m.interval.rotation = max(m.interval.rotation, elapsed)
}

func (m *housekeepingMonitor) restore(i housekeepingInterval) {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := &m.interval
	next.checked = next.checked || i.checked
	next.rotated = next.rotated || i.rotated
	next.check = max(next.check, i.check)
	next.rotation = max(next.rotation, i.rotation)
	for j, n := range i.freed {
		next.add(j, n)
	}
}

// HousekeepingSample starts the next interval before reading the gauges. Call
// the returned function only on a failed write to restore completed events.
func (s *Segments) HousekeepingSample(ctx context.Context, now time.Time) (map[string]float64, func()) {
	m := s.observations
	if m == nil {
		return nil, func() {}
	}
	m.mu.Lock()
	i := m.interval
	m.interval = housekeepingInterval{}
	m.mu.Unlock()
	v := make(map[string]float64, 12)
	if i.checked {
		v["hk_check_ms"] = float64(i.check) / float64(time.Millisecond)
	}
	if i.rotated {
		v["hk_rotation_ms"] = float64(i.rotation) / float64(time.Millisecond)
	}
	for j, k := range [...]string{"hk_freed_age", "hk_freed_size", "hk_freed_both"} {
		if i.freed[j] >= 0 {
			v[k] = i.freed[j]
		}
	}
	if s.policy.Enabled {
		if d := s.policy.Retention; d > 0 {
			v["hk_retention_days"] = float64(d) / float64(24*time.Hour)
		}
		if n := s.policy.RetentionMaxSize; n > 0 {
			v["hk_limit"] = float64(n) / mib
			v["hk_target"] = float64(sizeTarget(n)) / mib
		}
	}
	if first, ok := s.sampleSegments(ctx, now, v); ok && !first.After(now) && ctx.Err() == nil {
		v["hk_history_days"] = float64(now.Sub(first)) / float64(24*time.Hour)
	}
	return v, func() { m.restore(i) }
}
