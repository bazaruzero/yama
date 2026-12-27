package collect

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

// collectJob is one due metric plus the timestamp of the cycle that
// enqueued it. Every job from the same cycle carries the identical ts.
type collectJob struct {
	metric     config.Metric
	ts         time.Time
	queued     time.Time
	cycle      *roleCycle
	generation uint64
}

// dispatch owns one connected period. A name stays reserved from its first
// outstanding wake through role selection, queueing and execution.
type dispatch struct {
	mu        sync.Mutex
	available *sync.Cond
	pending   map[string]bool // false while waiting for a role, true once queued
	ready     []collectJob
	telemetry *Telemetry
	stopped   func() bool
	roles     roleSelection
}

func (d *dispatch) enqueue(job collectJob) {
	d.pending[job.metric.Name] = true
	job.queued = d.telemetry.enqueue()
	d.ready = append(d.ready, job)
	d.available.Signal()
}

func (d *dispatch) take() (collectJob, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for !d.stopped() {
		// Leave a recovering group in the queue until its last status
		// is committed. It remains subject to withdrawal and rechecks.
		for i, job := range d.ready {
			if _, busy := d.roles.writes[job.metric.Name]; busy {
				continue
			}
			job.generation = d.roles.generation
			if i == 0 {
				d.ready = d.ready[1:]
			} else {
				d.ready = slices.Delete(d.ready, i, i+1)
			}
			return job, true
		}
		d.available.Wait()
	}
	return collectJob{}, false
}

func (d *dispatch) finish(name string) {
	d.mu.Lock()
	delete(d.pending, name)
	d.mu.Unlock()
}

// Scheduler runs collection cycles: at each wake it collects every enabled
// metric that is due (elapsed time since its last collection >= its
// effective interval), sharing one timestamp — the wake time — across the
// whole cycle. Jobs execute on a bounded worker pool of at most maxConns
// workers, so concurrent database connections never exceed maxConns.
type Scheduler struct {
	telemetry *Telemetry
	collector *Collector
	metrics   []config.Metric
	global    time.Duration
	maxConns  int
	log       *slog.Logger
	logCfg    config.LogConfig
	stats     *slog.Logger
}

// NewScheduler creates a Scheduler for metrics, using global as the default
// collection interval and maxConns (>= 1) as the concurrent connection
// ceiling.
func NewScheduler(c *Collector, metrics []config.Metric, global time.Duration, maxConns int, log *slog.Logger) *Scheduler {
	if log == nil {
		log = slog.Default()
	}
	if maxConns < 1 {
		maxConns = 1
	}
	return &Scheduler{collector: c, metrics: metrics, global: global, maxConns: maxConns, log: log}
}

// ConfigureLogging sets the collection policy and independent statistics
// logger. Call it before Run.
func (s *Scheduler) ConfigureLogging(cfg config.LogConfig, stats *slog.Logger) {
	s.logCfg, s.stats = cfg, stats
}

// Run starts the collection cycles and blocks until ctx is cancelled and all
// workers have finished. The first cycle fires immediately at startup.
// Pending-but-unstarted jobs at cancellation are discarded; those metrics
// resume on their next due cycle.
func (s *Scheduler) Run(ctx context.Context) {
	enabled, r, finish := s.startReports(ctx)
	defer finish()
	if len(enabled) == 0 && !s.logCfg.Stats.Enabled {
		return
	}
	s.telemetry.connected(nil)
	s.runPeriod(ctx, enabled, r, nil)
}

func (s *Scheduler) startReports(ctx context.Context) ([]config.Metric, *reporter, func()) {
	enabled := make([]config.Metric, 0, len(s.metrics))
	for _, m := range s.metrics {
		if !m.IsEnabled() {
			continue
		}
		enabled = append(enabled, m)
	}
	r := newReporter(s.logCfg, s.log, s.stats, len(enabled))
	r.telemetry = s.telemetry
	ctx, stop := context.WithCancel(ctx)
	var reports sync.WaitGroup
	reports.Go(func() { r.run(ctx) })
	return enabled, r, func() {
		stop()
		reports.Wait()
		r.alarm.Stop()
		r.report(true)
	}
}

