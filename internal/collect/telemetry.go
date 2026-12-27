package collect

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/selfmon"
)

// Telemetry keeps one scheduler's live status and a window independent of log reports.
type Telemetry struct {
	mu                sync.Mutex
	status            selfmon.Collection
	health            map[string]selfmon.Failure
	required          map[string]config.MetricRole
	excluded          map[string]bool // versioned jobs only
	role              config.MetricRole
	pool              *postgres.Pool
	workers, maxConns int
	start, last       time.Time
	running, pending  occupancy
	window            observations
}

type occupancy struct {
	current, peak int
	area          time.Duration
}

func (o *occupancy) change(elapsed time.Duration, delta int) {
	o.area += elapsed * time.Duration(o.current)
	o.current += delta
	o.peak = max(o.peak, o.current)
}

type timings struct {
	sum, peak time.Duration
	n         int
}

func (t *timings) add(d time.Duration) {
	t.n++
	t.sum += d
	t.peak = max(t.peak, d)
}

type observations struct {
	jobs, values, stored, failed, timeouts, skipped, retries int
	query, total, wait                                       timings
}

// NewTelemetry starts a fresh interval at now.
func NewTelemetry(now time.Time) *Telemetry {
	return &Telemetry{start: now, last: now, status: selfmon.Collection{Connection: "Disconnected"}, health: make(map[string]selfmon.Failure)}
}

// SetTelemetry attaches an independent sampler before Run or RunManaged.
func (s *Scheduler) SetTelemetry(t *Telemetry) {
	s.telemetry = t
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.required = make(map[string]config.MetricRole)
	t.excluded = make(map[string]bool)
	for _, m := range s.metrics {
		if m.IsEnabled() {
			if m.HasVariants() {
				t.excluded[m.Name] = true
			}
			t.required[m.Name] = m.Role
			t.health[m.Name] = selfmon.Failure{Metric: m.Name}
		}
	}
	t.status.Enabled = len(t.health)
	t.workers = min(s.maxConns, len(t.health))
	t.maxConns = s.maxConns
}

func (t *Telemetry) advance(now time.Time, running, pending int) {
	elapsed := max(now.Sub(t.last), 0)
	t.running.change(elapsed, running)
	t.pending.change(elapsed, pending)
	if now.After(t.last) {
		t.last = now
	}
}

func (t *Telemetry) enqueue() time.Time {
	if t == nil {
		return time.Time{}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	t.advance(now, 0, 1)
	return now
}

// Check admission under the same lock as discard. Once the scheduler
// cancels the period and clears pending jobs, no worker can claim one.
func (t *Telemetry) begin(queued time.Time, stopped func() bool) bool {
	if t == nil {
		return !stopped()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if stopped() {
		return false
	}
	now := time.Now()
	t.advance(now, 1, -1)
	t.window.wait.add(now.Sub(queued))
	return true
}

func (t *Telemetry) end() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.advance(time.Now(), -1, 0)
}

func (t *Telemetry) discard() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.advance(time.Now(), 0, -t.pending.current)
}

func (t *Telemetry) selectVersion(selected []config.Metric) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.workers = min(t.maxConns, len(selected))
	for _, m := range selected {
		if m.HasVariants() {
			t.excluded[m.Name] = false
		}
	}
}

func (t *Telemetry) selectRole(role config.MetricRole) {
	if t == nil {
		return
	}
	t.mu.Lock()
	t.role = role
	t.mu.Unlock()
}

func (t *Telemetry) skip(n int) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.window.skipped += n
}

func (t *Telemetry) observe(name string, r jobResult, d postgres.Diagnostic, now time.Time) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	w := &t.window
	w.values += r.values
	w.stored += r.stored
	f := t.health[name]
	if r.err != nil {
		w.failed++
		if d.Timeout {
			w.timeouts++
		}
		if f.Consecutive == 0 {
			f.FirstFailure = now.UTC()
		}
		f.Consecutive++
		f.Cause = d.Cause
		if _, ok := errors.AsType[columnMismatch](r.err); ok {
			f.Cause = "column mismatch"
		}
	} else {
		w.jobs++
		w.query.add(r.query)
		w.total.add(r.total)
		t.status.LastSuccess = now.UTC()
		f = selfmon.Failure{Metric: name, LastSuccess: now.UTC()}
	}
	t.health[name] = f
}

