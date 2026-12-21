// Package monitor coordinates self sampling and live read-only state.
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
)

type collector interface {
	Sample(time.Time) map[string]float64
	Status() selfmon.Collection
}

type selfStore interface {
	WriteSelfLaunch(selfmon.Launch) error
	WriteSelfSample(time.Time, map[string]float64) error
	SelfHistory(context.Context, time.Time, time.Time, time.Time, []string) (selfmon.History, error)
	TrackingLogicalUsage() bool
	StartLogicalUsage(context.Context) error
	LogicalUsage() map[string]int64
	CheckpointUsage(time.Time, bool) error
	WriteUsageSample(time.Time, map[string]int64) error
}

// housekeepingObserver supplies live state and a batch of events. Restore
// the batch only if the corresponding sample could not be persisted.
type housekeepingObserver interface {
	EnableHousekeepingMonitoring()
	HousekeepingStatus() selfmon.HousekeepingStatus
	HousekeepingSample(context.Context, time.Time) (values map[string]float64, restore func())
}

// Monitor coordinates snapshots, disk measurements and usage checkpoints.
type Monitor struct {
	cfg            config.SelfMonitoringConfig
	db             selfStore
	process        *selfmon.Process
	collector      collector
	housekeeping   housekeepingObserver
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
func New(cfg config.SelfMonitoringConfig, dir, name string, db selfStore, c collector, l selfmon.Launch, log *slog.Logger) *Monitor {
	m := &Monitor{cfg: cfg, db: db, dataDir: dir, process: selfmon.NewProcess(dir, cfg.CgroupIO), collector: c,
		info: selfmon.Status{Launch: l, Agent: name, PID: os.Getpid(), Interval: cfg.Interval.Seconds()},
		log:  log.With("component", "self_monitoring")}
	if observer, ok := db.(housekeepingObserver); ok && cfg.Enabled {
		m.housekeeping = observer
		observer.EnableHousekeepingMonitoring()
	}
	return m
}

// Run waits for the storage measurement and checkpoint workers before returning.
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
				m.sample(ctx, time.Now())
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

func (m *Monitor) sample(ctx context.Context, now time.Time) {
	m.recordLaunch(now, m.db.WriteSelfLaunch)
	values, missing := m.process.Sample(now)
	maps.Copy(values, m.collector.Sample(now))
	m.disk.sample(values, missing)
	var restore func()
	if m.housekeeping != nil {
		batch, rollback := m.housekeeping.HousekeepingSample(ctx, now)
		restore = rollback
		maps.Copy(values, batch)
	}
	if ctx.Err() != nil {
		if restore != nil {
			restore()
		}
		return
	}
	m.mu.Lock()
	m.sampledAt = now
	m.unavailable = missing
	m.mu.Unlock()
	err := m.db.WriteSelfSample(now.UTC(), values)
	if err != nil && restore != nil {
		restore()
	}
	m.report("sample", now, err)
}

// Status returns current safe diagnostics independently of the log reporting window.
func (m *Monitor) Status() selfmon.Status {
	s := m.info
	s.Uptime = max(0, time.Since(s.Started).Seconds())
	s.Collection = m.collector.Status()
	if m.housekeeping != nil {
		hk := m.housekeeping.HousekeepingStatus()
		s.Housekeeping = &hk
	}
	m.mu.Lock()
	s.Unavailable = m.unavailable
	m.mu.Unlock()
	return s
}

// History reads through the current time. Storage applies global retention.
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
	if to.After(now) {
		to = now
	}
	h, err := m.db.SelfHistory(ctx, from, to, time.Time{}, keys)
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
