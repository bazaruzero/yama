package chart

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestAutoByteBoundaries(t *testing.T) {
	for _, tc := range []struct {
		step  int
		value float64
		want  string
	}{
		{1024, 0, "0 B"}, {1024, 0.0025, "0.0025 B"},
		{1024, 1023, "1023 B"}, {1024, 1024, "1 KiB"},
		{1000, 999, "999 B"}, {1000, 1000, "1 kB"},
		{1000, -1e15, "-1 PB"}, {1000, 1e21, "1000 EB"},
		{1024, 1 << 70, "1024 EiB"},
	} {
		opts := Options{From: winFrom, To: deltaTime(1), Derived: &config.Derived{AutoByteStep: tc.step, Unit: "B"}}
		points := []agent.Point{{Timestamp: deltaTime(-1), Value: 1e25}, {Timestamp: winFrom, Value: tc.value}}
		view := Render([]Series{{Name: "size", Points: points}}, opts)
		if !strings.Contains(view.Legend, "current "+tc.want+"<") {
			t.Errorf("base %d, %g bytes, want %s: %s", tc.step, tc.value, tc.want, view.Legend)
		}
	}
}

func TestAutoByteRateThresholds(t *testing.T) {
	opts := Options{
		From: winFrom, To: deltaTime(10), Rate: true,
		Derived:      &config.Derived{AutoByteStep: 1000, Unit: "B/s", Precision: new(2)},
		Thresholds:   []config.Threshold{{Value: 1e6}, {Metric: "limit"}},
		GaugeHistory: map[string][]agent.Point{"limit": {{Timestamp: winFrom, Value: 2e6}, {Timestamp: deltaTime(5), Value: 3e6}}},
	}
	points := []agent.Point{{Timestamp: winFrom, Value: 1e12}, {Timestamp: deltaTime(5), Value: 1e12 + 5e6}, {Timestamp: deltaTime(10)}}
	original := slices.Clone(points)
	named := []Series{{Name: "writes", Points: points}}
	family := opts
	family.FamilyLines, family.SumMembers = true, true
	plot := NewDynamicPlot("writes", nil, family)
	for _, point := range points {
		plot.Add(lineSnapshot(point.Timestamp, dynamic.Counter,
			dynamic.Observation{Key: "a", Value: point.Value / 2}, dynamic.Observation{Key: "b", Value: point.Value / 2}))
	}
	for range 2 {
		line, total := Render(named, opts), plot.Render(t.Context())
		if current := stackedClass(stackedNodes(t, line.Legend), "legend-current"); len(current) != 1 || current[0].text != "—" {
			t.Errorf("named current should be a dash after reset: %s", line.Legend)
		}
		if current := stackedClass(stackedNodes(t, total.Legend), "legend-current"); len(current) != 0 {
			t.Errorf("family total should omit current after reset: %s", total.Legend)
		}
		for _, view := range []View{line, total} {
			nodes := stackedNodes(t, view.Chart)
			hits, levels := stackedClass(nodes, "hit"), stackedClass(nodes, "threshold-line")
			if len(hits) != 1 || hits[0].attrs["data-value"] != "1.00" || !strings.Contains(view.Legend, "mean 1.00 MB/s<") {
				t.Errorf("expected one valid rate before reset: %v %s", hits, view.Legend)
			}
			if len(levels) != 3 || levels[0].attrs["data-threshold-caption"] != "1.00 MB/s" ||
				levels[1].attrs["data-threshold-caption"] != "2.00 MB/s" || levels[2].attrs["data-threshold-value"] != "3" {
				t.Errorf("unexpected scaled thresholds: %v", levels)
			}
		}
	}
	if !slices.Equal(points, original) || opts.Derived.Unit != "B/s" || opts.Thresholds[0].Value != 1e6 || opts.GaugeHistory["limit"][0].Value != 2e6 {
		t.Error("changed shared graph or original history")
	}
}

