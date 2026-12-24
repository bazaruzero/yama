package collect

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/postgres"
)

type roleCycle struct{ rechecked bool }

type rolePool interface {
	CheckRole(context.Context) (config.MetricRole, func(), error)
	AcquireForRole(context.Context) (context.Context, func(), config.MetricRole, error)
}

// The dispatch mutex protects selection and the queue together. Role
// reads use the same pool as metric SQL, without holding this lock.
type roleSelection struct {
	collector   *Collector
	writes      map[string]*roleMarker
	reporter    *reporter
	enabled     []config.Metric
	logged      config.MetricRole
	skips       map[string]int
	pool        rolePool
	ctx         context.Context
	timeout     time.Duration
	checks      *sync.WaitGroup
	cancelCheck context.CancelFunc
	// A first-use verification may complete while a probe is pending,
	// even during recovery when we have no usable role to compare yet.
	overlapping config.MetricRole
	paused      bool
	// Order overlapping session and cycle observations by start. A change
	// or failure also invalidates even previously admitted leases.
	issued, latest, generation uint64
	waiting                    []collectJob
	role                       config.MetricRole
}

func (d *dispatch) schedule(due []config.Metric, x time.Time, r *reporter) (int, int) {
	d.mu.Lock()
	if d.stopped() {
		d.mu.Unlock()
		return 0, 0
	}
	var skipped []config.Metric
	enqueued := 0
	var cycle *roleCycle
	for _, m := range due {
		job := collectJob{metric: m, ts: x}
		if m.Role != config.RoleAny {
			if cycle == nil {
				cycle = &roleCycle{}
			}
			job.cycle = cycle
			if ready, exists := d.pending[m.Name]; ready {
				if d.roles.skips == nil {
					d.roles.skips = make(map[string]int)
				}
				d.roles.skips[m.Name]++
			} else if !exists {
				d.pending[m.Name] = false
				d.roles.waiting = append(d.roles.waiting, job)
			}
		} else if d.pending[m.Name] {
			skipped = append(skipped, m)
		} else {
			d.enqueue(job)
			enqueued++
		}
	}
	if cycle != nil {
		d.requestCheck()
	}
	d.mu.Unlock()
	for _, m := range skipped {
		r.skip(m)
	}
	return enqueued, len(skipped)
}

// requestCheck runs under d.mu, including when a new cycle joins a slow check.
func (d *dispatch) requestCheck() {
	a := &d.roles
	if a.cancelCheck != nil {
		return
	}
	ctx, cancel := context.WithTimeout(a.ctx, a.timeout)
	a.cancelCheck = cancel
	a.overlapping = config.RoleAny
	a.issued++
	id := a.issued
	a.checks.Go(func() { defer cancel(); d.check(ctx, id) })
}

func (d *dispatch) check(ctx context.Context, id uint64) {
	a := &d.roles
	var role config.MetricRole
	var release func()
	var err error
	if a.pool == nil {
		err = errors.New("role checks unavailable")
	} else {
		role, release, err = a.pool.CheckRole(ctx)
	}
	// A worker borrowing this session skips first-use verification. Publish
	// the decision before handing it back, but never hold it during log I/O.
	emit := d.publishCheck(ctx, id, role, err)
	if release != nil {
		release()
	}
	if emit != nil {
		emit()
	}
}

func (d *dispatch) publishCheck(ctx context.Context, id uint64, role config.MetricRole, err error) func() {
	d.mu.Lock()
	defer d.mu.Unlock()
	a := &d.roles
	if err == nil {
		err = ctx.Err()
	}
	if d.stopped() {
		return nil
	}
	a.cancelCheck = nil
	// A canceled probe has no authority after an error. Only work
	// arriving after a failed decision can need a new probe.
	if id < a.latest && (a.paused || a.role == config.RoleAny) {
		if a.paused || len(a.waiting) > 0 || len(a.skips) > 0 {
			d.requestCheck()
		}
		return nil
	}
	// Pool acquisition order does not tell us which SQL ran last.
	if err == nil && a.overlapping != config.RoleAny && role != a.overlapping {
		d.pause()
		return nil
	}
	return d.selectRole(max(id, a.latest), role, err, a.timeout)
}

// selectRole admits each waiting parent at most once. Failure discards
// pending work and invalidates all observations already in progress.
func (d *dispatch) selectRole(id uint64, role config.MetricRole, err error, timeout time.Duration) func() {
	a := &d.roles
	a.latest = id
	a.paused = false
	if err == nil && role == config.RoleAny {
		err = errors.New("unknown role")
	}
	if err != nil {
		role = config.RoleAny
		a.latest = a.issued + 1
		if a.cancelCheck != nil {
			a.cancelCheck()
		}
	}
	record := d.roleStatus(role)
	if role != a.role {
		a.generation++
		a.role = role
		d.withdraw(false)
	}
	for _, job := range a.waiting {
		if job.metric.Role == role {
			d.enqueue(job)
		} else {
			delete(d.pending, job.metric.Name)
		}
	}
	a.waiting = nil
	d.telemetry.selectRole(role)
	selection := role != config.RoleAny && a.logged != role
	if selection {
		a.logged = role
	}
	emit := a.reporter.roleResult(role, err, selection, a.enabled, a.skips, timeout)
	a.skips = nil
	return func() {
		emit()
		if record != nil {
			record()
		}
	}
}

