package collect

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/postgres"
)

type incidentKey struct {
	event, metric string
}

type incident struct {
	first, next       time.Time
	lastLoss, retryAt time.Time
	timeout           time.Duration
	attempts, repeats int64
	reason            postgres.Diagnostic
	affected          map[string]bool
	suspended         int
	slowAttrs         []any
}

type notice struct {
	level slog.Level
	event string
	attrs []any
}

func diagnose(result jobResult) postgres.Diagnostic {
	if result.storage {
		return postgres.Diagnostic{Cause: "storage write failed", Timeout: errors.Is(result.err, context.DeadlineExceeded)}
	}
	if mismatch, ok := errors.AsType[columnMismatch](result.err); ok {
		return postgres.Diagnostic{Cause: mismatch.Error()}
	}
	return postgres.Diagnose(result.err)
}

func (r *reporter) recordFailure(key incidentKey, d postgres.Diagnostic, timeout time.Duration, now time.Time) (*incident, bool, []notice) {
	var notices []notice
	i := r.active[key]
	if i == nil {
		i = &incident{first: now}
		r.active[key] = i
	}
	changed := i.reason != d
	if changed {
		notices = i.remind(key, now, notices)
		i.reason = d
		i.timeout = timeout
		i.repeats = 0
		i.next = now.Add(time.Minute)
	}
	i.attempts++
	return i, changed, notices
}

func (r *reporter) failure(m config.Metric, result jobResult, d postgres.Diagnostic, now time.Time) []notice {
	key := incidentKey{"collection_failed", m.Name}
	if d.Connection {
		key = incidentKey{event: "connection_lost"}
	}
	i, changed, notices := r.recordFailure(key, d, result.timeout, now)
	if d.Connection {
		if i.affected == nil {
			i.affected = make(map[string]bool)
		}
		i.affected[m.Name] = true
		if result.queryEnd.After(i.lastLoss) {
			i.lastLoss = result.queryEnd
		}
	}
	if changed || r.cfg.Level == "debug" {
		attrs := i.attrs(key)
		if d.Connection && r.cfg.Level == "debug" {
			attrs = append(attrs, "metric", m.Name)
		}
		if r.cfg.Level == "debug" {
			attrs = append(attrs, result.details(m)...)
		} else if d.Timeout {
			attrs = append(attrs, "query_timeout_ms", millis(result.timeout))
		}
		return append(notices, notice{slog.LevelError, key.event, attrs})
	}
	return r.repeat(key, i, now, notices)
}

func (r *reporter) performance(m config.Metric, result jobResult, now time.Time, out []notice) []notice {
	pct := time.Duration(r.cfg.SlowQueryThresholdPct)
	if pct == 0 {
		return out
	}
	// Round the threshold up to a nanosecond, without overflowing long budgets.
	budget := result.timeout
	threshold := budget/100*pct + (budget%100*pct+99)/100
	key := incidentKey{"slow_query", m.Name}
	if result.query < threshold {
		return r.recover(key, now, out)
	}
	r.window.slow++
	i := r.active[key]
	first := i == nil
	if first {
		i = &incident{first: now, next: now.Add(time.Minute)}
		r.active[key] = i
	}
	i.attempts++
	i.slowAttrs = []any{"metric", m.Name, "query_ms", millis(result.query), "query_timeout_ms", millis(budget), "threshold_pct", int(pct)}
	if first || r.cfg.Level == "debug" {
		return append(out, notice{slog.LevelInfo, key.event, i.slowAttrs})
	}
	return r.repeat(key, i, now, out)
}

func (r *reporter) repeat(key incidentKey, i *incident, now time.Time, notices []notice) []notice {
	i.repeats++
	notices = i.remind(key, now, notices)
	if i.repeats > 0 {
		r.schedule(i.next)
	}
	return notices
}

func (i *incident) attrs(key incidentKey) []any {
	if i.slowAttrs != nil {
		return i.slowAttrs
	}
	attrs := []any{"cause", i.reason.Cause}
	if i.reason.SQLState != "" {
		attrs = append(attrs, "sqlstate", i.reason.SQLState)
	}
	if key.event == "connection_lost" {
		if !i.retryAt.IsZero() {
			attrs = append(attrs, "retryable", true, "connect_timeout_ms", millis(i.timeout))
		}
		return append(attrs, "affected_metrics", max(i.suspended, len(i.affected)))
	}
	if key.event == "role_check_failed" {
		return attrs
	}
	return append(attrs, "metric", key.metric)
}

