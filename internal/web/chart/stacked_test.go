package chart

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

type cancelAfterRenderChecks struct {
	context.Context
	cancel context.CancelFunc
	checks int
}

func (c *cancelAfterRenderChecks) Err() error {
	c.checks--
	if c.checks == 0 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestDynamicPlotCancelsDuringLegend(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	plot := NewDynamicPlot("Waits", func(string) bool { return false }, Options{From: from, To: from.Add(time.Second)})
	snapshot := dynamic.Snapshot{Timestamp: from, ValueType: dynamic.Gauge}
	for i := range dynamic.MaxRows {
		snapshot.Observations = append(snapshot.Observations, dynamic.Observation{Key: fmt.Sprintf("category-%03d", i), Value: 1})
	}
	plot.Add(snapshot)
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	// No visible series means legend construction is the only long work. Allow
	// key collection to finish and cancel while the legend formats its entries.
	ctx := &cancelAfterRenderChecks{Context: parent, cancel: cancel, checks: dynamic.MaxRows + 20}
	got := plot.Render(ctx)
	if got != (View{}) {
		t.Error("cancellation during legend construction published a partial view")
	}
	if parent.Err() != context.Canceled {
		t.Error("render finished without polling cancellation during legend construction")
	}
}

type stackedFixture struct {
	Family, Panel string
	From, To      time.Time
	Snapshots     []dynamic.Snapshot
	Totals        []*float64
	Colors        []string
	Legend        []stackedLegendReading
}

type stackedLegendReading struct{ Key, Latest, Min, Max, Mean string }

func readStackedFixture(t *testing.T) stackedFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/stacked.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture stackedFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func (f stackedFixture) options() Options {
	return Options{Panel: f.Panel, From: f.From, To: f.To}
}

type stackedNode struct {
	tag, text  string
	attrs      map[string]string
	start, end int
}

func stackedNodes(t *testing.T, markup string) []stackedNode {
	t.Helper()
	decoder := xml.NewDecoder(strings.NewReader(markup))
	var elements []stackedNode
	var parents []int
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return elements
		}
		if err != nil {
			t.Fatal(err)
		}
		switch token := token.(type) {
		case xml.StartElement:
			node := stackedNode{tag: token.Name.Local, attrs: make(map[string]string), start: len(elements)}
			for _, attr := range token.Attr {
				node.attrs[attr.Name.Local] = attr.Value
			}
			parents = append(parents, len(elements))
			elements = append(elements, node)
		case xml.CharData:
			for _, parent := range parents {
				elements[parent].text += string(token)
			}
		case xml.EndElement:
			elements[parents[len(parents)-1]].end = len(elements)
			parents = parents[:len(parents)-1]
		}
	}
}

func stackedClass(nodes []stackedNode, class string) (selected []stackedNode) {
	for _, node := range nodes {
		if slices.Contains(strings.Fields(node.attrs["class"]), class) {
			selected = append(selected, node)
		}
	}
	return selected
}

func stackedNumber(t *testing.T, number string) float64 {
	t.Helper()
	value, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		t.Fatalf("expected finite number, got %q", number)
	}
	return value
}

func stackTopAt(t *testing.T, layers []stackedNode, x float64) float64 {
	t.Helper()
	top := math.Inf(1)
	for _, layer := range layers {
		parts := strings.Fields(layer.attrs["d"])
		previousX, previousY := stackedNumber(t, parts[1]), stackedNumber(t, parts[2])
		for i := 4; i+1 < len(parts); i += 3 {
			nextX, nextY := stackedNumber(t, parts[i]), stackedNumber(t, parts[i+1])
			if min(previousX, nextX) <= x && x <= max(previousX, nextX) {
				y := min(previousY, nextY)
				if previousX != nextX {
					y = previousY + (nextY-previousY)*(x-previousX)/(nextX-previousX)
				}
				top = min(top, y)
			}
			previousX, previousY = nextX, nextY
		}
	}
	return top
}

func familyPanel(family string, snapshots []dynamic.Snapshot) func(func(string) bool, Options) View {
	var palette DynamicPalette
	return func(visible func(string) bool, opts Options) View {
		plot := NewDynamicPlot(family, visible, opts)
		for _, snapshot := range snapshots {
			plot.Add(snapshot)
		}
		return plot.RenderWithPalette(context.Background(), &palette, "source")
	}
}

