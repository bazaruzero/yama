package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

const (
	scopedNamespace = "\x00yama-store-v1\x00"
	descriptorKind  = 1
	pointKind       = 2
	metricNameKind  = 3
	textKind        = 6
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
	err := s.update(d.ID, func(txn *writeTxn) error {
		item, err := txn.Get(key)
		if errors.Is(err, badger.ErrKeyNotFound) {
			value, err := json.Marshal(d)
			if err != nil {
				return err
			}
			return txn.insert(key, value)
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
	_, err := s.WritePointCount(p, false)
	return err
}

// WriteIfChanged persists a first reading or a transition in type or value.
func (s *ScopedStore) WriteIfChanged(p Point) error {
	_, err := s.WritePointCount(p, true)
	return err
}

// WritePointCount reports whether this transaction committed a reading.
func (s *ScopedStore) WritePointCount(p Point, changesOnly bool) (int, error) {
	var count int
	write := func(txn *writeTxn) error {
		count = 0
		return s.stagePoint(txn, p, changesOnly, &count)
	}
	err := s.store.update(s.source.ID, write)
	if errors.Is(err, badger.ErrConflict) {
		// A concurrent first write can register the mapping before this commit.
		// Verify that mapping in a fresh transaction and write the point again.
		err = s.store.update(s.source.ID, write)
	}
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *ScopedStore) stagePoint(txn *writeTxn, p Point, changesOnly bool, count *int) error {
	if p.Timestamp.Before(minPointTime) || p.Timestamp.After(maxPointTime) {
		return fmt.Errorf("point timestamp %s is outside the Unix-nanosecond range", p.Timestamp)
	}
	kind := byte(pointKind)
	var value []byte
	if p.Type == "text" {
		if !utf8.ValidString(p.Text) {
			return errors.New("invalid UTF-8 text point")
		}
		kind = textKind
		value = []byte(p.Text)
	} else {
		var err error
		value, err = encodePointValue(p)
		if err != nil {
			return err
		}
	}
	prefix := s.metricPrefix(p.Name)
	nameKey := scopedRecordKey(prefix, metricNameKind)
	key := pointKey(append(prefix, kind), p.Timestamp, signedTimeMask)
	err := verifyMetricName(txn.Txn, nameKey, p.Name)
	missing := errors.Is(err, badger.ErrKeyNotFound)
	if err != nil && !missing {
		return err
	}
	if changesOnly {
		last, found, err := txn.lastPoint(prefix, p.Name, missing)
		if err != nil {
			return err
		}
		if found && sameReading(last, p) {
			return nil
		}
	}
	if missing {
		if err := txn.insert(nameKey, []byte(p.Name)); err != nil {
			return err
		}
	}
	(*count)++
	return txn.put(key, value)
}

func sameReading(a, b Point) bool {
	if a.Type != b.Type {
		return false
	}
	if a.Type == "text" {
		return a.Text == b.Text
	}
	return a.Value == b.Value || (math.IsNaN(a.Value) && math.IsNaN(b.Value))
}

func pointRange(from, to time.Time) (time.Time, time.Time, bool) {
	if from.Before(minPointTime) {
		from = minPointTime
	}
	if to.After(maxPointTime) {
		to = maxPointTime
	}
	return from, to, !from.After(to)
}

// LatestContext reads current state or the state through an inclusive cutoff.
func (s *ScopedStore) LatestContext(ctx context.Context, name string, cutoff *time.Time) (Point, bool, error) {
	if err := ctx.Err(); err != nil {
		return Point{}, false, err
	}
	if cutoff == nil {
		return s.Latest(name)
	}
	return s.LatestAt(name, *cutoff)
}

// VisitPoints visits numeric points in timestamp order within [from, to].
// Discard earlier visits on error.
func (s *ScopedStore) VisitPoints(ctx context.Context, name string, from, to time.Time, visit func(Point) error) error {
	return s.visitScalars(ctx, name, pointKind, from, to, visit)
}

// Query retrieves this source's numeric points within the inclusive time range.
func (s *ScopedStore) Query(name string, from, to time.Time) ([]Point, error) {
	points := []Point{}
	err := s.VisitPoints(context.Background(), name, from, to, func(p Point) error {
		points = append(points, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return points, nil
}

// Close satisfies Store. The owning BadgerStore manages the database lifetime.
func (s *ScopedStore) Close() error {
	return nil
}
