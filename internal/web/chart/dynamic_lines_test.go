package chart

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/config"
)

func lineSnapshot(at time.Time, valueType dynamic.ValueType, observations ...dynamic.Observation) dynamic.Snapshot {
	return dynamic.Snapshot{Timestamp: at, ValueType: valueType, Observations: observations}
}

func sessionLineSnapshots(from time.Time, spacing time.Duration, valueType dynamic.ValueType) []dynamic.Snapshot {
	return []dynamic.Snapshot{
		lineSnapshot(from, valueType,
			dynamic.Observation{Key: "postgres", Value: 10},
			dynamic.Observation{Key: "application", Value: 7},
			dynamic.Observation{Key: "monitoring", Value: 3}),
		lineSnapshot(from.Add(spacing), valueType,
			dynamic.Observation{Key: "postgres", Value: 8},
			dynamic.Observation{Key: "application", Value: 12}),
		lineSnapshot(from.Add(2*spacing), valueType,
			dynamic.Observation{Key: "postgres", Value: 8},
			dynamic.Observation{Key: "application", Value: 0},
			dynamic.Observation{Key: "monitoring", Value: 3}),
		lineSnapshot(from.Add(3*spacing), valueType),
		lineSnapshot(from.Add(4*spacing), valueType,
			dynamic.Observation{Key: "monitoring", Value: 0},
			dynamic.Observation{Key: "reporting", Value: 2}),
	}
}

func TestDynamicLineGradientFollowsEachRun(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(6 * time.Second), Panel: "Session by User", FamilyLines: true}
	snapshots := sessionLineSnapshots(opts.From.Add(time.Second), time.Second, dynamic.Gauge)
	for _, tc := range []struct {
		name, peak string
		visible    func(string) bool
		runs       int
		gradients  int
	}{
		{name: "all categories", peak: "0.09", runs: 6, gradients: 4},
		{name: "one category", peak: "0.18", visible: func(key string) bool { return key == "monitoring" }, runs: 3, gradients: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := RenderStacked("su", snapshots, tc.visible, opts)
			nodes := stackedNodes(t, view.Chart)
			lines, areas := stackedClass(nodes, "line"), stackedClass(nodes, "area")
			if len(lines) != tc.runs || len(areas) != tc.runs {
				t.Fatalf("got %d lines and %d fills, want %d of each", len(lines), len(areas), tc.runs)
			}
			gradients := make(map[string][]stackedNode)
			for _, node := range nodes {
				if node.tag == "linearGradient" {
					gradients["url(#"+node.attrs["id"]+")"] = nodes[node.start+1 : node.end]
				}
			}
			if len(gradients) != tc.gradients {
				t.Fatalf("got %d gradients, want %d", len(gradients), tc.gradients)
			}
			for i, line := range lines {
				path := line.attrs["d"]
				firstX := strings.Fields(path)[1]
				wantPath := path + " V" + nodes[0].attrs["data-plot-bottom"] + " H" + firstX + " Z"
				if areas[i].attrs["d"] != wantPath {
					t.Errorf("fill does not follow the line run for %s", line.attrs["data-series"])
				}
				stops := gradients[areas[i].attrs["fill"]]
				if len(stops) != 2 || stops[0].tag != "stop" || stops[1].tag != "stop" {
					t.Fatalf("fill for %s needs two gradient stops, got %v", line.attrs["data-series"], stops)
				}
				color := strings.TrimPrefix(line.attrs["style"], "stroke:")
				if stops[0].attrs["stop-color"] != color || stops[0].attrs["stop-opacity"] != tc.peak ||
					stops[1].attrs["stop-color"] != color || stops[1].attrs["stop-opacity"] != "0" || stops[1].attrs["offset"] != "1" {
					t.Errorf("gradient for %s does not fade from %s at %s, got %v", line.attrs["data-series"], color, tc.peak, stops)
				}
			}
		})
	}
}

