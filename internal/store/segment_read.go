package store

import (
	"bytes"
	"container/heap"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	badger "github.com/dgraph-io/badger/v4"
)

// Every stream starts with just a bound from the catalog. An unopened
// stream wins ties so the merger sees all candidates for the same instant.
// Only overlapping streams need pages in memory at the same time.
type rangeRow struct {
	at                  time.Time
	kind                byte
	generation, version uint64
	data                []byte
}

type pageStream struct {
	id        uint64
	prefix    []byte
	edge, end time.Time
	rows      []rangeRow
	page      []rangeRow
	values    []byte
	done      bool
}

const (
	pageByteLimit    = 128 << 10
	firstReserveRows = 32
)

// Exclude the narrowest and widest rows from the average so one outlier
// does not determine the reservation for the rest of the page.
func (p *pageStream) reserveValues(limit, next int) {
	small, large := len(p.values), 0
	for _, row := range p.page {
		small = min(small, len(row.data))
		large = max(large, len(row.data))
	}
	width := (len(p.values) - small - large) / (len(p.page) - 2)
	remaining := limit - len(p.page)
	size := pageByteLimit
	if width <= (pageByteLimit-len(p.values))/remaining {
		size = len(p.values) + width*remaining
	}
	if size > cap(p.values) && next <= size-len(p.values) {
		p.values = append(make([]byte, 0, size), p.values...)
	}
}

type rangeQueue struct {
	streams []*pageStream
	reverse bool
}

func (q rangeQueue) Len() int      { return len(q.streams) }
func (q rangeQueue) Swap(i, j int) { q.streams[i], q.streams[j] = q.streams[j], q.streams[i] }
func (q rangeQueue) Less(i, j int) bool {
	a, b := q.streams[i], q.streams[j]
	if !a.edge.Equal(b.edge) {
		return a.edge.Before(b.edge) != q.reverse
	}
	if len(a.rows) == 0 || len(b.rows) == 0 {
		return len(a.rows) == 0 && len(b.rows) > 0
	}
	if a.id != b.id {
		return a.id > b.id
	}
	return a.rows[0].version > b.rows[0].version
}
func (q *rangeQueue) Push(x any) { q.streams = append(q.streams, x.(*pageStream)) }
func (q *rangeQueue) Pop() any {
	n := len(q.streams) - 1
	x := q.streams[n]
	q.streams[n] = nil
	q.streams = q.streams[:n]
	return x
}

// A caller never needs two Badger handles. Copy a bounded page before
// returning the handle, including when visiting large text or dynamic values.
func (p *pageStream) load(ctx context.Context, v *segmentView, name string, reverse bool, limit int) error {
	return v.withTxn(ctx, p.id, func(tx *badger.Txn) error {
		kind := p.prefix[len(p.prefix)-1]
		missing := false
		if bytes.HasPrefix(p.prefix, []byte(scopedNamespace)) {
			mapping := byte(metricNameKind)
			if kind == dynamicSnapshotKind {
				mapping = dynamicFamilyNameKind
			}
			err := verifyMetricName(tx, scopedRecordKey(p.prefix[:len(p.prefix)-1], mapping), name)
			missing = errors.Is(err, badger.ErrKeyNotFound)
			if err != nil && !missing {
				return err
			}
		}
		opts := badger.DefaultIteratorOptions
		opts.Prefix = p.prefix
		opts.Reverse = reverse
		opts.PrefetchValues = false
		it := tx.NewIterator(opts)
		defer it.Close()
		firstPage := p.page == nil
		p.page = p.page[:0]
		p.values = p.values[:0]
		defer func() { p.rows = p.page }()
		for it.Seek(pointKey(p.prefix, p.edge, signedTimeMask)); it.ValidForPrefix(p.prefix); it.Next() {
			if err := ctx.Err(); err != nil {
				return err
			}
			item := it.Item()
			at, err := scalarTime(item.Key(), len(p.prefix))
			if err != nil {
				return err
			}
			if (reverse && at.Before(p.end)) || (!reverse && at.After(p.end)) {
				break
			}
			if missing {
				return errors.New("missing series name mapping")
			}
			if len(p.page) >= limit || len(p.values) >= pageByteLimit {
				return nil
			}
			// Reuse the page across seeks. No reference to Badger's own
			// buffers can escape the transaction.
			start := len(p.values)
			if err := item.Value(func(data []byte) error {
				if firstPage {
					// Defer a full reservation until the scan outgrows a short page.
					switch len(p.page) {
					case 8:
						p.reserveValues(min(limit, firstReserveRows), len(data))
					case firstReserveRows:
						// Earlier rows still reference the first reservation.
						// Keep using it until the next value no longer fits.
						if len(data) > cap(p.values)-start {
							p.reserveValues(limit, len(data))
						}
					}
				}
				p.values = append(p.values, data...)
				return nil
			}); err != nil {
				return err
			}
			p.page = append(p.page, rangeRow{at, kind, p.id, item.Version(), p.values[start:]})
		}
		p.done = true
		return ctx.Err()
	})
}

