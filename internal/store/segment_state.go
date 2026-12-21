package store

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	badger "github.com/dgraph-io/badger/v4"
)

// Numeric and text readings compete for the same last-known scalar.
// A dynamic family with the same name is independent.
func (r savedReading) identity() string {
	prefix := r.Prefix
	if prefix[len(prefix)-1] == dynamicSnapshotKind {
		return string(prefix)
	}
	return string(prefix[:len(prefix)-1])
}

func (r savedReading) newerThan(old savedReading) bool {
	if r.At != old.At {
		return r.At > old.At
	}
	if r.Generation != old.Generation {
		return r.Generation > old.Generation
	}
	return r.Version > old.Version
}

// Only the single maintenance worker retires files. It can prepare state
// without holding the writer mutex. A live view keeps its previous slice.
func (s *Segments) predecessors(ctx context.Context, id uint64, prior []savedReading) ([]savedReading, error) {
	h, err := s.pool.borrow(ctx, id, func() (*badger.DB, error) { return s.openHistorical(id) })
	if err != nil {
		return nil, err
	}
	defer s.pool.release(h)
	state := slices.Clone(prior)
	index := make(map[string]int, len(state))
	for i, r := range state {
		index[r.identity()] = i
	}
	err = h.db.View(func(tx *badger.Txn) error {
		count := 0
		return visitSeries(tx, func(prefix []byte, _ time.Time) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			count++
			if count%64 == 0 {
				runtime.Gosched()
			}
			owner := seriesOwner(string(prefix))
			if owner == selfmon.SelfStorage || owner == selfmon.OSStorage && prefix[len(prefix)-1] == osFrameKind {
				return nil
			}
			key, stamp, version, err := latestKey(tx, prefix, maxPointTime)
			if err != nil {
				return err
			}
			if key == nil {
				return errors.New("missing registered series")
			}
			r := savedReading{Prefix: slices.Clone(prefix), At: stamp.UnixNano(), Generation: id, Version: version}
			identity := r.identity()
			i, found := index[identity]
			if found && !r.newerThan(state[i]) {
				return nil
			}
			if owner == selfmon.OSStorage {
				r.Name = osSeriesName(string(prefix))
			} else {
				nameKind := byte(metricNameKind)
				if prefix[len(prefix)-1] == dynamicSnapshotKind {
					nameKind = dynamicFamilyNameKind
				}
				item, err := tx.Get(scopedRecordKey(prefix[:len(prefix)-1], nameKind))
				if err != nil {
					return err
				}
				if err := item.Value(func(data []byte) error { r.Name = string(data); return nil }); err != nil {
					return err
				}
			}
			item, err := tx.Get(key)
			if err != nil {
				return err
			}
			r.Value, err = item.ValueCopy(nil)
			if err != nil {
				return err
			}
			if found {
				state[i] = r
			} else {
				index[identity] = len(state)
				state = append(state, r)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return state, ctx.Err()
}
