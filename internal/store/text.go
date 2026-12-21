package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	badger "github.com/dgraph-io/badger/v4"
)

// VisitText visits stored strings in timestamp order within [from, to].
// Discard earlier visits on error.
func (s *ScopedStore) VisitText(ctx context.Context, name string, from, to time.Time, visit func(Point) error) error {
	return s.visitScalars(ctx, name, textKind, from, to, visit)
}

func (s *ScopedStore) visitScalars(ctx context.Context, name string, kind byte, from, to time.Time, visit func(Point) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	from, to, ok := pointRange(from, to)
	if !ok {
		return nil
	}
	prefix := s.metricPrefix(name)
	nameKey := scopedRecordKey(prefix, metricNameKind)
	records := append(prefix, kind)
	err := s.store.db.View(func(txn *badger.Txn) error {
		err := verifyMetricName(txn, nameKey, name)
		missing := errors.Is(err, badger.ErrKeyNotFound)
		if err != nil && !missing {
			return err
		}
		start := pointKey(records, from, signedTimeMask)
		end := pointKey(records, to, signedTimeMask)
		opts := badger.DefaultIteratorOptions
		opts.Prefix = records
		opts.PrefetchValues = false
		it := txn.NewIterator(opts)
		defer it.Close()
		for it.Seek(start); it.ValidForPrefix(records); it.Next() {
			if err := ctx.Err(); err != nil {
				return err
			}
			item := it.Item()
			key := item.Key()
			if bytes.Compare(key, end) > 0 {
				break
			}
			if missing {
				return errors.New("point records have no registered metric name")
			}
			ts, err := scalarTime(key, len(records))
			if err != nil {
				return err
			}
			p := Point{Name: name, Timestamp: ts}
			if err := readScalar(item, kind == textKind, &p, math.MaxInt); err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := visit(p); err != nil {
				return err
			}
		}
		return ctx.Err()
	})
	if err != nil {
		return fmt.Errorf("visit readings for metric %q: %w", name, err)
	}
	return nil
}
