package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

// WriteUsageSample stores byte counts once per minute. Descriptors are
// immutable and already registered, so only their IDs belong in snapshots.
func (s *BadgerStore) WriteUsageSample(at time.Time, sizes map[string]int64) error {
	data, err := json.Marshal(sizes)
	if err != nil {
		return err
	}
	return s.writeSelf(usagePrefix, at, data)
}

// Bound the aligned matrix before JSON encoding, including nulls for the
// interval before a newly registered source first appears.
const maxUsageCells = 1_000_000

func (v *segmentView) readUsageHistory(ctx context.Context, from, to time.Time, h *selfmon.History) error {
	h.Series[selfmon.SelfStorage] = []*float64{}
	_, err := v.visitSelf(ctx, usagePrefix, from, to, func(at time.Time, data []byte) error {
		var sizes map[string]int64
		if err := json.Unmarshal(data, &sizes); err != nil {
			return err
		}
		if _, ok := sizes[selfmon.SelfStorage]; !ok {
			return errors.New("missing self storage size")
		}
		n := len(h.Times) + 1
		if len(h.Series) > maxUsageCells/n {
			return selfmon.ErrRangeLimit
		}
		h.Times = append(h.Times, at)
		for key := range h.Series {
			h.Series[key] = append(h.Series[key], nil)
		}
		for key, size := range sizes {
			if size < 0 {
				return errors.New("invalid logical storage size")
			}
			if _, known := h.Series[key]; !known {
				if len(h.Series) >= maxUsageCells/n {
					return selfmon.ErrRangeLimit
				}
				h.Series[key] = make([]*float64, n)
			}
			mib := float64(size) / (1 << 20)
			h.Series[key][n-1] = &mib
		}
		return nil
	})
	if err != nil {
		return err
	}
	for id := range h.Series {
		if id == selfmon.SelfStorage || id == selfmon.OSStorage || id == selfmon.UnassignedStorage {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if !source.ValidID(id) {
			return errors.New("invalid storage source ID")
		}
		d, found := v.sources[id]
		if !found {
			if v.txn == nil {
				return errors.New("missing storage source descriptor")
			}
			item, err := v.txn.Get(descriptorKey(id))
			if err != nil {
				return err
			}
			if err := item.Value(func(data []byte) error { return json.Unmarshal(data, &d) }); err != nil {
				return err
			}
		}
		if d.ID != id || d.Validate() != nil {
			return errors.New("invalid storage source descriptor")
		}
		h.Sources = append(h.Sources, d)
	}
	sort.Slice(h.Sources, func(i, j int) bool { return h.Sources[i].ID < h.Sources[j].ID })
	return nil
}