func TestDynamicLineMembership(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(6 * time.Second), FamilyLines: true}
	snapshots := sessionLineSnapshots(opts.From.Add(time.Second), time.Second, dynamic.Gauge)
	view := RenderStacked("su", snapshots, nil, opts)
	nodes := stackedNodes(t, view.Chart)
	lines := stackedClass(nodes, "line")
	if len(lines) != 6 {
		t.Fatalf("want six independent runs, got %d, state %q", len(lines), view.Message)
	}

	xOf := func(at time.Time) float64 {
		left := stackedNumber(t, nodes[0].attrs["data-plot-left"])
		right := stackedNumber(t, nodes[0].attrs["data-plot-right"])
		return left + (right-left)*float64(at.Sub(opts.From))/float64(opts.To.Sub(opts.From))
	}
	readingAtY := lineReadingAtY(t, nodes)
	hits := stackedClass(nodes, "hit")
	for _, snapshot := range snapshots {
		stamp, x := utcTimestamp(snapshot.Timestamp), xOf(snapshot.Timestamp)
		seen := 0
		for _, hit := range hits {
			if len(snapshot.Observations) == 0 {
				left := stackedNumber(t, hit.attrs["x"])
				right := left + stackedNumber(t, hit.attrs["width"])
				if left <= x && x < right {
					t.Fatal("an adjacent band's hit covers the empty snapshot")
				}
			}
			if hit.attrs["data-time"] != stamp {
				continue
			}
			seen++
			key := hit.attrs["data-series"]
			i := slices.IndexFunc(snapshot.Observations, func(o dynamic.Observation) bool { return o.Key == key })
			if i < 0 {
				t.Fatalf("unobserved category %q has a hit at %s", key, stamp)
			}
			want := snapshot.Observations[i].Value
			if hit.attrs["data-value"] != strconv.FormatFloat(want, 'f', -1, 64) ||
				hit.attrs["role"] != "img" || !strings.Contains(hit.attrs["aria-label"], stamp) {
				t.Errorf("hit at %s does not expose reading %s %g: %v", stamp, key, want, hit.attrs)
			}
			if at := stackedNumber(t, hit.attrs["data-x"]); math.Abs(at-x) > 0.006 {
				t.Errorf("hit at %s moved from x=%g to %g", stamp, x, at)
			}
			matches := 0
			for _, line := range lines {
				if line.attrs["data-series"] != key {
					continue
				}
				for _, point := range lineVertices(t, line) {
					if math.Abs(point[0]-x) > 0.006 {
						continue
					}
					matches++
					top := stackedNumber(t, hit.attrs["y"])
					bottom := top + stackedNumber(t, hit.attrs["height"])
					if math.Abs(readingAtY(point[1])-want) > 0.08 || point[1] < top-0.01 || point[1] > bottom+0.01 {
						t.Errorf("%s at %s: line vertex %v misses reading %g or its hit band [%g, %g]", key, stamp, point, want, top, bottom)
					}
				}
			}
			if matches != 1 {
				t.Errorf("%s at %s has %d line vertices, want one", key, stamp, matches)
			}
		}
		if seen != len(snapshot.Observations) {
			t.Errorf("at %s: got %d hits, want %d", stamp, seen, len(snapshot.Observations))
		}
	}
	runs := make(map[string][]int)
	for _, line := range lines {
		vertices := lineVertices(t, line)
		key := line.attrs["data-series"]
		runs[key] = append(runs[key], len(vertices))
		if len(vertices) == 1 && (!strings.HasSuffix(line.attrs["d"], "h0.01") || line.attrs["stroke-linecap"] != "round") {
			t.Errorf("single-point %s run has no visible stroke: %v", key, line.attrs)
		}
	}
	for key, want := range map[string][]int{
		"application": {3}, "monitoring": {1, 1, 1}, "postgres": {3}, "reporting": {1},
	} {
		if !slices.Equal(runs[key], want) {
			t.Errorf("%s runs = %v, want %v", key, runs[key], want)
		}
	}

	chips := assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "application", Min: "min 0", Max: "max 12", Mean: "mean 6.33"},
		{Key: "monitoring", Latest: "0", Min: "min 0", Max: "max 3", Mean: "mean 2.00"},
		{Key: "postgres", Min: "min 8", Max: "max 10", Mean: "mean 8.67"},
		{Key: "reporting", Latest: "2", Min: "min 2", Max: "max 2", Mean: "mean 2.00"},
	})
	colors := make(map[string]string)
	for _, chip := range chips {
		colors[chip.attrs["data-series"]] = strings.TrimPrefix(chip.attrs["style"], "--series-color:")
	}
	filtered := RenderStacked("su", snapshots, func(key string) bool { return key == "monitoring" }, opts)
	filteredPaths := stackedClass(stackedNodes(t, filtered.Chart), "line")
	if len(filteredPaths) != 3 {
		t.Fatalf("isolated monitoring has %d paths, want three", len(filteredPaths))
	}
	for _, line := range append(lines, filteredPaths...) {
		key := line.attrs["data-series"]
		if color := colors[key]; color == "" || line.attrs["style"] != "stroke:"+color {
			t.Errorf("%s line changed the legend color: %v", key, line.attrs)
		}
	}
}