// Each verified pool gets its own queue and cadence. Discard pending jobs
// and drain active workers before the caller closes the pool.
func (s *Scheduler) runPeriod(ctx context.Context, enabled []config.Metric, r *reporter, failed <-chan struct{}) {
	// Report loss before draining workers or closing the failed pool. The
	// supervisor adds the retry deadline once outstanding logins finish.
	var workerWG sync.WaitGroup
	defer workerWG.Wait()
	if s.telemetry != nil && failed != nil {
		defer func() {
			select {
			case <-failed:
				s.telemetry.lost("PostgreSQL connection unavailable", retryPlan{failedAt: time.Now()})
			default:
			}
		}()
	}
	if len(enabled) == 0 {
		select {
		case <-ctx.Done():
		case <-failed:
		}
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	enabled, record := s.selectVersion(ctx, enabled, r)
	if record != nil {
		workerWG.Go(record)
	}
	if len(enabled) == 0 {
		s.waitForRestart(ctx, failed)
		return
	}

	stopped := func() bool {
		select {
		case <-failed:
			return true
		default:
			return ctx.Err() != nil
		}
	}
	d := &dispatch{pending: make(map[string]bool), telemetry: s.telemetry, stopped: stopped}
	d.available = sync.NewCond(&d.mu)
	pool, _ := s.collector.q.(rolePool)
	d.roles = roleSelection{checks: &workerWG, reporter: r, enabled: enabled, pool: pool, ctx: ctx, timeout: s.collector.globalTimeout, collector: s.collector}
	defer func() {
		cancel()
		d.mu.Lock()
		d.available.Broadcast()
		s.telemetry.discard()
		d.mu.Unlock()
	}()

	workers := s.maxConns
	if workers > len(enabled) {
		workers = len(enabled)
	}

	for i := 0; i < workers; i++ {
		workerWG.Go(func() {
			for {
				job, ok := d.take()
				if !ok {
					return
				}
				if job.metric.Role != config.RoleAny {
					s.runRestricted(ctx, d, job, r)
					continue
				}
				if !s.telemetry.begin(job.queued, stopped) {
					return
				}
				s.collectAndLog(ctx, job, r)
				s.telemetry.end()
				d.finish(job.metric.Name)
			}
		})
	}

	last := make(map[string]time.Time, len(enabled))
	runCycle := func() {
		x := time.Now().UTC()
		var due []config.Metric
		for _, m := range enabled {
			if stopped() {
				return
			}
			lastT, seen := last[m.Name]
			if seen && x.Sub(lastT) < m.EffectiveInterval(s.global) {
				continue // not due this cycle
			}
			// Phase-align at enqueue time even if dedup drops the job:
			// prevents unbounded catch-up bursts under sustained backlog.
			last[m.Name] = x
			due = append(due, m)
		}
		enqueued, skipped := d.schedule(due, x, r)
		r.scheduler.Debug("cycle_started", "wake", x, "enqueued", enqueued, "skipped_in_flight", skipped)
	}

	// nextDue returns the earliest time any enabled metric is next due.
	// Metrics never collected are due immediately.
	nextDue := func() time.Time {
		now := time.Now()
		var next time.Time
		for _, m := range enabled {
			due := now
			if lastT, seen := last[m.Name]; seen {
				due = lastT.Add(m.EffectiveInterval(s.global))
			}
			if next.IsZero() || due.Before(next) {
				next = due
			}
		}
		return next
	}

	runCycle() // immediate first cycle
	for {
		// Sleep until the earliest next due instant. Waking exactly at a
		// metric's due time (instead of on a fixed grid) keeps every metric
		// at its own cadence plus only timer jitter — never a full wake
		// step late. A non-positive delay (cycle overran an interval) fires
		// the timer immediately.
		timer := time.NewTimer(time.Until(nextDue()))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-failed:
			timer.Stop()
			return
		case <-timer.C:
			runCycle()
		}
	}
}

func (s *Scheduler) collectAndLog(ctx context.Context, job collectJob, r *reporter) {
	result := s.collector.collect(ctx, job.metric, job.ts)
	logResult(ctx, job, r, result)
	s.collector.failedPoll(ctx, job, result, r)
}

func logResult(ctx context.Context, job collectJob, r *reporter, result jobResult) {
	if ctx.Err() != nil && errors.Is(result.err, ctx.Err()) {
		return
	}
	r.observe(job.metric, result)
	if result.err == nil && r.events.Enabled(ctx, slog.LevelDebug) {
		r.events.Debug("collection_completed", append([]any{"metric", job.metric.Name}, result.details(job.metric)...)...)
	}
}

func (result jobResult) details(m config.Metric) []any {
	attrs := []any{"query_ms", millis(result.query), "collection_ms", millis(result.total), "query_timeout_ms", millis(result.timeout)}
	if filename := m.QueryFile(); filename != "" {
		return append(attrs, "query_source", "file", "file", filename)
	}
	return append(attrs, "query_source", "inline")
}
