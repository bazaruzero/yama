package chart

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

func TestMetricStackJoinsExactTimesInConfiguredOrder(t *testing.T) {
	start := time.Date(2026, 12, 8, 9, 0, 0, 123456789, time.UTC)
	end := start.Add(time.Second)
	sameInstant := start.In(time.FixedZone("UTC+3", 3*60*60))
	series := []Series{
		{Name: "we.CPU", ColorHex: "#123456", Points: []agent.Point{{Timestamp: start, Value: 100}, {Timestamp: sameInstant, Value: 2.125}, {Timestamp: end, Value: 1}}},
		{Name: "we.IO", Points: []agent.Point{{Timestamp: start, Value: 7}, {Timestamp: end, Value: 0}}},
		{Name: "we.Lock", Points: []agent.Point{{Timestamp: start, Value: 5}, {Timestamp: end.Add(time.Nanosecond), Value: -1}}},
		{Name: "we.Other", Hidden: true, Points: []agent.Point{{Timestamp: start, Value: -1}}},
	}
	view := RenderMetricStack(series, Options{From: start, To: end})
	if view.Message != "" || view.Chart == "" {
		t.Fatalf("expected a named stack, got %q", view.Message)
	}
	nodes := stackedNodes(t, view.Chart)
	columns := stackedClass(nodes, "stack-column")
	if len(columns) != 2 || columns[0].attrs["data-time"] != "2026-12-08T09:00:00.123456789Z" {
		t.Fatalf("expected a column per UTC instant: %+v", columns)
	}
	bars := stackedClass(nodes, "stack-bar")
	if len(bars) != 4 {
		t.Fatalf("expected three initial bars and one final bar, got %d", len(bars))
	}
	level := float64(plotBottom)
	for i, want := range []struct{ name, color string }{{"we.CPU", "#123456"}, {"we.IO", "#3f72af"}, {"we.Lock", "#5aa469"}} {
		bar := bars[i].attrs
		y, height := stackedNumber(t, bar["y"]), stackedNumber(t, bar["height"])
		if bar["data-series"] != want.name || bar["fill"] != want.color || height <= 0 || math.Abs(y+height-level) > 0.02 {
			t.Fatalf("expected %s stacked above y=%g: %+v", want.name, level, bar)
		}
		level = y
	}
	if ticks := stackedClass(nodes, "label-y"); stackedNumber(t, ticks[len(ticks)-1].attrs["data-value"]) < 14.125 {
		t.Fatal("Y scale omits the sum of the visible readings")
	}
	zeros := stackedClass(nodes, "stack-zero")
	if len(zeros) != 0 {
		t.Fatalf("zero readings need no visible shape in a stacked column: %+v", zeros)
	}
	values := map[string]string{}
	for _, hit := range stackedClass(nodes, "hit") {
		if stackedNumber(t, hit.attrs["height"]) <= 0 {
			t.Fatalf("reading has no hover area: %+v", hit)
		}
		values[hit.attrs["data-series"]+"/"+hit.attrs["data-time"]] = hit.attrs["data-value"]
	}
	if len(values) != 5 || values["we.CPU/2026-12-08T09:00:00.123456789Z"] != "2.12" || values["we.IO/2026-12-08T09:00:01.123456789Z"] != "0.00" {
		t.Fatalf("unexpected readings at the stacked timestamps: %v", values)
	}
	if !strings.Contains(view.Legend, "mean 34.38") || !strings.Contains(view.Legend, `data-series="we.Other" aria-pressed="false"`) {
		t.Fatalf("legend lost the duplicate reading or hidden control: %s", view.Legend)
	}
}

