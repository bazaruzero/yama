package store

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
)

var errNoProgress = errors.New("no safe way to reclaim more space")

type housekeeper struct {
	db      *Segments
	events  housekeepingEvents
	measure func(context.Context, string) (int64, error)
	remove  func(uint64) error
}

func (s *Segments) housekeeper(log *slog.Logger) *housekeeper {
	return &housekeeper{db: s, events: housekeepingEvents{log: log}, measure: selfmon.AllocatedBytes, remove: s.removeSegment}
}

// These are rotation hints. Neither estimate authorizes a deletion.
func (s *Segments) rotationTargets() (int64, time.Duration) {
	bytes, age := int64(32_000_000), 24*time.Hour
	if n := s.policy.RetentionMaxSize; n > 0 {
		bytes = max(16_000_000, min(128_000_000, n/32))
	}
	if d := s.policy.Retention; d > 0 {
		age = max(time.Nanosecond, d/32)
	}
	return bytes, age
}

// Run owns all housekeeping. Use one timer and a coalescing notification
// channel so a burst of writes never queues a burst of scans.
func (s *Segments) Run(ctx context.Context, log *slog.Logger) {
	s.housekeeper(log).run(ctx)
}

func (w *housekeeper) run(ctx context.Context) {
	s := w.db
	defer s.waitForReaders(false)
	bytes, age := s.rotationTargets()
	interval := s.policy.CheckInterval
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	timer := time.NewTimer(0)
	defer timer.Stop()
	var nextCheck, retry time.Time
	var waitingRotate, waitingRemove bool
	for ctx.Err() == nil {
		now := s.now()
		s.mu.Lock()
		growth, started, closed, released := s.growth, s.started, s.closed, s.released
		// A release can belong to an unrelated request. Retry only the
		// operation whose generation has lost its last reference.
		if waitingRotate && s.pins[s.cat.Active] == 0 {
			waitingRotate = false
			retry = time.Time{}
		}
		if pending := s.cat.Pending; waitingRemove && (pending == nil || s.pins[pending.ID] == 0) {
			waitingRemove = false
			nextCheck = time.Time{}
		}
		if !closed && s.replayPending() {
			// The recovery worker will signal when the active totals settle.
			growth = 0
		}
		s.mu.Unlock()
		if closed {
			return
		}
		var deadline time.Time
		if growth > 0 && !waitingRotate {
			deadline = started.Add(age)
			if growth >= bytes {
				deadline = now
			}
			if retry.After(deadline) {
				deadline = retry
			}
		}
		if !deadline.IsZero() && !now.Before(deadline) {
			start := time.Now()
			err := s.rotate(ctx)
			elapsed := time.Since(start)
			waitingRotate = errors.Is(err, errSegmentPinned)
			s.waitForReaders(waitingRotate)
			if ctx.Err() != nil {
				return
			}
			w.report(ctx, "rotation", err)
			if s.observations != nil && !waitingRotate {
				s.observations.rotated(elapsed)
			}
			if err == nil {
				retry = time.Time{}
				nextCheck = now
				deadline = time.Time{}
			} else {
				retry = now.Add(min(interval, time.Minute))
				deadline = retry
			}
		}
		if !now.Before(nextCheck) {
			err := w.check(ctx, now)
			if ctx.Err() != nil {
				return
			}
			waitingRemove = errors.Is(err, errSegmentPinned)
			nextCheck = s.now().Add(interval)
		}
		wake := nextCheck
		if !deadline.IsZero() && deadline.Before(wake) {
			wake = deadline
		}
		timer.Reset(max(0, wake.Sub(s.now())))
		if !waitingRotate && !waitingRemove {
			released = nil
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-s.wake:
		case <-released:
		}
	}
}