func TestStackedMembership(t *testing.T) {
	f := readStackedFixture(t)
	render := familyPanel(f.Family, f.Snapshots)
	view := render(nil, f.options())
	if view.Chart == "" || !strings.HasSuffix(view.Chart, "</svg>") || view.Message != "" {
		t.Fatalf("expected SVG-only chart, got chart length %d and message %q", len(view.Chart), view.Message)
	}
	chart, legend := stackedNodes(t, view.Chart), stackedNodes(t, view.Legend)
	if chart[0].attrs["data-from"] != f.From.Format(time.RFC3339Nano) || chart[0].attrs["data-to"] != f.To.Format(time.RFC3339Nano) {
		t.Fatal("chart changed the exact time window")
	}
	hits := stackedClass(chart, "hit")
	for i, snapshot := range f.Snapshots {
		stamp := snapshot.Timestamp.Format(time.RFC3339Nano)
		got := make(map[string]string)
		for _, hit := range hits {
			if hit.attrs["data-time"] == stamp && hit.attrs["data-series"] != "" {
				got[hit.attrs["data-series"]] = hit.attrs["data-value"]
				if stackedNumber(t, hit.attrs["height"]) <= 0 || hit.attrs["aria-label"] == "" {
					t.Fatalf("uninspectable hit at T%d: %v", i+1, hit)
				}
			}
		}
		if len(got) != len(snapshot.Observations) {
			t.Fatalf("T%d hit categories: %v", i+1, got)
		}
		for _, observation := range snapshot.Observations {
			if got[observation.Key] != strconv.FormatFloat(observation.Value, 'g', -1, 64) {
				t.Errorf("T%d hit %q changed %v to %q", i+1, observation.Key, observation.Value, got[observation.Key])
			}
		}
	}
	ticks := stackedClass(chart, "label-y")
	if len(ticks) < 2 {
		t.Fatal("stacked chart has no Y scale")
	}
	first, second := ticks[0].attrs, ticks[1].attrs
	baseline := stackedNumber(t, first["y"]) - 4
	unit := (baseline - (stackedNumber(t, second["y"]) - 4)) / stackedNumber(t, second["data-value"])
	layers, zeros := stackedClass(chart, "stack-layer"), stackedClass(chart, "stack-zero")
	lockBands, ioBands := 0, 0
	for _, layer := range layers {
		switch layer.attrs["data-series"] {
		case "Lock":
			lockBands++
		case "IO":
			ioBands++
		}
	}
	if lockBands != 2 || ioBands != 1 || len(zeros) != 0 {
		t.Fatalf("expected two Lock bands, one IO band, and no zero markers: %d, %d, %v", lockBands, ioBands, zeros)
	}
	left, right := stackedNumber(t, chart[0].attrs["data-plot-left"]), stackedNumber(t, chart[0].attrs["data-plot-right"])
	for i, total := range f.Totals {
		x := left + (right-left)*float64(f.Snapshots[i].Timestamp.Sub(f.From))/float64(f.To.Sub(f.From))
		y := stackTopAt(t, layers, x)
		if total == nil || *total == 0 {
			if !math.IsInf(y, 1) && y != baseline {
				t.Errorf("T%d layer did not taper to zero", i+1)
			}
		} else if math.Abs((baseline-y)/unit-*total) > 0.2 {
			t.Errorf("T%d top does not represent stack total %g (y=%g)", i+1, *total, y)
		}
	}
	chips := assertStackedLegend(t, legend, f.Legend)
	for i, expected := range f.Legend {
		if chips[i].attrs["style"] != "--series-color:"+f.Colors[i] {
			t.Errorf("%s color = %q, want %q", expected.Key, chips[i].attrs["style"], f.Colors[i])
		}
	}
	selected := render(func(key string) bool { return key == "Lock" }, f.options())
	filtered := stackedNodes(t, selected.Legend)
	if lock := stackedClass(filtered, "legend-chip")[2]; lock.attrs["style"] != chips[2].attrs["style"] {
		t.Fatal("filtering reassigned the Lock color")
	}
	selectedHits := stackedClass(stackedNodes(t, selected.Chart), "hit")
	if len(selectedHits) != 3 || len(stackedClass(selectedHits, "empty-hit")) != 1 {
		t.Errorf("expected two Lock readings and one successful empty snapshot, got %v", selectedHits)
	}
	trimmed := f.options()
	trimmed.From = f.Snapshots[1].Timestamp
	trimmed.To = f.Snapshots[1].Timestamp.Add(time.Nanosecond)
	trimmedView := render(nil, trimmed)
	trimmedNodes := stackedNodes(t, trimmedView.Chart)
	if len(stackedClass(trimmedNodes, "stack-mark")) != 0 || len(stackedClass(trimmedNodes, "stack-layer")) != 0 ||
		len(stackedClass(trimmedNodes, "hit")) != 2 {
		t.Fatal("a standalone snapshot should only supply inspection")
	}
	for i, chip := range stackedClass(stackedNodes(t, trimmedView.Legend), "legend-chip") {
		if chip.attrs["style"] != chips[i].attrs["style"] {
			t.Fatal("clipping reassigned a color after Lock left the interval")
		}
	}
}

