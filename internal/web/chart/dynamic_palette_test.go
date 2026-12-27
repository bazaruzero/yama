package chart

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

func legendColors(t *testing.T, legend string) map[string]string {
	t.Helper()
	colors := make(map[string]string)
	for _, chip := range stackedClass(stackedNodes(t, legend), "legend-chip") {
		colors[chip.attrs["data-series"]] = strings.TrimPrefix(chip.attrs["style"], "--series-color:")
	}
	return colors
}

func colorChannels(t *testing.T, color string) (float64, float64, float64) {
	t.Helper()
	rgb, err := strconv.ParseUint(strings.TrimPrefix(color, "#"), 16, 24)
	if err != nil || len(color) != 7 || color[0] != '#' {
		t.Fatalf("expected a six-digit base color, got %q", color)
	}
	return float64(rgb >> 16), float64(rgb >> 8 & 255), float64(rgb & 255)
}

func TestDynamicWaitColors(t *testing.T) {
	for _, mode := range []string{"area", "columns", "lines"} {
		t.Run(mode, func(t *testing.T) {
			opts := Options{Panel: "Waits", From: winFrom, To: winFrom.Add(time.Minute),
				Columns: mode == "columns", FamilyLines: mode == "lines"}
			const hidden = "__proto__"
			plot := NewDynamicPlot("we", func(key string) bool { return key != hidden }, opts)
			for _, stamp := range []time.Time{opts.From, opts.To} {
				plot.Add(dynamic.Snapshot{Timestamp: stamp, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
					{Key: "IO:WALSync", Value: 9}, {Key: "Lock:extend", Value: 3}, {Key: hidden, Value: 1},
				}})
			}
			view := plot.Render(context.Background())
			colors := legendColors(t, view.Legend)
			payload, err := plot.ZoomSnapshot(context.Background(), strings.Repeat("a", 64))
			var coverage struct{ CategoryColors [][2]string }
			if err != nil || json.Unmarshal(payload, &coverage) != nil {
				t.Fatalf("missing coverage, error %v", err)
			}
			cached := make(map[string]string)
			for _, pair := range coverage.CategoryColors {
				cached[pair[0]] = pair[1]
			}
			if len(coverage.CategoryColors) != 3 || !maps.Equal(cached, colors) || cached[hidden] == "" {
				t.Errorf("zoom colors %v, legend %v", cached, colors)
			}
			nodes := stackedNodes(t, view.Chart)
			marks := stackedClass(nodes, "stack-layer")
			if opts.FamilyLines {
				marks = stackedClass(nodes, "line")
			}
			if len(marks) < 2 || len(stackedClass(nodes, "stack-divider")) > 0 {
				t.Fatalf("expected contrasting, undivided marks, got %v", marks)
			}
			for _, mark := range marks {
				base := colors[mark.attrs["data-series"]]
				if mark.attrs["fill"] != base && mark.attrs["style"] != "stroke:"+base {
					t.Errorf("mark %v does not match its legend", mark.attrs)
				}
			}
			r, g, b := colorChannels(t, colors["IO:WALSync"])
			u, v, w := colorChannels(t, colors["Lock:extend"])
			if math.Abs(r-u)+math.Abs(g-v)+math.Abs(b-w) < 280 || math.Abs(.3*(r-u)+.6*(g-v)+.1*(b-w)) < 50 {
				t.Errorf("waits need both hue and lightness contrast, got %v", colors)
			}
		})
	}
}