func TestDynamicLineSignedValuesAndThreshold(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(time.Second), FamilyLines: true, CompactYAxis: true,
		Thresholds: []config.Threshold{{Value: 80, Label: "Warning", LineStyle: "dashed", ColorHex: "#c44e52"}}}
	snapshots := []dynamic.Snapshot{lineSnapshot(opts.From, dynamic.Gauge, dynamic.Observation{Key: "signed", Value: -12})}
	view := RenderStacked("load", snapshots, nil, opts)
	nodes := stackedNodes(t, view.Chart)
	paths, hits := stackedClass(nodes, "line"), stackedClass(nodes, "hit")
	thresholds := stackedClass(nodes, "threshold-line")
	if len(paths) != 1 || len(hits) != 1 || len(thresholds) != 1 {
		t.Fatalf("signed reading or threshold missing: %q", view.Message)
	}
	y := lineVertices(t, paths[0])[0][1]
	threshold := thresholds[0].attrs
	thresholdY := stackedNumber(t, threshold["y1"])
	if thresholdY < padTop || thresholdY >= y || threshold["data-threshold-caption"] != "Warning · 80" {
		t.Errorf("threshold should be above the negative reading within the chart: %v", threshold)
	}
	readingAtY := lineReadingAtY(t, nodes)
	if math.Abs(readingAtY(y)+12) > 0.35 || math.Abs(readingAtY(thresholdY)-80) > 0.35 || hits[0].attrs["data-value"] != "-12" {
		t.Errorf("axis or inspection lost the signed reading or threshold")
	}
}

func TestDynamicLineDoesNotRequireFiniteStackTotal(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(time.Second), FamilyLines: true}
	snapshots := []dynamic.Snapshot{lineSnapshot(opts.From, dynamic.Gauge,
		dynamic.Observation{Key: "a", Value: 1e308}, dynamic.Observation{Key: "b", Value: 1e308})}
	view := RenderStacked("load", snapshots, nil, opts)
	lines := stackedClass(stackedNodes(t, view.Chart), "line")
	if len(lines) != 2 {
		t.Fatalf("finite readings disappeared because their sum overflowed: %q", view.Message)
	}
	for _, line := range lines {
		lineVertices(t, line) // Requires finite SVG coordinates.
	}
}

