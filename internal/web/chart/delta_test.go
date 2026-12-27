package chart

import (
	"maps"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
)

func deltaOpts() Options {
	return Options{From: winFrom, To: deltaTime(25), Delta: true}
}

func deltaTime(s int) time.Time { return winFrom.Add(time.Duration(s) * time.Second) }

func TestDeltaObservedPairs(t *testing.T) {
	opts := deltaOpts()
	var points []agent.Point
	for i, s := range []int{0, 5, 15, 20, 25} {
		points = append(points, agent.Point{Timestamp: deltaTime(s), Value: []float64{7, 8, 10, 0, 0}[i]})
	}
	series := []Series{{Name: "db.events", Points: points}}
	for _, mode := range []string{"line", "column", "area", "stack"} {
		t.Run(mode, func(t *testing.T) {
			render := Render
			opts.Columns = mode == "column" || mode == "stack"
			opts.StackedArea = mode == "area"
			if opts.StackedArea || mode == "stack" {
				render = RenderMetricStack
			}
			view := render(series, opts)
			hits := stackedClass(stackedNodes(t, view.Chart), "hit")
			if len(hits) != 3 {
				t.Fatalf("got %d counts, want 3", len(hits))
			}
			for i, pair := range []struct {
				start, end int
				value      string
			}{{0, 5, "1"}, {5, 15, "2"}, {20, 25, "0"}} {
				a := hits[i].attrs
				start, end := utcTimestamp(deltaTime(pair.start)), utcTimestamp(deltaTime(pair.end))
				if a["data-observed-start"] != start || a["data-time"] != end || a["data-value"] != pair.value || !strings.Contains(a["aria-label"], start+" to "+end) {
					t.Errorf("wrong pair %v", a)
				}
			}
			for _, want := range []string{"current 0", "min 0", "max 2", "mean 1.00"} {
				if !strings.Contains(view.Legend, ">"+want+"<") {
					t.Errorf("missing %q in %s", want, view.Legend)
				}
			}
		})
	}
	opts.From = deltaTime(15)
	for _, view := range []View{Render(series, opts), RenderMetricStack(series, opts)} {
		if !strings.Contains(view.Chart, ">No earlier valid deltas</text>") {
			t.Error("coverage note should describe unavailable deltas despite earlier samples")
		}
	}
	if hits := stackedClass(stackedNodes(t, Render(series, opts).Chart), "hit"); len(hits) != 1 || hits[0].attrs["data-value"] != "0" {
		t.Errorf("zoom counts %v", hits)
	}
	opts.From = winFrom
	opts.To = deltaTime(20)
	if !strings.Contains(Render(series, opts).Legend, `class="legend-current">—<`) {
		t.Error("reset showed stale current")
	}
}

func TestDeltaInvalidPairs(t *testing.T) {
	for _, points := range [][]agent.Point{
		{{Timestamp: winFrom, Value: 0}, {Timestamp: winFrom, Value: 1}},
		{{Timestamp: deltaTime(1), Value: 1}, {Timestamp: winFrom, Value: 2}},
		{{Timestamp: winFrom, Value: -math.MaxFloat64}, {Timestamp: deltaTime(1), Value: math.MaxFloat64}},
	} {
		if Render([]Series{{Name: "events", Points: points}}, deltaOpts()).Chart != "" {
			t.Errorf("accepted invalid pair %v", points)
		}
	}
}

