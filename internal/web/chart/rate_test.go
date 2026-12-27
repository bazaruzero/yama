package chart

import (
	"maps"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

func TestRateChartUsesPairsInsideRange(t *testing.T) {
	series := []Series{{
		Name: "commits",
		Points: []agent.Point{
			{Timestamp: winFrom, Value: 1000},
			{Timestamp: winFrom.Add(5 * time.Second), Value: 1050},
			{Timestamp: winFrom.Add(10 * time.Second), Value: 1150},
			{Timestamp: winFrom.Add(20 * time.Second), Value: 1200},
			{Timestamp: winFrom.Add(25 * time.Second), Value: 1200},
			{Timestamp: winFrom.Add(30 * time.Second), Value: 15},
			{Timestamp: winFrom.Add(35 * time.Second), Value: 65},
		},
	}}
	for _, tc := range []struct {
		name      string
		from, to  time.Duration
		bySecond  map[int]string
		summaries []string
		lineRuns  int
	}{
		{"full", 0, 35 * time.Second, map[int]string{5: "10", 10: "20", 20: "5", 25: "0", 35: "10"},
			[]string{"current 10.00/s", "min 0.00/s", "max 20.00/s", "mean 9.00/s"}, 2},
		{"zoom", 5 * time.Second, 20 * time.Second, map[int]string{10: "20", 20: "5"},
			[]string{"current 5.00/s", "mean 12.50/s"}, 1},
		{"ends on reset", 0, 30 * time.Second, map[int]string{5: "10", 10: "20", 20: "5", 25: "0"},
			[]string{"—", "min 0.00/s", "max 20.00/s", "mean 8.75/s"}, 1},
		{"baseline only", 5 * time.Second, 9 * time.Second, nil, nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{From: winFrom.Add(tc.from), To: winFrom.Add(tc.to), Rate: true}
			view := Render(series, opts)
			if tc.lineRuns == 0 {
				if view.Chart != "" {
					t.Fatal("a single baseline drew a rate chart")
				}
				return
			}
			nodes := stackedNodes(t, view.Chart)
			got := map[string]string{}
			for _, hit := range stackedClass(nodes, "hit") {
				got[hit.attrs["data-time"]] = hit.attrs["data-value"]
			}
			want := map[string]string{}
			for second, rate := range tc.bySecond {
				want[utcTimestamp(winFrom.Add(time.Duration(second)*time.Second))] = rate
			}
			if !maps.Equal(got, want) {
				t.Errorf("rates = %v, want %v", got, want)
			}
			if lines, fills := len(stackedClass(nodes, "line")), len(stackedClass(nodes, "area")); lines != tc.lineRuns || fills != tc.lineRuns {
				t.Errorf("line runs = %d, fills = %d, want %d each", lines, fills, tc.lineRuns)
			}
			for _, summary := range tc.summaries {
				if !strings.Contains(view.Legend, ">"+summary+"<") {
					t.Errorf("legend missing %q: %s", summary, view.Legend)
				}
			}
		})
	}
	totals := Render(series, Options{From: winFrom, To: winFrom.Add(35 * time.Second)})
	if !strings.Contains(totals.Legend, ">min 15<") || !strings.Contains(totals.Legend, ">max 1200<") {
		t.Fatal("rendering rates changed the original counter history")
	}
}

func TestRateLegendRoundsAfterCalculatingSummaries(t *testing.T) {
	series := []Series{{Name: "commits", Points: []agent.Point{
		{Timestamp: winFrom, Value: 0},
		{Timestamp: winFrom.Add(time.Second), Value: 1.005},
		{Timestamp: winFrom.Add(2 * time.Second), Value: 4.004398685050719},
	}}}
	view := Render(series, Options{From: winFrom, To: winFrom.Add(2 * time.Second), Rate: true})
	for _, want := range []string{"current 3.00/s", "min 1.01/s", "max 3.00/s", "mean 2.00/s"} {
		if !strings.Contains(view.Legend, ">"+want+"<") {
			t.Errorf("legend missing %q: %s", want, view.Legend)
		}
	}
}