func (t *Telemetry) connected(pool *postgres.Pool) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.pool = pool
	for name := range t.excluded {
		t.excluded[name] = true
	}
	t.role = config.RoleAny
	t.status = selfmon.Collection{Enabled: t.status.Enabled, LastSuccess: t.status.LastSuccess, Connection: "Connected", LastConnected: time.Now().UTC()}
}

func (t *Telemetry) lost(cause string, retry retryPlan) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.pool = nil
	s := &t.status
	s.Connection = "Disconnected"
	if s.DownSince.IsZero() {
		s.DownSince = retry.failedAt.UTC()
	}
	s.Cause = cause
	s.NextRetry = retry.at.UTC()
}

func (t *Telemetry) retry() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.status.Connection = "Reconnecting"
	t.status.NextRetry = time.Time{}
	t.status.Attempts++
	t.window.retries++
}

// Status returns a detached view of current incidents ordered by parent name.
func (t *Telemetry) Status() selfmon.Collection {
	t.mu.Lock()
	s := t.status
	s.Failures = []selfmon.Failure{}
	for _, f := range t.health {
		if f.Consecutive != 0 {
			s.Failures = append(s.Failures, f)
		}
	}
	t.mu.Unlock()
	slices.SortFunc(s.Failures, func(a, b selfmon.Failure) int { return strings.Compare(a.Metric, b.Metric) })
	return s
}

// Sample drains interval counters while retaining live gauges and incidents.
func (t *Telemetry) Sample(now time.Time) map[string]float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := map[string]float64{"workers": float64(t.workers), "max_connections": float64(t.maxConns), "healthy": 0, "failing": 0, "untested": 0, "suspended": 0, "connected": 0}
	if t.status.Connection == "Connected" {
		out["connected"] = 1
		for name, f := range t.health {
			switch required := t.required[name]; {
			case t.excluded[name] || required != config.RoleAny && required != t.role:
				out["suspended"]++
			case f.Consecutive > 0:
				out["failing"]++
			case f.LastSuccess.IsZero():
				out["untested"]++
			default:
				out["healthy"]++
			}
		}
	} else {
		out["suspended"] = float64(len(t.health))
	}
	if t.pool != nil {
		stat := t.pool.Stat()
		out["acquired"] = float64(stat.AcquiredConns())
		out["idle"] = float64(stat.IdleConns())
		out["connections"] = float64(stat.TotalConns())
		out["max_connections"] = float64(stat.MaxConns())
	}
	if now.Before(t.last) {
		now = t.last
	}
	elapsed := now.Sub(t.start)
	if elapsed <= 0 {
		return out
	}
	t.advance(now, 0, 0)
	w := t.window
	for name, n := range map[string]int{"jobs": w.jobs, "values": w.values, "stored": w.stored, "failed": w.failed, "timeouts": w.timeouts, "skipped": w.skipped} {
		out[name] = float64(n) / elapsed.Seconds()
	}
	out["retries"] = float64(w.retries)
	for name, d := range map[string]timings{"query": w.query, "collection": w.total, "wait": w.wait} {
		if d.n > 0 {
			out[name+"_avg"] = float64(d.sum) / float64(d.n) / float64(time.Millisecond)
			out[name+"_max"] = float64(d.peak) / float64(time.Millisecond)
		}
	}
	for name, o := range map[string]*occupancy{"running": &t.running, "pending": &t.pending} {
		out[name+"_avg"] = float64(o.area) / float64(elapsed)
		out[name+"_max"] = float64(o.peak)
		o.peak = o.current
		o.area = 0
	}
	t.start = now
	t.window = observations{}
	return out
}

// withdraw removes queued jobs invalidated before execution.
func (t *Telemetry) withdraw(n int) {
	if t == nil || n == 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.advance(time.Now(), 0, -n)
}