func TestMetricStackPreservesControlsWhenRangeCannotBeStacked(t *testing.T) {
	start := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	opts := Options{From: start, To: start.Add(1000 * time.Second)}
	positive := []agent.Point{{Timestamp: start, Value: math.MaxFloat64}}
	for _, tc := range []struct {
		name     string
		first    []agent.Point
		second   []agent.Point
		wantText string
	}{
		{name: "empty"},
		{name: "negative", first: []agent.Point{{Timestamp: start, Value: -1}}, wantText: "negative"},
		{name: "overflow", first: positive, second: positive, wantText: "non-finite total"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, area := range []bool{false, true} {
				opts.StackedArea = area
				view := RenderMetricStack([]Series{{Name: "we.CPU", Points: tc.first}, {Name: "we.IO", Points: tc.second}}, opts)
				if view.Chart != "" || (view.Message == "") != (tc.wantText == "") || !strings.Contains(view.Message, tc.wantText) {
					t.Fatalf("area=%t: chart length %d, message %q, want %q", area, len(view.Chart), view.Message, tc.wantText)
				}
				for _, name := range []string{"we.CPU", "we.IO"} {
					if !strings.Contains(view.Legend, `data-series="`+name+`" aria-pressed="true"`) {
						t.Errorf("area=%t: series %s no longer has a control", area, name)
					}
				}
			}
		})
	}
}

func TestMetricAreaUsesConfiguredOrderAcrossExactTimes(t *testing.T) {
	opts := thresholdOptions()
	opts.StackedArea = true
	mid := winFrom.Add(winTo.Sub(winFrom) / 2)
	series := []Series{
		{Name: "z.lower", ColorHex: "#107ABC", Points: []agent.Point{
			{Timestamp: winFrom, Value: 1}, {Timestamp: winFrom, Value: 25}, {Timestamp: winTo, Value: 5},
		}},
		{Name: "hidden", Hidden: true, Points: []agent.Point{{Timestamp: mid, Value: -1}}},
		{Name: "a", Points: []agent.Point{{Timestamp: winFrom, Value: 20}, {Timestamp: mid, Value: 10}}},
	}
	view := RenderMetricStack(series, opts)
	nodes := stackedNodes(t, view.Chart)
	layers := stackedClass(nodes, "stack-layer")
	if len(layers) != 3 || layers[0].tag != "path" || layers[0].attrs["data-series"] != "z.lower" ||
		layers[0].attrs["fill"] != "#107ABC" || layers[1].attrs["data-series"] != "z.lower" || layers[2].attrs["fill"] != "#5aa469" {
		t.Fatalf("expected two runs of the lower series and one upper band in their own colors: %v", layers)
	}
	hits := stackedClass(nodes, "hit")
	if len(hits) != 4 || hits[0].attrs["data-series"] != "a" || hits[1].attrs["data-value"] != "25.00" ||
		hits[2].attrs["data-time"] != utcTimestamp(mid) || hits[3].attrs["data-series"] != "z.lower" {
		t.Fatalf("asynchronous union changed readings: %v", hits)
	}
	if !strings.Contains(view.Legend, "mean 10.33") || !strings.Contains(view.Legend, "mean 15.00") {
		t.Errorf("legend did not retain original readings: %s", view.Legend)
	}
	requireThresholdPlot(t, view.Chart)
	if strings.Index(view.Chart, `class="threshold-lines"`) < strings.LastIndex(view.Chart, `class="stack-layer"`) {
		t.Error("thresholds should paint above the stack")
	}
}

func TestMetricAreaRatesBreakAcrossReset(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(30 * time.Second), StackedArea: true, Rate: true}
	points := func(values ...float64) []agent.Point {
		var points []agent.Point
		for i, value := range values {
			points = append(points, agent.Point{Timestamp: winFrom.Add(time.Duration(i) * 5 * time.Second), Value: value})
		}
		return points
	}
	series := []Series{
		{Name: "tx.commits", Points: points(100, 140, 180, 0, 40, 80, 0)},
		{Name: "tx.rollbacks", Points: points(10, 15, 20, 0, 5, 10, 15)},
	}
	view := RenderMetricStack(series, opts)
	nodes := stackedNodes(t, view.Chart)
	hits, layers := stackedClass(nodes, "hit"), stackedClass(nodes, "stack-layer")
	if len(hits) != 9 || hits[0].attrs["data-value"] != "1" || hits[1].attrs["data-value"] != "8" ||
		hits[8].attrs["data-series"] != "tx.rollbacks" || hits[8].attrs["data-time"] != utcTimestamp(opts.To) {
		t.Fatalf("invalid rate union or reset value: %v", hits)
	}
	if len(layers) != 4 || !math.IsInf(stackTopAt(t, layers, 418), 1) {
		t.Fatalf("counter areas should break at 15s, got %v", layers)
	}
	if first := stackTopAt(t, layers, stackedNumber(t, hits[0].attrs["data-x"])); math.Abs(first-35.6) > 0.01 {
		t.Errorf("first rate stack should reach 9/s, got y=%g", first)
	}
	if !strings.Contains(view.Legend, "mean 8.00/s") || !strings.Contains(view.Legend, "mean 1.00/s") ||
		!strings.Contains(view.Legend, `class="legend-current">—`) || series[0].Points[1].Value != 140 {
		t.Error("rate summaries or source observations changed")
	}
}