func TestDynamicLineMixedValueTypes(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(3 * time.Second), FamilyLines: true}
	snapshots := []dynamic.Snapshot{
		lineSnapshot(opts.From, dynamic.Counter),
		lineSnapshot(opts.From.Add(time.Second), dynamic.Gauge, dynamic.Observation{Key: "gauge", Value: 1}),
		lineSnapshot(opts.From.Add(2*time.Second), dynamic.Counter, dynamic.Observation{Key: "counter", Value: 2}),
	}
	if view := RenderStacked("load", snapshots[:2], nil, opts); view.Chart == "" {
		t.Fatalf("empty snapshot should not set the observed value type: %q", view.Message)
	}
	view := RenderStacked("load", snapshots, nil, opts)
	if view.Chart != "" || !strings.Contains(view.Message, "mixed value types") || strings.Contains(view.Message, "stack") {
		t.Errorf("want a line-specific state explaining the mixed types, got %q", view.Message)
	}
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "counter", Latest: "2", Min: "min 2", Max: "max 2", Mean: "mean 2.00"},
		{Key: "gauge", Min: "min 1", Max: "max 1", Mean: "mean 1.00"},
	})
	t.Run("filter matches nothing", func(t *testing.T) {
		visible := func(key string) bool { return key == "retired" }
		filtered := RenderStacked("load", snapshots, visible, opts)
		if filtered.Chart != "" || !strings.Contains(filtered.Message, "Cannot plot mixed value types") {
			t.Errorf("the line should explain mixed types with an unmatched filter, got %q", filtered.Message)
		}
		buttons := stackedClass(stackedNodes(t, filtered.Legend), "legend-chip")
		if len(buttons) != 2 || strings.Count(filtered.Legend, `aria-pressed="false"`) != 2 {
			t.Errorf("the mixed-type state lost the inactive category controls: %s", filtered.Legend)
		}
		stackOpts := opts
		stackOpts.FamilyLines = false
		stacked := RenderStacked("load", snapshots, visible, stackOpts)
		if stacked.Chart != "" || !strings.Contains(stacked.Message, "No selected categories") {
			t.Errorf("stack state priority changed, got %q", stacked.Message)
		}
	})

}

func TestDynamicLineIntervalMeans(t *testing.T) {
	// A 40-second range selects 20 ms intervals. The first three snapshots
	// share the first interval, and monitoring is absent from the second.
	opts := Options{From: winFrom, To: winFrom.Add(40 * time.Second), FamilyLines: true}
	rows := make([]dynamic.Snapshot, 3001)
	for i := range rows {
		rows[i] = lineSnapshot(opts.From.Add(time.Duration(i)*5*time.Millisecond), dynamic.Counter)
	}
	copy(rows, sessionLineSnapshots(opts.From, 5*time.Millisecond, dynamic.Counter)[:3])
	rows[4].Observations = []dynamic.Observation{{Key: "application", Value: 11}}
	rows[8].Observations = []dynamic.Observation{{Key: "application", Value: 4}, {Key: "monitoring", Value: 0}}
	view := RenderStacked("su", rows, nil, opts)
	nodes := stackedNodes(t, view.Chart)
	if len(nodes) == 0 || nodes[0].attrs["data-resolution"] != "interval" {
		t.Fatalf("expected interval detail, got %q", view.Message)
	}
	left, right := stackedNumber(t, nodes[0].attrs["data-plot-left"]), stackedNumber(t, nodes[0].attrs["data-plot-right"])
	readings := lineReadingAtY(t, nodes)
	want := map[string]map[string]float64{
		"2026-10-02T11:00:00Z":    {"application": 19.0 / 3, "monitoring": 3, "postgres": 26.0 / 3},
		"2026-10-02T11:00:00.02Z": {"application": 11},
		"2026-10-02T11:00:00.04Z": {"application": 4, "monitoring": 0},
	}
	lines := stackedClass(nodes, "line")
	runs := map[string]int{}
	for _, line := range lines {
		runs[line.attrs["data-series"]]++
	}
	if runs["monitoring"] != 2 || runs["application"] != 1 || runs["postgres"] != 1 {
		t.Errorf("interval gaps split the wrong lines: %v", runs)
	}
	hits := stackedClass(nodes, "hit")
	if len(hits) != 6 {
		t.Fatalf("got %d interval readings, want six", len(hits))
	}
	for _, hit := range hits {
		start, key := hit.attrs["data-interval-start"], hit.attrs["data-series"]
		expected, ok := want[start][key]
		if !ok || hit.attrs["data-time"] != "" || !strings.Contains(hit.attrs["aria-label"], "mean ") {
			t.Fatalf("unexpected or inaccessible hit: %v", hit.attrs)
		}
		at, err := time.Parse(time.RFC3339Nano, start)
		if err != nil {
			t.Fatal(err)
		}
		end := at.Add(20 * time.Millisecond)
		x := left + (right-left)*float64(at.Add(10*time.Millisecond).Sub(opts.From))/float64(opts.To.Sub(opts.From))
		if got := stackedNumber(t, hit.attrs["data-value"]); math.Abs(got-expected) > 1e-12 || hit.attrs["data-interval-end"] != utcTimestamp(end) {
			t.Errorf("%s %s: mean or interval bounds incorrect: %v", key, start, hit.attrs)
		}
		if got := stackedNumber(t, hit.attrs["data-x"]); math.Abs(got-x) > 0.006 {
			t.Errorf("%s %s: hit not at interval midpoint, got %g, want %g", key, start, got, x)
		}
		matches := 0
		for _, line := range lines {
			if line.attrs["data-series"] != key {
				continue
			}
			for _, point := range lineVertices(t, line) {
				if math.Abs(point[0]-x) <= 0.006 && math.Abs(readings(point[1])-expected) <= 0.08 {
					matches++
				}
			}
		}
		if matches != 1 {
			t.Errorf("%s %s: want one vertex at the interval mean %g, got %d", key, start, expected, matches)
		}
		delete(want[start], key)
	}
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "application", Min: "min 0", Max: "max 12", Mean: "mean 6.80"},
		{Key: "monitoring", Min: "min 0", Max: "max 3", Mean: "mean 2.00"},
		{Key: "postgres", Min: "min 8", Max: "max 10", Mean: "mean 8.67"},
	})
}

