package store

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	badger "github.com/dgraph-io/badger/v4"
)

// VisitText visits stored strings in timestamp order within [from, to].
// Discard earlier visits on error.
func (s *ScopedStore) VisitText(ctx context.Context, name string, from, to time.Time, visit func(Point) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	from, to, ok := pointRange(from, to)
	if !ok {
		return nil
	}
	prefix := s.metricPrefix(name)
	nameKey := scopedRecordKey(prefix, metricNameKind)
	records := append(prefix, textKind)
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
			if len(key) != len(records)+8 {
				return errors.New("corrupt timestamp key")
			}
			nanos := binary.BigEndian.Uint64(key[len(records):]) ^ signedTimeMask
			p := Point{Name: name, Timestamp: time.Unix(0, int64(nanos)).UTC()}
			if err := item.Value(func(v []byte) error { return decodeTextValue(v, &p) }); err != nil {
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
		return fmt.Errorf("visit text for metric %q: %w", name, err)
	}
	return nil
}