func TestMetricAreaIgnoresUnrelatedAsynchronousReset(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(20 * time.Second), StackedArea: true, Rate: true}
	series := []Series{
		{Name: "A", Points: []agent.Point{
			{Timestamp: winFrom.Add(5 * time.Second), Value: 10},
			{Timestamp: winFrom.Add(15 * time.Second), Value: 0},
		}},
		{Name: "B", Points: []agent.Point{
			{Timestamp: winFrom, Value: 0},
			{Timestamp: winFrom.Add(10 * time.Second), Value: 10},
			{Timestamp: opts.To, Value: 20},
		}},
	}
	nodes := stackedNodes(t, RenderMetricStack(series, opts).Chart)
	hits, layers := stackedClass(nodes, "hit"), stackedClass(nodes, "stack-layer")
	if len(hits) != 2 || hits[0].attrs["data-series"] != "B" || hits[1].attrs["data-series"] != "B" ||
		hits[0].attrs["data-value"] != "1" || hits[1].attrs["data-value"] != "1" {
		t.Fatalf("only B should supply two rates of 1/s, got %v", hits)
	}
	if len(layers) != 1 || layers[0].attrs["data-series"] != "B" || stackTopAt(t, layers, 603) >= plotBottom {
		t.Fatalf("A's reset at 15s interrupted B's band: %v", layers)
	}
}

func TestMetricStackKeepsRawFramesWiderThanDynamicRows(t *testing.T) {
	start := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	points := make([]agent.Point, 64)
	for i := range points {
		points[i] = agent.Point{Timestamp: start.Add(time.Duration(i) * time.Second), Value: 1}
	}
	series := make([]Series, 257)
	for i := range series {
		series[i] = Series{Name: fmt.Sprintf("wide.%d", i), Points: points}
	}
	view := RenderMetricStack(series, Options{From: start, To: points[len(points)-1].Timestamp})
	if view.Message != "" || view.Chart == "" {
		t.Fatalf("wide stack should draw within its plot budget: %q", view.Message)
	}
	nodes := stackedNodes(t, view.Chart)
	columns := stackedClass(nodes, "stack-column")
	if len(columns) != len(points) || columns[0].attrs["data-time"] == "" {
		t.Fatalf("expected every original frame, got %d columns", len(columns))
	}
	if !slices.ContainsFunc(stackedClass(nodes, "stack-bar"), func(node stackedNode) bool { return node.attrs["data-series"] == "wide.256" }) {
		t.Fatal("wide stack lost its last series")
	}
}

func TestMetricStackCountsOriginalReadingsBeforeJoiningColumns(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(time.Second)}
	points := make([]agent.Point, 48001)
	for i := range points {
		points[i] = agent.Point{Timestamp: opts.From, Value: 1 + 2*float64(i%2)}
	}
	points[len(points)-1].Value = 2
	raw := RenderMetricStack([]Series{{Name: "load.work", Points: points[:48000]}}, opts)
	if hits := stackedClass(stackedNodes(t, raw.Chart), "hit"); len(hits) != 1 || hits[0].attrs["data-value"] != "3.00" {
		t.Fatal("the raw stack should use the last same-time reading")
	}
	wide := RenderMetricStack([]Series{{Name: "load.work", Points: points}}, opts)
	if hits := stackedClass(stackedNodes(t, wide.Chart), "hit"); len(hits) != 1 ||
		hits[0].attrs["data-interval-start"] != "2026-10-02T11:00:00Z" || hits[0].attrs["data-value"] != "2" {
		t.Fatal("the interval should use the mean of all 48,001 original observations")
	}
}