func TestStackedAreaTransientLayer(t *testing.T) {
	// The axis spans 0..20. IO has exactly one reading, between
	// the constant eight units of CPU and two units of Lock.
	opts := Options{From: winFrom, To: winFrom.Add(20 * time.Second)}
	var rows []dynamic.Snapshot
	for _, second := range []int{5, 10, 15} {
		obs := []dynamic.Observation{{Key: "Lock", Value: 2}, {Key: "CPU", Value: 8}}
		if second == 10 {
			obs = append(obs, dynamic.Observation{Key: "IO", Value: 5})
		}
		rows = append(rows, dynamic.Snapshot{
			Timestamp: winFrom.Add(time.Duration(second) * time.Second), ValueType: dynamic.Gauge, Observations: obs,
		})
	}
	view := RenderStacked("wait", rows, nil, opts)
	nodes := stackedNodes(t, view.Chart)
	layers := stackedClass(nodes, "stack-layer")
	if len(layers) != 3 || len(stackedClass(nodes, "hit")) != 7 {
		t.Fatal("expected one continuous band per category and only seven observations")
	}
	for i, want := range []struct{ name, path string }{
		{"CPU", "M 233 143.6 L 418 143.6 L 603 143.6 L 603 230 L 418 230 L 233 230 Z"},
		{"IO", "M 233 143.6 L 418 89.6 L 603 143.6 L 603 143.6 L 418 143.6 L 233 143.6 Z"},
		{"Lock", "M 233 122 L 418 68 L 603 122 L 603 143.6 L 418 89.6 L 233 143.6 Z"},
	} {
		layer := layers[i].attrs
		if layer["data-series"] != want.name || layer["d"] != want.path || layer["fill-opacity"] != "1" {
			t.Errorf("expected opaque %s band %q, got %v", want.name, want.path, layer)
		}
	}
	if !strings.Contains(view.Legend, "mean 5.00") {
		t.Fatal("taper endpoints changed the IO mean")
	}
}

func TestStackedAreaEmptySnapshots(t *testing.T) {
	opts := Options{From: winFrom, To: winFrom.Add(40 * time.Second)}
	var rows []dynamic.Snapshot
	for _, second := range []int{5, 10, 15, 20, 25, 30, 35} {
		row := dynamic.Snapshot{Timestamp: winFrom.Add(time.Duration(second) * time.Second), ValueType: dynamic.Gauge}
		switch second {
		case 5, 25:
			row.Observations = []dynamic.Observation{{Key: "A", Value: 4}}
		case 30:
			row.Observations = []dynamic.Observation{{Key: "hidden", Value: 1}}
		case 35:
			row.Observations = []dynamic.Observation{{Key: "A", Value: 0}}
		}
		rows = append(rows, row)
	}
	view := RenderStacked("wait", rows, func(key string) bool { return key == "A" }, opts)
	nodes := stackedNodes(t, view.Chart)
	hits := stackedClass(nodes, "hit")
	empty := stackedClass(nodes, "empty-hit")
	if len(hits) != 6 || len(empty) != 3 {
		t.Fatalf("expected three measured and three empty targets, got %d total and %d empty", len(hits), len(empty))
	}
	for i, hit := range empty {
		stamp := utcTimestamp(rows[i+1].Timestamp)
		if hit.attrs["data-time"] != stamp || hit.attrs["data-x"] == "" ||
			!strings.Contains(hit.attrs["aria-label"], "No observations") ||
			hit.attrs["data-series"] != "" || hit.attrs["data-value"] != "" {
			t.Errorf("expected an empty time target at %s, got %v", stamp, hit.attrs)
		}
	}
	if hits[5].attrs["data-value"] != "0" || len(stackedClass(nodes, "stack-zero")) != 0 {
		t.Fatal("measured zero must remain inspectable without a marker")
	}
	layers := stackedClass(nodes, "stack-layer")
	if len(layers) != 2 || stackTopAt(t, layers, 233) != plotBottom || stackTopAt(t, layers, 418) != plotBottom ||
		!math.IsInf(stackTopAt(t, layers, 325.5), 1) {
		t.Fatalf("expected a taper to zero at 10, a gap at 15 and a rise from 20, got %v", layers)
	}
}

