package store

import (
	"context"
	"encoding/binary"
	"strings"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

func seriesOwner(prefix string) string {
	switch prefix {
	case samplePrefix, launchPrefix, usagePrefix:
		return selfmon.SelfStorage
	}
	if strings.HasSuffix(prefix, "\x00") {
		return selfmon.UnassignedStorage
	}
	if strings.HasPrefix(prefix, osNamespace) && osSeriesName(prefix) != "" {
		return selfmon.OSStorage
	}
	const end = len(scopedNamespace) + 64
	if len(prefix) == end+32+1 && strings.HasPrefix(prefix, scopedNamespace) {
		id := prefix[len(scopedNamespace):end]
		switch prefix[len(prefix)-1] {
		case pointKind, textKind, dynamicSnapshotKind:
			if source.ValidID(id) {
				return id
			}
		}
	}
	return ""
}

// StartLogicalUsage finishes the frozen startup snapshot on a worker.
// Writers already account for all changes after it, even while replaying.
// A second crash still has the original checkpoint and all adjustments.
func (s *BadgerStore) StartLogicalUsage(ctx context.Context) error {
	u := &s.logical
	u.gate.Lock()
	if u.ready {
		u.gate.Unlock()
		return nil
	}
	snapshot := u.snapshot
	u.snapshot = nil
	prefixes, bounds := u.prefixes, u.boundary
	revision := u.adjustments.Revision
	u.gate.Unlock()
	if snapshot == nil {
		return errUsageMetadata
	}
	defer snapshot.Discard()

	sizes := make(map[string]int64)
	ends := make([]uint64, len(prefixes))
	// A short legacy name extension can interleave timestamps in both
	// directions. Filter by revision for both possible legacy series.
	overlaps := make(map[string]uint64)
	for _, prefix := range prefixes {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !strings.HasSuffix(prefix, "\x00") {
			continue
		}
		for n := 1; n < 8 && n < len(prefix); n++ {
			if prefix[len(prefix)-n-1] == 0 {
				overlaps[prefix] = revision
				overlaps[prefix[:len(prefix)-n]] = revision
			}
		}
	}
	for i, prefix := range prefixes {
		if err := ctx.Err(); err != nil {
			return err
		}
		var after uint64
		if i < len(bounds) {
			if bounds[i] == ^uint64(0) {
				continue
			}
			after = bounds[i] + 1
		}
		n, high, err := readTail(ctx, snapshot, prefix, after, overlaps[prefix])
		if err != nil {
			return err
		}
		sizes[seriesOwner(prefix)] += n
		ends[i] = high
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	u.gate.Lock()
	defer u.gate.Unlock()
	for id, size := range sizes {
		u.totals[id] += size
	}
	for i, end := range ends {
		u.high[i] = max(u.high[i], end)
	}
	u.ready = true
	return nil
}

func readTail(ctx context.Context, tx *badger.Txn, prefix string, after, since uint64) (int64, uint64, error) {
	opts := badger.DefaultIteratorOptions
	opts.Prefix = []byte(prefix)
	opts.SinceTs = since
	opts.PrefetchValues = false
	it := tx.NewIterator(opts)
	defer it.Close()
	start := binary.BigEndian.AppendUint64([]byte(prefix), after)
	var size int64
	var last uint64
	for it.Seek(start); it.ValidForPrefix(opts.Prefix); {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}
		item := it.Item()
		key := item.Key()
		if len(key) < len(start) {
			it.Next()
			continue
		}
		if len(key) > len(start) {
			// The exact key sorts before all its extensions. Seek to the
			// next possible timestamp without skipping that timestamp itself.
			stamp := binary.BigEndian.Uint64(key[len(prefix):])
			if stamp == ^uint64(0) {
				break
			}
			binary.BigEndian.PutUint64(start[len(prefix):], stamp+1)
			it.Seek(start)
			continue
		}
		n, err := logicalBytes(item)
		if err != nil {
			return 0, 0, err
		}
		size += n
		last = binary.BigEndian.Uint64(key[len(prefix):])
		it.Next()
	}
	return size, last, nil
}