// Only one pending decision is allowed. Failure to unlink it must never
// cause another generation to be sacrificed to reach the disk target.
// The result tracks the unlink even when the subsequent catalog write fails.
func (w *housekeeper) finishPending(ctx context.Context) (bool, error) {
	s := w.db
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	p := s.cat.Pending
	if p == nil {
		return false, nil
	}
	if s.pins[p.ID] != 0 {
		return false, errSegmentPinned
	}
	if err := s.pool.evict(p.ID); err != nil {
		return false, err
	}
	// removeSegment is idempotent. A previous attempt may already have
	// removed the directory before it could clear the pending marker.
	dir := s.segmentDir(p.ID)
	_, statErr := os.Lstat(dir)
	if err := w.remove(p.ID); err != nil {
		// The parent directory sync can fail after a successful unlink.
		_, afterErr := os.Lstat(dir)
		return statErr == nil && os.IsNotExist(afterErr), err
	}
	next := s.cat
	next.Pending = nil
	next.Pressure = nil
	return statErr == nil, s.publish(next)
}

func (s *Segments) oldest() (segmentInfo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var oldest segmentInfo
	for _, part := range s.cat.Closed {
		if oldest.ID == 0 || part.Max < oldest.Max || part.Max == oldest.Max && part.ID < oldest.ID {
			oldest = part
		}
	}
	return oldest, oldest.ID != 0
}

// Gather the candidate's last readings separately from the writer. The
// catalog handoff publishes the state, boundary and pending ID together.
func (w *housekeeper) retire(ctx context.Context, part segmentInfo, pressure *sizePressure) (bool, error) {
	s := w.db
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.Lock()
	prior := s.cat.State
	s.mu.Unlock()
	files, err := s.files(part.ID, false)
	if err != nil {
		return false, err
	}
	if !slices.Equal(files, part.Files) {
		return false, errOwnership
	}
	state, err := s.predecessors(ctx, part.ID, prior)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	next := s.cat
	i := slices.IndexFunc(next.Closed, func(p segmentInfo) bool { return p.ID == part.ID })
	if i < 0 || next.Pending != nil || s.closed {
		s.mu.Unlock()
		return false, errOwnership
	}
	next.Closed = slices.Delete(slices.Clone(next.Closed), i, i+1)
	next.State = state
	through := part.Max
	if next.Through == nil || *next.Through < through {
		next.Through = &through
	}
	next.Pending = &part
	next.Pressure = pressure
	if err = ctx.Err(); err == nil {
		err = s.publish(next)
	}
	s.mu.Unlock()
	if err != nil {
		return false, err
	}
	return w.finishPending(ctx)
}

func yieldMaintenance(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(10 * time.Millisecond):
		return nil
	}
}

// Count only the current store. A stray generation or extra file must
// never create pressure that is relieved by deleting legitimate history.
func (s *Segments) verifyAllocationScope(ctx context.Context) error {
	s.mu.Lock()
	cat := s.cat
	s.mu.Unlock()
	if err := s.verifyRoot(); err != nil {
		return err
	}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	required := 0
	for _, entry := range entries {
		if credentialFile(entry.Name()) {
			info, err := entry.Info()
			if err != nil || !safeCredential(info, entry.Name()) {
				return errOwnership
			}
			continue
		}
		switch entry.Name() {
		case "segments":
		case "catalog", "LOCK":
			if err := regular(filepath.Join(s.dir, entry.Name())); err != nil {
				return err
			}
		default:
			return errOwnership
		}
		required++
	}
	if required != 3 {
		return errOwnership
	}
	parts, err := os.ReadDir(filepath.Join(s.dir, "segments"))
	if err != nil {
		return err
	}
	if len(parts) != len(cat.Closed)+1 {
		return errOwnership
	}
	if _, err = s.files(cat.Active, false); err != nil {
		return err
	}
	for _, part := range cat.Closed {
		if err := ctx.Err(); err != nil {
			return err
		}
		files, err := s.files(part.ID, false)
		if err != nil {
			return err
		}
		if !slices.Equal(files, part.Files) {
			return errOwnership
		}
	}
	return nil
}

// Round the low watermark down without overflowing a large byte limit.
func sizeTarget(limit int64) int64 {
	target := limit - limit/20
	if limit%20 != 0 {
		target--
	}
	return target
}