func TestStackedAreaOrderIgnoresRankAndHiddenPriorities(t *testing.T) {
	opts := Options{From: winFrom, To: winTo, StackOrder: []string{"absent", "Z", " Y"}}
	rows := []dynamic.Snapshot{
		{Timestamp: winFrom, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
			{Key: "Z", Value: 1}, {Key: " Y", Value: 3}, {Key: "Y", Value: 5}, {Key: "A", Value: 9},
		}},
		{Timestamp: winTo, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
			{Key: "A", Value: 2}, {Key: " Y", Value: 9}, {Key: "Y", Value: 1}, {Key: "Z", Value: 5},
		}},
	}
	for _, tc := range []struct {
		visible func(string) bool
		want    []string
	}{
		{nil, []string{"Z", " Y", "A", "Y"}},
		{func(key string) bool { return key != " Y" }, []string{"Z", "A", "Y"}},
	} {
		nodes := stackedNodes(t, RenderStacked("wait", rows, tc.visible, opts).Chart)
		var order []string
		for _, layer := range stackedClass(nodes, "stack-layer") {
			order = append(order, layer.attrs["data-series"])
		}
		if !slices.Equal(order, tc.want) {
			t.Errorf("bottom-to-top layers = %q, want %q", order, tc.want)
		}
		for i, hit := range stackedClass(nodes, "hit") {
			if hit.attrs["data-series"] != tc.want[len(tc.want)-1-i%len(tc.want)] {
				t.Errorf("hit ordering changed with rank: %v", hit.attrs)
				break
			}
		}
	}
}

func TestStackedLegendRangeEndingWithEmptySnapshot(t *testing.T) {
	f := readStackedFixture(t)
	opts := f.options()
	opts.To = f.Snapshots[3].Timestamp
	view := RenderStacked(f.Family, f.Snapshots, nil, opts)
	assertStackedLegend(t, stackedNodes(t, view.Legend), []stackedLegendReading{
		{Key: "CPU", Min: "min 1", Max: "max 2", Mean: "mean 1.33"},
		{Key: "IO", Min: "min 1", Max: "max 1", Mean: "mean 1.00"},
		{Key: "Lock", Min: "min 4", Max: "max 8", Mean: "mean 6.00"},
	})
}

func assertStackedLegend(t *testing.T, legend []stackedNode, readings []stackedLegendReading) []stackedNode {
	t.Helper()
	chips := stackedClass(legend, "legend-chip")
	if len(chips) != len(readings) {
		t.Fatalf("got %d legend chips, want %d", len(chips), len(readings))
	}
	for i, expected := range readings {
		chip := chips[i]
		if chip.attrs["data-series"] != expected.Key {
			t.Errorf("legend order: got %q, want %q", chip.attrs["data-series"], expected.Key)
		}
		children := legend[chip.start+1 : chip.end]
		if len(children) == 0 {
			t.Errorf("%s legend chip has no content", expected.Key)
			continue
		}
		button := children[0]
		if button.tag != "button" || button.attrs["data-series"] != expected.Key || button.attrs["aria-pressed"] != "true" {
			t.Errorf("%s legend is missing its active visibility button: %v", expected.Key, button)
		}
		fields := []struct{ name, text string }{
			{"name", expected.Key}, {"current", expected.Latest},
			{"min", expected.Min}, {"max", expected.Max}, {"mean", expected.Mean},
		}
		var text []string
		for _, field := range fields {
			nodes := stackedClass(children, "legend-"+field.name)
			if field.text == "" {
				if len(nodes) != 0 {
					t.Errorf("%s has an unexpected %s element containing %q", expected.Key, field.name, nodes[0].text)
				}
				continue
			}
			if len(nodes) != 1 || nodes[0].text != field.text {
				t.Errorf("%s %s = %v, want one element containing %q", expected.Key, field.name, nodes, field.text)
			}
			text = append(text, field.text)
		}
		if want := strings.Join(text, " "); button.text != want {
			t.Errorf("%s legend button text = %q, want %q", expected.Key, button.text, want)
		}
	}
	return chips
}

