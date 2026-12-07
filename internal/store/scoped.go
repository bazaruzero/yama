package store

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

const (
	scopedNamespace = "\x00yama-store-v1\x00"
	descriptorKind  = 1
	pointKind       = 2
	metricNameKind  = 3
	signedTimeMask  = uint64(1) << 63 // flip the sign bit for chronological key order
)

var (
	minPointTime = time.Unix(0, math.MinInt64)
	maxPointTime = time.Unix(0, math.MaxInt64)
)

// ScopedStore is a view of the metric history for one registered source.
type ScopedStore struct {
	store  *BadgerStore
	source source.Descriptor
}

var _ Store = (*ScopedStore)(nil)

// ForSource verifies or durably registers d before returning its scoped view.
func (s *BadgerStore) ForSource(d source.Descriptor) (*ScopedStore, error) {
	if err := d.Validate(); err != nil {
		return nil, fmt.Errorf("source registration: %w", err)
	}
	s.registrationMu.Lock()
	defer s.registrationMu.Unlock()
	key := descriptorKey(d.ID)
	err := s.db.Update(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if errors.Is(err, badger.ErrKeyNotFound) {
			value, err := json.Marshal(d)
			if err != nil {
				return err
			}
			return txn.Set(key, value)
		}
		if err != nil {
			return err
		}
		return item.Value(func(value []byte) error {
			var persisted source.Descriptor
			if err := json.Unmarshal(value, &persisted); err != nil {
				return fmt.Errorf("decode descriptor: %w", err)
			}
			if persisted != d {
				return fmt.Errorf("stored descriptor differs from configured source")
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("source registration for %s: %w", d.ID, err)
	}
	if err := s.db.Sync(); err != nil {
		return nil, fmt.Errorf("source registration for %s: sync descriptor: %w", d.ID, err)
	}
	return &ScopedStore{store: s, source: d}, nil
}

func descriptorKey(id string) []byte {
	return scopedRecordKey([]byte(scopedNamespace+id), descriptorKind)
}

// Every scoped key has a nonzero kind marker followed by exactly eight
// bytes. Legacy keys always have a NUL byte at that position.
func scopedRecordKey(prefix []byte, kind byte) []byte {
	return append(prefix[:len(prefix):len(prefix)], kind, 0, 0, 0, 0, 0, 0, 0, 0)
}

func (s *ScopedStore) metricPrefix(name string) []byte {
	digest := sha256.Sum256([]byte(name))
	return append([]byte(scopedNamespace+s.source.ID), digest[:]...)
}

func verifyMetricName(txn *badger.Txn, key []byte, name string) error {
	item, err := txn.Get(key)
	if err != nil {
		return err
	}
	return item.Value(func(value []byte) error {
		if string(value) != name {
			return errors.New("metric name conflicts with registered digest")
		}
		return nil
	})
}

// Source returns the registered descriptor of this view.
func (s *ScopedStore) Source() source.Descriptor {
	return s.source
}

// Write persists the point in this source's history.
func (s *ScopedStore) Write(p Point) error {
	if p.Timestamp.Before(minPointTime) || p.Timestamp.After(maxPointTime) {
		return fmt.Errorf("point timestamp %s is outside the Unix-nanosecond range", p.Timestamp)
	}
	value, err := encodePointValue(p)
	if err != nil {
		return err
	}
	prefix := s.metricPrefix(p.Name)
	nameKey := scopedRecordKey(prefix, metricNameKind)
	key := pointKey(append(prefix, pointKind), p.Timestamp, signedTimeMask)
	write := func(txn *badger.Txn) error {
		err := verifyMetricName(txn, nameKey, p.Name)
		if errors.Is(err, badger.ErrKeyNotFound) {
			err = txn.Set(nameKey, []byte(p.Name))
		}
		if err != nil {
			return err
		}
		return txn.Set(key, value)
	}
	err = s.store.db.Update(write)
	if errors.Is(err, badger.ErrConflict) {
		// A concurrent first write can register the mapping before this commit.
		// Verify that mapping in a fresh transaction and write the point again.
		err = s.store.db.Update(write)
	}
	return err
}

// Query retrieves this source's points within the inclusive time range.
func (s *ScopedStore) Query(name string, from, to time.Time) ([]Point, error) {
	if from.After(to) || from.After(maxPointTime) || to.Before(minPointTime) {
		return []Point{}, nil
	}
	if from.Before(minPointTime) {
		from = minPointTime
	}
	if to.After(maxPointTime) {
		to = maxPointTime
	}
	prefix := s.metricPrefix(name)
	nameKey := scopedRecordKey(prefix, metricNameKind)
	points := []Point{}
	err := s.store.db.View(func(txn *badger.Txn) error {
		err := verifyMetricName(txn, nameKey, name)
		if errors.Is(err, badger.ErrKeyNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		points, err = queryPoints(txn, name, append(prefix, pointKind), from, to, signedTimeMask)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("query metric %q: %w", name, err)
	}
	return points, nil
}

// Close satisfies Store. The owning BadgerStore manages the database lifetime.
func (s *ScopedStore) Close() error {
	return nil
}
