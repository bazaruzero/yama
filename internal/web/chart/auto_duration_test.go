package chart

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func durationOptions(t *testing.T, from, fields string) Options {
	t.Helper()
	path := filepath.Join(t.TempDir(), "graphs.yaml")
	graph := "graphs: [{name: Wait, metric: wait, convert: {from: " + from + ", to: auto_duration}" + fields + "}]"
	if err := os.WriteFile(path, []byte(graph), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Graphs[0]
	return Options{From: winFrom, To: deltaTime(10), Rate: g.Rate, Delta: g.Delta, Derived: g.Derived}
}

func TestAutoDurationBoundaries(t *testing.T) {
	for _, source := range []struct {
		from, zero string
		boundaries []float64
	}{
		{"nanoseconds", "ns", []float64{1e3, 1e6, 1e9, 60e9, 3600e9, 86400e9}},
		{"microseconds", "µs", []float64{1, 1e3, 1e6, 60e6, 3600e6, 86400e6}},
		{"milliseconds", "ms", []float64{1e-3, 1, 1e3, 60e3, 3600e3, 86400e3}},
		{"seconds", "s", []float64{1e-6, 1e-3, 1, 60, 3600, 86400}},
	} {
		t.Run(source.from, func(t *testing.T) {
			opts := durationOptions(t, source.from, "")
			check := func(value float64, want string) {
				t.Helper()
				points := []agent.Point{{Timestamp: deltaTime(-1), Value: 1e25}, {Timestamp: winFrom, Value: value}}
				view := Render([]Series{{Name: "wait", Points: points}}, opts)
				if view.Unit != want || strings.Contains(view.Chart, "Inf") {
					t.Errorf("%g %s: got %q, want finite values in %s", value, source.from, view.Unit, want)
				}
				attrs := stackedNodes(t, view.Chart)[0].attrs
				left, right := stackedNumber(t, attrs["data-plot-left"]), stackedNumber(t, attrs["data-plot-right"])
				if left >= right {
					t.Errorf("%g %s: unusable plot width %g", value, source.from, right-left)
				}
			}
			check(0, source.zero)
			check(1e-10, "ns")
			check(1e301, "d")
			units := []string{"ns", "µs", "ms", "s", "min", "h", "d"}
			for i, value := range source.boundaries {
				check(math.Nextafter(value, 0), units[i])
				check(value, units[i+1])
			}
		})
	}
}

func TestAutoDurationCounters(t *testing.T) {
	for _, tc := range []struct{ fields, value, unit string }{
		{", rate: true", "125", "µs/s"},
		{", delta: true", "625", "µs"},
	} {
		opts := durationOptions(t, "milliseconds", tc.fields)
		points := []agent.Point{{Timestamp: winFrom, Value: 1e9}, {Timestamp: deltaTime(5), Value: 1e9 + 0.625}, {Timestamp: opts.To}}
		line := Render([]Series{{Name: "wait", Points: points}}, opts)
		opts.FamilyLines, opts.SumMembers = true, true
		plot := NewDynamicPlot("wait", nil, opts)
		for _, point := range points {
			plot.Add(lineSnapshot(point.Timestamp, dynamic.Counter, dynamic.Observation{Key: "a", Value: point.Value / 2},
				dynamic.Observation{Key: "b", Value: point.Value / 2}))
		}
		for _, view := range []View{line, plot.Render(t.Context()), plot.Render(t.Context())} {
			hits := stackedClass(stackedNodes(t, view.Chart), "hit")
			if len(hits) != 1 || hits[0].attrs["data-value"] != tc.value || view.Unit != tc.unit ||
				!strings.Contains(view.Legend, "mean "+tc.value+" "+tc.unit+"<") {
				t.Errorf("want one valid reading before reset, got %v %s", hits, view.Legend)
			}
		}
	}
}

func TestAutoDurationSignedChange(t *testing.T) {
	opts := durationOptions(t, "seconds", ", change: {lookback: 2h, per: 1h}, precision: 4")
	points := []agent.Point{{Timestamp: deltaTime(-7200), Value: 172800}, {Timestamp: winFrom}, {Timestamp: opts.To, Value: 1e12}}
	named := []Series{{Name: "wait", Points: points}, {Name: "peer", Points: []agent.Point{{Timestamp: deltaTime(-7200)}, {Timestamp: winFrom, Value: 7200}}}}
	view := Render(named, opts)
	hits := stackedClass(stackedNodes(t, view.Chart), "hit")
	if len(hits) != 2 || !strings.Contains(view.Chart, `data-value="-1.0000"`) || !strings.Contains(view.Legend, ">min -1.0000 d/h<") {
		t.Errorf("missing baseline or sign error: %v %s", hits, view.Legend)
	}
	if got := RenderMetricStack(named, opts); !strings.Contains(got.Message, "Cannot stack negative") ||
		!strings.Contains(got.Legend, "mean -86400.0000 s/h<") {
		t.Errorf("negative stack should preserve precision and source basis: %s %s", got.Message, got.Legend)
	}
	named[0].Hidden = true
	if got := RenderMetricStack(named, opts); got.Unit != "h/h" || !strings.Contains(got.Legend, "mean 1.0000 h/h<") {
		t.Error("positive change missing its basis")
	}
}

func TestAutomaticRankedDurationStack(t *testing.T) {
	opts := durationOptions(t, "milliseconds", ", rate: true, precision: 2")
	opts.Rank = &config.FamilyRank{By: "max", Limit: 2, Contains: "db"}
	opts.Thresholds = []config.Threshold{{Value: 900}, {Metric: "limit"}}
	opts.GaugeHistory = map[string][]agent.Point{"limit": {{Timestamp: winFrom, Value: 1200}, {Timestamp: opts.To, Value: 1800}}}
	for _, columns := range []bool{true, false} {
		opts.Columns = columns
		for _, single := range []bool{false, true, false} {
			plot := NewDynamicPlot("io", func(key string) bool { return !single || key == "db.a" }, opts)
			for _, i := range []float64{0, 1} {
				plot.Add(lineSnapshot(deltaTime(int(i)*5), dynamic.Counter, dynamic.Observation{Key: "db.a", Value: i * 3000},
					dynamic.Observation{Key: "db.b", Value: i * 3000}, dynamic.Observation{Key: "other", Value: i * 1e12}))
			}
			unit, value, literal, sampled := "s/s", "0.60", "0.90", "1.8"
			if single {
				unit, value, literal, sampled = "ms/s", "600.00", "900.00", "1800"
			}
			for range 2 {
				view := plot.Render(t.Context())
				if view.Unit != unit || !strings.Contains(view.Legend, "max "+value+" "+unit+"<") ||
					strings.Contains(view.Legend, "other") || !strings.Contains(view.Chart, `data-value="`+value+`"`) {
					t.Errorf("columns=%t single=%t: unexpected visible scaling %s", columns, single, view.Legend)
				}
				levels := stackedClass(stackedNodes(t, view.Chart), "threshold-line")
				if len(levels) != 3 || levels[0].attrs["data-threshold-caption"] != literal+" "+unit ||
					levels[2].attrs["data-threshold-value"] != sampled {
					t.Errorf("thresholds must follow visible stack in %s", unit)
				}
			}
		}
	}
}

func TestAutoDurationUnitRounding(t *testing.T) {
	for _, tc := range []struct {
		from, unit, precision string
		value                 float64
		rounded               string
	}{
		{"milliseconds", "µs", "0", 0.0215, "22"},
		{"milliseconds", "µs", "0", 0.5005, "501"},
		{"seconds", "ns", "0", 0.0000000215, "22"},
		{"seconds", "min", "2", 71.1, "1.19"},
		{"milliseconds", "s", "4", 1000.05, "1.0001"},
	} {
		opts := durationOptions(t, tc.from, ", precision: "+tc.precision)
		opts.Thresholds = []config.Threshold{{Value: tc.value}, {Metric: "limit"}}
		opts.GaugeHistory = map[string][]agent.Point{"limit": {{Timestamp: winFrom, Value: -tc.value}}}
		points := []agent.Point{{Timestamp: winFrom, Value: tc.value}, {Timestamp: opts.To, Value: -tc.value}}
		view := Render([]Series{{Name: "wait", Points: points}}, opts)
		nodes := stackedNodes(t, view.Chart)
		hits, levels := stackedClass(nodes, "hit"), stackedClass(nodes, "threshold-line")
		if len(hits) != 2 || len(levels) != 2 {
			t.Fatalf("%s: got %d readings and %d thresholds", tc.from, len(hits), len(levels))
		}
		for i, want := range []string{tc.rounded, "-" + tc.rounded} {
			value, caption := hits[i].attrs["data-value"], levels[i].attrs["data-threshold-caption"]
			if value != want || caption != want+" "+tc.unit {
				t.Errorf("%s: got reading %s and threshold %s, want %s %s", tc.from, value, caption, want, tc.unit)
			}
		}
	}
}

func TestAutoDurationOverflow(t *testing.T) {
	opts := durationOptions(t, "seconds", "")
	history := []dynamic.Snapshot{lineSnapshot(winFrom, dynamic.Gauge,
		dynamic.Observation{Key: "short", Value: 1e-9}, dynamic.Observation{Key: "long", Value: 1e305})}
	opts.FamilyLines = true
	view := RenderStacked("wait", history, func(key string) bool { return key == "short" }, opts)
	if strings.Contains(view.Legend, "Inf") || !strings.Contains(view.Legend, "long") {
		t.Error("the hidden member needs a finite summary")
	}
	opts.FamilyLines = false
	// A named stack uses the last sample at a timestamp, but earlier
	// samples still contribute to its original legend statistics.
	series := []Series{{Name: "wait", Points: []agent.Point{
		{Timestamp: winFrom, Value: 1e305}, {Timestamp: winFrom, Value: 1e-9},
	}}}
	stack := RenderMetricStack(series, opts)
	if stack.Unit != "s" || strings.Contains(stack.Legend, "Inf") || !strings.Contains(stack.Chart, `data-value="0.000000001"`) {
		t.Error("overwritten sample needs a finite duration summary")
	}
	opts.GaugeHistory = map[string][]agent.Point{"limit": {{Timestamp: winFrom, Value: 1e305}}}
	for _, threshold := range []config.Threshold{{Value: -1e305}, {Metric: "limit"}} {
		opts.Thresholds = []config.Threshold{threshold}
		points := []agent.Point{{Timestamp: winFrom, Value: 1e-9}}
		view := Render([]Series{{Name: "wait", Points: points}}, opts)
		if strings.Contains(view.Chart, "Inf") || strings.Contains(view.Chart, "NaN") ||
			!strings.Contains(view.Chart, "threshold-line") || !strings.Contains(view.Legend, "current 0.000000001 s<") {
			t.Errorf("cannot represent threshold %+v in ns, want seconds", threshold)
		}
	}
}

func TestAutoDurationVisibility(t *testing.T) {
	opts := durationOptions(t, "milliseconds", ", precision: 0")
	opts.FamilyLines = true
	opts.Rank = &config.FamilyRank{Limit: 2, By: "max"}
	opts.Thresholds = []config.Threshold{{Value: 0.5}, {Metric: "limit"}}
	opts.GaugeHistory = map[string][]agent.Point{"limit": {{Timestamp: winFrom, Value: 1}}}
	history := []dynamic.Snapshot{lineSnapshot(winFrom, dynamic.Gauge,
		dynamic.Observation{Key: "long", Value: 125000}, dynamic.Observation{Key: "short", Value: 0.025},
		dynamic.Observation{Key: "excluded", Value: -1e12})}
	for _, shortOnly := range []bool{false, true, false} {
		view := RenderStacked("wait", history, func(key string) bool { return !shortOnly || key == "short" }, opts)
		value, unit, literal, sampled := "0.000000417", "min", "0.00000833", "0.0000167"
		if shortOnly {
			value, unit, literal, sampled = "25", "µs", "500", "1000"
		}
		if !strings.Contains(view.Legend, ">"+value+" "+unit+"<") || strings.Contains(view.Legend, "excluded") ||
			!strings.Contains(view.Chart, `data-value="`+value+`"`) {
			t.Errorf("unexpected selection for shortOnly=%t: %s", shortOnly, view.Legend)
		}
		levels := stackedClass(stackedNodes(t, view.Chart), "threshold-line")
		if len(levels) != 2 || levels[0].attrs["data-threshold-caption"] != literal+" "+unit ||
			levels[1].attrs["data-threshold-caption"] != sampled+" "+unit {
			t.Errorf("wrong thresholds for shortOnly=%t: %v", shortOnly, levels)
		}
	}
}