func TestStackedColumnsRankEachSnapshot(t *testing.T) {
	f := readStackedFixture(t)
	f.Snapshots[0].Observations = []dynamic.Observation{{Key: "CPU", Value: 3}, {Key: "IO", Value: 5}, {Key: "Lock", Value: 10}}
	f.Snapshots[1].Observations = []dynamic.Observation{{Key: "CPU", Value: 11}, {Key: "IO", Value: 3}, {Key: "Lock", Value: 4}}
	f.Snapshots[2].Observations = []dynamic.Observation{{Key: "Lock", Value: 5}, {Key: "IO", Value: 5}, {Key: "CPU", Value: 5}}
	view := RenderStacked(f.Family, f.Snapshots, nil, Options{From: f.From, To: f.To, Panel: f.Panel, Columns: true})
	chart := stackedNodes(t, view.Chart)
	want := [][]string{{"Lock", "IO", "CPU"}, {"CPU", "Lock", "IO"}, {"CPU", "IO", "Lock"}}
	for i, order := range want {
		var keys []string
		for _, hit := range stackedClass(chart, "hit") {
			if hit.attrs["data-time"] == utcTimestamp(f.Snapshots[i].Timestamp) {
				keys = append(keys, hit.attrs["data-series"])
			}
		}
		slices.Reverse(keys)
		if !slices.Equal(keys, order) {
			t.Errorf("snapshot %d bottom-to-top = %v, want %v", i, keys, order)
		}
	}
	bars := stackedClass(chart, "stack-bar")
	if len(bars) != 9 {
		t.Fatalf("expected three columns with three positive categories, got %d bars", len(bars))
	}
	for i, order := range want {
		level := float64(plotBottom)
		for j, key := range order {
			bar := bars[i*len(order)+j]
			y := stackedNumber(t, bar.attrs["y"])
			height := stackedNumber(t, bar.attrs["height"])
			if bar.tag != "rect" || bar.attrs["data-series"] != key || height <= 0 || math.Abs(y+height-level) > 0.02 {
				t.Fatalf("expected a solid %s bar above y=%g, got %+v", key, level, bar)
			}
			level = y
		}
	}
	if columns, zeros := stackedClass(chart, "stack-column"), stackedClass(chart, "stack-zero"); len(columns) != 4 || len(zeros) != 0 {
		t.Fatalf("expected an empty gap and no visible zero marker, got %d columns and %d markers", len(columns), len(zeros))
	}
	zeroTime := utcTimestamp(f.Snapshots[4].Timestamp)
	if !slices.ContainsFunc(stackedClass(chart, "hit"), func(hit stackedNode) bool {
		return hit.attrs["data-time"] == zeroTime && hit.attrs["data-series"] == "CPU" &&
			hit.attrs["data-value"] == "0" && stackedNumber(t, hit.attrs["height"]) > 0
	}) {
		t.Fatal("expected the zero measurement to remain inspectable")
	}
	// At value 9 the pointer is inside the Lock band near its upper edge.
	point := stackedNumber(t, bars[0].attrs["y"]) + 0.1*stackedNumber(t, bars[0].attrs["height"])
	for _, hit := range stackedClass(chart, "hit") {
		if hit.attrs["data-time"] != utcTimestamp(f.Snapshots[0].Timestamp) {
			continue
		}
		y := stackedNumber(t, hit.attrs["y"])
		if y < point && point < y+stackedNumber(t, hit.attrs["height"]) {
			if hit.attrs["data-series"] != "Lock" {
				t.Fatalf("hover over the Lock band identifies %q", hit.attrs["data-series"])
			}
			return
		}
	}
	t.Fatal("hover over the Lock band has no hit")
}

