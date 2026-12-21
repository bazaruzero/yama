package store

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/selfmon"
)

func TestSegmentRanges(t *testing.T) {
	ctx := t.Context()
	db, err := OpenSegments(t.TempDir(), config.HousekeepingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	single, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer single.Close()
	descriptor := newTestSource(t, "alpha")
	reference := requireSource(t, single, descriptor)
	scoped, err := db.ForSource(descriptor)
	if err != nil {
		t.Fatal(err)
	}
	other, err := db.ForSource(newTestSource(t, "beta"))
	if err != nil {
		t.Fatal(err)
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	at := func(i int) time.Time { return time.Unix(1700000000+int64(i), 0).UTC() }
	write := func(i int, value float64, text string) {
		p := Point{Name: "test", Type: "gauge", Timestamp: at(i), Value: value}
		if text != "" {
			p.Type = "text"
			p.Text = text
		}
		check(scoped.Write(p))
		check(reference.Write(p))
	}
	for i := 0; i < 620; i += 2 {
		write(i, float64(i), "")
	}
	check(other.Write(Point{Name: "test", Type: "counter", Value: 555, Timestamp: at(1)}))
	write(602, 0, "old")
	write(600, 0, "original")
	check(db.rotate(ctx))
	for i := 1; i < 620; i += 2 {
		write(i, float64(i), "")
	}
	write(602, 4321, "")
	write(600, 0, "new")
	check(db.rotate(ctx))
	write(9, 42, "")
	write(10, 0, "a")
	for _, r := range [][2]int{{-1, 700}, {9, 10}, {300, 570}, {0, 0}, {620, 700}, {300, 10}} {
		from, to := at(r[0]), at(r[1])
		want, err := reference.Query("test", from, to)
		check(err)
		got, err := scoped.Query("test", from, to)
		check(err)
		if !reflect.DeepEqual(want, got) {
			t.Fatalf("range %v: got %d numeric values, want %d with identical order and replacements", r, len(got), len(want))
		}
		var haveStrings, wantStrings []Point
		check(scoped.VisitText(ctx, "test", from, to, func(p Point) error { haveStrings = append(haveStrings, p); return nil }))
		check(reference.VisitText(ctx, "test", from, to, func(p Point) error { wantStrings = append(wantStrings, p); return nil }))
		if !reflect.DeepEqual(haveStrings, wantStrings) {
			t.Fatalf("text %v: %v vs %v", r, haveStrings, wantStrings)
		}
	}
	var cursor *HistoryCursor
	for {
		want, err := reference.ScalarHistory(ctx, "test", at(-1), at(700), cursor)
		check(err)
		got, err := scoped.ScalarHistory(ctx, "test", at(-1), at(700), cursor)
		check(err)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("cursor=%v: got %+v want %+v", cursor, got, want)
		}
		cursor = got.Next
		if cursor == nil {
			break
		}
	}
	for _, i := range []int{-1, 0, 9, 10, 600, 602, 700} {
		want, exists, err := reference.LatestAt("test", at(i))
		check(err)
		got, ok, err := scoped.LatestAt("test", at(i))
		check(err)
		if got != want || ok != exists {
			t.Fatalf("latest at %d: %+v %v want %+v %v", i, got, ok, want, exists)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	n := 0
	err = scoped.VisitPoints(cancelled, "test", at(0), at(619), func(p Point) error { n++; cancel(); return nil })
	if n != 1 || !errors.Is(err, context.Canceled) {
		t.Fatalf("visits=%d err=%v", n, err)
	}
}

func TestSegmentSelfAndSnapshots(t *testing.T) {
	ctx := t.Context()
	db, err := OpenSegments(t.TempDir(), config.HousekeepingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	single, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer single.Close()
	d := newTestSource(t, "alpha")
	requireSource(t, single, d)
	scoped, err := db.ForSource(d)
	if err != nil {
		t.Fatal(err)
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	at := func(i int) time.Time { return time.Unix(1700000000+int64(i), 0).UTC() }
	for i := 0; i < 6; i++ {
		if i == 0 || i == 4 {
			l := selfmon.Launch{Started: at(i)}
			check(db.WriteSelfLaunch(l))
			check(single.WriteSelfLaunch(l))
		}
		m := map[string]float64{"connected": 0}
		if i == 5 {
			m["connected"] = 1
		}
		check(db.WriteSelfSample(at(i), m))
		check(single.WriteSelfSample(at(i), m))
		sizes := map[string]int64{selfmon.SelfStorage: 1, d.ID: int64(i)}
		check(db.WriteUsageSample(at(i), sizes))
		check(single.WriteUsageSample(at(i), sizes))
		snap := dynamic.Snapshot{Timestamp: at(5 - i), ValueType: dynamic.Gauge}
		if i%2 == 0 {
			snap.Observations = []dynamic.Observation{{Key: "row", Value: float64(i)}}
		}
		check(scoped.WriteSnapshot(ctx, "family", snap))
		if i != 5 {
			check(db.rotate(ctx))
		}
	}
	for _, name := range []string{"connected", selfmon.StorageBySource} {
		for _, r := range [][2]int{{0, 5}, {1, 3}, {2, 4}, {0, 2}} {
			from, to := at(r[0]).Add(time.Millisecond), at(r[1])
			want, err := single.SelfHistory(ctx, from, to, at(-1), []string{name})
			check(err)
			got, err := db.SelfHistory(ctx, from, to, at(-1), []string{name})
			check(err)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s %v: got %+v want %+v", name, r, got, want)
			}
		}
	}
	n := 0
	check(scoped.VisitSnapshots(ctx, "family", at(0), at(5), func(s dynamic.Snapshot) error {
		if !s.Timestamp.Equal(at(n)) || len(s.Observations) != n%2 {
			t.Fatalf("snapshot %d: %+v", n, s)
		}
		n++
		return nil
	}))
	if n != 6 {
		t.Fatalf("snapshots=%d", n)
	}
}

func TestSegmentSnapshotBudget(t *testing.T) {
	db, err := OpenSegments(t.TempDir(), config.HousekeepingConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	scoped, err := db.ForSource(newTestSource(t, "alpha"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i <= dynamic.MaxCategories; i += dynamic.MaxRows {
		if i > 0 {
			if err := db.rotate(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		snap := dynamic.Snapshot{Timestamp: time.Unix(int64(i), 0), ValueType: dynamic.Gauge}
		for j := i; j <= dynamic.MaxCategories && j < i+dynamic.MaxRows; j++ {
			snap.Observations = append(snap.Observations, dynamic.Observation{Key: fmt.Sprintf("key-%d", j)})
		}
		if err := scoped.WriteSnapshot(t.Context(), "series", snap); err != nil {
			t.Fatal(err)
		}
	}
	err = scoped.VisitSnapshots(t.Context(), "series", minPointTime, maxPointTime, func(dynamic.Snapshot) error { return nil })
	if !errors.Is(err, dynamic.ErrRangeLimit) {
		t.Fatalf("category cap reset at rotation: %v", err)
	}
}

func TestSegmentViewSnapshot(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	ctx := t.Context()
	d := newTestSource(t, "db")
	scoped, err := db.ForSource(d)
	mustSegment(t, err)
	p := Point{Name: "metric", Timestamp: time.Unix(1, 0), Value: 1, Type: "gauge"}
	mustSegment(t, scoped.Write(p))
	mustSegment(t, db.rotate(ctx))
	p.Timestamp = time.Unix(2, 0)
	mustSegment(t, scoped.Write(p))
	view, err := db.snapshot(ctx)
	mustSegment(t, err)
	defer view.close()
	p.Value = 2
	mustSegment(t, scoped.Write(p))
	if err := db.rotate(ctx); !errors.Is(err, errSegmentPinned) {
		t.Fatalf("rotation under live transaction: %v", err)
	}
	got, found, err := view.latest(ctx, p.Name, scoped.scalarPrefixes(p.Name), p.Timestamp, 1024)
	if err != nil || !found || got.Value != 1 {
		t.Fatalf("captured snapshot: %+v %v", got, err)
	}
	got, found, err = scoped.Latest(p.Name)
	if err != nil || !found || got.Value != 2 {
		t.Fatalf("fresh snapshot: %+v %v", got, err)
	}
}
