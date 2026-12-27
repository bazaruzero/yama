package store

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"maps"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

// Every recovery key has a nonzero kind before the eight-byte suffix,
// separating it from legacy metric names. This metadata has no retention.
const (
	usageMetadata        = "\x00yama-usage-v2"
	logicalCheckpointKey = usageMetadata + "\x01\x00\x00\x00\x00\x00\x00\x00\x00"
	adjustmentKey        = usageMetadata + "\x02\x00\x00\x00\x00\x00\x00\x00\x00"
	catalogPrefix        = usageMetadata + "\x03"
)

var errUsageMetadata = errors.New("missing or invalid logical storage metadata")

type usageCheckpoint struct {
	At       int64            `json:"at"`
	Revision uint64           `json:"revision"`
	Totals   map[string]int64 `json:"totals"`
	// Fixed width suffixes in catalog order, independent of metric names.
	Ends []byte `json:"ends"`
}

type usageAdjustments struct {
	Revision uint64           `json:"revision"`
	Series   int              `json:"series"`
	Delta    map[string]int64 `json:"delta"`
}

func validOwner(id string) bool {
	return id == selfmon.SelfStorage || id == selfmon.OSStorage || id == selfmon.UnassignedStorage || source.ValidID(id)
}

func sealed(key, data []byte) []byte {
	sum := crc32.Update(crc32.ChecksumIEEE(key), crc32.IEEETable, data)
	return append(binary.BigEndian.AppendUint32(nil, sum), data...)
}

func readSealed(item *badger.Item, decode func([]byte) error) error {
	return item.Value(func(v []byte) error {
		if len(v) < 4 || binary.BigEndian.Uint32(v) != crc32.Update(crc32.ChecksumIEEE(item.Key()), crc32.IEEETable, v[4:]) {
			return errUsageMetadata
		}
		return decode(v[4:])
	})
}

func writeMetadata(tx *badger.Txn, key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return tx.Set([]byte(key), sealed([]byte(key), data))
}

func readMetadata(tx *badger.Txn, key string, value any) (uint64, error) {
	item, err := tx.Get([]byte(key))
	if err != nil {
		return 0, err
	}
	return item.Version(), readSealed(item, func(data []byte) error { return json.Unmarshal(data, value) })
}

func writeCatalogEntry(tx *badger.Txn, id int, prefix []byte) error {
	key := binary.BigEndian.AppendUint64([]byte(catalogPrefix), uint64(id))
	return tx.Set(key, sealed(key, prefix))
}

// RestoreLogicalUsage runs before registration. A nonempty store without
// compatible metadata stays usable for collection, with no inferred totals.
func (s *BadgerStore) RestoreLogicalUsage() error {
	u := &s.logical
	u.gate.Lock()
	defer u.gate.Unlock()
	tx := s.db.NewTransaction(false)
	if tx.ReadTs() == 0 {
		tx.Discard()
		u.totals = map[string]int64{selfmon.SelfStorage: 0}
		u.index = make(map[string]int)
		u.ready = true
		if err := s.checkpointUsage(time.Now(), false); err != nil {
			u.ready = false
			u.totals = nil
			return err
		}
		return nil
	}
	version, err := u.load(tx)
	if err != nil {
		tx.Discard()
		return err
	}
	if version == tx.ReadTs() {
		u.ready = true
		tx.Discard()
	} else {
		// Freeze the tail before writers resume. Their committed deltas
		// will be merged with this snapshot exactly once.
		u.snapshot = tx
	}
	return nil
}

