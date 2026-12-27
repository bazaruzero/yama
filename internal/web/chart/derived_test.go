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

func TestDerivedGaugeLookback(t *testing.T) {
	const hour = time.Hour
	for _, tc := range []struct {
		name                string
		age, tolerance, per time.Duration
		before, after       float64
		want                string
	}{
		{"drop", 0, 0, 0, 10e9, 9e9, "-1.00"},
		{"per hour", 0, 0, hour, 10e9, 9e9, "-0.50"},
		{"elapsed", 30 * time.Minute, 30 * time.Minute, hour, 10e9, 9e9, "-0.40"},
		{"stale", 5*time.Minute + 1, 5 * time.Minute, 0, 10e9, 9e9, ""},
		{"exact default", time.Nanosecond, 0, 0, 10e9, 9e9, ""},
		{"future", -time.Nanosecond, 5 * time.Minute, 0, 10e9, 9e9, ""},
		{"unchanged", 0, 0, 0, 10e9, 10e9, "0.00"},
		{"overflow", 0, 0, 0, -math.MaxFloat64, math.MaxFloat64, ""},
		{"scaled overflow", 0, 0, 3 * hour, 0, math.MaxFloat64, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			end := winFrom.Add(3 * hour)
			opts := Options{From: end.Add(-time.Minute), To: end, Derived: &config.Derived{Lookback: 2 * hour, Tolerance: tc.tolerance, Per: tc.per, ByteDivisor: 1e9, Precision: new(2)}}
			points := []agent.Point{{Timestamp: end.Add(-2*hour - tc.age), Value: tc.before}, {Timestamp: end, Value: tc.after}}
			series := []Series{{Name: "size", Points: points}}
			original := slices.Clone(points)
			named := Render(series, opts)
			opts.FamilyLines = true
			plot := NewDynamicPlot("size", nil, opts)
			for _, point := range points {
				plot.Add(lineSnapshot(point.Timestamp, dynamic.Gauge, dynamic.Observation{Key: "db", Value: point.Value}))
			}
			for _, view := range []View{named, plot.Render(t.Context())} {
				if tc.want == "" {
					if view.Chart != "" {
						t.Errorf("invalid baseline produced %s", view.Legend)
					}
					continue
				}
				hits := stackedClass(stackedNodes(t, view.Chart), "hit")
				if len(hits) != 1 || hits[0].attrs["data-time"] != utcTimestamp(end) || hits[0].attrs["data-value"] != tc.want || !strings.Contains(view.Legend, "mean "+tc.want+"<") {
					t.Errorf("expected one %q at the endpoint, got %v %s", tc.want, hits, view.Legend)
				}
			}
			if !slices.Equal(original, points) {
				t.Error("changed source history")
			}
		})
	}
}

func TestDerivedGaugeHourlyRounding(t *testing.T) {
	const lookback = 384 * time.Second
	end := winFrom.Add(lookback)
	opts := Options{From: winFrom, To: end, Derived: &config.Derived{Lookback: lookback, Per: time.Hour, Precision: new(2)}}
	points := []agent.Point{{Timestamp: winFrom, Value: 10}, {Timestamp: end, Value: 7}}
	view := Render([]Series{{Name: "level", Points: points}}, opts)
	// The exact hourly change is -28.125.
	hits := stackedClass(stackedNodes(t, view.Chart), "hit")
	if len(hits) != 1 || hits[0].attrs["data-value"] != "-28.13" || !strings.Contains(view.Legend, ">current -28.13<") {
		t.Errorf("expected -28.13 in the tooltip and legend, got %v %s", hits, view.Legend)
	}
}

func TestDerivedPercentageRounding(t *testing.T) {
	for _, tc := range []struct {
		name        string
		part, total float64
		precision   int
		want        string
	}{
		{"whole percent", 29, 200, 0, "15"},
		{"hundredth percent", 7, 20_000, 2, "0.04"},
		{"large finite ratio", math.MaxFloat64 / 2, math.MaxFloat64, 2, "50.00"},
		{"overflow", math.MaxFloat64, 1, 2, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{From: winFrom, To: deltaTime(1), Derived: &config.Derived{Denominator: "total", Unit: "%", Precision: &tc.precision}}
			view := Render([]Series{{
				Name:        "part",
				Points:      []agent.Point{{Timestamp: winFrom}, {Timestamp: opts.To, Value: tc.part}},
				Denominator: []agent.Point{{Timestamp: winFrom}, {Timestamp: opts.To, Value: tc.total}},
			}}, opts)
			if tc.want == "" {
				if view.Chart != "" {
					t.Errorf("non-finite percentage produced %s", view.Legend)
				}
				return
			}
			hits := stackedClass(stackedNodes(t, view.Chart), "hit")
			if len(hits) != 1 || hits[0].attrs["data-value"] != tc.want || !strings.Contains(view.Legend, ">current "+tc.want+" %<") {
				t.Errorf("expected %s in the tooltip and legend, got %v %s", tc.want, hits, view.Legend)
			}
		})
	}
}