func TestDeltaFamily(t *testing.T) {
	for _, family := range []string{"tx", "db.tx"} {
		for _, mode := range []string{"line", "area", "columns"} {
			t.Run(family+mode, func(t *testing.T) {
				opts := deltaOpts()
				opts.FamilyLines = mode == "line"
				opts.Columns = mode == "columns"
				p := NewDynamicPlot(family, nil, opts)
				for i, s := range rateHistory() {
					if i == 4 {
						p.AddReset(lineSnapshot(s.Timestamp, dynamic.Gauge, dynamic.Observation{Key: "A", Value: float64(s.Timestamp.Unix())}))
					}
					p.Add(s)
				}
				view := p.Render(t.Context())
				got := map[string]string{}
				for _, hit := range stackedClass(stackedNodes(t, view.Chart), "hit") {
					a := hit.attrs
					got[a["data-series"]+a["data-time"]] = a["data-observed-start"] + " " + a["data-value"]
				}
				at := func(s int) string { return utcTimestamp(deltaTime(s)) }
				want := map[string]string{"A" + at(5): at(0) + " 25", "A" + at(15): at(5) + " 30", "B" + at(5): at(0) + " 0", "B" + at(25): at(20) + " 5"}
				if !maps.Equal(got, want) {
					t.Fatalf("family counts %v, want %v", got, want)
				}
				assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
					{Key: "A", Min: "min 25", Max: "max 30", Mean: "mean 27.50"},
					{Key: "B", Latest: "5", Min: "min 0", Max: "max 5", Mean: "mean 2.50"},
				})
			})
		}
	}
	gauge := lineSnapshot(winFrom, dynamic.Gauge, dynamic.Observation{Key: "A", Value: 1})
	if v := RenderStacked("tx", []dynamic.Snapshot{gauge}, nil, deltaOpts()); !strings.Contains(v.Message, "counter family") {
		t.Errorf("unexpected gauge state %q", v.Message)
	}
	p := NewDynamicPlot("tx", nil, deltaOpts())
	p.AddReset(rateHistory()[0])
	if !strings.Contains(p.Render(t.Context()).Message, "gauge reset") {
		t.Error("accepted counter reset source")
	}
}

func TestDeltaDensePartialSums(t *testing.T) {
	opts := deltaOpts()
	opts.To = deltaTime(4000) // Two-second intervals.
	var points []agent.Point
	p := NewDynamicPlot("tx", nil, opts)
	for i := 0; i < 3006; i++ {
		at := deltaTime(i)
		v := 0.0
		if i < 6 {
			at = winFrom.Add(time.Duration(i) * 500 * time.Millisecond)
			v = []float64{7, 8, 10, 0, 0, 0}[i]
		}
		points = append(points, agent.Point{Timestamp: at, Value: v})
		p.Add(lineSnapshot(at, dynamic.Counter, dynamic.Observation{Key: "A", Value: v}))
	}
	series := []Series{{Name: "events", Points: points}}
	for _, v := range []View{Render(series, opts), RenderMetricStack(series, opts), p.Render(t.Context())} {
		hits := stackedClass(stackedNodes(t, v.Chart), "hit")
		if len(hits) < 3 || !strings.Contains(v.Chart, `data-aggregation="sum"`) {
			t.Error("missing sums")
			continue
		}
		a, b, c := hits[0].attrs, hits[1].attrs, hits[2].attrs
		if a["data-value"] != "3" || a["data-partial"] != "true" || !strings.Contains(a["aria-label"], "partial sum 3") || b["data-value"] != "0" || b["data-partial"] != "" || c["data-interval-start"] != utcTimestamp(deltaTime(6)) {
			t.Errorf("unexpected buckets %v %v %v", a, b, c)
		}
		if !strings.Contains(v.Legend, ">max 2<") {
			t.Error("legend lost original pairs")
		}
	}
}

func TestDeltaMergedFamilyCoverage(t *testing.T) {
	opts := deltaOpts()
	opts.To = deltaTime(6000)
	opts.FamilyLines = true
	p := NewDynamicPlot("tx", nil, opts)
	// 17 keys over 3000 occupied buckets force merging pairs of buckets.
	for i := 0; i < 3001; i++ {
		var observations []dynamic.Observation
		for key := 'A'; key <= 'Q'; key++ {
			if i == 3 && key == 'A' {
				continue
			}
			observations = append(observations, dynamic.Observation{Key: string(key), Value: float64(i)})
		}
		p.Add(lineSnapshot(deltaTime(2*i), dynamic.Counter, observations...))
	}
	// A disappears at 6s and returns at 8s. Both buckets have one valid contribution.
	frames, _, _ := p.plot.result()
	if len(frames) != 1500 {
		t.Fatalf("unexpected merged bucket count %d", len(frames))
	}
	hits := stackedClass(stackedNodes(t, p.Render(t.Context()).Chart), "hit")
	partial := map[string]bool{}
	for _, hit := range hits {
		a := hit.attrs
		if a["data-partial"] == "true" {
			partial[a["data-series"]+a["data-interval-start"]] = true
		}
	}
	if !maps.Equal(partial, map[string]bool{"A" + utcTimestamp(deltaTime(4)): true, "A" + utcTimestamp(deltaTime(8)): true}) {
		t.Fatalf("unexpected partial sums %v", partial)
	}
}

