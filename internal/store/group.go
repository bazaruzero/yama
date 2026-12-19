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
	return s.updateWithRetry(ctx, func(txn *badger.Txn) error {
		for _, p := range group.Points {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := s.stagePoint(txn, p.Point, p.ChangesOnly); err != nil {
				return err
			}
		}
		for _, f := range group.Snapshots {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := s.stageSnapshot(txn, f.Family, f.Snapshot, f.ChangesOnly); err != nil {
				return err
			}
		}
		return nil
	})
}

// Retry every lookup and write together, checking cancellation before commit.
func (s *ScopedStore) updateWithRetry(ctx context.Context, stage func(*badger.Txn) error) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := s.store.db.Update(func(txn *badger.Txn) error {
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
