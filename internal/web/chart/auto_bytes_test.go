package chart

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestAutomaticComparisonPeaks(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(5), Columns: true,
		Derived: &config.Derived{AutoByteStep: 1024, Unit: "B", Precision: new(4)}}
	named := []Series{
		{Name: "a", Points: []agent.Point{{Timestamp: winFrom, Value: 614400}}},
		{Name: "b", Points: []agent.Point{{Timestamp: winFrom, Value: 614400}}},
	}
	for _, columns := range []bool{true, false} {
		opts.Columns, opts.StackedArea, opts.AreaSmoothing = columns, !columns, !columns
		separate := opts
		separate.StackedArea = false
		if view := Render(named, separate); view.Unit != "KiB" || strings.Count(view.Chart, `data-value="600.0000"`) != 2 {
			t.Errorf("independent peaks should use KiB: %s", view.Legend)
		}
		view := RenderMetricStack(named, opts)
		if view.Unit != "MiB" || strings.Count(view.Chart, `data-value="0.5859"`) != 2 ||
			!strings.Contains(view.Legend, "mean 0.5859 MiB<") {
			t.Errorf("simultaneous visible total should select MiB: %s", view.Legend)
		}
		if !columns && !strings.Contains(view.Chart, `"samples":[[0,0.5859375],[1,0.5859375]]`) {
			t.Error("area smoothing needs unrounded scaled values")
		}
		named[1].Hidden = true
		if got := RenderMetricStack(named, opts); got.Unit != "KiB" || strings.Count(got.Chart, `class="hit"`) != 1 {
			t.Error("hidden series affected scale")
		}
		named[1].Hidden = false
	}
	named[1].Points[0].Timestamp = opts.To
	named[0].Points = append([]agent.Point{{Timestamp: winFrom, Value: 1 << 40}}, named[0].Points...)
	if got := RenderMetricStack(named, opts); got.Unit != "KiB" || strings.Count(got.Chart, `data-value="600.0000"`) != 2 {
		t.Error("distinct times and overwritten samples must not promote a stack")
	}
	for _, value := range []float64{-1, math.MaxFloat64} {
		named[0].Points = []agent.Point{{Timestamp: winFrom, Value: value}}
		named[1].Points = named[0].Points
		if got := RenderMetricStack(named, opts); got.Chart != "" || !strings.Contains(got.Message, "Cannot stack") {
			t.Errorf("invalid stack should be rejected for %g", value)
		}
	}
}

func TestAutomaticStackBoundaries(t *testing.T) {
	seconds := durationOptions(t, "seconds", "")
	bytes := Options{From: winFrom, To: deltaTime(10), Derived: &config.Derived{AutoByteStep: 1024, Unit: "B"}}
	for _, tc := range []struct {
		opts    Options
		segment float64
		want    string
	}{
		{seconds, 0.1, "s"},
		{seconds, math.Nextafter(0.1, 0), "ms"},
		{bytes, 102.4, "KiB"},
		{bytes, math.Nextafter(102.4, 0), "B"},
	} {
		for _, delta := range []bool{false, true} {
			opts := tc.opts
			kind := dynamic.Gauge
			points := []agent.Point{{Timestamp: winFrom, Value: tc.segment}}
			if delta {
				// Two half-sized increments per series in one reduced interval.
				kind, opts.Delta, opts.To = dynamic.Counter, true, deltaTime(15000)
				points = make([]agent.Point, maxPlotTimes+2)
				for i := range points {
					points[i] = agent.Point{Timestamp: winFrom.Add(time.Duration(i) * time.Millisecond), Value: tc.segment}
				}
				points[0].Value, points[1].Value = 0, tc.segment/2
			}
			var named []Series
			for _, key := range "abcdefghij" {
				named = append(named, Series{Name: string(key), Points: points})
			}
			var snapshots []dynamic.Snapshot
			for _, point := range points {
				frame := lineSnapshot(point.Timestamp, kind)
				for _, s := range named {
					frame.Observations = append(frame.Observations, dynamic.Observation{Key: s.Name, Value: point.Value})
				}
				snapshots = append(snapshots, frame)
			}
			for _, columns := range []bool{true, false} {
				opts.Columns, opts.StackedArea = columns, !columns
				for name, view := range map[string]View{
					"named":  RenderMetricStack(named, opts),
					"family": RenderStacked("io", snapshots, nil, opts),
				} {
					if view.Unit != tc.want || view.Chart == "" {
						t.Errorf("%s columns=%t delta=%t: 10 × %g got %q, want %q (%s)", name, columns, delta, tc.segment, view.Unit, tc.want, view.Message)
					}
				}
			}
		}
	}
}