func lineVertices(t *testing.T, line stackedNode) [][2]float64 {
	t.Helper()
	parts := strings.Fields(line.attrs["d"])
	if len(parts) < 3 || parts[0] != "M" {
		t.Fatalf("line has no SVG vertices: %v", line.attrs)
	}
	vertices := [][2]float64{{stackedNumber(t, parts[1]), stackedNumber(t, parts[2])}}
	if len(parts) > 3 && parts[3] == "C" {
		for end := 9; end < len(parts); end += 6 {
			vertices = append(vertices, [2]float64{stackedNumber(t, parts[end-1]), stackedNumber(t, parts[end])})
		}
	}
	return vertices
}

func lineReadingAtY(t *testing.T, nodes []stackedNode) func(float64) float64 {
	t.Helper()
	ticks := stackedClass(nodes, "label-y")
	if len(ticks) < 2 {
		t.Fatal("missing numeric axis")
	}
	first, last := ticks[0].attrs, ticks[len(ticks)-1].attrs
	low, high := stackedNumber(t, first["data-value"]), stackedNumber(t, last["data-value"])
	yLow, yHigh := stackedNumber(t, first["y"])-4, stackedNumber(t, last["y"])-4
	return func(y float64) float64 { return low + (y-yLow)*(high-low)/(yHigh-yLow) }
}

func TestDynamicLineNearbyHitBands(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(40 * time.Second), FamilyLines: true}
	snapshot := lineSnapshot(opts.From, dynamic.Gauge,
		dynamic.Observation{Key: "peak", Value: 1000},
		dynamic.Observation{Key: "small", Value: 1},
		dynamic.Observation{Key: "zero", Value: 0},
	)
	dense := make([]dynamic.Snapshot, 3001)
	dense[0] = snapshot
	for i := 1; i < len(dense); i++ {
		dense[i] = lineSnapshot(opts.From.Add(time.Duration(i)*5*time.Millisecond), dynamic.Gauge)
	}
	for _, tc := range []struct {
		name      string
		snapshots []dynamic.Snapshot
	}{
		{"raw", []dynamic.Snapshot{snapshot}},
		{"interval", dense},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nodes := stackedNodes(t, RenderStacked("load", tc.snapshots, nil, opts).Chart)
			paths, hits := stackedClass(nodes, "line"), stackedClass(nodes, "hit")
			if len(paths) != 3 || len(hits) != 3 {
				t.Fatalf("expected three inspectable readings, got %d paths and %d hits", len(paths), len(hits))
			}
			bands := make(map[string]stackedNode, len(hits))
			for _, hit := range hits {
				bands[hit.attrs["data-series"]] = hit
			}
			for _, line := range paths {
				key := line.attrs["data-series"]
				y := lineVertices(t, line)[0][1]
				hit := bands[key]
				top := stackedNumber(t, hit.attrs["y"])
				bottom := top + stackedNumber(t, hit.attrs["height"])
				if y < top-0.006 || y > bottom+0.006 {
					t.Errorf("%s rendered at y=%.3f, outside its matching hit band [%.3f, %.3f]", key, y, top, bottom)
				}
			}
		})
	}
}

