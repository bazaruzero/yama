package collect

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

// collectJob is one due metric plus the timestamp of the cycle that
// enqueued it. Every job from the same cycle carries the identical ts.
type collectJob struct {
	metric config.Metric
	ts     time.Time
	queued time.Time
}

// dispatch is a FIFO job queue with per-metric dedup: a metric whose
// collection is already queued or running is not enqueued again. Because of
// this rule the number of in-flight jobs never exceeds the number of enabled
// metrics, so a buffered channel of that capacity never blocks the producer.
type dispatch struct {
	telemetry *Telemetry
	ch        chan collectJob
	mu        sync.Mutex
	pending   map[string]bool
}

func newDispatch(capacity int) *dispatch {
	if capacity < 1 {
		capacity = 1
	}
	return &dispatch{
		ch:      make(chan collectJob, capacity),
		pending: make(map[string]bool),
	}
}

// tryEnqueue adds the job unless one for the same metric is in flight.
// It reports whether the job was enqueued.
func (d *dispatch) tryEnqueue(job collectJob) bool {
	d.mu.Lock()
	if d.pending[job.metric.Name] {
		d.mu.Unlock()
		return false
	}
	d.pending[job.metric.Name] = true
	d.mu.Unlock()
	job.queued = d.telemetry.enqueue()
	d.ch <- job
	return true
}

// finish marks the metric's job as complete, allowing future enqueues.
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
	defer s.telemetry.discard()
	defer cancel()
	stopped := func() bool {
		select {
		case <-failed:
			return true
		default:
			return ctx.Err() != nil
		}
	}
	d := newDispatch(len(enabled))
	d.telemetry = s.telemetry

	workers := s.maxConns
	if workers > len(enabled) {
		workers = len(enabled)
	}

	for i := 0; i < workers; i++ {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job := <-d.ch:
					if !s.telemetry.begin(job.queued, stopped) {
						return
					}
					s.collectAndLog(ctx, job, r)
					s.telemetry.end()
					d.finish(job.metric.Name)
				}
			}
		}()
	}

	last := make(map[string]time.Time, len(enabled))
	runCycle := func() {
		x := time.Now().UTC()
		enqueued, skipped := 0, 0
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
			if d.tryEnqueue(collectJob{metric: m, ts: x}) {
				enqueued++
			} else {
				skipped++ // previous collection still in flight
				r.skip(m)
			}
		}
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
