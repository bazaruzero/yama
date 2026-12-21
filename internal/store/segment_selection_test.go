package store

import (
	"context"
	"testing"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
)

// Tests that exercise file lifetime directly capture all generations.
func (s *Segments) snapshot(ctx context.Context) (*segmentView, error) {
	return s.snapshotFor(ctx, nil, minPointTime, maxPointTime, true)
}

func TestHistoricalReadAllowsRotation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		other  bool
		active int
	}{
		{"different time", false, 3},
		{"different source", true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db, a, w := hkFixture(t, config.HousekeepingConfig{}, 1, 2)
			writer := a
			if tc.other {
				var err error
				writer, err = db.ForSource(newTestSource(t, "beta"))
				mustSegment(t, err)
			}
			mustSegment(t, writer.Write(Point{Name: "n", Type: "gauge", Timestamp: hkTime(tc.active)}))
			err := a.VisitPoints(ctx, "n", hkTime(2), hkTime(2), func(p Point) error {
				if p.Value != 2 {
					t.Fatalf("unexpected historical point: %+v", p)
				}
				if err := db.rotate(ctx); err != nil {
					return err
				}
				_, err := w.retire(ctx, db.cat.Closed[0], nil)
				return err
			})
			mustSegment(t, err)
			if db.cat.Active != 4 || db.cat.Pending != nil || len(db.cat.Closed) != 2 {
				t.Fatal("historical visitor blocked unrelated rotation or removal")
			}
		})
	}
}

func TestSparseComparisonsSkipUnrelatedSegments(t *testing.T) {
	ctx := t.Context()
	db, a, _ := hkFixture(t, config.HousekeepingConfig{})
	role := Point{Name: "role", Type: "text", Text: "primary", Timestamp: hkTime(1)}
	waits := dynamic.Snapshot{Timestamp: hkTime(1), ValueType: dynamic.Gauge, Observations: []dynamic.Observation{{Key: "io", Value: 1}}}
	mustSegment(t, a.Write(role))
	mustSegment(t, a.WriteSnapshot(ctx, "waits", waits))
	mustSegment(t, db.rotate(ctx))
	for i := 2; i <= 6; i++ {
		mustSegment(t, a.Write(Point{Name: "n", Type: "gauge", Timestamp: hkTime(i)}))
		mustSegment(t, db.rotate(ctx))
	}
	mustSegment(t, db.Close())
	db = openTemporary(t, db.dir)
	mustSegment(t, db.StartLogicalUsage(ctx))
	a, err := db.ForSource(a.Source())
	mustSegment(t, err)
	poll := func(limit uint64) {
		t.Helper()
		for i := 10; i < 13; i++ {
			role.Timestamp, waits.Timestamp = hkTime(i), hkTime(i)
			before := db.pool.clock
			n, err := a.WriteGroupCount(ctx, Group{
				Points:    []GroupPoint{{role, true}},
				Snapshots: []GroupSnapshot{{"waits", waits, true}},
			})
			mustSegment(t, err)
			if n != 0 || db.growth != 0 {
				t.Fatal("repeated sparse values were stored")
			}
			if used := db.pool.clock - before; used > limit {
				t.Errorf("poll borrowed %d historical handles, want at most %d", used, limit)
			}
		}
	}
	poll(2)
	_, err = db.housekeeper(nil).retire(ctx, db.cat.Closed[0], nil)
	mustSegment(t, err)
	poll(0)
}