func TestDynamicLineCoincidentHitBands(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(time.Second), FamilyLines: true}
	for _, tc := range []struct {
		name string
		a, b float64
	}{
		{"equal values", 1, 1},
		{"equal rendered coordinates", 2e-13, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := lineSnapshot(opts.From, dynamic.Gauge,
				dynamic.Observation{Key: "a", Value: tc.a},
				dynamic.Observation{Key: "b", Value: tc.b},
				dynamic.Observation{Key: "peak", Value: 1000},
			)
			nodes := stackedNodes(t, RenderStacked("load", []dynamic.Snapshot{snapshot}, nil, opts).Chart)
			paths, hits := stackedClass(nodes, "line"), stackedClass(nodes, "hit")
			if len(paths) != 3 || len(hits) != 3 {
				t.Fatalf("expected three paths and three hit bands, got %d paths and %d hits", len(paths), len(hits))
			}
			if lineVertices(t, paths[0])[0][1] != lineVertices(t, paths[1])[0][1] {
				t.Fatal("fixture readings should render at the same Y coordinate")
			}
			if hits[1].attrs["data-series"] != "a" || hits[2].attrs["data-series"] != "b" {
				t.Fatalf("coincident readings should have separate ordered targets: %v", hits)
			}
			first, second := stackedNumber(t, hits[1].attrs["height"]), stackedNumber(t, hits[2].attrs["height"])
			if first <= 0 || second <= 0 || math.Abs(first-second) > 0.006 {
				t.Errorf("coincident readings should share their band evenly, got heights %.3f and %.3f", first, second)
			}
		})
	}
}

func TestDynamicLineMarksCoincidentTimeCoordinates(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.AddDate(1, 0, 0), FamilyLines: true}
	snapshots := []dynamic.Snapshot{
		lineSnapshot(opts.To.Add(-time.Nanosecond), dynamic.Gauge, dynamic.Observation{Key: "sessions", Value: 0}),
		lineSnapshot(opts.To, dynamic.Gauge, dynamic.Observation{Key: "sessions", Value: 2}),
	}
	nodes := stackedNodes(t, RenderStacked("su", snapshots, nil, opts).Chart)
	hits := stackedClass(nodes, "hit")
	if len(hits) != 2 || hits[0].attrs["data-x"] != hits[1].attrs["data-x"] ||
		hits[0].attrs["data-time"] != utcTimestamp(snapshots[0].Timestamp) ||
		hits[1].attrs["data-time"] != utcTimestamp(snapshots[1].Timestamp) {
		t.Fatalf("expected separate original hit times at the same plot coordinate: %v", hits)
	}
	paths := stackedClass(nodes, "line")
	if len(paths) != 2 {
		t.Fatalf("the two readings at the collapsed coordinate need visible marks, got %v", paths)
	}
	readingAtY := lineReadingAtY(t, nodes)
	for i, path := range paths {
		vertex := lineVertices(t, path)[0]
		if !strings.HasSuffix(path.attrs["d"], "h0.01") || math.Abs(readingAtY(vertex[1])-snapshots[i].Observations[0].Value) > 0.02 {
			t.Errorf("missing visible stroke for reading %g at the collapsed coordinate: %v", snapshots[i].Observations[0].Value, path)
		}
	}
}
