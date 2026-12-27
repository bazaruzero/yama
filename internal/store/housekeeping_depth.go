package store

import (
	"context"
	"slices"
	"time"

	badger "github.com/dgraph-io/badger/v4"
)

// A bounded lookahead amortizes the boundary seeks across sampling ticks.
// The keys in [floor, last] are complete even when several series overlap.
const historyLookahead = 8

type historyWindow struct {
	floor int64
	times []int64
}

func (w historyWindow) contains(at int64) bool {
	return len(w.times) > 0 && at >= w.floor && at <= w.times[len(w.times)-1]
}

// sampleSegments pins only segments straddling the visibility boundary.
// Fully retained segments contribute their catalog minima without file I/O.
func (s *Segments) sampleSegments(ctx context.Context, now time.Time, values map[string]float64) (time.Time, bool) {
	s.mu.Lock()
	if s.closed || ctx.Err() != nil {
		s.mu.Unlock()
		return time.Time{}, false
	}
	values["hk_active"] = 1
	values["hk_closed"] = float64(len(s.cat.Closed))
	values["hk_pending"] = 0
	if s.cat.Pending != nil {
		values["hk_pending"] = 1
	}

	floor := s.retentionFloor(now)
	if floor.After(maxPointTime) {
		s.mu.Unlock()
		return time.Time{}, false
	}
	start := floor.UnixNano()
	if cached := s.observations.window; cached.contains(start) {
		i, _ := slices.BinarySearch(cached.times, start)
		s.mu.Unlock()
		return time.Unix(0, cached.times[i]), true
	}

	v := segmentView{store: s, active: s.cat.Active}
	var first time.Time
	consider := func(p segmentInfo) {
		if p.Max < start {
			return
		}
		if p.Min < start {
			v.parts = append(v.parts, p)
		} else if first.IsZero() || p.Min < first.UnixNano() {
			first = time.Unix(0, p.Min)
		}
	}
	for _, p := range s.cat.Closed {
		consider(p)
	}
	if s.growth != 0 {
		consider(s.activeInfo)
	}
	if len(v.parts) == 0 || first.Equal(floor) {
		s.mu.Unlock()
		return first, !first.IsZero()
	}
	if v.parts[len(v.parts)-1].ID == v.active {
		if s.rotationDone != nil {
			s.mu.Unlock()
			return time.Time{}, false
		}
		v.txn = s.active.db.NewTransaction(false)
	}
	for _, p := range v.parts {
		s.pins[p.ID]++
	}
	growth := s.growth
	s.mu.Unlock()
	defer v.close()

	w := historyWindow{floor: start, times: make([]int64, 0, historyLookahead)}
	for _, p := range v.parts {
		if err := v.withTxn(ctx, p.ID, func(tx *badger.Txn) error {
			return w.includeSeries(ctx, tx, floor)
		}); err != nil {
			return time.Time{}, false
		}
	}
	if len(w.times) == 0 {
		return time.Time{}, false
	}
	// A whole segment supplies just its minimum. Never cache past it.
	if !first.IsZero() {
		i, _ := slices.BinarySearch(w.times, first.UnixNano())
		if i < len(w.times) {
			w.times[i] = first.UnixNano()
			w.times = w.times[:i+1]
		}
	}
	s.mu.Lock()
	if v.active == s.cat.Active && growth == s.growth {
		s.observations.window = w
	}
	s.mu.Unlock()
	return time.Unix(0, w.times[0]), true
}

// For each registered series, seek directly to the cutoff and inspect at
// most one page of keys. No values, state records or historical scans.
func (w *historyWindow) includeSeries(ctx context.Context, tx *badger.Txn, floor time.Time) error {
	return visitSeries(tx, func(prefix []byte, _ time.Time) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		opts := badger.DefaultIteratorOptions
		opts.Prefix = prefix
		opts.PrefetchValues = false
		it := tx.NewIterator(opts)
		defer it.Close()
		it.Seek(pointKey(prefix, floor, signedTimeMask))
		for range historyLookahead {
			if !it.ValidForPrefix(prefix) {
				break
			}
			at, err := scalarTime(it.Item().Key(), len(prefix))
			if err != nil {
				return err
			}
			i, found := slices.BinarySearch(w.times, at.UnixNano())
			if i == historyLookahead {
				break
			}
			if !found {
				if len(w.times) == historyLookahead {
					w.times = w.times[:historyLookahead-1]
				}
				w.times = slices.Insert(w.times, i, at.UnixNano())
			}
			it.Next()
		}
		return nil
	})
}
