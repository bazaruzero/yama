package store

import (
	"context"
	"maps"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/selfmon"
)

func TestOSUsageRecovery(t *testing.T) {
	for _, withOS := range []bool{false, true} {
		name := "legacy"
		if withOS {
			name = "os"
		}
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			db := openTemporary(t, t.TempDir())
			sql, err := db.ForSource(newTestSource(t, "alpha"))
			mustSegment(t, err)
			mustSegment(t, sql.Write(Point{Timestamp: hkTime(1), Name: "cpu.user", Type: "gauge", Value: 5}))
			mustSegment(t, db.WriteSelfSample(hkTime(1), nil))
			mustSegment(t, db.CheckpointUsage(hkTime(1), true))
			before := db.LogicalUsage()
			b := osBatch(osHostA, hkTime(2), osmetrics.Frame{Group: "cpu"})
			if withOS {
				mustSegment(t, db.WriteOS(ctx, b))
				totals := db.LogicalUsage()
				if totals[selfmon.OSStorage] <= 0 || totals[selfmon.SelfStorage] != before[selfmon.SelfStorage] || totals[sql.Source().ID] != before[sql.Source().ID] || len(totals) != 3 {
					t.Fatalf("owners mixed: %v vs %v", totals, before)
				}
			}
			bytes := db.LogicalUsage()[selfmon.OSStorage]
			mustSegment(t, db.CheckpointUsage(hkTime(2), true))
			mustSegment(t, db.rotate(ctx))
			if withOS {
				mustSegment(t, db.WriteOS(ctx, osBatch(osHostB, hkTime(3), osmetrics.Frame{Group: "cpu"})))
			}
			mustSegment(t, db.WriteSelfSample(hkTime(3), nil))
			want := db.LogicalUsage()
			if want[selfmon.OSStorage] != 2*bytes {
				t.Fatalf("double count after rotation: %v", want)
			}
			// Leave an uncheckpointed tail like an interrupted run.
			mustSegment(t, db.active.Close())
			mustSegment(t, db.lock.Close())
			db.closed = true
			db = openTemporary(t, db.dir)
			if db.LogicalUsage() != nil {
				t.Fatal("partial totals exposed")
			}
			mustSegment(t, db.StartLogicalUsage(ctx))
			if !maps.Equal(db.LogicalUsage(), want) {
				t.Fatalf("replay: %v, want %v", db.LogicalUsage(), want)
			}
			h, err := db.SelfHistory(ctx, hkTime(1), hkTime(3), hkTime(1), []string{selfmon.StorageBySource})
			mustSegment(t, err)
			col, present := h.Series[selfmon.OSStorage]
			if present != withOS || len(h.Sources) != 1 || withOS && (len(col) != 2 || col[0] != nil || col[1] == nil || *col[1] != float64(bytes)/(1<<20)) {
				t.Fatalf("usage history %+v", h)
			}
			if withOS {
				for _, id := range []string{osHostA, osHostB} {
					if got := osFrames(t, db, id, "cpu", hkTime(1), hkTime(3)); len(got) != 1 {
						t.Fatalf("recovered frames %+v", got)
					}
				}
			}
		})
	}
}

func TestOSUsageSizeAndDepth(t *testing.T) {
	db, _, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1000, Retention: 90 * time.Second})
	db.EnableHousekeepingMonitoring()
	ctx := t.Context()
	for _, i := range []int{5, 11} {
		mustSegment(t, db.WriteOS(ctx, osBatch(osHostA, hkTime(i), osmetrics.Frame{Group: "network"})))
	}
	first, ok := db.sampleSegments(ctx, db.now(), map[string]float64{})
	if !ok || !first.Equal(hkTime(11)) {
		t.Fatalf("depth boundary: %v %v", first, ok)
	}
	mustSegment(t, db.rotate(ctx))
	mustSegment(t, db.WriteOS(ctx, osBatch(osHostA, hkTime(12), osmetrics.Frame{Group: "network"})))
	before := db.LogicalUsage()[selfmon.OSStorage]
	w.measure = func(context.Context, string) (int64, error) {
		if len(db.cat.Closed) > 0 {
			return 1100, nil
		}
		return 900, nil
	}
	mustSegment(t, w.check(ctx, db.now()))
	if after := db.LogicalUsage()[selfmon.OSStorage]; after <= 0 || 3*after != before {
		t.Fatalf("retired frame bytes: before %d after %d", before, after)
	}
	got := osFrames(t, db, osHostA, "network", hkTime(1), hkTime(20))
	if len(got) != 1 || got[0].Timestamp != hkTime(12) {
		t.Fatalf("retained frames: %+v", got)
	}
}