func TestDerivedGaugeContinuity(t *testing.T) {
	opts := Options{From: deltaTime(10), To: deltaTime(15), FamilyLines: true, IdentityKeys: true, Derived: &config.Derived{Lookback: 10 * time.Second, Tolerance: time.Second}}
	for _, mode := range []string{"continuous", "absent", "replacement", "wrong type"} {
		t.Run(mode, func(t *testing.T) {
			plot := NewDynamicPlot("size", nil, opts)
			for _, second := range []int{-1, 0, 5, 10, 15} {
				row := dynamic.Observation{Key: "v1:1::old", Value: 100 + float64(second)}
				if second >= 10 {
					row.Key = "v1:1::new"
				}
				kind := dynamic.Gauge
				if second == 5 && mode == "replacement" {
					row.Key = "v1:1:new:old"
				}
				if second == 5 && mode == "wrong type" {
					kind = dynamic.Counter
				}
				if second == 5 && mode == "absent" {
					plot.Add(lineSnapshot(deltaTime(second), kind))
					continue
				}
				plot.Add(lineSnapshot(deltaTime(second), kind, row))
			}
			view := plot.Render(t.Context())
			switch mode {
			case "continuous":
				if strings.Count(view.Chart, `class="hit"`) != 2 || !strings.Contains(view.Legend, ">new<") || !strings.Contains(view.Legend, ">min 10<") {
					t.Errorf("did not use latest eligible sample across rename: %s", view.Legend)
				}
			default:
				if view.Chart != "" || strings.Contains(view.Legend, "legend-current") {
					t.Error("bridged a change of type, generation or membership")
				}
			}
		})
	}
}

func TestDerivedBytes(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(10), Rate: true, Derived: &config.Derived{ByteDivisor: 1e6, Precision: new(2), Unit: "MB/s"},
		Thresholds: []config.Threshold{{Value: 1, Label: "Slow"}}}
	points := []agent.Point{{Timestamp: winFrom, Value: 5}, {Timestamp: deltaTime(5), Value: 5000005}, {Timestamp: deltaTime(10), Value: 11150005}}
	series := []Series{{Name: "temp", Points: points}}
	named := Render(series, opts)
	opts.SumMembers = true
	opts.FamilyLines = true
	opts.IdentityKeys = true
	plot := NewDynamicPlot("temp", nil, opts)
	for i, point := range points {
		if i == 1 {
			plot.AddReset(lineSnapshot(deltaTime(2), dynamic.Gauge, dynamic.Observation{Key: "v1:2::reset", Value: float64(deltaTime(1).Unix())}))
		}
		plot.Add(lineSnapshot(point.Timestamp, dynamic.Counter, dynamic.Observation{Key: "v1:1::db", Value: point.Value}, dynamic.Observation{Key: "v1:2::b", Value: []float64{0, 10000000, 10000000}[i]}))
	}
	for i, view := range []View{named, plot.Render(t.Context())} {
		hits := stackedClass(stackedNodes(t, view.Chart), "hit")
		if len(hits) != 2 || hits[0].attrs["data-value"] != "1.00" || hits[1].attrs["data-value"] != "1.23" || (hits[0].attrs["data-partial"] == "true") != (i == 1) {
			t.Errorf("wrong byte rate %v", hits)
		}
		if !strings.Contains(view.Chart, `data-threshold-caption="Slow · 1.00 MB/s"`) || !strings.Contains(view.Legend, "1.23 MB/s<") || !strings.Contains(view.Legend, "min 1.00 MB/s<") || strings.Contains(view.Legend, "/s/s") {
			t.Errorf("legend or threshold has wrong units: %s", view.Legend)
		}
		ticks := stackedClass(stackedNodes(t, view.Chart), "label-y")
		if len(ticks) < 2 || !strings.HasPrefix(ticks[len(ticks)-1].text, "1.") {
			t.Errorf("wrong axis scale %v", ticks)
		}
	}
	opts.Rate = false
	opts.SumMembers = false
	opts.Derived = &config.Derived{ByteDivisor: 1e6, Unit: "MB", Precision: new(3)}
	raw := Render(series, opts)
	if !strings.Contains(raw.Legend, "current 11.150 MB<") || points[1].Value != 5000005 {
		t.Errorf("raw byte graph cannot reuse source: %s", raw.Legend)
	}
}

