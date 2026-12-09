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
			view := RenderMetricStack([]Series{{Name: "we.CPU", Points: tc.first}, {Name: "we.IO", Points: tc.second}}, opts)
			if view.Chart != "" || (view.Message == "") != (tc.wantText == "") || !strings.Contains(view.Message, tc.wantText) {
				t.Fatalf("chart length %d, message %q, want %q", len(view.Chart), view.Message, tc.wantText)
			}
			for _, name := range []string{"we.CPU", "we.IO"} {
				if !strings.Contains(view.Legend, `data-series="`+name+`" aria-pressed="true"`) {
					t.Errorf("series %s no longer has a control", name)
				}
			}
		})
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