func TestGroupedWaitShades(t *testing.T) {
	const blue = "#264CC7"
	opts := Options{From: winFrom, To: winTo, StackGroups: &config.StackGroups{
		Separator: ":", Categories: []config.StackGroup{{Name: "IO", ColorHex: blue}},
	}}
	var cache DynamicPalette
	window := func(source, hidden string, keys ...string) map[string]string {
		plot := NewDynamicPlot("waits", func(key string) bool { return key != hidden }, opts)
		row := dynamic.Snapshot{Timestamp: winFrom, ValueType: dynamic.Gauge}
		for _, key := range keys {
			row.Observations = append(row.Observations, dynamic.Observation{Key: key, Value: 1})
		}
		plot.Add(row)
		row.Timestamp = winTo
		plot.Add(row)
		return legendColors(t, plot.RenderWithPalette(context.Background(), &cache, source).Legend)
	}
	const read, write, sync = "IO:DataFileRead", "IO:DataFileWrite", "IO:WALSync"
	initial := window("one", "", sync, read, write, "IOOther", "io:lower")
	if initial[read] != blue {
		t.Errorf("first IO color = %s, want parent %s", initial[read], blue)
	}
	for _, key := range []string{"IOOther", "io:lower"} {
		if !slices.Contains(familyColors[:], initial[key]) {
			t.Errorf("unmatched %q lost automatic palette color %s", key, initial[key])
		}
	}
	lightness := func(key string) float64 {
		r, g, b := colorChannels(t, initial[key])
		if b-g < 60 || g <= r || math.Abs((g-r)/(b-r)-0.236) > 0.03 {
			t.Errorf("%s changed hue from blue to %s", key, initial[key])
		}
		return (r + b) / 2
	}
	base := lightness(read)
	if lightness(write)-base < 35 || base-lightness(sync) < 35 {
		t.Errorf("need lighter and darker IO shades with visible separation, got %v", initial)
	}
	if got := window("one", "", sync)[sync]; got != initial[sync] {
		t.Errorf("surviving sibling changed to %s", got)
	}
	if got := window("two", "", sync)[sync]; got != blue {
		t.Errorf("a new source with one IO event should start at %s, got %s", blue, got)
	}
	const added = "IO:Added"
	next := window("one", read, added, read, write, sync, "IOOther", "io:lower")
	for key, color := range initial {
		if next[key] != color || next[added] == color {
			t.Errorf("new sibling or hidden first member disrupted colors, before %v, after %v", initial, next)
		}
	}
}

func TestGroupedWaitNeighborsAndDividers(t *testing.T) {
	opts := Options{From: winFrom, To: winTo, StackGroups: &config.StackGroups{
		Separator: ":", Categories: []config.StackGroup{
			{Name: "Lock", ColorHex: "#FFFFFF"}, {Name: "LWLock", ColorHex: "#ffffff"}, {Name: "Client", ColorHex: "#fcfcfc"},
			{Name: "CPU", ColorHex: "#205bd6"}, {Name: "IO", ColorHex: "#205bd7"},
		},
	}}
	observations := []dynamic.Observation{
		{Key: "CPU", Value: 1}, {Key: "Client", Value: 1}, {Key: "IO:Read", Value: 1}, {Key: "IOOther", Value: 1},
		{Key: "LWLock", Value: 1}, {Key: "Lock", Value: 1},
	}
	view := RenderStacked("waits", []dynamic.Snapshot{
		{Timestamp: winFrom, ValueType: dynamic.Gauge, Observations: observations},
		{Timestamp: winTo, ValueType: dynamic.Gauge, Observations: observations},
	}, nil, opts)
	colors := legendColors(t, view.Legend)
	if colors["IOOther"] == "#205bd7" {
		t.Error("unmatched group reused the adjacent inherited blue")
	}
	edges := make(map[string]int)
	for _, path := range stackedClass(stackedNodes(t, view.Chart), "stack-divider") {
		edges[path.attrs["stroke"]] += strings.Count(path.attrs["d"], "M ")
	}
	if !maps.Equal(edges, map[string]int{"#555": 2, "#fff": 1}) {
		t.Errorf("want dark dividers between white and near-white fills and a white divider between blues, got %v", edges)
	}
}

