package store

import (
	"context"
	"errors"
	"maps"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/osmetrics"
)

var (
	osHostA = strings.Repeat("a", 64)
	osHostB = strings.Repeat("b", 64)
)

func osBatch(id string, at time.Time, frames ...osmetrics.Frame) osmetrics.Batch {
	for i := range frames {
		frames[i].Timestamp = at
	}
	return osmetrics.Batch{Host: osmetrics.Identity{ID: id}, Timestamp: at, Frames: frames}
}

func osFrames(t *testing.T, db *Segments, id, group string, from, to time.Time) []osmetrics.Frame {
	t.Helper()
	var got []osmetrics.Frame
	mustSegment(t, db.VisitOS(t.Context(), id, group, from, to, func(f osmetrics.Frame) error { got = append(got, f); return nil }))
	return got
}

func TestOSFrameIsolationAndOverlap(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	ctx := t.Context()
	at := time.Unix(101, 123).UTC()
	later := at.Add(time.Second)
	cpu := func(v float64) osmetrics.Frame {
		return osmetrics.Frame{Group: "cpu", Values: map[string]float64{"cpu.user": v}}
	}
	mustSegment(t, db.WriteOS(ctx, osBatch(osHostA, at, cpu(99))))
	mustSegment(t, db.WriteOS(ctx, osBatch(osHostA, later, osmetrics.Frame{Group: "cpu"})))
	mustSegment(t, db.rotate(ctx))
	mustSegment(t, db.WriteOS(ctx, osBatch(osHostB, at, cpu(88))))
	devices := map[string]float64{"vdb Read": 0, "vda Read": 10, "vda Write": 7}
	mustSegment(t, db.WriteOS(ctx, osBatch(osHostA, at, cpu(0), osmetrics.Frame{Group: "io", Families: map[string]map[string]float64{"io.traffic": devices}})))
	got := osFrames(t, db, osHostA, "cpu", at, later)
	if len(got) != 2 || got[0].Timestamp != at || got[1].Timestamp != later || len(got[1].Values) != 0 || got[0].Group != "cpu" {
		t.Fatalf("CPU history %+v", got)
	}
	if v, ok := got[0].Values["cpu.user"]; !ok || v != 0 || len(got[0].Values) != 1 {
		t.Fatalf("CPU zero or gap lost: %+v", got[0])
	}
	if got := osFrames(t, db, osHostB, "cpu", at, later); len(got) != 1 || got[0].Values["cpu.user"] != 88 {
		t.Fatalf("second host %+v", got)
	}
	if got := osFrames(t, db, osHostA, "io", at, at); len(got) != 1 || !maps.Equal(got[0].Families["io.traffic"], devices) {
		t.Fatalf("device set %+v", got)
	}
	if got := osFrames(t, db, osHostA, "io", later, later); len(got) != 0 {
		t.Fatalf("range leak %+v", got)
	}
}

func TestOSBatchAtomicAndBounded(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	at := time.Unix(123, 0)
	before := db.LogicalUsage()
	tooMany := make(map[string]float64)
	for i := range 513 {
		tooMany[string(rune(1000+i))] = 1
	}
	for _, bad := range []osmetrics.Frame{
		{Group: "memory", Values: map[string]float64{"memory.free": math.NaN()}},
		{Group: "cpu"},
		{Group: "network", Families: map[string]map[string]float64{"network.traffic": tooMany}},
		{Group: "io", Families: map[string]map[string]float64{"io.utilization": {strings.Repeat("a", 257): 1}}},
		{Group: "unknown"},
	} {
		if db.WriteOS(t.Context(), osBatch(osHostA, at, osmetrics.Frame{Group: "cpu"}, bad)) == nil {
			t.Errorf("accepted invalid %s frame", bad.Group)
		}
	}
	if got := osFrames(t, db, osHostA, "cpu", at, at); len(got) != 0 || !maps.Equal(before, db.LogicalUsage()) || db.growth != 0 {
		t.Fatalf("partial batch published: %+v", got)
	}
}

func TestOSCancellation(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	at := time.Unix(123, 0)
	b := osBatch(osHostA, at, osmetrics.Frame{Group: "memory", Values: map[string]float64{"swap.used": 0}})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := db.WriteOS(ctx, b); !errors.Is(err, context.Canceled) || db.growth != 0 {
		t.Fatalf("cancelled publish: %v", err)
	}
	mustSegment(t, db.WriteOS(t.Context(), b))
	err := db.VisitOS(ctx, osHostA, "memory", at, at, func(osmetrics.Frame) error { t.Fatal("visit after cancel"); return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled read: %v", err)
	}
	stop := errors.New("stop reading")
	err = db.VisitOS(t.Context(), osHostA, "memory", at, at, func(osmetrics.Frame) error { return stop })
	if !errors.Is(err, stop) {
		t.Fatalf("visitor error: %v", err)
	}
}

func TestOSCorruptFamilyOrder(t *testing.T) {
	// Two keys out of order in the first network family, then two empty families.
	data := []byte{2, 0, 1, 0, 'b', 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 'a', 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if err := decodeOSFrame(data, &osmetrics.Frame{Group: "network"}); err == nil {
		t.Fatal("accepted an unsorted family")
	}
}
