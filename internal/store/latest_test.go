package store

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	badger "github.com/dgraph-io/badger/v4"
)

func TestLatestTextSurvivesReopenAndKeepsExactChanges(t *testing.T) {
	dir := t.TempDir()
	desc := newTestSource(t, "first")
	db, err := OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := time.Unix(0, -1).UTC()
	p := Point{Name: "state", Type: "text", Timestamp: first}
	if err := requireSource(t, db, desc).Write(p); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := requireSource(t, db, desc)
	other := requireSource(t, db, newTestSource(t, "second"))
	if _, found, err := other.Latest(p.Name); err != nil || found {
		t.Fatalf("other source found=%v err=%v", found, err)
	}
	p.Timestamp = first.Add(time.Second)
	for _, scope := range []*ScopedStore{s, other} {
		if err := scope.WriteIfChanged(p); err != nil {
			t.Fatal(err)
		}
	}
	requireLatest(t, other, p)
	if got, found, err := s.Latest(p.Name); err != nil || !found || !got.Timestamp.Equal(first) || got.Text != "" || got.Type != "text" {
		t.Fatalf("after repeat: %+v found=%v err=%v", got, found, err)
	}
	for _, value := range []string{"OK", "OK ", ""} {
		p.Timestamp = p.Timestamp.Add(time.Second)
		p.Text = value
		if err := s.WriteIfChanged(p); err != nil {
			t.Fatal(err)
		}
		requireLatest(t, s, p)
	}
	p.Timestamp = p.Timestamp.Add(time.Second)
	if err := s.Write(p); err != nil {
		t.Fatal(err)
	}
	requireLatest(t, s, p)
	requirePoints(t, s, p.Name, minPointTime, maxPointTime, nil)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenBadger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	s = requireSource(t, reopened, desc)
	requireLatest(t, s, p)
	for _, tc := range []struct {
		to   time.Time
		ts   time.Time
		text string
	}{
		{first.Add(time.Second), first, ""},
		{first.Add(3*time.Second - 1), first.Add(2 * time.Second), "OK"},
		{first.Add(3 * time.Second), first.Add(3 * time.Second), "OK "},
		{maxPointTime.Add(1), p.Timestamp, ""},
	} {
		want := Point{Name: p.Name, Type: "text", Timestamp: tc.ts, Text: tc.text}
		if got, found, err := s.LatestAt(p.Name, tc.to); err != nil || !found || got != want {
			t.Errorf("through %v: got %+v found=%v err=%v, want %+v", tc.to, got, found, err, want)
		}
	}
	for _, to := range []time.Time{minPointTime.Add(-1), first.Add(-1)} {
		if _, found, err := s.LatestAt(p.Name, to); err != nil || found {
			t.Errorf("through %v: found=%v err=%v", to, found, err)
		}
	}
	var got, want []Point
	for _, tc := range []struct {
		offset time.Duration
		text   string
	}{{0, ""}, {2, "OK"}, {3, "OK "}, {4, ""}, {5, ""}} {
		want = append(want, Point{Name: p.Name, Type: "text", Timestamp: first.Add(tc.offset * time.Second), Text: tc.text})
	}
	err = s.VisitText(t.Context(), p.Name, minPointTime.Add(-1), maxPointTime.Add(1), func(p Point) error {
		got = append(got, p)
		return nil
	})
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("reopened text history=%+v err=%v, want %+v", got, err, want)
	}
}

