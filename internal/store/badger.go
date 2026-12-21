package store

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	badger "github.com/dgraph-io/badger/v4"
)

// BadgerStore owns the embedded BadgerDB database and exposes legacy point operations.
//
// Legacy keys are <metric-name> 0x00 <8-byte big-endian Unix-nano timestamp>.
// Both legacy and scoped numeric points store a type byte ('c' counter, 'g' gauge)
// followed by an 8-byte big-endian float64.
type BadgerStore struct {
	db             *badger.DB
	registrationMu sync.Mutex
	logical        logicalUsage
	segments       *Segments
}

var _ Store = (*BadgerStore)(nil)

// OpenBadger opens (creating if needed) a BadgerDB store in dir.
func OpenBadger(dir string) (*BadgerStore, error) {
	db, err := badger.Open(badger.DefaultOptions(dir).WithLogger(nil))
	if err != nil {
		return nil, fmt.Errorf("open storage at %q: %w", dir, err)
	}
	return &BadgerStore{db: db}, nil
}

// OpenBadgerInMemory returns a BadgerDB store that keeps data in memory only.
// Intended for tests.
func OpenBadgerInMemory() (*BadgerStore, error) {
	db, err := badger.Open(badger.DefaultOptions("").WithInMemory(true).WithLogger(nil))
	if err != nil {
		return nil, fmt.Errorf("open in-memory storage: %w", err)
	}
	return &BadgerStore{db: db}, nil
}

func keyPrefix(name string) []byte {
	return []byte(name + "\x00")
}

func pointKey(prefix []byte, ts time.Time, signMask uint64) []byte {
	// Force a fresh allocation so the prefix can be reused for both range keys.
	return binary.BigEndian.AppendUint64(prefix[:len(prefix):len(prefix)], uint64(ts.UnixNano())^signMask)
}

// Write persists a legacy data point.
func (s *BadgerStore) Write(p Point) error {
	val, err := encodePointValue(p)
	if err != nil {
		return err
	}
	key := pointKey(keyPrefix(p.Name), p.Timestamp, 0)
	return s.update(selfmon.UnassignedStorage, func(txn *writeTxn) error {
		return txn.put(key, val)
	})
}

func encodePointValue(p Point) ([]byte, error) {
	val := make([]byte, 0, 9)
	switch p.Type {
	case "counter":
		val = append(val, 'c')
	case "gauge":
		val = append(val, 'g')
	default:
		return nil, fmt.Errorf("unknown metric type %q", p.Type)
	}
	return binary.BigEndian.AppendUint64(val, math.Float64bits(p.Value)), nil
}

// Query returns legacy points for name within [from, to] inclusive,
// ordered by timestamp ascending.
func (s *BadgerStore) Query(name string, from, to time.Time) ([]Point, error) {
	var points []Point
	err := s.db.View(func(txn *badger.Txn) error {
		var err error
		points, err = queryPoints(txn, name, keyPrefix(name), from, to, 0)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("query metric %q: %w", name, err)
	}
	return points, nil
}

func queryPoints(txn *badger.Txn, name string, prefix []byte, from, to time.Time, signMask uint64) ([]Point, error) {
	points := []Point{}
	start := pointKey(prefix, from, signMask)
	end := pointKey(prefix, to, signMask)

	opts := badger.DefaultIteratorOptions
	opts.Prefix = prefix
	it := txn.NewIterator(opts)
	defer it.Close()
	for it.Seek(start); it.ValidForPrefix(prefix); it.Next() {
		item := it.Item()
		if bytes.Compare(item.Key(), end) > 0 {
			break // past the inclusive end of the window
		}
		p := Point{Name: name}
		key := item.KeyCopy(nil)
		if len(key) != len(prefix)+8 {
			continue // defensive: skip malformed keys
		}
		tsNano := binary.BigEndian.Uint64(key[len(prefix):]) ^ signMask
		err := item.Value(func(v []byte) error {
			return decodePointValue(key, v, &p)
		})
		if err != nil {
			return nil, err
		}
		p.Timestamp = time.Unix(0, int64(tsNano)).UTC()
		points = append(points, p)
	}
	return points, nil
}

// Close cleanly closes the underlying database, flushing pending writes.
func (s *BadgerStore) Close() error {
	s.registrationMu.Lock()
	defer s.registrationMu.Unlock()
	// Startup can fail after preparing recovery but before starting its worker.
	if s.logical.snapshot != nil {
		s.logical.snapshot.Discard()
		s.logical.snapshot = nil
	}
	return s.db.Close()
}

func decodePointValue(key, v []byte, p *Point) error {
	if len(v) != 9 {
		return fmt.Errorf("corrupt value for key %q: %d bytes", key, len(v))
	}
	switch v[0] {
	case 'c':
		p.Type = "counter"
	case 'g':
		p.Type = "gauge"
	default:
		return fmt.Errorf("corrupt type tag for key %q: %q", key, v[0])
	}
	p.Value = math.Float64frombits(binary.BigEndian.Uint64(v[1:]))
	return nil
}
