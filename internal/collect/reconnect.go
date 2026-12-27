package collect

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/postgres"
)

// RunManaged takes ownership of the initial Open result. It keeps a single
// reporter and retry schedule until cancellation or a terminal login error.
func (s *Scheduler) RunManaged(ctx context.Context, cfg config.PostgresConfig, pool *postgres.Pool, err error) int {
	enabled, r, finish := s.startReports(ctx)
	defer finish()
	delays := backoff{cfg: cfg.Reconnect}
	timeout := cfg.ConnectTimeout.Duration
	for {
		if pool != nil {
			if ctx.Err() == nil {
				delays.reset()
				s.telemetry.connected(pool)
				r.connectionRestored()
				r.sourceErr = pool.Err
				period := *s
				period.collector = NewCollector(pool, s.collector.st, s.collector.globalTimeout)
				period.runPeriod(ctx, enabled, r, pool.Failed())
			}
			// Close waits for constructors that outlived a job. A late
			// rejection takes priority even when shutdown has begun.
			pool.Close()
			err = pool.Err()
			r.sourceErr = nil
		}
		if status := LogTerminalLogin(s.log, "connection_failed", err, timeout); status != 0 {
			return status
		}
		if ctx.Err() != nil {
			return 0
		}
		wait := delays.next()
		retry := r.connectionLost(err, timeout, wait)
		select {
		case <-ctx.Done():
			return 0
		case <-time.After(time.Until(retry.at)):
		}
		if ctx.Err() != nil {
			return 0
		}
		r.postgres.Info("reconnecting", "retry_attempt", retry.attempt,
			"planned_delay_ms", millis(wait), "actual_delay_ms", millis(time.Since(retry.failedAt)))
		s.telemetry.retry()
		pool, err = postgres.Open(ctx, cfg, timeout)
	}
}

// LogTerminalLogin reports an unrecoverable Open or pool failure and
// returns its exit status. Transient failures and normal stops return zero.
func LogTerminalLogin(log *slog.Logger, event string, err error, timeout time.Duration) int {
	status := postgres.LoginStatus(err)
	if status == 0 {
		return 0
	}
	d := postgres.Diagnose(err)
	if status == 77 {
		switch d.SQLState {
		case "28P01":
			d.Cause = "PostgreSQL authentication failed. Check the role and password"
		case "42501":
			d.Cause = "PostgreSQL authorization failed. Check the role's database access"
		default:
			d.Cause = "PostgreSQL authorization failed. Check the role and applicable pg_hba.conf rules"
		}
	}
	if d.SQLState != "" {
		log = log.With("sqlstate", d.SQLState)
	}
	if d.Field != "" {
		log = log.With("config_file", d.ConfigFile, "field", d.Field)
	}
	log.Error(event, "component", "postgres", "cause", d.Cause, "retryable", false,
		"exit_status", status, "connect_timeout_ms", millis(timeout))
	return status
}

type backoff struct {
	cfg   config.ReconnectConfig
	delay time.Duration
}

func (b *backoff) reset() { b.delay = 0 }

func (b *backoff) next() time.Duration {
	switch {
	case b.delay == 0:
		b.delay = b.cfg.InitialDelay.Duration
	case b.delay > b.cfg.MaxDelay.Duration/2:
		b.delay = b.cfg.MaxDelay.Duration
	default:
		b.delay *= 2
	}
	if b.cfg.Jitter {
		// Round the lower bound up. Even a 1ns setting must wait.
		return b.delay - rand.N(b.delay/2+1)
	}
	return b.delay
}

type retryPlan struct {
	attempt      int64
	failedAt, at time.Time
}

func (r *reporter) connectionLost(err error, timeout, wait time.Duration) retryPlan {
	d := postgres.Diagnose(err)
	if d.Timeout {
		d.Cause = "PostgreSQL connection timeout"
	}
	r.mu.Lock()
	now := time.Now()
	key := incidentKey{event: "connection_lost"}
	i, changed, notices := r.recordFailure(key, d, timeout, now)
	// Keep the last completed failure and its deadline together until
	// the next attempt finishes, even if a reminder fires during login.
	retry := retryPlan{attempt: i.attempts, failedAt: now, at: now.Add(wait)}
	r.telemetry.lost(d.Cause, retry)
	i.lastLoss, i.retryAt, i.suspended = now, retry.at, r.enabled
	if changed || r.cfg.Level == "debug" {
		attrs := append(i.attrs(key), "retry_in_ms", millis(wait))
		notices = append(notices, notice{slog.LevelError, key.event, attrs})
	} else {
		notices = r.repeat(key, i, now, notices)
	}
	r.unlockAndEmit(notices)
	return retry
}

func (r *reporter) connectionRestored() {
	r.mu.Lock()
	r.unlockAndEmit(r.recover(incidentKey{event: "connection_lost"}, time.Now(), nil))
}
