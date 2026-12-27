package chart

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func TestDenseChartDrawsIntervalMeans(t *testing.T) {
	// With a 40-second selection, the first fitting width is 20 ms.
	// The empty second interval leaves a gap between the two runs.
	base := Options{From: winFrom, To: winFrom.Add(40 * time.Second), Panel: "activity"}
	cpu := Series{Name: "we.CPU"}
	io := Series{Name: "we.IO"}
	var snapshots []dynamic.Snapshot
	for i := 0; i < 3003; i++ {
		stamp := winFrom.Add(time.Duration(i) * 10 * time.Millisecond)
		snapshot := dynamic.Snapshot{Timestamp: stamp, ValueType: dynamic.Gauge}
		if i != 2 && i != 3 {
			value := 4.0
			if i == 0 {
				value = 0
			}
			cpu.Points = append(cpu.Points, agent.Point{Timestamp: stamp, Value: value})
			snapshot.Observations = append(snapshot.Observations, dynamic.Observation{Key: "we.CPU", Value: value})
		}
		if i == 1 {
			io.Points = append(io.Points, agent.Point{Timestamp: stamp, Value: 8})
			snapshot.Observations = append(snapshot.Observations, dynamic.Observation{Key: "we.IO", Value: 8})
		}
		snapshots = append(snapshots, snapshot)
	}
	for _, tc := range []struct {
		name   string
		mode   string
		series []Series
		cols   bool
	}{
		{"line", "named", []Series{cpu}, false},
		{"single columns", "named", []Series{cpu}, true},
		{"adjacent columns", "named", []Series{cpu, io}, true},
		{"named stack", "stack", []Series{cpu, io}, true},
		{"named area", "stack", []Series{cpu, io}, false},
		{"dynamic area", "family", []Series{cpu, io}, false},
		{"dynamic columns", "family", []Series{cpu, io}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := base
			opts.Columns = tc.cols
			var chart, legend string
			switch tc.mode {
			case "named":
				view := Render(tc.series, opts)
				chart, legend = view.Chart, view.Legend
			case "stack":
				opts.StackedArea = !tc.cols
				view := RenderMetricStack(tc.series, opts)
				chart, legend = view.Chart, view.Legend
			case "family":
				view := RenderStacked("wait", snapshots, nil, opts)
				chart, legend = view.Chart, view.Legend
			}
			hits := stackedClass(stackedNodes(t, chart), "hit")
			if len(hits) == 0 {
				t.Fatal("dense input has no plotted measurements")
			}
			first := make(map[string]string)
			for _, hit := range hits {
				if _, raw := hit.attrs["data-time"]; raw {
					t.Fatal("an averaged hit is advertised as an original sample")
				}
				switch hit.attrs["data-interval-start"] {
				case "2026-10-02T11:00:00Z":
					if hit.attrs["data-interval-end"] != "2026-10-02T11:00:00.02Z" || !strings.Contains(hit.attrs["aria-label"], "mean") {
						t.Fatalf("inspection lacks interval bounds or mean label: %v", hit.attrs)
					}
					first[hit.attrs["data-series"]] = hit.attrs["data-value"]
				case "2026-10-02T11:00:00.02Z":
					t.Fatal("empty interval has an inspection target")
				}
			}
			if first["we.CPU"] != "2" || (len(tc.series) == 2 && first["we.IO"] != "8") {
				t.Fatalf("first interval: want CPU mean 2 and, where visible, IO mean 8, got %v", first)
			}
			if tc.name == "line" {
				lines := stackedClass(stackedNodes(t, chart), "line")
				if len(lines) != 2 && (len(lines) != 1 || strings.Count(lines[0].attrs["d"], "M") != 2) {
					t.Fatalf("line crosses the missing interval: %d paths", len(lines))
				}
			}
			if !strings.Contains(legend, "mean 4.00") {
				t.Fatal("range legend used the mean of display intervals")
			}
		})
	}
}

func TestAlternatingWaitStackDrawsThreeHoursRaw(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(3 * time.Hour)}
	series := []Series{{Name: "we.CPU"}, {Name: "we.IO"}, {Name: "we.Lock"}}
	for i := 0; i < 1080; i++ {
		stamp := opts.From.Add(time.Duration(i) * 10 * time.Second)
		for j := range series {
			value := 1.0
			if j == 2 {
				value = float64(i % 2)
			}
			series[j].Points = append(series[j].Points, agent.Point{Timestamp: stamp, Value: value})
		}
	}
	view := RenderMetricStack(series, opts)
	if view.Chart == "" {
		t.Fatalf("three-hour stack did not draw: %s", view.Message)
	}
	hits := stackedClass(stackedNodes(t, view.Chart), "hit")
	if len(hits) != 3240 || hits[0].attrs["data-time"] != "2026-10-02T11:00:00Z" {
		t.Fatalf("three hours must expose 3,240 raw readings, got %d hits", len(hits))
	}
}