func TestDynamicColorsUseNeighborsAcrossWindow(t *testing.T) {
	for _, mode := range []string{"area", "columns", "lines"} {
		t.Run(mode, func(t *testing.T) {
			// A and B are seen first. Z arrives later next to just one of them.
			choose := func(neighbor string) map[string]string {
				opts := Options{From: winFrom, To: winFrom.Add(time.Minute), Columns: mode == "columns", FamilyLines: mode == "lines"}
				plot := NewDynamicPlot("we", nil, opts)
				for i, keys := range [][]string{{"A", "B"}, {"A", "B"}, {}, {neighbor, "Z"}, {neighbor, "Z"}} {
					row := dynamic.Snapshot{Timestamp: winFrom.Add(time.Duration(i) * time.Second), ValueType: dynamic.Gauge}
					for _, key := range keys {
						row.Observations = append(row.Observations, dynamic.Observation{Key: key, Value: 2})
					}
					plot.Add(row)
				}
				return legendColors(t, plot.Render(context.Background()).Legend)
			}
			a, b := choose("A"), choose("B")
			if a["Z"] == b["Z"] || a["Z"] == a["A"] || b["Z"] == b["B"] {
				t.Errorf("Z ignored its later neighbors, A-Z = %v, B-Z = %v", a, b)
			}
		})
	}
}

func TestAreaColorsFollowPaintedSpans(t *testing.T) {
	// Exhaust the palette before C with measured zeros, which never
	// separate the positive layers. C must reuse a non-neighbor's color.
	ac := []dynamic.Observation{{Key: "A", Value: 1}, {Key: "C", Value: 1}}
	abc := []dynamic.Observation{{Key: "A", Value: 1}, {Key: "B", Value: 1}}
	for len(abc) < len(familyColors) {
		abc = append(abc, dynamic.Observation{Key: fmt.Sprintf("B%02d", len(abc))})
	}
	abc = append(abc, dynamic.Observation{Key: "C", Value: 1})
	t.Run("left edge of dense run", func(t *testing.T) {
		// Two-second intervals. A touches C only between the start of
		// the first occupied interval and its center, before B tapers in.
		opts := Options{From: winFrom, To: winFrom.Add(3001 * time.Second)}
		rows := make([]dynamic.Snapshot, 3002)
		for i := range rows {
			rows[i] = dynamic.Snapshot{Timestamp: winFrom.Add(time.Duration(i) * time.Second), ValueType: dynamic.Gauge}
		}
		rows[4].Observations, rows[6].Observations = ac, abc
		view := RenderStacked("wait", rows, nil, opts)
		nodes := stackedNodes(t, view.Chart)
		if nodes[0].attrs["data-resolution"] != "interval" || len(stackedClass(nodes, "stack-layer")) != 3 {
			t.Fatal("expected three positive layers in interval mode")
		}
		colors := legendColors(t, view.Legend)
		if colors["C"] == colors["A"] || colors["C"] == colors["B"] || len(stackedClass(nodes, "stack-divider")) != 0 {
			t.Errorf("avoidable conflict at a painted edge, A=%s B=%s C=%s", colors["A"], colors["B"], colors["C"])
		}
	})
	t.Run("last raw point", func(t *testing.T) {
		// If B ends at the last raw time, A and C meet at that point
		// only. Their common edge has no length and must not affect C.
		opts := Options{From: winFrom, To: winFrom.Add(time.Second)}
		colors := func(last []dynamic.Observation) map[string]string {
			view := RenderStacked("wait", []dynamic.Snapshot{
				{Timestamp: opts.From, ValueType: dynamic.Gauge, Observations: abc},
				{Timestamp: opts.To, ValueType: dynamic.Gauge, Observations: last},
			}, nil, opts)
			return legendColors(t, view.Legend)
		}
		if tapered, level := colors(ac), colors(abc); !maps.Equal(tapered, level) {
			t.Errorf("point contact changed C from %s to %s", level["C"], tapered["C"])
		}
	})
}