func (u *logicalUsage) load(tx *badger.Txn) (uint64, error) {
	var c usageCheckpoint
	version, err := readMetadata(tx, logicalCheckpointKey, &c)
	if err != nil {
		return 0, err
	}
	var a usageAdjustments
	adjusted, err := readMetadata(tx, adjustmentKey, &a)
	if err != nil {
		return 0, err
	}
	if c.Revision >= version || a.Revision != c.Revision || adjusted < version || a.Delta == nil || len(c.Ends)%8 != 0 || a.Series < len(c.Ends)/8 {
		return 0, errUsageMetadata
	}
	if _, ok := c.Totals[selfmon.SelfStorage]; !ok {
		return 0, errUsageMetadata
	}
	for id, n := range c.Totals {
		if !validOwner(id) || n < 0 {
			return 0, errUsageMetadata
		}
	}
	for id, delta := range a.Delta {
		if !validOwner(id) || c.Totals[id]+delta < 0 {
			return 0, errUsageMetadata
		}
		c.Totals[id] += delta
	}
	opts := badger.DefaultIteratorOptions
	opts.Prefix = []byte(catalogPrefix)
	it := tx.NewIterator(opts)
	defer it.Close()
	index := make(map[string]int)
	var prefixes []string
	for it.Seek(opts.Prefix); it.ValidForPrefix(opts.Prefix); it.Next() {
		item := it.Item()
		key := item.Key()
		if len(key) != len(catalogPrefix)+8 {
			continue
		}
		id := len(prefixes)
		if binary.BigEndian.Uint64(key[len(catalogPrefix):]) != uint64(id) || item.Version() > adjusted {
			return 0, errUsageMetadata
		}
		err := readSealed(item, func(v []byte) error {
			prefix := string(v)
			if _, ok := index[prefix]; ok || seriesOwner(prefix) == "" {
				return errUsageMetadata
			}
			index[prefix] = id
			prefixes = append(prefixes, prefix)
			return nil
		})
		if err != nil {
			return 0, err
		}
	}
	if len(prefixes) != a.Series {
		return 0, errUsageMetadata
	}
	ends := make([]uint64, len(c.Ends)/8)
	for i := range ends {
		ends[i] = binary.BigEndian.Uint64(c.Ends[8*i:])
	}
	u.index, u.prefixes = index, prefixes
	u.boundary = ends
	u.high = make([]uint64, len(prefixes))
	copy(u.high, ends)
	u.totals, u.adjustments = c.Totals, a
	return version, nil
}

// SaveLogicalUsage is also used after all writers stop at orderly shutdown.
func (s *BadgerStore) SaveLogicalUsage() error {
	return s.CheckpointUsage(time.Now(), false)
}

// CheckpointUsage folds all committed corrections into the new boundary.
// A coincident size sample describes the state immediately before its write.
func (s *BadgerStore) CheckpointUsage(at time.Time, sample bool) error {
	u := &s.logical
	u.gate.Lock()
	defer u.gate.Unlock()
	return s.checkpointUsage(at, sample)
}

func (s *BadgerStore) checkpointUsage(at time.Time, sample bool) error {
	return s.checkpointSample(at, sample, s.logical.totals)
}

func (s *BadgerStore) checkpointSample(at time.Time, sample bool, visible map[string]int64) error {
	u := &s.logical
	if !u.ready {
		return errUsageMetadata
	}
	totals := maps.Clone(u.totals)
	ends := slices.Clone(u.high)
	writer := writeTxn{owner: selfmon.SelfStorage, usage: u, segments: s.segments}
	var next usageAdjustments
	err := s.db.Update(func(tx *badger.Txn) error {
		if sample {
			writer.Txn = tx
			data, err := json.Marshal(visible)
			if err != nil {
				return err
			}
			if err := writer.put(pointKey([]byte(usagePrefix), at, signedTimeMask), data); err != nil {
				return err
			}
			if err := writer.prepare(); err != nil {
				return err
			}
			totals[selfmon.SelfStorage] += writer.delta
			ends = append(ends, make([]uint64, len(writer.additions))...)
			for _, p := range writer.points {
				ends[p.id] = max(ends[p.id], p.stamp)
			}
		}
		encoded := make([]byte, 0, len(ends)*8)
		for _, end := range ends {
			encoded = binary.BigEndian.AppendUint64(encoded, end)
		}
		c := usageCheckpoint{At: at.UnixNano(), Revision: tx.ReadTs(), Totals: totals, Ends: encoded}
		if err := writeMetadata(tx, logicalCheckpointKey, c); err != nil {
			return err
		}
		next = usageAdjustments{Revision: c.Revision, Series: len(ends), Delta: map[string]int64{}}
		return writeMetadata(tx, adjustmentKey, next)
	})
	if err == nil {
		if sample {
			writer.apply()
			if s.segments != nil {
				s.segments.committed(writer.observed)
			}
		}
		u.boundary, u.adjustments = ends, next
	}
	return err
}