func TestStackedRankedTotalStaysFinite(t *testing.T) {
	f := readStackedFixture(t)
	unit := math.Ldexp(1, 971)
	snapshot := f.Snapshots[0]
	snapshot.Observations = []dynamic.Observation{
		{Key: "A", Value: 0.375 * unit}, {Key: "B", Value: 0.375 * unit},
		{Key: "C", Value: math.MaxFloat64 - 2*unit},
		{Key: "D", Value: 0.625 * unit}, {Key: "E", Value: 0.625 * unit},
	}
	opts := f.options()
	opts.Columns = true
	view := RenderStacked(f.Family, []dynamic.Snapshot{snapshot}, nil, opts)
	if view.Chart == "" || view.Message != "" {
		t.Fatalf("the ranked stack total fits, got %q", view.Message)
	}
}

func TestStackedAreaKeepsSubpixelSpanWithoutMarks(t *testing.T) {
	f := readStackedFixture(t)
	near := f.Snapshots[0]
	near.Timestamp = f.From.Add(999 * time.Millisecond)
	empty := f.Snapshots[3]
	empty.Timestamp = f.From.Add(time.Second)
	opts := f.options()
	opts.To = f.From.Add(time.Hour)
	view := RenderStacked(f.Family, []dynamic.Snapshot{f.Snapshots[0], near, empty}, nil, opts)
	nodes := stackedNodes(t, view.Chart)
	layers := stackedClass(nodes, "stack-layer")
	if len(stackedClass(nodes, "stack-mark")) != 0 || len(layers) != 3 {
		t.Fatal("expected three narrow tapers without point decorations")
	}
	for _, layer := range layers {
		points := strings.Fields(layer.attrs["d"])
		if stackedNumber(t, points[7]) <= stackedNumber(t, points[4]) {
			t.Fatalf("subpixel span collapsed or reversed: %v", layer.attrs)
		}
	}
}

func TestStackedDenseMeansKeepRangeStatistics(t *testing.T) {
	f := readStackedFixture(t)
	rows := make([]dynamic.Snapshot, 3200)
	for i := range rows {
		a := 3.0
		if i%2 != 0 {
			a = 7
		}
		if i == 777 {
			a = 9
		}
		rows[i] = dynamic.Snapshot{Timestamp: f.From.Add(time.Duration(i) * time.Second), ValueType: dynamic.Gauge,
			Observations: []dynamic.Observation{{Key: "A", Value: a}, {Key: "B", Value: 10 - a}}}
	}
	opts := Options{From: f.From, To: f.From.Add(3200 * time.Second), Panel: f.Panel}
	view := RenderStacked(f.Family, rows, nil, opts)
	if view.Chart == "" || view.Message != "" {
		t.Fatalf("dense family should draw: %q", view.Message)
	}
	hits := stackedClass(stackedNodes(t, view.Chart), "hit")
	if len(hits) != 3200 {
		t.Fatalf("expected two means per two-second interval, got %d hits", len(hits))
	}
	stamp := utcTimestamp(rows[776].Timestamp)
	at := make(map[string]string)
	for _, hit := range hits {
		if hit.attrs["data-interval-start"] == stamp {
			at[hit.attrs["data-series"]] = hit.attrs["data-value"]
		}
	}
	if at["A"] != "6" || at["B"] != "4" {
		t.Errorf("sampled composition must yield two means, got %v", at)
	}
	if got := stackedClass(stackedNodes(t, view.Legend), "legend-max")[0].text; got != "max 9" {
		t.Errorf("range legend lost original maximum: %q", got)
	}
}

