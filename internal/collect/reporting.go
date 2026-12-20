package collect

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/postgres"
)

type window struct {
	start                                    time.Time
	success, failed, skipped, timeouts, slow int64
	querySum, queryMax, totalSum             time.Duration
	slowest                                  string
}

type reporter struct {
	telemetry           *Telemetry
	cfg                 config.LogConfig
	events, stats       *slog.Logger
	scheduler, postgres *slog.Logger
	enabled             int
	// Set between collection periods. Only a verified pool can resolve
	// a supervised outage, and its supervisor reports the cause once.
	sourceErr func() error

	mu        sync.Mutex
	window    window
	active    map[incidentKey]*incident
	alarm     *time.Timer
	next      time.Time
	lastWrite chan struct{}
}

func newReporter(cfg config.LogConfig, events, stats *slog.Logger, enabled int) *reporter {
	if stats == nil {
		stats = events
	}
	alarm := time.NewTimer(time.Minute)
	alarm.Stop()
	return &reporter{
		alarm:     alarm,
		active:    make(map[incidentKey]*incident),
		cfg:       cfg,
		events:    events.With("component", "collector"),
		scheduler: events.With("component", "scheduler"),
		postgres:  events.With("component", "postgres"),
		stats:     stats.With("component", "collector"),
		enabled:   enabled,
		window:    window{start: time.Now()},
	}
}

func (r *reporter) run(ctx context.Context) {
	var ticks <-chan time.Time
	if r.cfg.Stats.Enabled {
		ticker := time.NewTicker(r.cfg.Stats.ReportInterval)
		defer ticker.Stop()
		ticks = ticker.C
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.alarm.C:
			r.reminders()
		case <-ticks:
			if ctx.Err() == nil {
				r.report(false)
			}
		}
	}
}

func (r *reporter) skip(m config.Metric) {
	r.mu.Lock()
	r.window.skipped++
	r.telemetry.skip()
	r.mu.Unlock()
	r.scheduler.Debug("collection_skipped", "metric", m.Name, "cause", "previous job in flight")
}

func (r *reporter) observe(m config.Metric, result jobResult) {
	r.mu.Lock()
	now := time.Now()
	w := &r.window
	if result.err != nil {
		d := diagnose(result)
		w.failed++
		if d.Timeout {
			w.timeouts++
		}
		if r.sourceErr != nil && !result.storage && (d.Connection || errors.Is(result.err, r.sourceErr())) {
			r.mu.Unlock()
			if r.cfg.Level == "debug" {
				r.events.Debug("collection_interrupted", append([]any{"metric", m.Name}, result.details(m)...)...)
			}
			return
		}
		r.telemetry.observe(m.Name, result, d, now)
		r.unlockAndEmit(r.failure(m, result, d, now))
		return
	}
	r.telemetry.observe(m.Name, result, postgres.Diagnostic{}, now)
	w.success++
	w.querySum += result.query
	w.totalSum += result.total
	if w.success == 1 || result.query > w.queryMax {
		w.queryMax = result.query
		w.slowest = m.Name
	}
	// An earlier successful query can still be writing when a different
	// worker loses connectivity. Only a newer query confirms recovery.
	var out []notice
	source := incidentKey{event: "connection_lost"}
	if i := r.active[source]; r.sourceErr == nil && i != nil && result.queryEnd.After(i.lastLoss) {
		out = r.recover(source, now, out)
	}
	out = r.recover(incidentKey{"collection_failed", m.Name}, now, out)
	out = r.performance(m, result, now, out)
	r.unlockAndEmit(out)
}

func millis(d time.Duration) float64 { return meanMillis(d, 1) }

func meanMillis(sum time.Duration, n int64) float64 {
	return math.Round(float64(sum)/float64(n)/float64(time.Microsecond)) / 1000
}

func (r *reporter) report(final bool) {
	if !r.cfg.Stats.Enabled {
		return
	}
	r.mu.Lock()
	end := time.Now()
	w := r.window
	r.window = window{start: end}
	r.mu.Unlock()

	attrs := []any{
		"interval", end.Sub(w.start).Round(time.Millisecond).String(), "final", final, "metrics_enabled", r.enabled,
		"success", w.success, "failed", w.failed, "skipped", w.skipped, "timeouts", w.timeouts, "slow_queries", w.slow,
	}
	if w.success > 0 {
		attrs = append(attrs, "query_avg_ms", meanMillis(w.querySum, w.success), "query_max_ms", millis(w.queryMax),
			"slowest_metric", w.slowest, "collection_avg_ms", meanMillis(w.totalSum, w.success))
	}
	r.stats.Info("stats", attrs...)
}
