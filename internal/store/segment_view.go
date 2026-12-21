package store

import (
	"context"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

// A view pins files, not historical DB handles. The active transaction
// and immutable catalog slices have the same lifetime as the request.
type segmentView struct {
	store   *Segments
	parts   []segmentInfo
	active  uint64
	txn     *badger.Txn
	floor   time.Time
	sources map[string]source.Descriptor
	state   []savedReading
}

// Endpoint queries need earlier readings even below the visible floor.
// A raw range only needs the intersection with retained history.
func (s *Segments) snapshotFor(ctx context.Context, prefixes [][]byte, from, to time.Time, predecessors bool) (*segmentView, error) {
	fingerprints := make([]uint64, len(prefixes))
	for i, prefix := range prefixes {
		fingerprints[i] = seriesFingerprint(prefix)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if s.closed {
			return nil, os.ErrClosed
		}
		v := s.viewLocked(nil)
		v.floor = s.retentionFloor(s.now())
		start := from
		if !predecessors {
			start = v.visibleFrom(from)
		}
		v.parts = slices.DeleteFunc(v.parts, func(part segmentInfo) bool {
			if start.After(to) || time.Unix(0, part.Min).After(to) || time.Unix(0, part.Max).Before(start) {
				return true
			}
			if len(prefixes) == 0 {
				return false
			}
			if part.ID == v.active {
				return !slices.ContainsFunc(prefixes, func(prefix []byte) bool { return s.series[string(prefix)] })
			}
			return !slices.ContainsFunc(fingerprints, part.mayContain)
		})
		if n := len(v.parts); n > 0 && v.parts[n-1].ID == v.active {
			if ready := s.rotationDone; ready != nil {
				// Wait without pins or the writer lock. Rebuild the entire
				// view on wake, since the catalog may have changed.
				s.mu.Unlock()
				select {
				case <-ctx.Done():
				case <-ready:
				}
				s.mu.Lock()
				continue
			}
			v.txn = s.active.db.NewTransaction(false)
			v.parts[n-1].Sources = slices.Clone(s.activeInfo.Sources)
		}
		v.sources = maps.Clone(s.cat.Sources)
		for _, part := range v.parts {
			s.pins[part.ID]++
		}
		return v, nil
	}
}

// Caller holds the catalog lock. Permanent retirement is inclusive,
// whereas a reading exactly at the age cutoff remains visible.
func (s *Segments) retentionFloor(now time.Time) time.Time {
	floor := minPointTime
	if through := s.cat.Through; through != nil {
		floor = time.Unix(0, *through).UTC().Add(1)
	}
	if s.policy.Enabled && s.policy.Retention > 0 {
		if cutoff := now.UTC().Add(-s.policy.Retention); cutoff.After(floor) {
			floor = cutoff
		}
	}
	return floor
}

// A writer already holds the handoff lock and owns its transaction.
// Only readers escaping that lock need file references.
func (s *Segments) viewLocked(tx *badger.Txn) *segmentView {
	parts := make([]segmentInfo, len(s.cat.Closed)+1)
	copy(parts, s.cat.Closed)
	parts[len(parts)-1] = s.activeInfo
	return &segmentView{
		store: s, active: s.cat.Active, txn: tx, parts: parts,
		state: s.cat.State, floor: minPointTime,
	}
}

func (v *segmentView) visibleFrom(from time.Time) time.Time {
	if v.floor.After(from) {
		return v.floor
	}
	return from
}

func (v *segmentView) close() {
	if v.txn != nil {
		v.txn.Discard()
	}
	if len(v.parts) == 0 {
		return
	}
	s := v.store
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, part := range v.parts {
		s.pins[part.ID]--
		if s.pins[part.ID] == 0 {
			delete(s.pins, part.ID)
		}
	}
	close(s.released)
	s.released = make(chan struct{})
}

func (v *segmentView) withTxn(ctx context.Context, id uint64, fn func(*badger.Txn) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if id == v.active {
		return fn(v.txn)
	}
	s := v.store
	h, err := s.pool.borrow(ctx, id, func() (*badger.DB, error) { return s.openHistorical(id) })
	if err != nil {
		return err
	}
	defer s.pool.release(h)
	return h.db.View(fn)
}