func (i *incident) outageTotals(now time.Time) []any {
	return []any{"outage_ms", millis(now.Sub(i.first)), "failed_attempts", i.attempts}
}

func (i *incident) remind(key incidentKey, now time.Time, out []notice) []notice {
	if i.repeats == 0 || now.Before(i.next) {
		return out
	}
	event := "collection_failure_repeated"
	level := slog.LevelError
	attrs := append(i.attrs(key), "repeats", i.repeats)
	if key.event == "connection_lost" {
		event = "connection_unavailable"
		attrs = append(attrs, i.outageTotals(now)...)
		if !i.retryAt.IsZero() {
			attrs = append(attrs, "last_attempt_at", i.lastLoss, "next_attempt_at", i.retryAt)
		}
	} else if i.slowAttrs != nil {
		event, level = "slow_query", slog.LevelInfo
	} else if key.event == "role_check_failed" || key.event == "availability_write_failed" {
		event = key.event
	}
	if i.reason.Timeout && i.retryAt.IsZero() {
		attrs = append(attrs, "query_timeout_ms", millis(i.timeout))
	}
	i.repeats = 0
	i.next = now.Add(time.Minute)
	return append(out, notice{level, event, attrs})
}

func (r *reporter) recover(key incidentKey, now time.Time, out []notice) []notice {
	i := r.active[key]
	if i == nil {
		return out
	}
	delete(r.active, key)
	out = i.remind(key, now, out)
	if i.slowAttrs != nil {
		return append(out, notice{slog.LevelInfo, "query_performance_recovered", []any{"metric", key.metric, "slow_queries", i.attempts, "duration_ms", millis(now.Sub(i.first))}})
	}
	event := "collection_recovered"
	attrs := i.outageTotals(now)
	if key.event == "connection_lost" {
		event = "connection_restored"
		attrs = append(attrs, "affected_metrics", max(i.suspended, len(i.affected)))
	} else if key.event == "role_check_failed" {
		event = "role_check_recovered"
	} else {
		if key.event == "availability_write_failed" {
			event = "availability_write_recovered"
		}
		attrs = append(attrs, "metric", key.metric)
	}
	return append(out, notice{slog.LevelInfo, event, attrs})
}

// Schedule only the earliest pending repeat. A single timer covers all
// configured metrics even when periodic statistics are disabled.
func (r *reporter) schedule(next time.Time) {
	if r.next.IsZero() || next.Before(r.next) {
		r.next = next
		r.alarm.Reset(time.Until(next))
	}
}

func (r *reporter) reminders() {
	r.mu.Lock()
	now := time.Now()
	r.next = time.Time{}
	var out []notice
	for key, i := range r.active {
		out = i.remind(key, now, out)
		if i.repeats > 0 {
			r.schedule(i.next)
		}
	}
	r.unlockAndEmit(out)
}

// Preserve incident order across workers without holding the state lock
// during synchronous writes. No log records are queued in the reporter.
func (r *reporter) unlockAndEmit(out []notice) {
	r.prepareWrite(out)()
}

// Reserve the write order before dropping the dispatch lock. The caller
// invokes the returned function after releasing any other locks.
func (r *reporter) prepareWrite(out []notice) func() {
	if len(out) == 0 {
		r.mu.Unlock()
		return func() {}
	}
	previous := r.lastWrite
	done := make(chan struct{})
	r.lastWrite = done
	r.mu.Unlock()
	return func() {
		defer close(done)
		if previous != nil {
			<-previous
		}
		for _, n := range out {
			logger := r.events
			switch n.event {
			case "connection_lost", "connection_unavailable", "connection_restored", "role_check_failed", "role_check_recovered", "role_selected":
				logger = r.postgres
			case "collection_skipped":
				logger = r.scheduler
			}
			logger.Log(context.Background(), n.level, n.event, n.attrs...)
		}
	}
}
