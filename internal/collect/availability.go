package collect

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/store"
)

func hasStatus(m config.Metric) bool {
	return slices.ContainsFunc(m.Outputs, func(out config.MetricOutput) bool { return out.StatusMetric != "" })
}

type roleMarker struct {
	status   string
	ts       time.Time
	released <-chan struct{}
}

// Under d.mu, reserve this parent's publication order for an admitted poll
// or marker writer. Keep at most the latest subsequent decision. A nil
// value means the parent is busy but has no pending decision.
func (a *roleSelection) reserveStatus(name string, pending *roleMarker) bool {
	if a.writes == nil {
		a.writes = make(map[string]*roleMarker)
	}
	_, busy := a.writes[name]
	a.writes[name] = pending
	return !busy
}

// The caller runs the callback after releasing the session and dropping
// d.mu. A writer from an earlier decision also waits for that handoff.
func (d *dispatch) roleStatus(role config.MetricRole) func() {
	a := &d.roles
	var start []config.Metric
	var released chan struct{}
	status := dynamic.StatusExcludedRole
	if role == config.RoleAny {
		status = dynamic.StatusUnknownRole
	}
	ts := time.Now().UTC()
	for _, m := range a.enabled {
		if m.Role == config.RoleAny || m.Role == role || !hasStatus(m) {
			continue
		}
		if _, due := d.pending[m.Name]; !due && a.role == role {
			continue
		}
		if released == nil {
			released = make(chan struct{})
		}
		if a.reserveStatus(m.Name, &roleMarker{status, ts, released}) {
			start = append(start, m)
		}
	}
	if released == nil {
		return nil
	}
	return func() {
		close(released)
		for _, m := range start {
			d.publishStatus(m)
		}
	}
}

// Called once per parent after a role decision or an admitted poll.
// Drain independently of SQL workers and other parents' marker writes.
func (d *dispatch) publishStatus(m config.Metric) {
	next := d.nextStatus(m.Name)
	if next == nil {
		return
	}
	a := &d.roles
	a.checks.Go(func() {
		for p := next; p != nil; p = d.nextStatus(m.Name) {
			select {
			case <-p.released:
			case <-a.ctx.Done():
				return
			}
			a.collector.writeStatus(a.ctx, a.reporter, m, p.ts, p.status)
		}
	})
}

func (d *dispatch) nextStatus(name string) *roleMarker {
	d.mu.Lock()
	defer d.mu.Unlock()
	p := d.roles.writes[name]
	if p == nil || d.stopped() {
		delete(d.roles.writes, name)
		d.available.Signal()
		return nil
	}
	d.roles.writes[name] = nil
	return p
}

func (c *Collector) failedPoll(ctx context.Context, job collectJob, result jobResult, r *reporter) {
	if result.err == nil || ctx.Err() != nil || errors.Is(result.err, context.Canceled) || !hasStatus(job.metric) {
		return
	}
	status := dynamic.StatusPollFailed
	if !result.storage && errors.Is(result.err, postgres.ErrMissingExtension) {
		status = dynamic.StatusMissingExtension
	} else if !result.storage && postgres.Diagnose(result.err).SQLState == "42501" {
		status = dynamic.StatusInsufficientPrivileges
	}
	c.writeStatus(ctx, r, job.metric, job.ts, status)
}

// A marker can outlive the query deadline but never its connection period.
// Publish only the bound text outputs, with their normal change policies.
func (c *Collector) writeStatus(ctx context.Context, r *reporter, m config.Metric, ts time.Time, status string) {
	if ctx.Err() != nil {
		return
	}
	var group store.Group
	for _, out := range m.Outputs {
		if out.StatusMetric == "" {
			continue
		}
		i := slices.IndexFunc(m.Outputs, func(sibling config.MetricOutput) bool { return sibling.Name == out.StatusMetric })
		group.Points = append(group.Points, store.GroupPoint{
			Point:       store.Point{Name: out.StatusMetric, Type: "text", Text: status, Timestamp: ts.UTC()},
			ChangesOnly: m.Outputs[i].ChangesOnly,
		})
	}
	writeCtx, cancel := context.WithTimeout(ctx, m.EffectiveQueryTimeout(c.globalTimeout))
	defer cancel()
	writer, ok := c.st.(groupWriter)
	failed := !ok || writer.WriteGroup(writeCtx, group) != nil
	if ctx.Err() == nil {
		r.statusWrite(m.Name, failed)
	}
}

// Standalone status writes are independent of job and source incidents.
func (r *reporter) statusWrite(name string, failed bool) {
	r.mu.Lock()
	key := incidentKey{"availability_write_failed", name}
	now := time.Now()
	if !failed {
		r.unlockAndEmit(r.recover(key, now, nil))
		return
	}
	i, first, notices := r.recordFailure(key, postgres.Diagnostic{Cause: "storage write failed"}, 0, now)
	if first {
		notices = append(notices, notice{slog.LevelError, key.event, i.attrs(key)})
	} else {
		notices = r.repeat(key, i, now, notices)
	}
	r.unlockAndEmit(notices)
}