func TestTextHistoryStopsOnCancellationOrCorruption(t *testing.T) {
	db, s := newSnapshotStore(t)
	for i := range 2 {
		if err := s.Write(Point{Name: "state", Type: "text", Timestamp: time.Unix(0, int64(i)), Text: "ok"}); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	visits := 0
	err := s.VisitText(ctx, "state", minPointTime, maxPointTime, func(Point) error {
		visits++
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || visits != 1 {
		t.Errorf("canceled after first point: visits=%d err=%v", visits, err)
	}
	prefix := s.metricPrefix("state")
	for _, tc := range []struct{ key, value []byte }{
		{scopedRecordKey(prefix, metricNameKind), []byte("other")},
		{pointKey(append(prefix, textKind), time.Unix(0, 0), signedTimeMask), []byte{0xff}},
	} {
		if err := db.db.Update(func(txn *badger.Txn) error {
			if err := txn.Set(scopedRecordKey(prefix, metricNameKind), []byte("state")); err != nil {
				return err
			}
			return txn.Set(tc.key, tc.value)
		}); err != nil {
			t.Fatal(err)
		}
		err := s.VisitText(t.Context(), "state", minPointTime, maxPointTime, func(Point) error {
			t.Fatal("returned corrupt data")
			return nil
		})
		if err == nil {
			t.Error("ignored corrupt text history")
		}
	}
}

func TestLatestTieUsesLastSavedType(t *testing.T) {
	_, s := newSnapshotStore(t)
	ts := time.Unix(0, 1).UTC()
	number := Point{Name: "x", Type: "gauge", Timestamp: ts}
	text := Point{Name: "x", Type: "text", Text: "0", Timestamp: ts}
	for _, p := range []Point{number, text, number} {
		if err := s.WriteIfChanged(p); err != nil {
			t.Fatal(err)
		}
		requireLatest(t, s, p)
		if got, found, err := s.LatestAt(p.Name, ts); err != nil || !found || got != p {
			t.Errorf("tie: got %+v found=%v err=%v, want %+v", got, found, err, p)
		}
	}
}

func TestWriteIfChangedSkipsRepeatedNaN(t *testing.T) {
	db, s := newSnapshotStore(t)
	first := time.Unix(0, 1).UTC()
	p := Point{Name: "x", Type: "gauge", Timestamp: first, Value: math.NaN()}
	if err := s.WriteIfChanged(p); err != nil {
		t.Fatal(err)
	}
	before := db.db.MaxVersion()
	p.Timestamp = first.Add(time.Second)
	if err := s.WriteIfChanged(p); err != nil {
		t.Fatal(err)
	}
	if db.db.MaxVersion() != before {
		t.Fatal("repeated NaN committed a write")
	}
	if got, found, err := s.Latest(p.Name); err != nil || !found || !math.IsNaN(got.Value) || got.Timestamp != first {
		t.Fatalf("latest=%+v found=%v err=%v", got, found, err)
	}
}

func TestWriteIfChangedKeepsNumericTransitionsAcrossTypes(t *testing.T) {
	db, s := newSnapshotStore(t)
	var history []Point
	var latest Point
	for i, tc := range []struct {
		typ     string
		value   float64
		text    string
		changed bool
	}{
		{"gauge", 0, "", true},
		{"gauge", math.Copysign(0, -1), "", false},
		{"gauge", 1, "", true},
		{"gauge", 1, "", false},
		{"gauge", 0, "", true},
		{"counter", 0, "", true},
		{"text", 0, "0", true},
		{"counter", 0, "", true},
	} {
		p := Point{Name: "x", Type: tc.typ, Value: tc.value, Text: tc.text, Timestamp: time.Unix(0, int64(i)).UTC()}
		before := db.db.MaxVersion()
		if err := s.WriteIfChanged(p); err != nil {
			t.Fatal(err)
		}
		if !tc.changed && db.db.MaxVersion() != before {
			t.Fatal("unchanged point committed a write")
		}
		if tc.changed {
			latest = p
			if p.Type != "text" {
				history = append(history, p)
			}
		}
		requireLatest(t, s, latest)
	}
	requirePoints(t, s, "x", minPointTime, maxPointTime, history)
}

func requireLatest(t *testing.T, s *ScopedStore, want Point) {
	t.Helper()
	if got, found, err := s.Latest(want.Name); err != nil || !found || got != want {
		t.Fatalf("latest=%+v found=%v err=%v want %+v", got, found, err, want)
	}
}

func TestLatestCorruptionBlocksConditionalWrite(t *testing.T) {
	db, s := newSnapshotStore(t)
	p := Point{Name: "x", Type: "gauge", Timestamp: time.Unix(0, 1).UTC()}
	if err := s.Write(p); err != nil {
		t.Fatal(err)
	}
	key := pointKey(append(s.metricPrefix(p.Name), pointKind), p.Timestamp, signedTimeMask)
	if err := db.db.Update(func(txn *badger.Txn) error { return txn.Set(key, []byte("bad")) }); err != nil {
		t.Fatal(err)
	}
	p.Timestamp = p.Timestamp.Add(time.Second)
	if err := s.WriteIfChanged(p); err == nil {
		t.Fatal("ignored corrupt reading")
	}
	if _, _, err := s.Latest(p.Name); err == nil {
		t.Fatal("replaced corrupt reading")
	}
}