func TestNamedPanelUsesTotalVisibleValueBudget(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(3000 * time.Second)}
	points := make([]agent.Point, 3000)
	for i := range points {
		points[i] = agent.Point{Timestamp: opts.From.Add(time.Duration(i) * time.Second), Value: 1}
	}
	series := make([]Series, 17)
	for i := range series {
		series[i] = Series{Name: fmt.Sprintf("series.%d", i), Points: points}
	}
	series[16].Points = points[:1]
	series[16].Hidden = true
	if raw := Render(series, opts).Chart; strings.Count(raw, `class="hit"`) != 48000 || strings.Contains(raw, `data-interval-start`) {
		t.Fatalf("exact limit must show 48,000 originals, got %d", strings.Count(raw, `class="hit"`))
	}
	series[16].Hidden = false
	if avg := Render(series, opts).Chart; !strings.Contains(avg, `data-interval-start`) || strings.Count(avg, `class="hit"`) > 48000 {
		t.Fatal("48,001 visible values must use bounded interval means")
	}
}

func TestNamedPlotAndRangeLegendKeepSmallReadingsAfterCancellation(t *testing.T) {
	opts := Options{From: winFrom, To: winTo}
	points := make([]agent.Point, 3003)
	pattern := [...]float64{1e20, 3, -1e20}
	for i := range points {
		points[i] = agent.Point{Timestamp: opts.From.Add(time.Duration(i)), Value: pattern[i%len(pattern)]}
	}
	view := Render([]Series{{Name: "m", Points: points}}, opts)
	if !strings.Contains(view.Chart, `data-value="1" role="img"`) {
		t.Fatal("interval arithmetic lost the small readings")
	}
	if !strings.Contains(view.Legend, `>mean 1.00</span>`) {
		t.Fatal("original-data mean disagrees with the same samples averaged in one interval")
	}
}

func TestLineCentersNanosecondIntervals(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(3000 * time.Nanosecond)}
	points := make([]agent.Point, 3001)
	for i := range points {
		points[i] = agent.Point{Timestamp: opts.From.Add(time.Duration(i)), Value: 10}
	}
	nodes := stackedNodes(t, Render([]Series{{Name: "m", Points: points}}, opts).Chart)
	left := stackedNumber(t, nodes[0].attrs["data-plot-left"])
	right := stackedNumber(t, nodes[0].attrs["data-plot-right"])
	want := left + (right-left)/6000
	line := stackedClass(nodes, "line")[0]
	hit := stackedClass(nodes, "hit")[0]
	for _, x := range []string{strings.Fields(line.attrs["d"])[1], hit.attrs["data-x"]} {
		if got := stackedNumber(t, x); math.Abs(got-want) > 0.006 {
			t.Errorf("first bucket should be centered at %.4f, got %s", want, x)
		}
	}
}

func TestAveragedDynamicStackCoversIntervalWithManyCategories(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(4000 * time.Second), Columns: true,
		Thresholds: []config.Threshold{{Value: -5, Label: "Lower"}}}
	rows := make([]dynamic.Snapshot, 3001)
	for i := range rows {
		rows[i] = dynamic.Snapshot{Timestamp: opts.From.Add(time.Duration(i) * time.Second), ValueType: dynamic.Gauge}
	}
	for i := range 256 {
		rows[0].Observations = append(rows[0].Observations, dynamic.Observation{Key: fmt.Sprintf("c%03d", i), Value: 1})
	}
	rows[1].Observations = []dynamic.Observation{{Key: "later", Value: 2}}
	rows[2].Observations = []dynamic.Observation{{Key: "zero", Value: 0}}
	view := RenderStacked("load", rows, nil, opts)
	nodes := stackedNodes(t, view.Chart)
	hits := stackedClass(nodes, "hit")
	if len(hits) != 258 {
		t.Fatalf("257 observations in one interval and a zero in the next should stay inspectable, got %d", len(hits))
	}
	var occupiedBottom, zeroBottom float64
	for _, hit := range hits {
		edge := stackedNumber(t, hit.attrs["y"]) + stackedNumber(t, hit.attrs["height"])
		if hit.attrs["data-series"] == "zero" {
			zeroBottom = edge
		} else {
			occupiedBottom = max(occupiedBottom, edge)
		}
	}
	if math.Abs(occupiedBottom-plotBottom) > 0.01 || math.Abs(zeroBottom-plotBottom) > 0.01 {
		t.Errorf("means should be inspectable below zero with a negative threshold, hit edges %.2f and %.2f", occupiedBottom, zeroBottom)
	}
	n := stackedClass(nodes, "threshold-line")
	if len(n) != 1 || n[0].attrs["data-threshold-caption"] != "Lower · -5" {
		t.Error("averaged chart did not retain its configured threshold")
	}
}