func TestAutoByteCounterDelta(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(15), Delta: true,
		Derived: &config.Derived{Unit: "B", AutoByteStep: 1024, Precision: new(6)}}
	const start = 1 << 50
	const burst = start + 1<<30
	var points []agent.Point
	var history []dynamic.Snapshot
	for i, value := range []float64{start, burst, burst + 1, burst + 1} {
		at := deltaTime(i * 5)
		points = append(points, agent.Point{Timestamp: at, Value: value})
		history = append(history, lineSnapshot(at, dynamic.Counter, dynamic.Observation{Key: "db", Value: value}))
	}
	named := Render([]Series{{Name: "writes", Points: points}}, opts)
	opts.FamilyLines = true
	for _, view := range []View{named, RenderStacked("writes", history, nil, opts)} {
		hits := stackedClass(stackedNodes(t, view.Chart), "hit")
		if len(hits) != 3 || hits[0].attrs["data-value"] != "1.000000" ||
			hits[1].attrs["data-value"] != "0.000000000931" || hits[2].attrs["data-value"] != "0.000000" ||
			!strings.Contains(view.Legend, ">max 1.000000 GiB<") || strings.Contains(view.Legend, "GiB/s") {
			t.Errorf("expected 1 GiB, 1 B and zero as deltas: %v %s", hits, view.Legend)
		}
	}
}

func TestAutoByteSignedChange(t *testing.T) {
	opts := Options{From: deltaTime(7200), To: deltaTime(7201), Derived: &config.Derived{
		Lookback: 2 * time.Hour, Per: time.Hour, Unit: "B/h", AutoByteStep: 1024}}
	points := []agent.Point{{Timestamp: winFrom, Value: 1 << 42}, {Timestamp: opts.From, Value: 1<<42 - 4<<30}, {Timestamp: opts.To, Value: 1 << 52}}
	named := Render([]Series{{Name: "size", Points: points}}, opts)
	opts.FamilyLines = true
	plot := NewDynamicPlot("size", nil, opts)
	for _, point := range points {
		plot.Add(lineSnapshot(point.Timestamp, dynamic.Gauge, dynamic.Observation{Key: "db", Value: point.Value}))
	}
	for _, view := range []View{named, plot.Render(t.Context())} {
		hits := stackedClass(stackedNodes(t, view.Chart), "hit")
		if len(hits) != 1 || hits[0].attrs["data-value"] != "-2" || !strings.Contains(view.Legend, ">min -2 GiB/h<") {
			t.Errorf("baseline or gap affected calculated change: %v %s", hits, view.Legend)
		}
	}
}

func TestAutoByteVisibility(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(1), FamilyLines: true,
		Derived:    &config.Derived{Unit: "B", AutoByteStep: 1024, Precision: new(0)},
		Rank:       &config.FamilyRank{Limit: 2, By: "max"},
		Thresholds: []config.Threshold{{Value: 1 << 50}}}
	history := []dynamic.Snapshot{lineSnapshot(winFrom, dynamic.Gauge,
		dynamic.Observation{Key: "big", Value: 2 << 40}, dynamic.Observation{Key: "small", Value: 16 << 20},
		dynamic.Observation{Key: "excluded", Value: -1 << 60})}
	for _, smallOnly := range []bool{false, true, false} {
		view := RenderStacked("size", history, func(key string) bool { return !smallOnly || key == "small" }, opts)
		value, unit := "0.0000153", "TiB"
		if smallOnly {
			value, unit = "16", "MiB"
		}
		if !strings.Contains(view.Legend, ">"+value+" "+unit+"<") || strings.Contains(view.Legend, "excluded") ||
			!strings.Contains(view.Chart, `data-value="`+value+`"`) {
			t.Errorf("wrong visible scale for smallOnly=%t: %s", smallOnly, view.Legend)
		}
	}
}

func TestAutoBytePeakBeforeReduction(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(6000), Derived: &config.Derived{Unit: "B", AutoByteStep: 1024}}
	points := make([]agent.Point, 6000)
	family := opts
	family.FamilyLines = true
	plot := NewDynamicPlot("size", nil, family)
	for i := range points {
		points[i].Timestamp = deltaTime(i)
		if i == 0 {
			points[i].Value = 1024
		}
		plot.Add(lineSnapshot(points[i].Timestamp, dynamic.Gauge, dynamic.Observation{Key: "db", Value: points[i].Value}))
	}
	for _, view := range []View{Render([]Series{{Name: "size", Points: points}}, opts), plot.Render(t.Context())} {
		if !strings.Contains(view.Legend, ">max 1 KiB<") || !strings.Contains(view.Chart, `data-value="0.5"`) {
			t.Errorf("original peak should select KiB before interval means: %s", view.Legend)
		}
	}
}