func TestStackedStates(t *testing.T) {
	f := readStackedFixture(t)
	row := func(i int, kind dynamic.ValueType, observations ...dynamic.Observation) dynamic.Snapshot {
		return dynamic.Snapshot{Timestamp: f.From.Add(time.Duration(i) * time.Millisecond), ValueType: kind, Observations: observations}
	}
	value := func(key string, value float64) dynamic.Observation {
		return dynamic.Observation{Key: key, Value: value}
	}
	boundaryRows := make([]dynamic.Snapshot, 1001)
	for i := range boundaryRows {
		boundaryRows[i] = row(i, dynamic.Gauge, value("switch", float64(i%2)))
	}
	wide := make([]dynamic.Snapshot, 64)
	for i := range wide {
		obs := make([]dynamic.Observation, 256)
		for j := range obs {
			obs[j] = value(fmt.Sprintf("cat-%03d", j), float64((i+j)%2))
		}
		wide[i] = row(i, dynamic.Gauge, obs...)
	}
	for _, tc := range []struct {
		name, want string
		rows       []dynamic.Snapshot
		visible    func(string) bool
	}{
		{name: "no snapshots", want: "No data"},
		{name: "successful empty", want: "No categories observed", rows: f.Snapshots[3:4]},
		{name: "filtered", want: "No selected categories", rows: f.Snapshots, visible: func(string) bool { return false }},
		{name: "negative", want: "negative", rows: []dynamic.Snapshot{row(0, dynamic.Gauge, value("A", -1))}},
		{name: "counter", rows: []dynamic.Snapshot{row(0, dynamic.Counter, value("A", 12.34567))}},
		{name: "mixed", want: "mixed value types", rows: []dynamic.Snapshot{row(0, dynamic.Gauge, value("A", 1)), row(1, dynamic.Counter, value("A", 1))}},
		{name: "zero", rows: f.Snapshots[4:]},
		{name: "large", rows: []dynamic.Snapshot{row(0, dynamic.Gauge, value("A", math.MaxFloat64))}},
		{name: "non-finite total", want: "non-finite", rows: []dynamic.Snapshot{row(0, dynamic.Gauge, value("A", math.MaxFloat64), value("B", math.MaxFloat64))}},
		{name: "timestamp budget", rows: boundaryRows},
		{name: "observation budget", rows: wide},
		{name: "unselected negative", rows: []dynamic.Snapshot{row(0, dynamic.Gauge, value("A", 1), value("B", -20))}, visible: func(key string) bool { return key == "A" }},
		{name: "literal key", rows: []dynamic.Snapshot{row(0, dynamic.Gauge, value("Å <\"&\r\n>😀", 0.00001234567), value("B", 0), value("C", 0))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := RenderStacked(f.Family, tc.rows, tc.visible, f.options())
			if (view.Chart == "") != (tc.want != "") || !strings.Contains(view.Message, tc.want) {
				t.Fatalf("chart length %d, message %q, want %q", len(view.Chart), view.Message, tc.want)
			}
			if view.Chart == "" {
				if !strings.Contains(view.Message, f.From.Format(time.RFC3339Nano)) || !strings.Contains(view.Message, f.To.Format(time.RFC3339Nano)) {
					t.Error("state omits the time window")
				}
				return
			}
			nodes := stackedNodes(t, view.Chart)
			if stackedNumber(t, nodes[0].attrs["data-plot-left"]) >= stackedNumber(t, nodes[0].attrs["data-plot-right"]) {
				t.Error("value labels displaced the whole plot")
			}
			for _, hit := range stackedClass(nodes, "hit") {
				if stackedNumber(t, hit.attrs["height"]) <= 0 || stackedNumber(t, hit.attrs["width"]) <= 0 {
					t.Errorf("coincident hit has no area: %v", hit)
				}
			}
			if tc.name == "zero" && stackedClass(nodes, "label-y")[0].attrs["data-value"] != "0" {
				t.Error("zero-only plot should have a nonnegative scale")
			}
			if tc.name == "literal key" {
				hits := stackedClass(nodes, "hit")
				found := slices.ContainsFunc(hits, func(hit stackedNode) bool {
					return hit.attrs["data-series"] == "Å <\"&\r\n>😀" && hit.attrs["data-value"] == "0.00001234567"
				})
				if !found || strings.Contains(view.Chart+view.Legend, "<\"&") {
					t.Error("literal key or exact small reading was altered or unescaped")
				}
			}
		})
	}
}