func TestAutomaticStackReduction(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(6000), Columns: true,
		Derived: &config.Derived{AutoByteStep: 1024, Unit: "B", Precision: new(3)}}
	for _, delta := range []bool{false, true} {
		opts.Delta = delta
		plot := NewDynamicPlot("io", nil, opts)
		points := make([]agent.Point, 6000)
		for i := range points {
			value, kind := 0.0, dynamic.Gauge
			if delta {
				// Two 256 KiB deltas per member per complete interval.
				value, kind = float64(i*262144), dynamic.Counter
			} else if i == 0 {
				// The 1 MiB stack peak falls to 0.5 MiB after averaging.
				value = 524288
			}
			points[i] = agent.Point{Timestamp: deltaTime(i), Value: value}
			plot.Add(lineSnapshot(deltaTime(i), kind, dynamic.Observation{Key: "a", Value: value}, dynamic.Observation{Key: "b", Value: value}))
		}
		named := []Series{{Name: "a", Points: points}, {Name: "b", Points: points}}
		value, peak := "0.250", "0.500"
		if delta {
			value, peak = "0.500", "0.250"
		}
		for _, view := range []View{RenderMetricStack(named, opts), plot.Render(t.Context()), plot.Render(t.Context())} {
			if view.Unit != "MiB" || !strings.Contains(view.Chart, `data-value="`+value+`"`) ||
				!strings.Contains(view.Legend, "max "+peak+" MiB<") {
				t.Errorf("delta=%t: wrong interval scale or original summaries: %s", delta, view.Legend)
			}
		}
	}
}

func TestAutomaticAreaGaps(t *testing.T) {
	for _, mode := range []string{"change", "rate", "delta"} {
		t.Run(mode, func(t *testing.T) {
			opts := Options{From: winFrom, To: deltaTime(20), StackedArea: true,
				Derived: &config.Derived{AutoByteStep: 1000, Unit: "B"}}
			kind, values := dynamic.Counter, []float64{0, 1e6, 0, 2e6}
			switch mode {
			case "change":
				// The sample at 15s has no baseline at 5s.
				opts.Derived.Lookback = 10 * time.Second
				kind, values = dynamic.Gauge, []float64{500e6, 501e6, 502e6, 503e6}
			case "rate":
				opts.Rate, opts.Derived.Unit = true, "B/s"
				values = []float64{0, 10e6, 0, 10e6}
			case "delta":
				opts.Delta = true
			}
			var points []agent.Point
			var snapshots []dynamic.Snapshot
			for i, second := range []int{0, 10, 15, 20} {
				at := deltaTime(second)
				points = append(points, agent.Point{Timestamp: at, Value: values[i]})
				snapshots = append(snapshots, lineSnapshot(at, kind, dynamic.Observation{Key: "a", Value: values[i]}))
			}
			for _, smooth := range []bool{false, true} {
				opts.AreaSmoothing = smooth
				for name, view := range map[string]View{
					"named":  RenderMetricStack([]Series{{Name: "a", Points: points}}, opts),
					"family": RenderStacked("io", snapshots, nil, opts),
				} {
					nodes := stackedNodes(t, view.Chart)
					hits := stackedClass(nodes, "hit")
					if len(hits) != 2 || hits[0].attrs["data-value"] != "1" || hits[1].attrs["data-value"] != "2" ||
						len(stackedClass(nodes, "stack-mark")) != 2 || len(stackedClass(nodes, "stack-layer")) != 0 {
						t.Errorf("%s smooth=%t: want two isolated readings separated by a gap", name, smooth)
					}
					if smooth && !strings.Contains(view.Chart, `"time":"`+utcTimestamp(opts.To)+`","breakBefore":true`) {
						t.Errorf("%s: smoothing would bridge the gap", name)
					}
				}
			}
		})
	}
}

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
