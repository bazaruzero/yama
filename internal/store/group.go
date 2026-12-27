package store

import (
	"context"
	"errors"

	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

// Group holds the observations from one query, before change filtering.
type Group struct {
	Points    []GroupPoint
	Snapshots []GroupSnapshot
}

// GroupPoint is a scalar or multi child with its output's change policy.
type GroupPoint struct {
	Point       Point
	ChangesOnly bool
}

// GroupSnapshot applies one change policy to a complete family.
type GroupSnapshot struct {
	Family      string
	Snapshot    dynamic.Snapshot
	ChangesOnly bool
}

// WriteGroup publishes all retained observations in one source transaction.
func (s *ScopedStore) WriteGroup(ctx context.Context, group Group) error {
	_, err := s.WriteGroupCount(ctx, group)
	return err
}

// WriteGroupCount returns the number of individual values committed after filtering.
func (s *ScopedStore) WriteGroupCount(ctx context.Context, group Group) (int, error) {
	var count int
	err := s.updateWithRetry(ctx, func(txn *writeTxn) error {
		count = 0
		for _, p := range group.Points {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := s.stagePoint(txn, p.Point, p.ChangesOnly, &count); err != nil {
				return err
			}
		}
		for _, f := range group.Snapshots {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := s.stageSnapshot(txn, f.Family, f.Snapshot, f.ChangesOnly, &count); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

// Retry every lookup and write together, checking cancellation before commit.
func (s *ScopedStore) updateWithRetry(ctx context.Context, stage func(*writeTxn) error) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := s.store.update(s.source.ID, func(txn *writeTxn) error {
			txn.ctx = ctx
			if err := stage(txn); err != nil {
				return err
			}
			return ctx.Err()
		})
		if !errors.Is(err, badger.ErrConflict) {
			return err
		}
	}
}
