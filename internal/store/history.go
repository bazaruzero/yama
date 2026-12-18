package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

const historyPageSize = 25

// ErrHistoryCursor means the continuation does not identify a reading in the window.
var ErrHistoryCursor = errors.New("invalid history cursor")

// HistoryCursor identifies a record within the numeric and text key spaces.
type HistoryCursor struct {
	Timestamp time.Time
	Text      bool
}

// HistoryPage contains the opening and closing state and up to 25 readings.
type HistoryPage struct {
	AtStart *Point
	AtEnd   *Point
	Records []Point
	Next    *HistoryCursor
}

// ScalarHistory returns one newest-first page of readings in (from, to].
func (s *ScopedStore) ScalarHistory(ctx context.Context, name string, from, to time.Time, cursor *HistoryCursor) (HistoryPage, error) {
	if err := ctx.Err(); err != nil {
		return HistoryPage{}, err
	}
	if to.After(maxPointTime) {
		to = maxPointTime
	}
	if cursor != nil && (!cursor.Timestamp.After(from) || cursor.Timestamp.After(to) || cursor.Timestamp.Before(minPointTime)) {
		return HistoryPage{}, ErrHistoryCursor
	}
	prefix := s.metricPrefix(name)
	var page HistoryPage
	err := s.store.db.View(func(txn *badger.Txn) error {
		err := verifyMetricName(txn, scopedRecordKey(prefix, metricNameKind), name)
		missing := errors.Is(err, badger.ErrKeyNotFound)
		if err != nil && !missing {
			return err
		}
		// Even before JSON escaping the strings must fit the response.
		remaining := dynamic.MaxHistoryBytes
		endpoint := func(at time.Time) (*Point, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if at.Before(minPointTime) {
				return nil, nil
			}
			if at.After(maxPointTime) {
				at = maxPointTime
			}
			p, found, err := latestPointWithin(txn, prefix, name, missing, at, remaining)
			if err != nil || !found {
				return nil, err
			}
			remaining -= len(p.Text)
			return &p, nil
		}
		page.AtStart, err = endpoint(from)
		if err != nil {
			return err
		}
		page.AtEnd, err = endpoint(to)
		if err != nil {
			return err
		}
		if page.AtEnd == nil || !page.AtEnd.Timestamp.After(from) {
			if cursor != nil {
				return ErrHistoryCursor
			}
			return ctx.Err()
		}
		return page.readRecords(ctx, txn, prefix, from, to, cursor, remaining)
	})
	if err != nil {
		return HistoryPage{}, fmt.Errorf("history for metric %q: %w", name, err)
	}
	return page, nil
}

func (page *HistoryPage) readRecords(ctx context.Context, txn *badger.Txn, prefix []byte, from, to time.Time, cursor *HistoryCursor, remaining int) error {
	if cursor != nil {
		to = cursor.Timestamp
	}
	// Each active iterator owns its prefix, including the kind byte.
	prefix = prefix[:len(prefix):len(prefix)]
	numbers := seekScalar(txn, append(prefix, pointKind), to)
	defer numbers.Close()
	text := seekScalar(txn, append(prefix, textKind), to)
	defer text.Close()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		it, ts, err := newestScalar(numbers, text, len(prefix)+1)
		if err != nil {
			return err
		}
		// Seek is inclusive. Skip through the cursor in commit order, leaving
		// the other kind available if it was written earlier at the same time.
		if cursor != nil {
			if it == nil || !ts.Equal(cursor.Timestamp) {
				return ErrHistoryCursor
			}
			if (it == text) == cursor.Text {
				cursor = nil
			}
			it.Next()
			continue
		}
		if it == nil || !ts.After(from) {
			return nil
		}
		if len(page.Records) == historyPageSize {
			last := page.Records[historyPageSize-1]
			page.Next = &HistoryCursor{Timestamp: last.Timestamp, Text: last.Type == "text"}
			return nil
		}
		p := Point{Name: page.AtEnd.Name, Timestamp: ts}
		if err := readScalar(it.Item(), it == text, &p, remaining); err != nil {
			return err
		}
		remaining -= len(p.Text)
		page.Records = append(page.Records, p)
		it.Next()
	}
}

func newestScalar(numbers, text *badger.Iterator, prefixLen int) (*badger.Iterator, time.Time, error) {
	var winner *badger.Iterator
	var latest time.Time
	for _, it := range []*badger.Iterator{numbers, text} {
		if !it.Valid() {
			continue
		}
		ts, err := scalarTime(it.Item().Key(), prefixLen)
		if err != nil {
			return nil, time.Time{}, err
		}
		if winner == nil || ts.After(latest) || (ts.Equal(latest) && it.Item().Version() > winner.Item().Version()) {
			winner, latest = it, ts
		}
	}
	return winner, latest, nil
}