func TestStackedCoverageOrder(t *testing.T) {
	f := readStackedFixture(t)
	for _, tc := range []struct {
		name           string
		columns, lines bool
		priorities     []string
		want           []string
	}{
		{"implicit area", false, false, nil, []string{"CPU", "IO", "Lock"}},
		{"priority area", false, false, []string{"unseen", "Lock", "IO"}, []string{"Lock", "IO", "CPU"}},
		{"columns", true, false, nil, nil},
		{"lines", false, true, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := f.options()
			opts.Columns, opts.FamilyLines, opts.StackOrder = tc.columns, tc.lines, tc.priorities
			plot := NewDynamicPlot(f.Family, func(key string) bool { return key != "IO" }, opts)
			for _, snapshot := range f.Snapshots {
				plot.Add(snapshot)
			}
			payload, err := plot.ZoomSnapshot(context.Background(), strings.Repeat("a", 64))
			if err != nil {
				t.Fatal(err)
			}
			var got struct{ StackOrder []string }
			if err := json.Unmarshal(payload, &got); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.StackOrder, tc.want) || (tc.want == nil) != (got.StackOrder == nil) {
				t.Errorf("order of observed categories including hidden = %v, want %v", got.StackOrder, tc.want)
			}
		})
	}
}

func TestStackedCoverage(t *testing.T) {
	f := readStackedFixture(t)
	sourceID := strings.Repeat("a", 64)
	payload, err := StackedZoomSnapshot(f.Family, f.Snapshots, f.options(), sourceID)
	if err != nil || len(payload) == 0 {
		t.Fatalf("complete coverage unavailable: %q %v", payload, err)
	}
	var got struct {
		Version  int
		SourceID string
		stackedFixture
	}
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 || got.SourceID != sourceID || got.Panel != f.Panel || got.Family != f.Family ||
		!got.From.Equal(f.From) || !got.To.Equal(f.To) || len(got.Snapshots) != len(f.Snapshots) {
		t.Fatalf("wrong coverage provenance or shape: %s", payload)
	}
	for i, snapshot := range got.Snapshots {
		if !snapshot.Timestamp.Equal(f.Snapshots[i].Timestamp) || snapshot.ValueType != f.Snapshots[i].ValueType ||
			!slices.Equal(snapshot.Observations, f.Snapshots[i].Observations) || snapshot.Observations == nil {
			t.Errorf("coverage changed snapshot T%d: %+v", i+1, snapshot)
		}
	}
	badBounds := f.options()
	badBounds.To = f.To.Add(-1)
	if payload, err := StackedZoomSnapshot(f.Family, f.Snapshots, badBounds, sourceID); err == nil || payload != nil {
		t.Errorf("out-of-range snapshot encoded as coverage: %q (%v)", payload, err)
	}
	if payload, err := StackedZoomSnapshot(f.Family, f.Snapshots, f.options(), "wrong-source"); err == nil || payload != nil {
		t.Errorf("invalid source accepted: %q (%v)", payload, err)
	}
	large := make([]dynamic.Snapshot, 3001)
	for i := range large {
		large[i] = dynamic.Snapshot{Timestamp: f.From.Add(time.Duration(i) * time.Millisecond), ValueType: dynamic.Gauge}
	}
	if payload, err := StackedZoomSnapshot(f.Family, large, f.options(), sourceID); err != nil || payload != nil {
		t.Errorf("oversized timestamp coverage emitted: len=%d err=%v", len(payload), err)
	}
	obs := make([]dynamic.Observation, 256)
	for i := range obs {
		obs[i] = dynamic.Observation{Key: fmt.Sprintf("cat-%03d", i), Value: 1}
	}
	for i := range large[:188] {
		large[i].Observations = obs
	}
	large[187].Observations = obs[:129]
	if payload, err := StackedZoomSnapshot(f.Family, large[:188], f.options(), sourceID); err != nil || payload != nil {
		t.Errorf("oversized original observation coverage emitted: len=%d err=%v", len(payload), err)
	}
	large[187].Observations = obs[:128]
	if payload, err := StackedZoomSnapshot(f.Family, large[:3000], f.options(), sourceID); err != nil || len(payload) == 0 {
		t.Errorf("original coverage at both exact limits unavailable: len=%d err=%v", len(payload), err)
	}
	if payload, err := StackedZoomSnapshot(f.Family, nil, f.options(), sourceID); err != nil || !strings.Contains(string(payload), `"snapshots":[]`) {
		t.Errorf("complete empty coverage unavailable: %s (%v)", payload, err)
	}
}