// Pull restricted jobs out of the ready queue before another worker can
// take one. A 55000 needs a fresh decision, not a retry of the failed SQL.
func (d *dispatch) withdraw(pause bool) {
	var held []collectJob
	ready := d.ready[:0]
	for _, j := range d.ready {
		if j.metric.Role == config.RoleAny {
			ready = append(ready, j)
			continue
		}
		if pause {
			d.pending[j.metric.Name] = false
			held = append(held, j)
		} else {
			delete(d.pending, j.metric.Name)
		}
	}
	d.telemetry.withdraw(len(d.ready) - len(ready))
	d.ready = ready
	if pause {
		d.roles.waiting = append(held, d.roles.waiting...)
	}
}

func (d *dispatch) recheck(cycle *roleCycle) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if cycle.rechecked || d.stopped() {
		return
	}
	cycle.rechecked = true
	d.pause()
}

// pause holds queued jobs until a single check started after the conflict.
func (d *dispatch) pause() {
	a := &d.roles
	a.paused = true
	d.telemetry.selectRole(config.RoleAny)
	a.latest = a.issued + 1
	d.withdraw(true)
	if a.cancelCheck != nil {
		// Drain the obsolete check before starting its replacement.
		a.cancelCheck()
		return
	}
	d.requestCheck()
}

// Reserve an observation number just before acquisition. The role may
// change while waiting for a connection, even twice back to the same role.
func (d *dispatch) beforeLease(job collectJob) (uint64, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.eligible(job) {
		return 0, false
	}
	d.roles.issued++
	return d.roles.issued, true
}

func (d *dispatch) eligible(job collectJob) bool {
	a := &d.roles
	if d.stopped() {
		return false
	}
	if job.generation != a.generation || job.metric.Role != a.role {
		delete(d.pending, job.metric.Name)
	} else if a.paused {
		d.pending[job.metric.Name] = false
		a.waiting = append(a.waiting, job)
	} else {
		return true
	}
	d.telemetry.withdraw(1)
	return false
}

// A first-use check marks the physical session reusable. A conflicting
// observation therefore requires a fresh decision even if the original
// job was invalidated. An obsolete error cannot change a recovered role.
func (d *dispatch) observeLease(job collectJob, id uint64, observed config.MetricRole, err error, timeout time.Duration) func() {
	a := &d.roles
	if d.stopped() {
		return nil
	}
	if err != nil {
		if job.generation != a.generation || a.paused || a.role == config.RoleAny {
			return nil
		}
		return d.selectRole(id, "", err, timeout)
	}
	if observed == config.RoleAny {
		return nil
	}
	if a.cancelCheck != nil {
		if a.overlapping != config.RoleAny && a.overlapping != observed {
			d.pause()
			return nil
		}
		a.overlapping = observed
	}
	if a.paused || a.role == config.RoleAny {
		return nil
	}
	if observed == a.role {
		// Verification must not release later wakes or account their skips.
		a.latest = max(a.latest, id)
		return nil
	}
	if id < a.latest || job.generation != a.generation || a.cancelCheck != nil {
		d.pause()
		return nil
	}
	return d.selectRole(id, observed, nil, timeout)
}

// Run the returned callback after releasing the lease. A new role decision
// invalidates this attempt before any other job can use its session.
func (d *dispatch) admit(job collectJob, id uint64, observed config.MetricRole, err error, timeout time.Duration) (bool, func()) {
	d.mu.Lock()
	defer d.mu.Unlock()
	emit := d.observeLease(job, id, observed, err, timeout)
	if !d.eligible(job) {
		return false, emit
	}
	if err != nil || observed != "" && observed != job.metric.Role {
		d.telemetry.withdraw(1)
		delete(d.pending, job.metric.Name)
		return false, emit
	}
	if !d.telemetry.begin(job.queued, d.stopped) {
		return false, emit
	}
	if hasStatus(job.metric) {
		d.roles.reserveStatus(job.metric.Name, nil)
		return true, func() { d.publishStatus(job.metric) }
	}
	return true, nil
}

func (s *Scheduler) runRestricted(ctx context.Context, d *dispatch, job collectJob, r *reporter) {
	id, ok := d.beforeLease(job)
	if !ok {
		return
	}
	// The session wait, its first verification, and SQL share the existing
	// per-metric deadline. Cancellation of this period also releases the lease.
	timeout := job.metric.EffectiveQueryTimeout(s.collector.globalTimeout)
	start := time.Now()
	lease, cancel := context.WithTimeout(postgres.WithDatabase(ctx, job.metric.Database), timeout)
	defer cancel()
	bound, release, observed, err := d.roles.pool.AcquireForRole(lease)
	if err == nil {
		err = lease.Err()
	}
	// A denied database has no role observation. Account the failed poll
	// under the parent, preserving the current decision for other jobs.
	admissionErr := err
	if postgres.IsDatabaseError(err) {
		admissionErr = nil
	}
	admitted, finish := d.admit(job, id, observed, admissionErr, timeout)
	if finish != nil {
		defer finish()
	}
	if !admitted {
		if release != nil {
			release()
		}
		return
	}
	result := jobResult{err: err, timeout: timeout}
	if err != nil {
		result.finishQuery(start)
		result.total = result.query
	} else {
		if job.metric.Type == config.MetricTypeGroup {
			release = sync.OnceFunc(release)
		}
		result = s.collector.collectWithLease(bound, job.metric, job.ts, release)
		if result.err != nil && !result.storage && postgres.Diagnose(result.err).SQLState == "55000" {
			d.recheck(job.cycle)
		}
		release()
	}
	logResult(ctx, job, r, result)
	s.collector.failedPoll(ctx, job, result, r)
	s.telemetry.end()
	d.finish(job.metric.Name)
}
