package store

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

const (
	dynamicFamilyNameKind = 4
	dynamicSnapshotKind   = 5
	snapshotVersion       = 1
	snapshotHeaderBytes   = 4
	snapshotRowOverhead   = 10 // uint16 key length followed by key bytes and binary64
	maxSnapshotBytes      = snapshotHeaderBytes + dynamic.MaxRows*(snapshotRowOverhead+dynamic.MaxCategoryBytes)
)

// WriteSnapshot publishes one complete snapshot and its exact family mapping.
// The stored record is immutable. A byte-identical normalized replay succeeds.
func (s *ScopedStore) WriteSnapshot(ctx context.Context, family string, snapshot dynamic.Snapshot) error {
	return s.writeSnapshot(ctx, family, snapshot, false)
}

// WriteSnapshotIfChanged publishes only a first snapshot or a changed result.
func (s *ScopedStore) WriteSnapshotIfChanged(ctx context.Context, family string, snapshot dynamic.Snapshot) error {
	return s.writeSnapshot(ctx, family, snapshot, true)
}

func (s *ScopedStore) writeSnapshot(ctx context.Context, family string, snapshot dynamic.Snapshot, changesOnly bool) error {
	_, err := s.WriteSnapshotCount(ctx, family, snapshot, changesOnly)
	return err
}

