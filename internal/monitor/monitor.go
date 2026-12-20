// Package monitor coordinates self sampling, retention and live read-only state.
package monitor

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/store"
)

type collector interface {
	Sample(time.Time) map[string]float64
	Status() selfmon.Collection
}

// Monitor coordinates snapshots, disk measurements and bounded cleanup.
type Monitor struct {
	cfg            config.SelfMonitoringConfig
	db             *store.BadgerStore
	process        *selfmon.Process
	collector      collector
	info           selfmon.Status
	log            *slog.Logger
	dataDir        string
	disk           diskCache
	launchRecorded bool
	usageRecorded  atomic.Bool
	usageFailed    atomic.Bool

	mu          sync.Mutex
	sampledAt   time.Time
	unavailable map[string]string
	issues      map[string]time.Time
}

// New prepares the accounting worker and optional self sampling.
func New(cfg config.SelfMonitoringConfig, dir, name string, db *store.BadgerStore, c collector, l selfmon.Launch, log *slog.Logger) *Monitor {
	return &Monitor{cfg: cfg, db: db, dataDir: dir, process: selfmon.NewProcess(dir, cfg.CgroupIO), collector: c,
		info: selfmon.Status{Launch: l, Agent: name, PID: os.Getpid(), Interval: cfg.Interval.Seconds()},
		log:  log.With("component", "self_monitoring")}
}

// Run waits for the storage measurement and cleanup workers before returning.
func (m *Monitor) Run(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	if !m.cfg.Enabled {
		m.runUsage(ctx)
		return
	}
	m.recordLaunch(time.Now(), m.db.WriteSelfLaunch)
	var wg sync.WaitGroup
	wg.Go(func() { m.disk.run(ctx, m.dataDir, selfmon.DiskUsage) })
	wg.Go(func() { m.runUsage(ctx) })
	wg.Go(func() {
		ticker := time.NewTicker(m.cfg.RetentionCheckInterval)
		defer ticker.Stop()
		for ctx.Err() == nil {
			now := time.Now()
			err := m.db.CleanSelf(ctx, now.Add(-m.cfg.Retention))
			if ctx.Err() == nil {
				m.report("cleanup", now, err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	})
	defer wg.Wait()
	// Prime cumulative process counters. Collection begins with its own baseline.
	m.process.Sample(time.Now())
	ticker := time.NewTicker(m.cfg.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() == nil {
				m.sample(time.Now())
			}
		}
	}
}

func (m *Monitor) recordLaunch(now time.Time, write func(selfmon.Launch) error) {
	if m.launchRecorded {
		return
	}
	err := write(m.info.Launch)
	m.launchRecorded = err == nil
	m.report("launch", now, err)
}

func (m *Monitor) sample(now time.Time) {
	m.recordLaunch(now, m.db.WriteSelfLaunch)
	values, missing := m.process.Sample(now)
	maps.Copy(values, m.collector.Sample(now))
	m.disk.sample(values, missing)
	m.mu.Lock()
	m.sampledAt = now
	m.unavailable = missing
	m.mu.Unlock()
	m.report("sample", now, m.db.WriteSelfSample(now.UTC(), values))
}

// Status returns current safe diagnostics independently of the log reporting window.
func (m *Monitor) Status() selfmon.Status {
	s := m.info
	s.Uptime = max(0, time.Since(s.Started).Seconds())
	s.Collection = m.collector.Status()
	m.mu.Lock()
	s.Unavailable = m.unavailable
	m.mu.Unlock()
	return s
}

// History enforces the current retention immediately, even while the sweeper is busy.
func (m *Monitor) History(ctx context.Context, from, to time.Time, keys []string) (selfmon.History, error) {
	usage := len(keys) == 1 && keys[0] == selfmon.StorageBySource
	if usage && !m.usageRecorded.Load() {
		state := selfmon.StorageInitializing
		if !m.cfg.Enabled || !m.cfg.StorageBySource {
			state = selfmon.StorageDisabled
		} else if m.usageFailed.Load() || !m.db.TrackingLogicalUsage() {
			state = selfmon.StorageUnavailable
		}
		return selfmon.History{StorageState: state, Times: []time.Time{}, Series: map[string][]*float64{selfmon.SelfStorage: {}}}, nil
	}
	now := time.Now().UTC()
	cutoff := now.Add(-m.cfg.Retention)
	if from.Before(cutoff) {
		from = cutoff
	}
	if to.After(now) {
		to = now
	}
	h, err := m.db.SelfHistory(ctx, from, to, cutoff, keys)
	if !errors.Is(err, selfmon.ErrRangeLimit) && ctx.Err() == nil {
		m.report("history", now, err)
	}
	if err != nil {
		return selfmon.History{}, err
	}
	if usage {
		return h, nil
	}
	m.mu.Lock()
	if last := len(h.Times) - 1; last >= 0 && h.Times[last].Equal(m.sampledAt) {
		for _, key := range keys {
			if reason := m.unavailable[key]; reason != "" && h.Series[key][last] == nil {
				if h.Unavailable == nil {
					h.Unavailable = map[string]string{}
				}
				h.Unavailable[key] = reason
			}
		}
	}
	m.mu.Unlock()
	return h, nil
}

// report uses an operation allowlist at call sites. Never print storage errors.
func (m *Monitor) report(operation string, now time.Time, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	last, active := m.issues[operation]
	if err == nil {
		if active {
			delete(m.issues, operation)
			m.log.Info("self_monitoring_recovered", "operation", operation)
		}
		return
	}
	if active && now.Sub(last) < time.Minute {
		return
	}
	if m.issues == nil {
		m.issues = make(map[string]time.Time)
	}
	m.issues[operation] = now
	m.log.Error("self_monitoring_failed", "operation", operation, "cause", "self-monitoring storage operation failed")
}
