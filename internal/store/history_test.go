package store

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	badger "github.com/dgraph-io/badger/v4"
)

func TestScalarHistoryPages(t *testing.T) {
	start := Point{Name: "db.reads", Type: "text", Text: "opening", Timestamp: time.Unix(0, -10).UTC()}
	number := Point{Name: start.Name, Type: "counter", Timestamp: start.Timestamp.Add(1)}
	text := Point{Name: start.Name, Type: "text", Timestamp: number.Timestamp}
	for _, tc := range []struct {
		name         string
		older, newer Point
	}{
		{"text first on page one", number, text},
		{"number first on page one", text, number},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, s := newSnapshotStore(t)
			other := requireSource(t, db, newTestSource(t, "db-b"))
			// Keep repeated readings and split the two kinds at the page boundary.
			for _, p := range []Point{start, tc.older, tc.newer} {
				if err := s.Write(p); err != nil {
					t.Fatal(err)
				}
			}
			for i := 2; i <= 25; i++ {
				if err := s.Write(Point{Name: start.Name, Type: "gauge", Value: -2.5, Timestamp: start.Timestamp.Add(time.Duration(i))}); err != nil {
					t.Fatal(err)
				}
			}
			end := Point{Name: start.Name, Type: "gauge", Value: -2.5, Timestamp: start.Timestamp.Add(25)}
			if err := other.Write(Point{Name: start.Name, Type: "text", Text: "other", Timestamp: end.Timestamp}); err != nil {
				t.Fatal(err)
			}
			first, err := s.ScalarHistory(t.Context(), start.Name, start.Timestamp, end.Timestamp, nil)
			if err != nil || len(first.Records) != 25 || first.Next == nil {
				t.Fatalf("first page: %+v err=%v", first, err)
			}
			for i, got := range first.Records[:24] {
				want := end
				want.Timestamp = end.Timestamp.Add(-time.Duration(i))
				if got != want {
					t.Errorf("record %d: got %+v, want %+v", i, got, want)
				}
			}
			if got := first.Records[24]; got != tc.newer {
				t.Errorf("record 25: got %+v, want %+v", got, tc.newer)
			}
			second, err := s.ScalarHistory(t.Context(), start.Name, start.Timestamp, end.Timestamp, first.Next)
			if err != nil || !slices.Equal(second.Records, []Point{tc.older}) || second.Next != nil {
				t.Fatalf("second page: %+v err=%v", second, err)
			}
			for _, page := range []HistoryPage{first, second} {
				if page.AtStart == nil || *page.AtStart != start || page.AtEnd == nil || *page.AtEnd != end {
					t.Errorf("endpoints: opening=%+v closing=%+v", page.AtStart, page.AtEnd)
				}
			}
		})
	}
}

func TestScalarHistoryWindows(t *testing.T) {
	db, s := newSnapshotStore(t)
	other := requireSource(t, db, newTestSource(t, "db-b"))
	name := " state/β "
	first := Point{Name: name, Type: "text", Timestamp: minPointTime.UTC()}
	middle := Point{Name: name, Type: "text", Timestamp: time.Unix(0, 1).UTC(), Text: " A\n"}
	last := Point{Name: name, Type: "counter", Value: 5, Timestamp: maxPointTime.UTC()}
	for _, p := range []Point{first, middle, last} {
		if err := s.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := other.Write(Point{Name: name, Type: "text", Text: "other", Timestamp: middle.Timestamp.Add(1)}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		label, metric string
		from, to      time.Time
		open, close   *Point
		records       []Point
	}{
		{"exact name", "state/β", minPointTime, maxPointTime, nil, nil, nil},
		{"before", name, minPointTime.Add(-2), minPointTime.Add(-1), nil, nil, nil},
		{"first", name, minPointTime.Add(-1), minPointTime, nil, &first, []Point{first}},
		{"start excluded", name, first.Timestamp, middle.Timestamp, &first, &middle, []Point{middle}},
		{"unchanged", name, middle.Timestamp.Add(1), middle.Timestamp.Add(2), &middle, &middle, nil},
		{"after", name, maxPointTime.Add(1), maxPointTime.Add(2), &last, &last, nil},
		{"all", name, minPointTime.Add(-1), maxPointTime.Add(1), nil, &last, []Point{last, middle, first}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			page, err := s.ScalarHistory(t.Context(), tc.metric, tc.from, tc.to, nil)
			if err != nil || page.Next != nil || !slices.Equal(page.Records, tc.records) ||
				!reflect.DeepEqual(page.AtStart, tc.open) || !reflect.DeepEqual(page.AtEnd, tc.close) {
				t.Errorf("page: %+v opening=%+v closing=%+v err=%v", page, page.AtStart, page.AtEnd, err)
			}
		})
	}
}