// Diagnostic scans run outside the catalog lock. Their results never drive
// retirement or change the status of the size policy's measurement incident.
func (w *housekeeper) diagnosticBytes(ctx context.Context) int64 {
	if ctx.Err() == nil && (w.db.observations != nil || w.events.log.Enabled(ctx, slog.LevelInfo)) {
		if n, err := w.measure(ctx, w.db.dir); err == nil && n >= 0 {
			return n
		}
	}
	return -1
}

func (w *housekeeper) check(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s := w.db
	policy := s.policy
	summary := cleanupSummary{before: -1, after: -1}
	needAfter := false
	started := time.Now()
	defer func() {
		if needAfter {
			summary.after = w.diagnosticBytes(ctx)
		}
		elapsed := time.Since(started)
		if s.observations != nil && ctx.Err() == nil {
			s.observations.checked(s.now(), elapsed, summary)
		}
		if summary.removed > 0 {
			w.events.cleaned(ctx, elapsed, summary)
		}
		w.events.checked(ctx, elapsed, summary.after, policy.RetentionMaxSize, summary.removed)
	}()
	report := func(op string, err error) error {
		w.report(ctx, op, err)
		return err
	}
	removal := func(bySize, unlinked bool, err error) error {
		if unlinked {
			summary.removed++
			if bySize {
				summary.bySize++
			}
		}
		// Even an incomplete removal can change the catalog or drop files
		// after the last size check. Refresh the final size on early exit.
		needAfter = summary.removed > 0
		return report("removal", err)
	}
	s.mu.Lock()
	pending := s.cat.Pending
	pressure := s.cat.Pressure
	pinned := pending != nil && s.pins[pending.ID] != 0
	s.mu.Unlock()
	if pending != nil {
		if pinned {
			return report("removal", errSegmentPinned)
		}
		if _, err := os.Lstat(s.segmentDir(pending.ID)); err == nil {
			summary.before = w.diagnosticBytes(ctx)
		}
		unlinked, err := w.finishPending(ctx)
		if err := removal(pressure != nil, unlinked, err); err != nil {
			return err
		}
	}
	if !policy.Enabled {
		return nil
	}
	if policy.Retention > 0 {
		cutoff := now.Add(-policy.Retention)
		for {
			part, ok := s.oldest()
			if !ok || !time.Unix(0, part.Max).Before(cutoff) {
				break
			}
			if summary.removed > 0 {
				if err := yieldMaintenance(ctx); err != nil {
					return err
				}
			} else {
				summary.before = w.diagnosticBytes(ctx)
			}
			unlinked, err := w.retire(ctx, part, nil)
			if err := removal(false, unlinked, err); err != nil {
				return err
			}
		}
	}
	limit := policy.RetentionMaxSize
	if limit == 0 {
		return nil
	}
	target := sizeTarget(limit)
	previous := int64(-1)
	// Resume the interrupted pass only under the original size policy.
	// Always measure again before deciding whether to retire more data.
	if pressure != nil && pressure.Limit == limit {
		previous = pressure.Before
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		// A policy scan supplies the final reading until the next unlink.
		// Do not retry a failed scan for diagnostics or report a stale size.
		needAfter = false
		summary.after = -1
		if err := s.verifyAllocationScope(ctx); err != nil {
			return report("measurement", err)
		}
		n, err := w.measure(ctx, s.dir)
		if err != nil {
			return report("measurement", err)
		}
		if n < 0 {
			return report("measurement", errOwnership)
		}
		report("measurement", nil)
		summary.after = n
		if previous < 0 && n < limit || n <= target {
			return report("capacity", nil)
		}
		part, ok := s.oldest()
		if !ok || previous >= 0 && n >= previous {
			return report("capacity", errNoProgress)
		}
		if summary.removed > 0 {
			if err := yieldMaintenance(ctx); err != nil {
				return err
			}
		} else {
			summary.before = n
		}
		unlinked, err := w.retire(ctx, part, &sizePressure{Limit: limit, Before: n})
		if err := removal(true, unlinked, err); err != nil {
			return err
		}
		previous = n
	}
}
