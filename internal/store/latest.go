package store

import (
	"encoding/binary"
	"errors"
	"math"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

// Latest returns the newest persisted numeric or text reading for this source.
func (s *ScopedStore) Latest(name string) (Point, bool, error) {
	return s.LatestAt(name, maxPointTime)
}

// LatestAt returns the last stored numeric or text reading through to, inclusive.
func (s *ScopedStore) LatestAt(name string, to time.Time) (Point, bool, error) {
	if to.Before(minPointTime) {
		return Point{}, false, nil
	}
	if to.After(maxPointTime) {
		to = maxPointTime
	}
	prefix := s.metricPrefix(name)
	var point Point
	var found bool
	err := s.store.db.View(func(txn *badger.Txn) error {
		err := verifyMetricName(txn, scopedRecordKey(prefix, metricNameKind), name)
		missing := errors.Is(err, badger.ErrKeyNotFound)
		if err != nil && !missing {
			return err
		}
		point, found, err = latestPoint(txn, prefix, name, missing, to)
		return err
	})
	if err != nil {
		return Point{}, false, err
	}
	return point, found, nil
}

func latestPoint(txn *badger.Txn, prefix []byte, name string, missingName bool, to time.Time) (Point, bool, error) {
	return latestPointWithin(txn, prefix, name, missingName, to, math.MaxInt)
}

func latestPointWithin(txn *badger.Txn, prefix []byte, name string, missingName bool, to time.Time, textLimit int) (Point, bool, error) {
	p := Point{Name: name}
	var key []byte
	var version uint64
	for _, kind := range []byte{pointKind, textKind} {
		candidate, ts, candidateVersion, err := latestKey(txn, append(prefix, kind), to)
		if err != nil {
			return Point{}, false, err
		}
		// Only break timestamp ties across record kinds by Badger commit order.
		if candidate != nil && (key == nil || ts.After(p.Timestamp) || (ts.Equal(p.Timestamp) && candidateVersion > version)) {
			version = candidateVersion
			key = candidate
			p.Timestamp = ts
		}
	}
	if key == nil {
		return Point{}, false, nil
	}
	if missingName {
		return Point{}, false, errors.New("point records have no registered metric name")
	}
	item, err := txn.Get(key)
	if err != nil {
		return Point{}, false, err
	}
	err = readScalar(item, key[len(prefix)] == textKind, &p, textLimit)
	return p, err == nil, err
}

func readScalar(item *badger.Item, text bool, p *Point, textLimit int) error {
	return item.Value(func(v []byte) error {
		if !text {
			return decodePointValue(item.Key(), v, p)
		}
		if len(v) > textLimit {
			return dynamic.ErrRangeLimit
		}
		return decodeTextValue(v, p)
	})
}

func decodeTextValue(v []byte, p *Point) error {
	if !utf8.Valid(v) {
		return errors.New("corrupt text point")
	}
	p.Type = "text"
	p.Text = string(v)
	return nil
}

// Seek through the inclusive cutoff without fetching older values.
func seekScalar(txn *badger.Txn, prefix []byte, to time.Time) *badger.Iterator {
	opts := badger.DefaultIteratorOptions
	opts.Prefix = prefix
	opts.Reverse = true
	opts.PrefetchValues = false
	it := txn.NewIterator(opts)
	it.Seek(pointKey(prefix, to, signedTimeMask))
	return it
}

func latestKey(txn *badger.Txn, prefix []byte, to time.Time) ([]byte, time.Time, uint64, error) {
	it := seekScalar(txn, prefix, to)
	defer it.Close()
	if !it.ValidForPrefix(prefix) {
		return nil, time.Time{}, 0, nil
	}
	key := it.Item().KeyCopy(nil)
	ts, err := scalarTime(key, len(prefix))
	return key, ts, it.Item().Version(), err
}

func scalarTime(key []byte, prefixLen int) (time.Time, error) {
	if len(key) != prefixLen+8 {
		return time.Time{}, errors.New("corrupt timestamp key")
	}
	nanos := binary.BigEndian.Uint64(key[prefixLen:]) ^ signedTimeMask
	return time.Unix(0, int64(nanos)).UTC(), nil
}
