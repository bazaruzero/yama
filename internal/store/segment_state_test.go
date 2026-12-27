package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func TestSegmentState(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	ctx := t.Context()
	a, err := db.ForSource(newTestSource(t, "alpha"))
	mustSegment(t, err)
	b, err := db.ForSource(newTestSource(t, "beta"))
	mustSegment(t, err)
	at := time.Unix(101, 0).UTC()
	p := Point{Timestamp: at, Name: "metric", Type: "gauge", Value: 1}
	mustSegment(t, a.Write(p))
	mustSegment(t, b.Write(p))
	mustSegment(t, a.Write(Point{Timestamp: at, Name: p.Name, Type: "text", Text: "text"}))
	mustSegment(t, a.WriteSnapshot(ctx, p.Name, dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge}))
	mustSegment(t, db.WriteSelfSample(at, map[string]float64{"connected": 1}))
	mustSegment(t, db.rotate(ctx))
	p.Timestamp = at.Add(-time.Second)
	mustSegment(t, a.Write(p))
	p.Timestamp = at
	p.Value = 2
	mustSegment(t, b.Write(p))
	mustSegment(t, db.rotate(ctx))
	first := db.cat.Closed[0].ID
	second := db.cat.Closed[1].ID
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := db.predecessors(cancelled, first, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled lookup: %v", err)
	}
	prior, err := db.predecessors(ctx, first, nil)
	mustSegment(t, err)
	next, err := db.predecessors(ctx, second, prior)
	mustSegment(t, err)
	if len(next) != 3 || len(prior) != 3 {
		t.Fatalf("expected only two scalars and an empty family: %+v", next)
	}
	for _, state := range next {
		if state.Name != p.Name || state.At != at.UnixNano() {
			t.Fatalf("bad predecessor %+v", state)
		}
		switch state.Prefix[len(state.Prefix)-1] {
		case pointKind:
			if state.Generation != second || seriesOwner(string(state.Prefix)) != b.Source().ID {
				t.Fatal("wrong numeric predecessor")
			}
		case textKind:
			if state.Generation != first || string(state.Value) != "text" {
				t.Fatal("late scalar replaced newer text")
			}
		case dynamicSnapshotKind:
			if state.Generation != first {
				t.Fatal("wrong snapshot")
			}
		default:
			t.Fatal("retained non-metric state")
		}
	}
	for _, state := range prior {
		if state.Generation != first {
			t.Fatal("overwrote an existing view")
		}
	}
}