func TestDeltaOverflowDoesNotReachAxes(t *testing.T) {
	opts := deltaOpts()
	opts.To = deltaTime(4000)
	opts.FamilyLines = true
	plot := NewDynamicPlot("tx", nil, opts)
	var points []agent.Point
	for i := 0; i < 3010; i++ {
		at := winFrom.Add(time.Duration(i) * 500 * time.Millisecond)
		v := math.MaxFloat64
		if i == 0 || i == 2 {
			v = 0
		}
		points = append(points, agent.Point{Timestamp: at, Value: v})
		plot.Add(lineSnapshot(at, dynamic.Counter, dynamic.Observation{Key: "A", Value: v}))
	}
	// Each difference fits, but the two increases in the first bucket do not.
	for _, view := range []View{Render([]Series{{Name: "events", Points: points}}, opts), plot.Render(t.Context())} {
		if view.Chart != "" || !strings.Contains(view.Message, "non-finite") {
			t.Errorf("expected a non-finite sum warning, got %q", view.Message)
		}
	}
}

func TestDeltaDuplicateTimestampBreaksAfterValidEndpoint(t *testing.T) {
	series := []Series{{Name: "events", Points: []agent.Point{
		{Timestamp: deltaTime(0), Value: 1}, {Timestamp: deltaTime(5), Value: 3},
		{Timestamp: deltaTime(5), Value: 4}, {Timestamp: deltaTime(10), Value: 7},
	}}}
	opts := deltaOpts()
	nodes := stackedNodes(t, Render(series, opts).Chart)
	if hits := stackedClass(nodes, "hit"); len(hits) != 2 || hits[0].attrs["data-value"] != "2" || hits[1].attrs["data-value"] != "3" {
		t.Errorf("unexpected valid pairs %v", hits)
	}
	if len(stackedClass(nodes, "line")) != 2 {
		t.Error("duplicate timestamp joined valid observations")
	}
	// A 15,000-second range has five-second buckets. The rejected pair
	// belongs to the bucket starting at 5s, even though the next result is at 10s.
	opts.To = deltaTime(15000)
	for i := 11; i < 3015; i++ {
		series[0].Points = append(series[0].Points, agent.Point{Timestamp: deltaTime(i), Value: float64(i)})
	}
	nodes = stackedNodes(t, Render(series, opts).Chart)
	hits := stackedClass(nodes, "hit")
	if len(hits) < 2 || hits[0].attrs["data-partial"] != "true" || hits[1].attrs["data-partial"] != "" || len(stackedClass(nodes, "line")) != 2 {
		t.Error("wrong coverage or connection at duplicate timestamp bucket edge")
	}
}

func TestDeltaRejectsUnorderedHistory(t *testing.T) {
	series := []Series{{Name: "events", Points: []agent.Point{
		{Timestamp: deltaTime(0), Value: 0}, {Timestamp: deltaTime(10), Value: 1},
		{Timestamp: deltaTime(1), Value: 2}, {Timestamp: deltaTime(2), Value: 3},
	}}}
	opts := deltaOpts()
	for _, view := range []View{Render(series, opts), RenderMetricStack(series, opts)} {
		if view.Chart != "" || !strings.Contains(view.Message, "out of order") {
			t.Errorf("expected unordered history warning, got %q", view.Message)
		}
	}
}