func TestAveragedNamedStackCoversBelowSubpixelBottomLayer(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(4000 * time.Second), Columns: true,
		Thresholds: []config.Threshold{{Value: -5, Label: "Lower"}}}
	series := []Series{{Name: "wait.small"}, {Name: "wait.busy"}}
	for i := range 3001 {
		stamp := opts.From.Add(time.Duration(i) * time.Second)
		series[0].Points = append(series[0].Points, agent.Point{Timestamp: stamp, Value: 1e-300})
		series[1].Points = append(series[1].Points, agent.Point{Timestamp: stamp, Value: 1})
	}
	hits := stackedClass(stackedNodes(t, RenderMetricStack(series, opts).Chart), "hit")
	for _, h := range hits {
		if h.attrs["data-series"] == "wait.busy" && h.attrs["data-interval-start"] == "2026-10-02T11:00:00Z" {
			bottom := stackedNumber(t, h.attrs["y"]) + stackedNumber(t, h.attrs["height"])
			if math.Abs(bottom-plotBottom) > 0.01 {
				t.Errorf("visible layer should cover below the baseline, got %g", bottom)
			}
			return
		}
	}
	t.Fatal("first averaged column has no hit region")
}

func TestAveragedStackDrawsNarrowFinalInterval(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(3000*time.Second + time.Nanosecond)}
	observations := []dynamic.Observation{{Key: "wait", Value: 3}}
	rows := make([]dynamic.Snapshot, 3001)
	for i := range rows {
		rows[i] = dynamic.Snapshot{
			Timestamp: opts.From.Add(time.Duration(i)), ValueType: dynamic.Gauge, Observations: observations,
		}
	}
	rows[len(rows)-1].Timestamp = opts.To
	for _, columns := range []bool{false, true} {
		opts.Columns = columns
		nodes := stackedNodes(t, RenderStacked("wait", rows, nil, opts).Chart)
		if marks := stackedClass(nodes, "stack-mark"); len(marks) != 0 {
			t.Fatalf("columns=%t: narrow average became a stroke that extends outside its interval", columns)
		}
		layers := stackedClass(nodes, "stack-layer")
		if len(layers) != 2 {
			t.Fatalf("columns=%t: expected two occupied intervals separated by a gap, got %d", columns, len(layers))
		}
		last := layers[len(layers)-1]
		if columns {
			left := stackedNumber(t, last.attrs["x"])
			size := stackedNumber(t, last.attrs["width"])
			if size <= 0 || left >= plotRight || left+size > plotRight+1e-9 {
				t.Errorf("invalid geometry near final bound: %v", last.attrs)
			}
		} else {
			points := strings.Fields(last.attrs["d"])
			left, right := stackedNumber(t, points[1]), stackedNumber(t, points[4])
			if left < plotRight-0.001 || right <= left || right > plotRight {
				t.Errorf("final averaged area left its interval: %s", last.attrs["d"])
			}
		}
	}
}

func TestAveragedAreaJoinsOccupiedCentersAndClipsEnds(t *testing.T) {
	// Two-second intervals. A and B start at 2 and 4, and the
	// second interval contains only A at 6. The final second stands alone.
	opts := Options{From: winFrom, To: winFrom.Add(3001 * time.Second)}
	rows := make([]dynamic.Snapshot, 3002)
	for i := range rows {
		rows[i] = dynamic.Snapshot{Timestamp: winFrom.Add(time.Duration(i) * time.Second), ValueType: dynamic.Gauge}
	}
	rows[0].Observations = []dynamic.Observation{{Key: "A", Value: 1}, {Key: "B", Value: 4}}
	rows[1].Observations = []dynamic.Observation{{Key: "A", Value: 3}}
	rows[2].Observations = []dynamic.Observation{{Key: "A", Value: 6}}
	rows[3001].Observations = []dynamic.Observation{{Key: "A", Value: 5}}
	view := RenderStacked("wait", rows, nil, opts)
	nodes := stackedNodes(t, view.Chart)
	layers := stackedClass(nodes, "stack-layer")
	if len(layers) != 3 || len(stackedClass(nodes, "hit")) != 4 {
		t.Fatal("expected three runs, four observed means and no empty interval targets")
	}
	if top := stackTopAt(t, layers, 48.5); top != 68 {
		t.Errorf("stack top changed between equal interval totals: %g", top)
	}
	if top := stackTopAt(t, layers, 49); !math.IsInf(top, 1) {
		t.Error("area crosses a wholly unobserved interval")
	}
	for _, layer := range layers {
		if layer.attrs["data-series"] == "B" {
			path := layer.attrs["d"]
			if !strings.HasPrefix(path, "M 48 68 L 48.25 68 L 48.74 68") || !strings.Contains(path, "L 48.25 176") {
				t.Errorf("B should extend to the left edge and taper between interval centers: %s", path)
			}
		}
	}
	if top := stackTopAt(t, layers, 788); top != 95 {
		t.Errorf("last clipped interval does not reach the selection end: %g", top)
	}
}
