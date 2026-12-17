package store

import (
	"encoding/binary"
	"errors"
	"time"
	"unicode/utf8"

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
	err = item.Value(func(v []byte) error {
		if key[len(prefix)] == pointKind {
			return decodePointValue(key, v, &p)
		}
		return decodeTextValue(v, &p)
	})
	return p, err == nil, err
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
func latestKey(txn *badger.Txn, prefix []byte, to time.Time) ([]byte, time.Time, uint64, error) {
	opts := badger.DefaultIteratorOptions
	opts.Prefix = prefix
	opts.Reverse = true
	opts.PrefetchValues = false
	it := txn.NewIterator(opts)
	defer it.Close()
	it.Seek(pointKey(prefix, to, signedTimeMask))
	if !it.ValidForPrefix(prefix) {
		return nil, time.Time{}, 0, nil
	}
	key := it.Item().KeyCopy(nil)
	if len(key) != len(prefix)+8 {
		return nil, time.Time{}, 0, errors.New("corrupt timestamp key")
	}
	nanos := binary.BigEndian.Uint64(key[len(prefix):]) ^ signedTimeMask
	return key, time.Unix(0, int64(nanos)).UTC(), it.Item().Version(), nil
}