func TestScalarHistoryResumeAfterBothKinds(t *testing.T) {
	_, s := newSnapshotStore(t)
	ts := time.Unix(0, 1).UTC()
	number := Point{Name: "state", Type: "counter", Timestamp: ts.Add(1)}
	text := Point{Name: "state", Type: "text", Timestamp: number.Timestamp}
	older := Point{Name: "state", Type: "gauge", Value: 2, Timestamp: ts}
	for _, p := range []Point{number, text, older} {
		if err := s.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	page, err := s.ScalarHistory(t.Context(), "state", ts.Add(-1), text.Timestamp, &HistoryCursor{Timestamp: number.Timestamp})
	if err != nil || !slices.Equal(page.Records, []Point{older}) || page.Next != nil ||
		page.AtEnd == nil || *page.AtEnd != text {
		t.Errorf("replayed a tie or changed closing state: %+v err=%v", page, err)
	}
	for _, cursor := range []HistoryCursor{
		{Timestamp: ts.Add(-1)}, {Timestamp: ts.Add(2)}, {Timestamp: ts, Text: true},
	} {
		page, err := s.ScalarHistory(t.Context(), "state", ts.Add(-1), text.Timestamp, &cursor)
		if err == nil || !reflect.DeepEqual(page, HistoryPage{}) {
			t.Errorf("accepted cursor %+v: %+v err=%v", cursor, page, err)
		}
	}
}

func TestScalarHistoryFailuresDiscardPage(t *testing.T) {
	db, s := newSnapshotStore(t)
	ts := time.Unix(0, 0).UTC()
	for i := range 27 {
		if err := s.Write(Point{Name: "state", Type: "text", Text: "good", Timestamp: ts.Add(time.Duration(i))}); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	page, err := s.ScalarHistory(ctx, "state", ts, maxPointTime, nil)
	if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(page, HistoryPage{}) {
		t.Errorf("canceled page: %+v err=%v", page, err)
	}

	// The 26th value must not be decoded until the second request.
	prefix := s.metricPrefix("state")
	key := pointKey(append(prefix, textKind), ts.Add(1), signedTimeMask)
	if err := db.db.Update(func(txn *badger.Txn) error { return txn.Set(key, []byte{0xff}) }); err != nil {
		t.Fatal(err)
	}
	first, err := s.ScalarHistory(t.Context(), "state", ts, maxPointTime, nil)
	if err != nil || first.Next == nil || len(first.Records) != 25 {
		t.Fatalf("first page: %+v err=%v", first, err)
	}
	for _, tc := range []struct {
		to     time.Time
		cursor *HistoryCursor
	}{{maxPointTime, first.Next}, {ts.Add(25), nil}} {
		page, err := s.ScalarHistory(t.Context(), "state", ts, tc.to, tc.cursor)
		if err == nil || !reflect.DeepEqual(page, HistoryPage{}) {
			t.Errorf("returned corrupt page: %+v err=%v", page, err)
		}
	}
}

func TestScalarHistoryLimitsRetainedText(t *testing.T) {
	db, err := OpenBadger(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := requireSource(t, db, newTestSource(t, "db"))
	ts := time.Unix(0, 0).UTC()
	large := strings.Repeat("x", 2<<20)
	for i := range 16 {
		if err := s.Write(Point{Name: "state", Type: "text", Text: large, Timestamp: ts.Add(time.Duration(i))}); err != nil {
			t.Fatal(err)
		}
	}
	// Opening and closing text count toward the budget as well as records.
	page, err := s.ScalarHistory(t.Context(), "state", ts, maxPointTime, nil)
	if !errors.Is(err, dynamic.ErrRangeLimit) || !reflect.DeepEqual(page, HistoryPage{}) {
		t.Errorf("got %d records, err=%v", len(page.Records), err)
	}
}