func TestRateChartHandlesFractionalAndInvalidIntervals(t *testing.T) {
	for _, tc := range []struct {
		name     string
		points   []agent.Point
		expected map[string]string
	}{
		{"a nanosecond across the second boundary",
			[]agent.Point{{Timestamp: winFrom.Add(-time.Nanosecond), Value: 0}, {Timestamp: winFrom, Value: 1}},
			map[string]string{utcTimestamp(winFrom): "1000000000"}},
		{"duplicate timestamp and fractional seconds",
			[]agent.Point{{Timestamp: winFrom, Value: 10}, {Timestamp: winFrom, Value: 20},
				{Timestamp: winFrom.Add(1500 * time.Millisecond), Value: 23}},
			map[string]string{utcTimestamp(winFrom.Add(1500 * time.Millisecond)): "2"}},
		{"a small positive rate",
			[]agent.Point{{Timestamp: winFrom, Value: 10}, {Timestamp: winFrom.Add(500 * time.Second), Value: 11}},
			map[string]string{utcTimestamp(winFrom.Add(500 * time.Second)): "0.002"}},
		{"a large delta over whole seconds",
			[]agent.Point{{Timestamp: winFrom, Value: 0}, {Timestamp: winFrom.Add(5 * time.Second), Value: 5_000_000_005}},
			map[string]string{utcTimestamp(winFrom.Add(5 * time.Second)): "1000000001"}},
		{"a rate that overflows",
			[]agent.Point{{Timestamp: winFrom, Value: 0}, {Timestamp: winFrom.Add(time.Nanosecond), Value: math.MaxFloat64}},
			nil},
		{"a decrease that would round to zero",
			[]agent.Point{{Timestamp: winFrom, Value: math.SmallestNonzeroFloat64}, {Timestamp: winFrom.Add(500 * time.Second), Value: 0}},
			nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := Render([]Series{{Name: "commits", Points: tc.points}},
				Options{From: winFrom.Add(-time.Second), To: winFrom.Add(500 * time.Second), Rate: true})
			got := map[string]string{}
			if view.Chart != "" {
				for _, hit := range stackedClass(stackedNodes(t, view.Chart), "hit") {
					got[hit.attrs["data-time"]] = hit.attrs["data-value"]
				}
			}
			if !maps.Equal(got, tc.expected) {
				t.Errorf("rates = %v, want %v", got, tc.expected)
			}
		})
	}
}

func TestDenseRateChartAveragesRatesAndLeavesResetGap(t *testing.T) {
	points := make([]agent.Point, 3004)
	for i := range points {
		at, value := time.Duration(i)*10*time.Millisecond, float64(i)
		switch i {
		case 0:
			value = 100
		case 1:
			at, value = 3*time.Millisecond, 103
		case 2:
			at, value = 5*time.Millisecond, 0
		case 3:
			at, value = 25*time.Millisecond, 2
		case 4, 5:
			value = 5
		}
		points[i] = agent.Point{Timestamp: winFrom.Add(at), Value: value}
	}
	// The reset precedes the first interval's midpoint. The only rate in
	// that interval is before the reset and the next starts a separate run.
	// The 20 ms interval starting at 40 ms contains rates of 200 and 0.
	view := Render([]Series{{Name: "commits", Points: points}},
		Options{From: winFrom, To: winFrom.Add(40 * time.Second), Rate: true})
	nodes := stackedNodes(t, view.Chart)
	if nodes[0].attrs["data-resolution"] != "interval" || len(stackedClass(nodes, "line")) != 2 {
		t.Fatal("dense view must draw interval means with a break across the reset")
	}
	area := RenderMetricStack([]Series{{Name: "commits", Points: points}},
		Options{From: winFrom, To: winFrom.Add(40 * time.Second), Rate: true, StackedArea: true})
	areaNodes := stackedNodes(t, area.Chart)
	if areaNodes[0].attrs["data-resolution"] != "interval" || len(stackedClass(areaNodes, "stack-layer")) != 2 {
		t.Error("dense rate area must split at the reset between consecutive occupied intervals")
	}
	for _, hit := range stackedClass(nodes, "hit") {
		if hit.attrs["data-interval-start"] == utcTimestamp(winFrom.Add(40*time.Millisecond)) {
			if hit.attrs["data-value"] != "100" {
				t.Errorf("want the mean of the valid rates, found %v", hit.attrs)
			}
			return
		}
	}
	t.Fatal("interval with valid rates was omitted")
}

func TestColumnRateChartOmitsOnlyTheResetSeries(t *testing.T) {
	mid, end := winFrom.Add(time.Second), winFrom.Add(2*time.Second)
	series := []Series{
		{Name: "db.commits", Points: []agent.Point{
			{Timestamp: winFrom, Value: 200}, {Timestamp: mid, Value: 210}, {Timestamp: end, Value: 1},
		}},
		{Name: "db.rollbacks", Points: []agent.Point{
			{Timestamp: winFrom, Value: 10}, {Timestamp: mid, Value: 10}, {Timestamp: end, Value: 14},
		}},
	}
	opts := Options{From: winFrom, To: end, Columns: true, Rate: true}
	for _, tc := range []struct {
		name string
		draw func([]Series, Options) View
	}{
		{"adjacent", Render},
		{"stacked", RenderMetricStack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := tc.draw(series, opts)
			values := map[string]string{}
			for _, hit := range stackedClass(stackedNodes(t, view.Chart), "hit") {
				values[hit.attrs["data-series"]+"/"+hit.attrs["data-time"]] = hit.attrs["data-value"]
			}
			want := map[string]string{
				"db.commits/" + utcTimestamp(mid):   "10",
				"db.rollbacks/" + utcTimestamp(mid): "0",
				"db.rollbacks/" + utcTimestamp(end): "4",
			}
			if !maps.Equal(values, want) {
				t.Errorf("rates = %v, want %v", values, want)
			}
			assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
				{Key: "db.commits", Latest: "—", Min: "min 10.00/s", Max: "max 10.00/s", Mean: "mean 10.00/s"},
				{Key: "db.rollbacks", Latest: "4.00/s", Min: "min 0.00/s", Max: "max 4.00/s", Mean: "mean 2.00/s"},
			})
		})
	}
}
