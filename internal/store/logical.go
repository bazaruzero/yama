package store

import (
	"encoding/binary"
	"maps"
	"sync"

	badger "github.com/dgraph-io/badger/v4"
)

// A checkpoint forms an inclusive boundary for each series in Badger key
// order. The catalog keeps its indexes stable across configuration changes.
// Only timestamps and totals are rewritten at a checkpoint.
type logicalUsage struct {
	gate sync.RWMutex // exclusive during checkpoint or snapshot installation
	mu   sync.Mutex   // merge concurrent writers, serialize catalog and correction commits

	totals      map[string]int64
	index       map[string]int
	prefixes    []string
	boundary    []uint64
	high        []uint64
	adjustments usageAdjustments

	snapshot *badger.Txn
	ready    bool
}

// TrackingLogicalUsage reports whether the store has usable recovery metadata.
func (s *BadgerStore) TrackingLogicalUsage() bool {
	s.logical.gate.RLock()
	defer s.logical.gate.RUnlock()
	return s.logical.totals != nil
}

// LogicalUsage returns only complete totals, detached from ongoing writes.
func (s *BadgerStore) LogicalUsage() map[string]int64 {
	u := &s.logical
	u.gate.Lock()
	defer u.gate.Unlock()
	if !u.ready {
		return nil
	}
	return maps.Clone(u.totals)
}

// A transaction writes records for a single owner. Keep its changes private
// until Badger confirms the commit, including on each conflict retry.
type writeTxn struct {
	*badger.Txn
	usage             *logicalUsage
	owner             string
	delta, correction int64
	points            []usagePoint
	additions         []string
	locked            bool
}

type usagePoint struct {
	prefix []byte
	stamp  uint64
	size   int64
	id     int
}

func (s *BadgerStore) update(owner string, stage func(*writeTxn) error) error {
	u := &s.logical
	u.gate.RLock()
	defer u.gate.RUnlock()
	tx := writeTxn{usage: u, owner: owner}
	err := s.db.Update(func(t *badger.Txn) error {
		tx.Txn = t
		if err := stage(&tx); err != nil {
			return err
		}
		if u.totals == nil || (len(tx.points) == 0 && tx.delta == 0) {
			return nil
		}
		u.mu.Lock()
		tx.locked = true
		if err := tx.prepare(); err != nil {
			return err
		}
		if tx.correction == 0 && len(tx.additions) == 0 {
			// Ordinary appends may commit concurrently, even to the same source.
			tx.locked = false
			u.mu.Unlock()
			return nil
		}
		// A changed catalog or aggregate adjustment must stay serialized
		// through commit. Other transactions never read this key from Badger.
		next := u.adjustments
		next.Series += len(tx.additions)
		next.Delta = maps.Clone(next.Delta)
		next.Delta[owner] += tx.correction
		return writeMetadata(t, adjustmentKey, next)
	})
	if tx.locked {
		defer u.mu.Unlock()
	}
	if err != nil || (len(tx.points) == 0 && tx.delta == 0) {
		return err
	}
	if !tx.locked {
		u.mu.Lock()
		defer u.mu.Unlock()
	}
	tx.apply()
	if tx.locked {
		u.adjustments.Series = len(u.prefixes)
		u.adjustments.Delta[owner] += tx.correction
	}
	return nil
}

// prepare registers newly observed series in the first transaction that
// needs them. Points in the replay range need no persistent size adjustment.
func (tx *writeTxn) prepare() error {
	u := tx.usage
	var added map[string]int
	for i := range tx.points {
		p := &tx.points[i]
		id, ok := u.index[string(p.prefix)]
		if !ok {
			id, ok = added[string(p.prefix)]
			if !ok {
				if added == nil {
					added = make(map[string]int)
				}
				id = len(u.prefixes) + len(tx.additions)
				prefix := string(p.prefix)
				added[prefix] = id
				tx.additions = append(tx.additions, prefix)
				if err := writeCatalogEntry(tx.Txn, id, p.prefix); err != nil {
					return err
				}
			}
		}
		p.id = id
		if id < len(u.boundary) && p.stamp <= u.boundary[id] {
			tx.correction += p.size
		}
	}
	return nil
}

func (tx *writeTxn) apply() {
	u := tx.usage
	for _, prefix := range tx.additions {
		u.index[prefix] = len(u.prefixes)
		u.prefixes = append(u.prefixes, prefix)
		u.high = append(u.high, 0)
	}
	for _, p := range tx.points {
		u.high[p.id] = max(u.high[p.id], p.stamp)
	}
	u.totals[tx.owner] += tx.delta
}

// insert is for new descriptors and name mappings. These have no time
// suffix to replay, so their contribution always belongs in the adjustment.
func (tx *writeTxn) insert(key, value []byte) error {
	if tx.usage.totals != nil {
		n := int64(len(key) + len(value))
		tx.delta += n
		tx.correction += n
	}
	return tx.Set(key, value)
}

func (tx *writeTxn) recordPoint(key []byte, n int64) {
	end := len(key) - 8
	tx.delta += n
	tx.points = append(tx.points, usagePoint{prefix: key[:end], stamp: binary.BigEndian.Uint64(key[end:]), size: n})
}

// insertPoint is for a snapshot whose absence was already verified.
func (tx *writeTxn) insertPoint(key, value []byte) error {
	if tx.usage.totals != nil {
		tx.recordPoint(key, int64(len(key)+len(value)))
	}
	return tx.Set(key, value)
}

// Badger's ValueSize estimates the header length for value-log entries.
// Reading the actual length keeps replacements, cleanup and replay consistent.
func logicalBytes(item *badger.Item) (int64, error) {
	n := item.KeySize()
	err := item.Value(func(v []byte) error { n += int64(len(v)); return nil })
	return n, err
}

func (tx *writeTxn) put(key, value []byte) error {
	if tx.usage.totals != nil {
		n := int64(len(key) + len(value))
		item, err := tx.Get(key)
		switch err {
		case nil:
			prior, err := logicalBytes(item)
			if err != nil {
				return err
			}
			n -= prior
		case badger.ErrKeyNotFound:
		default:
			return err
		}
		tx.recordPoint(key, n)
	}
	return tx.Set(key, value)
}

func (tx *writeTxn) remove(item *badger.Item) error {
	key := item.KeyCopy(nil)
	if tx.usage.totals != nil {
		n, err := logicalBytes(item)
		if err != nil {
			return err
		}
		tx.recordPoint(key, -n)
	}
	return tx.Delete(key)
}
