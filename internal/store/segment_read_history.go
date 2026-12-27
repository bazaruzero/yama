package store

import (
	"bytes"
	"context"
	"math"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func (s *SegmentSource) Latest(name string) (Point, bool, error) {
	return s.LatestContext(context.Background(), name, nil)
}

func (s *SegmentSource) LatestAt(name string, to time.Time) (Point, bool, error) {
	return s.LatestContext(context.Background(), name, &to)
}

// LatestContext honors cancellation while waiting for a historical handle.
// A nil cutoff requests current state, including a preserved predecessor.
func (s *SegmentSource) LatestContext(ctx context.Context, name string, cutoff *time.Time) (Point, bool, error) {
	to := maxPointTime
	if cutoff != nil {
		to = *cutoff
	}
	prefixes := s.scalarPrefixes(name)
	v, err := s.store.snapshotFor(ctx, prefixes, minPointTime, to, true)
	if err != nil {
		return Point{}, false, err
	}
	defer v.close()
	if cutoff == nil {
		v.floor = minPointTime
	}
	return v.latest(ctx, name, prefixes, to, math.MaxInt)
}

func (s *SegmentSource) scalarPrefixes(name string) [][]byte {
	return [][]byte{s.prefix(name, pointKind), s.prefix(name, textKind)}
}

// A retained instant can be answered by state predating the window.
// Only state lookups can see these predecessors, never range visitors.
func (v *segmentView) latest(ctx context.Context, name string, prefixes [][]byte, to time.Time, remaining int) (Point, bool, error) {
	if to.Before(v.floor) {
		return Point{}, false, nil
	}
	best, found, err := v.lookup(ctx, name, prefixes, minPointTime, to)
	if err != nil || !found {
		return Point{}, false, err
	}
	p, err := best.scalar(name, remaining)
	return p, err == nil, err
}

// lookup also serves change filtering and exact snapshot retries. It must
// consider state and late commits even outside the raw history window.
func (v *segmentView) lookup(ctx context.Context, name string, prefixes [][]byte, from, to time.Time) (rangeRow, bool, error) {
	var best rangeRow
	for _, state := range v.state {
		if err := ctx.Err(); err != nil {
			return rangeRow{}, false, err
		}
		if state.Name != name {
			continue
		}
		for _, prefix := range prefixes {
			if !bytes.Equal(state.Prefix, prefix) {
				continue
			}
			at := time.Unix(0, state.At).UTC()
			if !at.Before(from) && !at.After(to) {
				best = rangeRow{at, prefix[len(prefix)-1], state.Generation, state.Version, state.Value}
				from = at
			}
		}
	}
	err := v.walk(ctx, name, prefixes, from, to, true, 1, func(row rangeRow) error {
		if row.at.After(best.at) || row.at.Equal(best.at) && row.generation > best.generation {
			best = row
		}
		return errEndRange
	})
	return best, !best.at.IsZero(), err
}

func (s *SegmentSource) ScalarHistory(ctx context.Context, name string, from, to time.Time, cursor *HistoryCursor) (HistoryPage, error) {
	return s.store.scalarHistory(ctx, name, s.scalarPrefixes(name), from, to, cursor)
}

func (s *Segments) scalarHistory(ctx context.Context, name string, prefixes [][]byte, from, to time.Time, cursor *HistoryCursor) (HistoryPage, error) {
	v, err := s.snapshotFor(ctx, prefixes, minPointTime, to, true)
	if err != nil {
		return HistoryPage{}, err
	}
	defer v.close()
	if to.After(maxPointTime) {
		to = maxPointTime
	}
	if cursor != nil && (!cursor.Timestamp.After(from) || cursor.Timestamp.After(to) || cursor.Timestamp.Before(v.floor)) {
		return HistoryPage{}, ErrHistoryCursor
	}
	remaining := dynamic.MaxHistoryBytes
	endpoint := func(at time.Time) (*Point, error) {
		p, found, err := v.latest(ctx, name, prefixes, at, remaining)
		if err != nil || !found {
			return nil, err
		}
		remaining -= len(p.Text)
		return &p, nil
	}
	var page HistoryPage
	if page.AtStart, err = endpoint(from); err != nil {
		return HistoryPage{}, err
	}
	if page.AtEnd, err = endpoint(to); err != nil {
		return HistoryPage{}, err
	}
	if cursor != nil {
		to = cursor.Timestamp
	}
	err = v.walk(ctx, name, prefixes, v.visibleFrom(from.Add(1)), to, true, historyPageSize+1, func(row rangeRow) error {
		if cursor != nil {
			if !row.at.Equal(cursor.Timestamp) {
				return ErrHistoryCursor
			}
			if (row.kind == textKind) == cursor.Text {
				cursor = nil
			}
			return nil
		}
		if len(page.Records) == historyPageSize {
			last := page.Records[historyPageSize-1]
			page.Next = &HistoryCursor{Timestamp: last.Timestamp, Text: last.Type == "text"}
			return errEndRange
		}
		p, err := row.scalar(name, remaining)
		if err != nil {
			return err
		}
		remaining -= len(p.Text)
		page.Records = append(page.Records, p)
		return nil
	})
	if err != nil {
		return HistoryPage{}, err
	}
	if cursor != nil {
		return HistoryPage{}, ErrHistoryCursor
	}
	return page, nil
}