func TestDerivedDecimalRounding(t *testing.T) {
	for _, tc := range []struct {
		value  float64
		digits int
		want   string
	}{
		{0.5, 0, "1"}, {-0.5, 0, "-1"}, {-0.05, 1, "-0.1"},
		{1.005, 2, "1.01"}, {0.0625, 3, "0.063"}, {-1.00005, 4, "-1.0001"},
		{9.999995, 5, "10.00000"}, {0.0000005, 6, "0.000001"},
		{-0.00000049, 6, "0.000000"}, {math.Copysign(0, -1), 0, "0"},
		{1e30, 3, "1000000000000000000000000000000.000"},
	} {
		opts := Options{From: winFrom, To: deltaTime(1), Derived: &config.Derived{Precision: &tc.digits}, Thresholds: []config.Threshold{{Value: tc.value}}}
		view := Render([]Series{{Name: "level", Points: []agent.Point{{Timestamp: winFrom, Value: tc.value}}}}, opts)
		hits := stackedClass(stackedNodes(t, view.Chart), "hit")
		if len(hits) != 1 || hits[0].attrs["data-value"] != tc.want ||
			!strings.Contains(view.Chart, `data-threshold-caption="`+tc.want+`"`) ||
			!strings.Contains(view.Legend, ">current "+tc.want+"<") || !strings.Contains(view.Legend, ">mean "+tc.want+"<") {
			t.Errorf("value %g at precision %d: expected %q, got %s", tc.value, tc.digits, tc.want, view.Legend)
		}
	}
}

func TestDerivedMixedFamilyLegend(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(1), FamilyLines: true, Derived: &config.Derived{Precision: new(2)}}
	history := []dynamic.Snapshot{
		lineSnapshot(winFrom, dynamic.Gauge, dynamic.Observation{Key: "A", Value: 1}),
		lineSnapshot(deltaTime(1), dynamic.Counter, dynamic.Observation{Key: "B", Value: 2}),
	}
	view := RenderStacked("load", history, nil, opts)
	if view.Chart != "" || !strings.Contains(view.Message, "mixed value types") {
		t.Errorf("expected mixed type notice, got %s", view.Message)
	}
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{{Key: "A"}, {Key: "B"}})
	filtered := RenderStacked("load", history, func(key string) bool { return key == "A" }, opts)
	if !strings.Contains(filtered.Legend, `data-series="B" aria-pressed="false"`) {
		t.Error("missing inactive series control")
	}
	opts.Derived.Lookback = time.Second
	change := RenderStacked("load", history, nil, opts)
	if change.Chart != "" || !strings.Contains(change.Message, "gauge") {
		t.Errorf("expected gauge type notice, got %s", change.Message)
	}
	assertStackedLegend(t, stackedNodes(t, change.Legend), []stackedLegendReading{{Key: "A"}, {Key: "B"}})
}

func TestDerivedMixedRatioLegend(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		primary, denominator dynamic.ValueType
	}{
		{"mixed primary", dynamic.Gauge, dynamic.Counter},
		{"wrong denominator", dynamic.Counter, dynamic.Gauge},
		{"both changed", dynamic.Gauge, dynamic.Gauge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{From: winFrom, To: deltaTime(2), FamilyLines: true, Derived: &config.Derived{Denominator: "reads", SumInputs: true}}
			plot := NewDynamicPlot("hits", nil, opts)
			for i := range 2 {
				a := lineSnapshot(deltaTime(i), dynamic.Counter, dynamic.Observation{Key: "A", Value: float64(i)})
				plot.AddRatio(&a, &a)
			}
			first := lineSnapshot(deltaTime(2), tc.primary, dynamic.Observation{Key: "B", Value: 5})
			second := lineSnapshot(deltaTime(2), tc.denominator, dynamic.Observation{Key: "B", Value: 6}, dynamic.Observation{Key: "denominator only", Value: 7})
			plot.AddRatio(&first, &second)
			view := plot.Render(t.Context())
			if view.Chart != "" || !strings.Contains(view.Message, "counter family") ||
				tc.primary == dynamic.Gauge && !strings.Contains(view.Message, "mixed value types") {
				t.Errorf("expected a type notice without a chart, got %q", view.Message)
			}
			// Keep both numerator controls. Suppress even the earlier valid percentage.
			assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{{Key: "A"}, {Key: "B"}})
		})
	}
}

func TestDerivedPrecisionAfterArithmetic(t *testing.T) {
	opts := Options{From: winFrom, To: deltaTime(1), Derived: &config.Derived{Precision: new(2), ByteDivisor: 1e6, Unit: "MB"}}
	points := []agent.Point{{Timestamp: winFrom, Value: 1001000}, {Timestamp: deltaTime(1), Value: 1006000}}
	view := Render([]Series{{Name: "size", Points: points}}, opts)
	// Rounding before the range mean, or double conversion, changes the result.
	if !strings.Contains(view.Legend, ">min 1.00 MB<") || !strings.Contains(view.Legend, ">max 1.01 MB<") || !strings.Contains(view.Legend, ">mean 1.00 MB<") {
		t.Errorf("precision affected arithmetic: %s", view.Legend)
	}
}
