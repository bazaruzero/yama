package store

import (
	"bytes"
	"context"
	"errors"
	"math"
	"slices"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func (s *SegmentSource) Write(p Point) error {
	_, err := s.WritePointCount(p, false)
	return err
}

func (s *SegmentSource) WriteIfChanged(p Point) error {
	_, err := s.WritePointCount(p, true)
	return err
}

func (s *SegmentSource) WritePointCount(p Point, changesOnly bool) (int, error) {
	return s.WriteGroupCount(context.Background(), Group{Points: []GroupPoint{{p, changesOnly}}})
}

func (s *SegmentSource) WriteSnapshot(ctx context.Context, family string, snapshot dynamic.Snapshot) error {
	_, err := s.WriteSnapshotCount(ctx, family, snapshot, false)
	return err
}

func (s *SegmentSource) WriteSnapshotIfChanged(ctx context.Context, family string, snapshot dynamic.Snapshot) error {
	_, err := s.WriteSnapshotCount(ctx, family, snapshot, true)
	return err
}

func (s *SegmentSource) WriteSnapshotCount(ctx context.Context, family string, snapshot dynamic.Snapshot, changesOnly bool) (int, error) {
	return s.WriteGroupCount(ctx, Group{Snapshots: []GroupSnapshot{{family, snapshot, changesOnly}}})
}

func (s *SegmentSource) WriteGroup(ctx context.Context, group Group) error {
	_, err := s.WriteGroupCount(ctx, group)
	return err
}

func (s *SegmentSource) WriteGroupCount(ctx context.Context, group Group) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	db := s.store
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := db.admit(); err != nil {
		return 0, err
	}
	current := ScopedStore{store: db.active, source: s.source}
	return current.WriteGroupCount(ctx, group)
}

func (tx *writeTxn) lastPoint(prefix []byte, name string, missing bool) (Point, bool, error) {
	if tx.segments == nil {
		return latestPoint(tx.Txn, prefix, name, missing, maxPointTime)
	}
	v := tx.segments.viewLocked(tx.Txn)
	kinds := [][]byte{append(slices.Clone(prefix), pointKind), append(prefix, textKind)}
	return v.latest(tx.ctx, name, kinds, maxPointTime, math.MaxInt)
}

// Check for an exact retry before change filtering. Even the family
// mapping must stay untouched on replay or a suppressed first write.
func (tx *writeTxn) skipSnapshot(name string, prefix []byte, snapshot dynamic.Snapshot, data []byte, changesOnly bool) (bool, error) {
	view := tx.segments.viewLocked(tx.Txn)
	prefixes := [][]byte{prefix}
	at := snapshot.Timestamp
	prior, found, err := view.lookup(tx.ctx, name, prefixes, at, at)
	if err != nil {
		return false, err
	}
	if found {
		if !bytes.Equal(prior.data, data) {
			return false, errors.New("snapshot contents conflict with the stored snapshot")
		}
		return true, nil
	}
	if !changesOnly {
		return false, nil
	}
	last, ok, err := view.lookup(tx.ctx, name, prefixes, minPointTime, maxPointTime)
	if err != nil || !ok {
		return false, err
	}
	var previous dynamic.Snapshot
	if err := decodeSnapshot(last.data, &previous); err != nil {
		return false, err
	}
	return previous.ValueType == snapshot.ValueType && slices.Equal(previous.Observations, snapshot.Observations), nil
}