func TestDynamicPaletteRetainsWindowAndEvictsOldest(t *testing.T) {
	var cache DynamicPalette
	assign := func(keys ...*stackCategory) { cache.assign(context.Background(), "source", keys, nil) }
	old := &stackCategory{key: "old", visible: true}
	recent := &stackCategory{key: "recent", visible: true}
	assign(old, recent)
	original := recent.color
	active := make([]*stackCategory, maxPlotValues)
	for i := range active {
		active[i] = &stackCategory{key: fmt.Sprintf("visible-%05d", i), visible: true}
	}
	assign(active...)
	assign(recent)
	if recent.color != original || len(cache.entries) != maxPlotValues+2 {
		t.Fatal("a full window evicted the recently absent identity")
	}
	hidden := make([]*stackCategory, dynamic.MaxCategories+1)
	for i := range hidden {
		hidden[i] = &stackCategory{key: fmt.Sprintf("hidden-%04d", i)}
	}
	assign(append(active, hidden...)...)
	if len(cache.entries) != maxPlotValues+dynamic.MaxCategories || cache.entries[colorIdentity{"source", "old"}] != nil {
		t.Fatal("retention exceeded its bound or kept the oldest key")
	}
	for _, c := range active {
		if cache.entries[colorIdentity{"source", c.key}] == nil {
			t.Fatalf("oversized history evicted active key %q", c.key)
		}
	}
}

func TestDynamicPaletteAvoidsReusingRecentlyAbsentColors(t *testing.T) {
	var cache DynamicPalette
	view := func(keys ...string) map[string]string {
		plot := NewDynamicPlot("we", nil, Options{From: winFrom, To: winFrom.Add(time.Minute), FamilyLines: true})
		row := dynamic.Snapshot{Timestamp: winFrom, ValueType: dynamic.Gauge}
		for _, key := range keys {
			row.Observations = append(row.Observations, dynamic.Observation{Key: key, Value: 1})
		}
		plot.Add(row)
		return legendColors(t, plot.RenderWithPalette(context.Background(), &cache, "source").Legend)
	}
	a, b := view("IO:WALSync"), view("Lock:extend")
	both := view("IO:WALSync", "Lock:extend")
	if a["IO:WALSync"] == b["Lock:extend"] || both["IO:WALSync"] != a["IO:WALSync"] || both["Lock:extend"] != b["Lock:extend"] {
		t.Errorf("separate arrivals became indistinguishable or changed color on overlap, %v, %v, %v", a, b, both)
	}
}

func TestDynamicPalettePrioritizesVisibleNeighbors(t *testing.T) {
	row := dynamic.Snapshot{Timestamp: winFrom, ValueType: dynamic.Gauge}
	for i := range 11 {
		row.Observations = append(row.Observations, dynamic.Observation{Key: fmt.Sprintf("A%d", i), Value: 10})
	}
	row.Observations = append(row.Observations, dynamic.Observation{Key: "IO", Value: 1}, dynamic.Observation{Key: "Lock", Value: 2})
	opts := Options{From: winFrom, To: winFrom.Add(time.Minute), Columns: true}
	first := RenderStacked("we", []dynamic.Snapshot{row}, func(k string) bool { return !strings.HasPrefix(k, "A") }, opts)
	row.Observations = row.Observations[11:]
	only := RenderStacked("we", []dynamic.Snapshot{row}, nil, opts)
	if first.Chart != only.Chart {
		t.Error("initially hidden categories took first choice over visible neighbors")
	}
}

func TestDynamicPaletteConcurrentFirstUse(t *testing.T) {
	var palette DynamicPalette
	const clients = 24
	start, colors := make(chan struct{}), make(chan string, clients)
	for i := range clients {
		go func() {
			plot := NewDynamicPlot("we", nil, Options{From: winFrom, To: winFrom.Add(time.Minute), Columns: true})
			row := dynamic.Snapshot{Timestamp: winFrom, ValueType: dynamic.Gauge}
			for j := range dynamic.MaxRows - 1 {
				row.Observations = append(row.Observations, dynamic.Observation{Key: fmt.Sprintf("%02d-%03d", i, j), Value: 2})
			}
			row.Observations = append(row.Observations, dynamic.Observation{Key: "shared", Value: 1})
			plot.Add(row)
			<-start
			plot.RenderWithPalette(context.Background(), &palette, "source")
			colors <- plot.categories["shared"].color
		}()
	}
	close(start)
	var shared string
	for range clients {
		color := <-colors
		if color == "" || shared != "" && color != shared {
			t.Fatalf("overlapping first use changed shared color from %q to %q", shared, color)
		}
		shared = color
	}
	if len(palette.entries) != clients*(dynamic.MaxRows-1)+1 {
		t.Fatal("concurrent first use lost some identities")
	}
}

