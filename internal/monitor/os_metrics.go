package monitor

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/store"
)

// OSMonitor coordinates one local sampler and exposes its active identity.
type OSMonitor struct {
	cfg    config.OSMetricsConfig
	log    *slog.Logger
	sample func(context.Context, time.Time, bool, bool) osmetrics.Batch
	write  func(context.Context, osmetrics.Batch) error

	mu         sync.Mutex
	id         string
	generation uint64
	issues     map[string]osIssue
}

type osIssue struct {
	cause          string
	last, reported time.Time
}

// NewOS prepares the sampler without reading the host or starting a goroutine.
func NewOS(cfg config.OSMetricsConfig, db *store.Segments, log *slog.Logger) *OSMonitor {
	return &OSMonitor{cfg: cfg, log: log.With("component", "os_metrics"),
		sample: osmetrics.NewSampler(cfg).Sample, write: db.WriteOS, issues: make(map[string]osIssue)}
}

// State captures the discovery headers and a generation in one snapshot.
// The generation detects a host changing and returning during a read.
func (m *OSMonitor) State() (state, hostID string, generation uint64) {
	if !m.cfg.Enabled() {
		return "disabled", "", 0
	}
	if !osmetrics.Supported() {
		return "unsupported", "", 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.id == "" {
		return "unavailable", "", m.generation
	}
	return "enabled", m.id, m.generation
}

// GroupEnabled selects the configured subset of the catalog.
func (m *OSMonitor) GroupEnabled(group string) bool {
	switch group {
	case "host_info":
		return m.cfg.HostInfo
	case "cpu":
		return m.cfg.CPU
	case "memory":
		return m.cfg.Memory
	case "io":
		return m.cfg.IO
	case "network":
		return m.cfg.Network
	}
	return false
}

// Run primes counters immediately. Advance each due deadline past any
// missed ticks without shifting the other schedule or queuing catch-up work.
func (m *OSMonitor) Run(ctx context.Context) {
	if !m.cfg.Enabled() || !osmetrics.Supported() {
		return
	}
	info := time.Now()
	perf := info
	for ctx.Err() == nil {
		now := time.Now()
		performance := m.cfg.Performance() && !now.Before(perf)
		refresh := !now.Before(info)
		m.cycle(ctx, now, performance, refresh)
		end := time.Now()
		if performance {
			perf = end.Add(m.cfg.Interval - end.Sub(perf)%m.cfg.Interval)
		}
		if refresh {
			info = end.Add(time.Minute - end.Sub(info)%time.Minute)
		}
		wake := info
		if m.cfg.Performance() && perf.Before(wake) {
			wake = perf
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(wake)):
		}
	}
}

func (m *OSMonitor) cycle(parent context.Context, now time.Time, performance, refresh bool) {
	limit := 30 * time.Second
	if performance {
		limit = min(limit, m.cfg.Interval)
	}
	ctx, cancel := context.WithDeadline(parent, now.Add(limit))
	defer cancel()
	b := m.sample(ctx, now, performance, refresh)
	if parent.Err() != nil {
		return
	}
	m.publish(b.Host)
	if ctx.Err() != nil && b.Host.ID == "" {
		m.report("identity", now, "timeout")
		return
	}
	m.report("identity", now, b.Failed["identity"])
	if b.Host.ID == "" {
		return
	}
	for _, op := range []string{"host_info", "cpu", "memory", "network", "io"} {
		due := performance
		if op == "host_info" {
			due = b.Info != nil
		}
		// Refresh-only topology checks can fail but cannot confirm a full sample.
		if m.GroupEnabled(op) && (due && ctx.Err() == nil || b.Failed[op] != "") {
			m.report(op, now, b.Failed[op])
		}
	}
	if len(b.Info) == 0 && len(b.Frames) == 0 || ctx.Err() != nil {
		return
	}
	err := m.write(ctx, b)
	if parent.Err() == nil {
		cause := ""
		if err != nil {
			cause = "storage"
		}
		m.report("persist", now, cause)
	}
}

func (m *OSMonitor) publish(host osmetrics.Identity) {
	m.mu.Lock()
	changed := m.id != host.ID
	if changed {
		m.generation++
		m.id = host.ID
	}
	m.mu.Unlock()
	if changed && (host.Kind == "fqdn" || host.Kind == "short") {
		m.log.Info("os_metrics_identity", "kind", host.Kind)
	}
}

// HistoryResult records completed history reads. The caller filters normal
// request errors, limits, identity conflicts and cancellations.
func (m *OSMonitor) HistoryResult(start time.Time, err error) {
	cause := ""
	if err != nil {
		cause = "storage"
	}
	m.report("history", start, cause)
}

// Operations are fixed at call sites. Never log input values or errors.
func (m *OSMonitor) report(op string, start time.Time, cause string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	issue, active := m.issues[op]
	switch cause {
	case "":
		if active && !start.Before(issue.last) {
			delete(m.issues, op)
			m.log.Info("os_metrics_recovered", "operation", op)
		}
		return
	case "invalid_data", "unavailable", "limit", "storage", "timeout":
	default:
		cause = "unavailable"
	}
	now := time.Now()
	issue.last = now
	emit := issue.cause != cause || now.Sub(issue.reported) >= time.Minute
	if emit {
		issue.cause = cause
		issue.reported = now
		m.log.Error("os_metrics_failed", "operation", op, "cause", cause)
	}
	m.issues[op] = issue
}