var errEndRange = errors.New("end of requested range")

func (v *segmentView) walk(ctx context.Context, name string, prefixes [][]byte, from, to time.Time, reverse bool, pageSize int, visit func(rangeRow) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	from, to, ok := pointRange(from, to)
	if !ok {
		return nil
	}
	q := rangeQueue{reverse: reverse}
	owner := seriesOwner(string(prefixes[0]))
	fingerprints := make([]uint64, len(prefixes))
	for i, prefix := range prefixes {
		fingerprints[i] = seriesFingerprint(prefix)
	}
	for _, part := range v.parts {
		if err := ctx.Err(); err != nil {
			return err
		}
		if source.ValidID(owner) && len(part.Sources) > 0 && !slices.Contains(part.Sources, owner) {
			continue
		}
		lo, hi := time.Unix(0, part.Min), time.Unix(0, part.Max)
		if lo.After(to) || hi.Before(from) {
			continue
		}
		if lo.Before(from) {
			lo = from
		}
		if hi.After(to) {
			hi = to
		}
		if reverse {
			lo, hi = hi, lo
		}
		for i, prefix := range prefixes {
			if !part.mayContain(fingerprints[i]) {
				continue
			}
			q.streams = append(q.streams, &pageStream{id: part.ID, prefix: prefix, edge: lo, end: hi})
		}
	}
	heap.Init(&q)
	var previous time.Time
	var emitted uint64
	for q.Len() > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		p := q.streams[0]
		if len(p.rows) == 0 {
			if err := p.load(ctx, v, name, reverse, pageSize); err != nil {
				return err
			}
		} else {
			row := p.rows[0]
			if !row.at.Equal(previous) {
				previous = row.at
				emitted = 0
			}
			bit := uint64(1) << row.kind
			if emitted&bit == 0 {
				if err := visit(row); err != nil {
					if err == errEndRange {
						return nil
					}
					return err
				}
				emitted |= bit
			}
			p.rows[0] = rangeRow{}
			p.rows = p.rows[1:]
			if len(p.rows) == 0 && !p.done {
				if reverse {
					p.edge = row.at.Add(-1)
				} else {
					p.edge = row.at.Add(1)
				}
			}
		}
		if len(p.rows) > 0 {
			p.edge = p.rows[0].at
		} else if p.done {
			heap.Pop(&q)
			continue
		}
		heap.Fix(&q, 0)
	}
	return ctx.Err()
}

func (s *SegmentSource) prefix(name string, kind byte) []byte {
	return append((&ScopedStore{source: s.source}).metricPrefix(name), kind)
}

func (r rangeRow) scalar(name string, limit int) (Point, error) {
	p := Point{Name: name, Timestamp: r.at}
	if r.kind == textKind {
		if len(r.data) > limit {
			return Point{}, dynamic.ErrRangeLimit
		}
		err := decodeTextValue(r.data, &p)
		return p, err
	}
	err := decodePointValue(nil, r.data, &p)
	return p, err
}

func (s *SegmentSource) visit(ctx context.Context, name string, kind byte, from, to time.Time, fn func(rangeRow) error) error {
	prefixes := [][]byte{s.prefix(name, kind)}
	v, err := s.store.snapshotFor(ctx, prefixes, from, to, false)
	if err != nil {
		return err
	}
	defer v.close()
	return v.walk(ctx, name, prefixes, v.visibleFrom(from), to, false, 256, fn)
}

func (s *SegmentSource) visitScalars(ctx context.Context, name string, kind byte, from, to time.Time, fn func(Point) error) error {
	return s.visit(ctx, name, kind, from, to, func(r rangeRow) error {
		p, err := r.scalar(name, len(r.data))
		if err != nil {
			return err
		}
		return fn(p)
	})
}

// VisitPoints visits the retained numeric series without accumulating points.
func (s *SegmentSource) VisitPoints(ctx context.Context, name string, from, to time.Time, fn func(Point) error) error {
	return s.visitScalars(ctx, name, pointKind, from, to, fn)
}

func (s *SegmentSource) VisitText(ctx context.Context, name string, from, to time.Time, fn func(Point) error) error {
	return s.visitScalars(ctx, name, textKind, from, to, fn)
}

func (s *SegmentSource) Query(name string, from, to time.Time) ([]Point, error) {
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

func (s *SegmentSource) VisitSnapshots(ctx context.Context, name string, from, to time.Time, fn func(dynamic.Snapshot) error) error {
	var budget snapshotReadBudget
	return s.visit(ctx, name, dynamicSnapshotKind, from, to, func(r rangeRow) error {
		snap := dynamic.Snapshot{Timestamp: r.at}
		if err := decodeSnapshot(r.data, &snap); err != nil {
			return err
		}
		if err := budget.add(snap.Observations); err != nil {
			return err
		}
		return fn(snap)
	})
}