func TestNamedStackColorsNeverGetDynamicDividers(t *testing.T) {
	end := winFrom.Add(time.Minute)
	points := []agent.Point{{Timestamp: winFrom, Value: 3}, {Timestamp: end, Value: 2}}
	series := []Series{{Name: "x.A", ColorHex: "#1478b8", Points: points}, {Name: "x.B", ColorHex: "#1579b9", Points: points}}
	for _, area := range []bool{true, false} {
		opts := Options{From: winFrom, To: end, StackedArea: area, Columns: !area, StackColumns: !area}
		nodes := stackedNodes(t, RenderMetricStack(series, opts).Chart)
		if len(stackedClass(nodes, "stack-layer")) < 2 || len(stackedClass(nodes, "stack-divider")) != 0 {
			t.Errorf("area=%t, a named stack should keep the configured fills alone", area)
		}
	}
}

func TestStackDividersOnlyOnSharedPositiveEdges(t *testing.T) {
	// A and C have the same color. B separates them at the first
	// time and tapers to zero at the second. C ends at the fourth time.
	var palette DynamicPalette
	seed := []*stackCategory{{key: "A"}, {key: "B"}}
	for len(seed) < len(familyColors) {
		seed = append(seed, &stackCategory{key: fmt.Sprintf("B%02d", len(seed))})
	}
	seed = append(seed, &stackCategory{key: "C"})
	palette.assign(context.Background(), "source", seed, nil)
	var snapshots []dynamic.Snapshot
	for i, values := range [][]float64{{8, 2, 1}, {8, 0, 1}, {8, 0, 1}, {8}, {8}} {
		row := dynamic.Snapshot{Timestamp: winFrom.Add(time.Duration(i) * time.Second), ValueType: dynamic.Gauge}
		for j, value := range values {
			row.Observations = append(row.Observations, dynamic.Observation{Key: []string{"A", "B", "C"}[j], Value: value})
		}
		snapshots = append(snapshots, row)
	}
	for _, area := range []bool{true, false} {
		opts := Options{From: winFrom, To: winFrom.Add(4 * time.Second), Columns: !area,
			Thresholds: []config.Threshold{{Value: 18, ColorHex: "#bb3333", LineStyle: "solid"}}}
		plot := NewDynamicPlot("we", nil, opts)
		for _, row := range snapshots {
			plot.Add(row)
		}
		view := plot.RenderWithPalette(context.Background(), &palette, "source")
		nodes := stackedNodes(t, view.Chart)
		dividers := stackedClass(nodes, "stack-divider")
		if len(dividers) == 0 {
			t.Errorf("area=%t, missing divider where A touches C", area)
			continue
		}
		if len(stackedClass(nodes, "hit")) != 11 || strings.Index(view.Chart, "threshold-lines") < strings.LastIndex(view.Chart, "stack-divider") {
			t.Errorf("area=%t, divider changed inspection or threshold order", area)
		}
		var paths []string
		for _, divider := range dividers {
			if divider.attrs["pointer-events"] != "none" || divider.attrs["data-series"] != "" ||
				divider.attrs["fill"] != "none" || divider.attrs["stroke"] == "" {
				t.Errorf("divider can affect inspection or add fill %v", divider.attrs)
			}
			paths = append(paths, divider.attrs["d"])
		}
		if area {
			if got := strings.Join(paths, " "); got != "M 233 143.6 L 418 143.6 M 418 143.6 L 603 143.6" {
				t.Errorf("unexpected shared area edge %q", got)
			}
		} else {
			for i, column := range stackedClass(nodes, "stack-column") {
				edges := stackedClass(nodes[column.start:column.end], "stack-divider")
				if (i == 1 || i == 2) != (len(edges) == 1) {
					t.Errorf("column %d unexpected shared edge %v", i, edges)
				}
			}
		}
	}
}