// WriteSnapshotCount returns the number of observations committed in a new snapshot.
func (s *ScopedStore) WriteSnapshotCount(ctx context.Context, family string, snapshot dynamic.Snapshot, changesOnly bool) (int, error) {
	var count int
	err := s.updateWithRetry(ctx, func(txn *writeTxn) error {
		count = 0
		return s.stageSnapshot(txn, family, snapshot, changesOnly, &count)
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *ScopedStore) stageSnapshot(txn *writeTxn, family string, snapshot dynamic.Snapshot, changesOnly bool, count *int) error {
	if snapshot.Timestamp.Before(minPointTime) || snapshot.Timestamp.After(maxPointTime) {
		return fmt.Errorf("snapshot timestamp %s is outside the Unix-nanosecond range", snapshot.Timestamp)
	}
	value, err := normalizeAndEncodeSnapshot(&snapshot)
	if err != nil {
		return err
	}

	prefix := s.metricPrefix(family)
	nameKey := scopedRecordKey(prefix, dynamicFamilyNameKind)
	recordPrefix := append(prefix, dynamicSnapshotKind)
	key := pointKey(recordPrefix, snapshot.Timestamp, signedTimeMask)
	if txn.segments != nil {
		skip, err := txn.skipSnapshot(family, recordPrefix, snapshot, value, changesOnly)
		if err != nil || skip {
			return err
		}
		changesOnly = false
	}
	err = verifyMetricName(txn.Txn, nameKey, family)
	if errors.Is(err, badger.ErrKeyNotFound) {
		if hasSnapshotRecords(txn.Txn, recordPrefix) {
			return errors.New("snapshot records have no registered family name")
		}
		err = txn.insert(nameKey, []byte(family))
	}
	if err != nil {
		return err
	}
	item, err := txn.Get(key)
	if err == nil {
		return item.Value(func(persisted []byte) error {
			if !bytes.Equal(value, persisted) {
				return errors.New("snapshot contents conflict with the stored snapshot")
			}
			return nil
		})
	}
	if !errors.Is(err, badger.ErrKeyNotFound) {
		return err
	}
	if changesOnly {
		same, err := matchesLatestSnapshot(txn.Txn, recordPrefix, snapshot)
		if err != nil || same {
			return err
		}
	}
	*count += len(snapshot.Observations)
	return txn.insertPoint(key, value)
}

func matchesLatestSnapshot(txn *badger.Txn, prefix []byte, snapshot dynamic.Snapshot) (bool, error) {
	key, _, _, err := latestKey(txn, prefix, maxPointTime)
	if err != nil || key == nil {
		return false, err
	}
	item, err := txn.Get(key)
	if err != nil {
		return false, err
	}
	var last dynamic.Snapshot
	if err := item.Value(func(value []byte) error { return decodeSnapshot(value, &last) }); err != nil {
		return false, err
	}
	return last.ValueType == snapshot.ValueType && slices.Equal(last.Observations, snapshot.Observations), nil
}

func hasSnapshotRecords(txn *badger.Txn, prefix []byte) bool {
	opts := badger.DefaultIteratorOptions
	opts.Prefix = prefix
	opts.PrefetchValues = false
	it := txn.NewIterator(opts)
	defer it.Close()
	it.Seek(prefix)
	return it.ValidForPrefix(prefix)
}

// VisitSnapshots visits one family's snapshots in ascending order over the
// inclusive time bounds, using a single read transaction. A later error may
// follow earlier visits, so callers should buffer output pending success.
func (s *ScopedStore) VisitSnapshots(ctx context.Context, family string, from, to time.Time, visit func(dynamic.Snapshot) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if from.After(to) || from.After(maxPointTime) || to.Before(minPointTime) {
		return nil
	}
	if from.Before(minPointTime) {
		from = minPointTime
	}
	if to.After(maxPointTime) {
		to = maxPointTime
	}
	prefix := s.metricPrefix(family)
	nameKey := scopedRecordKey(prefix, dynamicFamilyNameKind)
	recordPrefix := append(prefix, dynamicSnapshotKind)
	err := s.store.db.View(func(txn *badger.Txn) error {
		err := verifyMetricName(txn, nameKey, family)
		missingName := errors.Is(err, badger.ErrKeyNotFound)
		if err != nil && !missingName {
			return err
		}
		start := pointKey(recordPrefix, from, signedTimeMask)
		end := pointKey(recordPrefix, to, signedTimeMask)
		opts := badger.DefaultIteratorOptions
		opts.Prefix = recordPrefix
		opts.PrefetchValues = false
		it := txn.NewIterator(opts)
		defer it.Close()
		var budget snapshotReadBudget
		for it.Seek(start); it.ValidForPrefix(recordPrefix); it.Next() {
			if err := ctx.Err(); err != nil {
				return err
			}
			item := it.Item()
			key := item.Key()
			if bytes.Compare(key, end) > 0 {
				break
			}
			if missingName {
				return errors.New("snapshot records have no registered family name")
			}
			if len(key) != len(recordPrefix)+8 {
				return errors.New("corrupt snapshot timestamp key")
			}
			nanos := binary.BigEndian.Uint64(key[len(recordPrefix):]) ^ signedTimeMask
			snapshot := dynamic.Snapshot{Timestamp: time.Unix(0, int64(nanos)).UTC()}
			if err := item.Value(func(value []byte) error { return decodeSnapshot(value, &snapshot) }); err != nil {
				return fmt.Errorf("decode snapshot at %s: %w", snapshot.Timestamp, err)
			}
			if err := budget.add(snapshot.Observations); err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := visit(snapshot); err != nil {
				return err
			}
		}
		return ctx.Err()
	})
	if err != nil {
		return fmt.Errorf("visit snapshots for family %q: %w", family, err)
	}
	return nil
}

// The version byte and type tag precede a big-endian uint16 row count. Each
// row has a big-endian uint16 key byte length, those exact key bytes and the
// big-endian IEEE 754 bits of its value. The storage key contains the time.
func normalizeAndEncodeSnapshot(snapshot *dynamic.Snapshot) ([]byte, error) {
	var tag byte
	switch snapshot.ValueType {
	case dynamic.Gauge:
		tag = 'g'
	case dynamic.Counter:
		tag = 'c'
	default:
		return nil, fmt.Errorf("unknown snapshot value type %q", snapshot.ValueType)
	}
	if err := dynamic.ValidateObservations(snapshot.Observations); err != nil {
		return nil, err
	}
	observations := slices.Clone(snapshot.Observations)
	slices.SortFunc(observations, func(a, b dynamic.Observation) int { return strings.Compare(a.Key, b.Key) })
	snapshot.Observations = observations
	size := snapshotHeaderBytes + len(observations)*snapshotRowOverhead
	for _, observation := range observations {
		size += len(observation.Key)
	}
	value := make([]byte, 0, size)
	value = append(value, snapshotVersion, tag)
	value = binary.BigEndian.AppendUint16(value, uint16(len(observations)))
	for _, observation := range observations {
		value = binary.BigEndian.AppendUint16(value, uint16(len(observation.Key)))
		value = append(value, observation.Key...)
		value = binary.BigEndian.AppendUint64(value, math.Float64bits(observation.Value))
	}
	return value, nil
}

func decodeSnapshot(value []byte, snapshot *dynamic.Snapshot) error {
	if len(value) < snapshotHeaderBytes || len(value) > maxSnapshotBytes {
		return errors.New("invalid snapshot record length")
	}
	if value[0] != snapshotVersion {
		return fmt.Errorf("unknown snapshot record version %d", value[0])
	}
	switch value[1] {
	case 'g':
		snapshot.ValueType = dynamic.Gauge
	case 'c':
		snapshot.ValueType = dynamic.Counter
	default:
		return fmt.Errorf("invalid snapshot value type tag %q", value[1])
	}
	count := int(binary.BigEndian.Uint16(value[2:snapshotHeaderBytes]))
	value = value[snapshotHeaderBytes:]
	if count > dynamic.MaxRows || len(value) < count*(snapshotRowOverhead+1) {
		return errors.New("invalid snapshot observation count")
	}
	snapshot.Observations = make([]dynamic.Observation, count)
	var previous string
	for i := range snapshot.Observations {
		if len(value) < snapshotRowOverhead {
			return fmt.Errorf("truncated snapshot observation %d", i+1)
		}
		length := int(binary.BigEndian.Uint16(value[:2]))
		if length > dynamic.MaxCategoryBytes || len(value) < length+snapshotRowOverhead {
			return fmt.Errorf("invalid category key length for observation %d", i+1)
		}
		keyEnd := 2 + length
		key := string(value[2:keyEnd])
		if err := dynamic.ValidateKey(key); err != nil {
			return fmt.Errorf("observation %d: %w", i+1, err)
		}
		if i > 0 && key <= previous {
			return errors.New("snapshot observations are not strictly sorted by category key")
		}
		reading := math.Float64frombits(binary.BigEndian.Uint64(value[keyEnd:]))
		if math.IsNaN(reading) || math.IsInf(reading, 0) {
			return fmt.Errorf("category %q has a non-finite value", key)
		}
		snapshot.Observations[i] = dynamic.Observation{Key: key, Value: reading}
		previous = key
		value = value[length+snapshotRowOverhead:]
	}
	if len(value) != 0 {
		return errors.New("trailing bytes in snapshot record")
	}
	return nil
}

type snapshotReadBudget struct {
	snapshots    int
	observations int
	categories   map[string]struct{}
}

func (b *snapshotReadBudget) add(observations []dynamic.Observation) error {
	if b.snapshots == dynamic.MaxSnapshots {
		return fmt.Errorf("%w: more than %d snapshots", dynamic.ErrRangeLimit, dynamic.MaxSnapshots)
	}
	if len(observations) > dynamic.MaxObservations-b.observations {
		return fmt.Errorf("%w: more than %d observations", dynamic.ErrRangeLimit, dynamic.MaxObservations)
	}
	if b.categories == nil && len(observations) > 0 {
		b.categories = make(map[string]struct{}, len(observations))
	}
	for _, observation := range observations {
		if _, exists := b.categories[observation.Key]; exists {
			continue
		}
		if len(b.categories) == dynamic.MaxCategories {
			return fmt.Errorf("%w: more than %d categories", dynamic.ErrRangeLimit, dynamic.MaxCategories)
		}
		b.categories[observation.Key] = struct{}{}
	}
	b.snapshots++
	b.observations += len(observations)
	return nil
}
