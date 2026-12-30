// Package chart renders metric data points as server-side SVG charts.
package chart

import (
	"container/heap"
	"encoding/base64"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

// SVG canvas dimensions.
const (
	width  = 800.0
	height = 260.0
	padTop = 14.0
	padBot = 30.0 // room for x axis labels; the legend is outside the SVG
	padL   = 48.0 // room for y axis labels
	padR   = 12.0
)

// palette is the fixed fallback color cycle. Index 0 matches the stylesheet accent.
var palette = []string{"#d97d45", "#3f72af", "#5aa469", "#8e6bbf", "#c44e52", "#4c9a9f"}

// Options controls the rendering of one chart.
type Options struct {
	// From and To define the visible time window (the x axis domain).
	// Points outside the window are excluded.
	From, To time.Time
	// Panel identifies this plot within the dashboard document.
	Panel string
	// CompactYAxis abbreviates the display of Y-axis values.
	CompactYAxis bool
	// Columns selects a column chart. Dynamic categories stack within each column.
	Columns bool
	// Aggregation selects "max" or "sum" for dense plots. The default is the mean.
	Aggregation string
	// FamilyLines selects independent lines for a dynamic family.
	FamilyLines bool
	// Sparse observations preserve explicit gaps across display intervals.
	Sparse bool
	// UnitScale describes the display values of a scaled line family.
	UnitScale *UnitScale
	// PairScale coordinates the two selections of an offline comparison.
	PairScale *PairScale
	unitPeak  float64
	// StackColumns records the shared column mode for a named multi graph.
	StackColumns bool
	// StackedArea selects an area stack for named series.
	StackedArea bool
	// AreaSmoothing retains the displayed stack for projection after layout.
	AreaSmoothing bool
	// StackOrder prioritizes exact family area keys or, with StackGroups, group names.
	StackOrder []string
	// StackGroups supplies inherited category order and colors for a family area.
	StackGroups *config.StackGroups
	// Rate interprets each named series or family member as a cumulative counter.
	Rate bool
	// Delta uses the observed increase without dividing by elapsed time.
	Delta bool
	// IdentityKeys matches family members by the ID and generation in their keys.
	IdentityKeys bool
	// SumMembers combines valid member changes over the same two snapshots.
	SumMembers bool
	// Rank selects one set of identities from the original calculated readings.
	Rank *config.FamilyRank
	// Derived selects typed calculations and exact range requests.
	Derived *config.Derived
	// displayDivisor is selected per render from the visible calculated values.
	displayDivisor float64
	// Thresholds are graph-wide reference values in the same units as the data.
	Thresholds []config.Threshold
	// GaugeHistory contains ascending settings for this window with their
	// opening clipped to From. A replay can retain just the extrema for
	// axis measurement and stream the original settings during painting.
	GaugeHistory map[string][]agent.Point
	GaugeSteps   func(metric string, emit func(agent.Point))
}

// Series is one named metric series.
type Series struct {
	// Hidden retains the configured palette position while excluding this series from the plot.
	Hidden bool
	Name   string
	// Label is the display name. An empty label uses Name.
	Label  string
	Points []agent.Point
	// Denominator contains the second verified counter for a named ratio.
	Denominator []agent.Point
	// ColorHex is an optional #RRGGBB override validated by the graph loader.
	ColorHex string
	// Dashed draws a historical guide without an area fill.
	Dashed bool

	// Breaks are ordered timestamps of resets, missing samples or restarts.
	Breaks         []time.Time
	MissingCurrent bool
	// ThreeDecimals is shared by the series of a high-precision panel.
	ThreeDecimals bool
	// UnitScale is shared by series converted to a common unit.
	UnitScale    *UnitScale
	rate         bool
	savedChanges bool
	pairStarts   []time.Time
	rejected     []time.Time    // Invalid delta endpoints for interval coverage.
	summary      *seriesSummary // Offline statistics before resolution reduction.
}

func (s Series) displayLabel() string {
	if s.Label != "" {
		return s.Label
	}
	return s.Name
}

func (s Series) colorAt(index int) string {
	if s.ColorHex != "" {
		return s.ColorHex
	}
	return palette[index%len(palette)]
}

// Clip returns only the points that fall within the window in opts, in
// their original order, for each series.
func Clip(series []Series, opts Options) []Series {
	out := make([]Series, len(series))
	for i, s := range series {
		in := make([]agent.Point, 0, len(s.Points))
		for _, p := range s.Points {
			if p.Timestamp.Before(opts.From) || p.Timestamp.After(opts.To) {
				continue
			}
			in = append(in, p)
		}
		s.Points = in
		out[i] = s
	}
	return out
}

// View contains the chart, its legend, and an optional panel state.
type View struct {
	Chart   string
	Legend  string
	Message string
	// Unit overrides the configured label for this selection only.
	Unit string
	// NoObservations distinguishes empty family history from a filtered or invalid plot.
	NoObservations bool
}

const plotSeriesLimitMessage = "Too many visible series. Select fewer series"

type seriesCursor struct {
	index  int
	points []agent.Point
}

type seriesQueue []seriesCursor

func (q seriesQueue) Len() int { return len(q) }
func (q seriesQueue) Less(i, j int) bool {
	if order := q[i].points[0].Timestamp.Compare(q[j].points[0].Timestamp); order != 0 {
		return order < 0
	}
	return q[i].index < q[j].index
}
func (q seriesQueue) Swap(i, j int)  { q[i], q[j] = q[j], q[i] }
func (q *seriesQueue) Push(item any) { *q = append(*q, item.(seriesCursor)) }
func (q *seriesQueue) Pop() any {
	last := len(*q) - 1
	item := (*q)[last]
	(*q)[last] = seriesCursor{}
	*q = (*q)[:last]
	return item
}

// visitNamedFrames merges the visible series by exact source time, using one
// cursor per series instead of building a second copy of the full history.
func visitNamedFrames(series []Series, visit func(time.Time, []plotReading[int]) bool) {
	var queue seriesQueue
	for i, s := range series {
		if s.Hidden || len(s.Points) == 0 {
			continue
		}
		points := s.Points
		compare := func(a, b agent.Point) int { return a.Timestamp.Compare(b.Timestamp) }
		if !slices.IsSortedFunc(points, compare) {
			points = slices.Clone(points)
			slices.SortStableFunc(points, compare)
		}
		queue = append(queue, seriesCursor{index: i, points: points})
	}
	heap.Init(&queue)
	var readings []plotReading[int]
	for len(queue) != 0 {
		stamp := queue[0].points[0].Timestamp.UTC()
		readings = readings[:0]
		for len(queue) != 0 && queue[0].points[0].Timestamp.Equal(stamp) {
			head := &queue[0]
			for len(head.points) != 0 && head.points[0].Timestamp.Equal(stamp) {
				readings = append(readings, plotReading[int]{key: head.index, value: head.points[0].Value})
				head.points = head.points[1:]
			}
			if len(head.points) == 0 {
				heap.Pop(&queue)
			} else {
				heap.Fix(&queue, 0)
			}
		}
		if !visit(stamp, readings) {
			return
		}
	}
}

type plottedPoint struct {
	agent.Point
	interval plotInterval
	delta    deltaInfo
}

// Render draws the selected named series as lines or adjacent columns.
func Render(series []Series, opts Options) View {
	in, invalid := namedPlotSeries(series, opts)
	if invalid != "" {
		return chartState(View{}, invalid, opts)
	}
	p := newNamedPlot(opts)
	p.addLines(in, opts)
	return p.renderLines(in, opts)
}

type namedPlot struct {
	plot                  *plotAccumulator[int]
	peak, overwrittenPeak float64
	invalid               string
}

func newNamedPlot(opts Options) namedPlot {
	from, to := opts.From, opts.To
	if !from.Before(to) {
		to = from.Add(time.Second)
	}
	plot := newPlotAccumulator[int](from, to)
	plot.aggregation = opts.aggregation()
	return namedPlot{plot: plot}
}

func (p *namedPlot) addLines(in []Series, opts Options) {
	visitNamedFrames(in, func(at time.Time, readings []plotReading[int]) bool {
		if opts.automaticUnits() {
			for _, reading := range readings {
				p.peak = max(p.peak, math.Abs(reading.value))
			}
		}
		p.plot.addFrame(at, readings)
		return true
	})
}

func (p *namedPlot) renderLines(in []Series, opts Options) View {
	plot := p.plot
	from, to := plot.from, plot.to
	var unit string
	if opts.automaticUnits() {
		unit = opts.selectDisplayUnit(p.peak, 0)
	}
	frames, reduced, fits := plot.result()
	if !fits {
		return View{Legend: Legend(in), Message: plotSeriesLimitMessage}
	}

	plotted := make([][]plottedPoint, len(in))
	earliest := to
	first := true
	var vmin, vmax float64
	for _, frame := range frames {
		for _, value := range frame.readings {
			point := plottedPoint{Point: agent.Point{Timestamp: frame.at, Value: opts.displayValue(value.value)}, interval: frame.interval}
			if opts.Delta {
				point.delta = in[value.key].deltaInfo(frame.at, frame.interval, to)
			}
			plotted[value.key] = append(plotted[value.key], point)
			if first {
				earliest, vmin, vmax = frame.at, point.Value, point.Value
				if reduced {
					earliest = frame.interval.from
				}
				first = false
			}
			vmin, vmax = min(vmin, point.Value), max(vmax, point.Value)
		}
	}
	if first {
		return View{Legend: namedLegend(in, true, opts)}
	}

	if opts.Delta && math.IsInf(vmax, 0) {
		return chartState(View{Legend: Legend(in)}, nonFiniteDeltaMessage, opts)
	}

	if opts.Columns {
		vmin, vmax = min(vmin, 0), max(vmax, 0)
	}
	fit := opts.Columns || reduced || opts.Derived != nil && opts.Derived.AutoDurationUnit != 0
	axis := plotValueAxis(vmin, vmax, opts, axisOptions{fit: fit, threeDecimals: in[0].ThreeDecimals})
	if opts.PairScale.Measuring() {
		return View{}
	}
	left := axis.left
	span := to.Sub(from)
	xOf, tickAt := timeScale(from, to, left)
	var b strings.Builder
	aggregation := intervalAggregation(reduced, plot.aggregation)
	writeChartStart(&b, from, to, left, opts.CompactYAxis, "", aggregation)
	writeAxes(&b, axis, xOf, tickAt, span >= 12*time.Hour, earliest.Sub(from) >= span/2, earliest, opts)

	panelID := base64.RawURLEncoding.EncodeToString([]byte(opts.Panel))
	visible := 0
	for _, s := range in {
		if !s.Hidden {
			visible++
		}
	}
	var hits []hit
	for i, points := range plotted {
		if len(points) == 0 {
			continue
		}
		s := in[i]
		color, name := s.colorAt(i), escapedIdentity(s.Name)
		label := escapedIdentity(s.displayLabel())
		for _, p := range points {
			hits = append(hits, hit{
				x: plotPosition(p.Timestamp, p.interval, xOf), y: axis.y(p.Value),
				series: name, label: label, point: p, color: color,
			})
		}
		if opts.Columns {
			continue
		}
		id := fmt.Sprintf("area-%s-%d", panelID, i)
		if !s.Dashed {
			writeLineGradient(&b, id, color, visible)
		}
		// An empty interval or reset breaks both the fill and the line.
		for start := 0; start < len(points); {
			end := start + 1
			for end < len(points) {
				previous, next := points[end-1], points[end]
				if (reduced && !previous.interval.to.Equal(next.interval.from)) || s.rateBreakBetween(previous, next) {
					break
				}
				end++
			}
			verts := make([][2]float64, end-start)
			for j, p := range points[start:end] {
				verts[j] = [2]float64{plotPosition(p.Timestamp, p.interval, xOf), axis.y(p.Value)}
			}
			writeLineRun(&b, id, color, "", verts, s.Dashed)
			start = end
		}
	}
	format := hitFormat{value: readingFormat(opts.counter()), aggregation: aggregation, paired: opts.PairScale != nil}
	if reduced {
		format.value = decimalValue
	}
	if opts.Derived != nil {
		format.value = opts.derivedFormat(false)
	} else if in[0].ThreeDecimals {
		format.value = formatThreeDecimals
	} else if opts.Sparse || in[0].UnitScale != nil {
		format.value = formatScaled
	}
	if opts.Columns {
		writeMetricColumns(&b, hits, axis, xOf, format)
	} else {
		b.WriteString(`<g fill="transparent">`)
		writeHits(&b, hits, left, plotRight, plotBottom, xOf, format)
		b.WriteString("</g>")
	}
	writeThresholds(&b, axis, opts)
	writeChartEnd(&b)
	return View{Chart: b.String(), Legend: namedLegend(in, false, opts), Unit: unit}
}

// Legend returns the configured chips and the visible series' summaries.
// Pass the same window-clipped points used to render the chart. A multi-series
// panel can also use this legend to change selection while it has no data.
func Legend(series []Series) string {
	return namedLegend(series, false, Options{})
}

func namedLegend(series []Series, emptyWindow bool, opts Options) string {
	if len(series) == 0 {
		return ""
	}
	var b strings.Builder
	visible := 0
	for _, s := range series {
		if !s.Hidden {
			visible++
		}
	}
	b.WriteString(`<ul class="legend" aria-label="Series">`)
	interactive := len(series) > 1
	for i, s := range series {
		name := escapedIdentity(s.Name)
		fmt.Fprintf(&b, `<li class="legend-chip" data-series="%s" data-series-index="%d" style="--series-color:%s">`, name, i, s.colorAt(i))
		if interactive {
			fmt.Fprintf(&b, `<button type="button" data-series="%s" aria-pressed="%t">`, name, !s.Hidden)
		}
		fmt.Fprintf(&b, `<span class="legend-name">%s</span>`, escapedIdentity(s.displayLabel()))
		if !s.Hidden && emptyWindow {
			// Keep the fallback summaries labeled even without the browser's legend table.
			b.WriteString(` <strong class="legend-current">current —</strong> <span class="legend-min">min —</span> <span class="legend-max">max —</span> <span class="legend-mean">mean —</span>`)
		} else if !s.Hidden {
			suffix := ""
			format := decimalValue
			if s.ThreeDecimals {
				format = formatThreeDecimals
			} else if opts.Sparse || s.UnitScale != nil {
				format = formatScaled
			}
			if s.rate {
				suffix = "/s"
				format = formatTwoDecimals
			}
			if opts.Derived != nil {
				format, suffix = opts.derivedSummary(false), escapedIdentity(opts.derivedSuffix())
			}
			stats := s.summary
			if stats == nil {
				stats = &seriesSummary{}
				stats.add(s.Points)
			}
			current := "—"
			if stats.mean.count > 0 && !s.MissingCurrent {
				current = format(stats.last) + suffix
				if visible == 1 {
					current = "current " + current
				}
			}
			fmt.Fprintf(&b, ` <strong class="legend-current">%s</strong>`, current)
			if stats.mean.count > 0 {
				fmt.Fprintf(&b, ` <span class="legend-min">min %s%s</span> <span class="legend-max">max %s%s</span>`,
					format(stats.low), suffix, format(stats.high), suffix)
				fmt.Fprintf(&b, ` <span class="legend-mean">mean %s%s</span>`, meanValue(stats.mean, s, opts), suffix)
			}
		}
		if interactive {
			b.WriteString("</button>")
		}
		b.WriteString("</li>")
	}
	b.WriteString("</ul>")
	return b.String()
}

func decimalValue(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

type seriesSummary struct {
	low, high, last float64
	mean            valueMean
}

func (s *seriesSummary) add(points []agent.Point) {
	for _, point := range points {
		if s.mean.count == 0 {
			s.low, s.high = point.Value, point.Value
		}
		s.low, s.high = min(s.low, point.Value), max(s.high, point.Value)
		s.last = point.Value
		s.mean.add(point.Value)
	}
}

// meanValue uses all selected-window readings before display averaging.
func meanValue(mean valueMean, s Series, opts Options) string {
	if opts.Derived != nil {
		return opts.derivedSummary(true)(mean.average())
	}
	if s.ThreeDecimals {
		return formatThreeDecimals(mean.average())
	}
	if opts.Sparse || s.UnitScale != nil {
		return formatScaled(mean.average())
	}
	return formatTwoDecimals(mean.average())
}

// Retain three significant digits for small components of a much larger
// total, such as a 4 KiB value log on a GiB axis. Match zoom.js.
func formatScaled(value float64) string {
	if value == 0 {
		return "0"
	}
	places := max(3, 2-int(math.Floor(math.Log10(math.Abs(value)))))
	text := strconv.FormatFloat(value, 'f', places, 64)
	return strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
}

func formatThreeDecimals(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }

func formatTwoDecimals(value float64) string {
	return formatDecimalPlaces(value, 2)
}

// Round the shortest decimal representation, so 1.005 displays as 1.01.
// Carry through the digits directly to avoid scaling large values.
func formatDecimalPlaces(value float64, places int) string {
	whole, fraction, _ := strings.Cut(decimalValue(math.Abs(value)), ".")
	fraction += strings.Repeat("0", places+1)
	text := whole
	if places > 0 {
		text += "." + fraction[:places]
	}
	if fraction[places] >= '5' {
		digits := []byte("0" + text)
		for i := len(digits) - 1; i >= 0; i-- {
			if digits[i] == '.' {
				continue
			}
			if digits[i] != '9' {
				digits[i]++
				break
			}
			digits[i] = '0'
		}
		text = strings.TrimPrefix(string(digits), "0")
	}
	if value < 0 && strings.Trim(text, "0.") != "" {
		return "-" + text
	}
	return text
}

func niceStep(target float64) float64 {
	if target == 0 {
		return 0
	}
	base := math.Pow10(int(math.Floor(math.Log10(target))))
	for _, factor := range []float64{1, 2, 5} {
		if target <= factor*base {
			return factor * base
		}
	}
	return 10 * base
}

type hit struct {
	x, y   float64
	series string
	label  string
	point  plottedPoint
	color  string
}

type hitFormat struct {
	value       func(float64) string
	aggregation string
	paired      bool
}

// A rounded label can turn a small difference into zero. Preserve the
// unrounded value in the shared display unit only where a pair needs it.
func (f hitFormat) reading(v float64) (text, extra string) {
	text = f.value(v)
	if f.paired {
		if displayed, err := strconv.ParseFloat(text, 64); err != nil || displayed != v {
			extra = ` data-precise-value="` + decimalValue(v) + `"`
		}
	}
	return text, extra
}

// writeHits partitions time at adjacent sample midpoints. At shared times,
// vertical midpoints select the closest value. The browser uses native SVG
// hit testing, including on the empty margins before and after the samples.
func writeHits(b *strings.Builder, hits []hit, left, right, bottom float64, x func(time.Time) float64, format hitFormat) {
	samePosition := func(a, b hit) bool {
		if a.point.interval.present() {
			return a.point.interval.from.Equal(b.point.interval.from)
		}
		return a.x == b.x
	}
	sort.SliceStable(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if samePosition(a, b) {
			return a.y < b.y
		}
		if a.point.interval.present() {
			return a.point.interval.from.Before(b.point.interval.from)
		}
		return a.x < b.x
	})
	for i := 0; i < len(hits); {
		end := i + 1
		for end < len(hits) && samePosition(hits[i], hits[end]) {
			end++
		}
		edge := right
		if end < len(hits) {
			edge = math.Round((hits[i].x+hits[end].x)*50) / 100
		}
		interval := hits[i].point.interval
		if interval.present() {
			left, edge = intervalEdges(interval, x)
		}
		top := padTop
		for j := i; j < end; j++ {
			h := hits[j]
			lower := bottom
			if j+1 < end {
				lower = math.Round((h.y+hits[j+1].y)*50) / 100
			}
			writeHit(b, h, left, edge, top, lower, format)
			top = lower
		}
		left = edge
		i = end
	}
}

func (p plotInterval) present() bool { return p.from.Before(p.to) }

func plotPosition(stamp time.Time, p plotInterval, x func(time.Time) float64) float64 {
	if !p.present() {
		return x(stamp)
	}
	left, right := intervalEdges(p, x)
	return (left + right) / 2
}

func intervalEdges(p plotInterval, x func(time.Time) float64) (float64, float64) {
	left, right := x(p.from), x(p.to)
	if left == right {
		left = right - 1e-6
	}
	return left, right
}

func writePlotTime(b *strings.Builder, at time.Time, interval plotInterval) {
	if interval.present() {
		fmt.Fprintf(b, ` data-interval-start="%s" data-interval-end="%s"`, utcTimestamp(interval.from), utcTimestamp(interval.to))
		return
	}
	fmt.Fprintf(b, ` data-time="%s"`, utcTimestamp(at))
}

func writeHit(b *strings.Builder, h hit, left, right, top, bottom float64, format hitFormat) {
	value, precision := format.reading(h.point.Value)
	if h.point.interval.present() {
		writeIntervalHit(b, h.series, h.label, h.x, left, right, top, bottom, h.point.interval, format.aggregation, value, precision, h.point.delta.partial)
		return
	}
	ts := utcTimestamp(h.point.Timestamp)
	extra, period := h.point.delta.label(ts)
	fmt.Fprintf(b, `<rect class="hit" x="%s" y="%s" width="%s" height="%s" data-x="%s" data-series="%s" data-time="%s"%s data-value="%s" role="img" aria-label="%s %s %s"/>`,
		coord(left), coord(top), coord(right-left), coord(bottom-top), coord(h.x), h.series, ts, extra+precision, value, h.label, period, value)
}

func writeIntervalHit(b *strings.Builder, series, label string, at, left, right, top, bottom float64, interval plotInterval, aggregation, value, extra string, partial bool) {
	if partial {
		extra += ` data-partial="true"`
		aggregation = "partial " + aggregation
	}
	start, end := utcTimestamp(interval.from), utcTimestamp(interval.to)
	fmt.Fprintf(b, `<rect class="hit" fill="transparent" x="%g" y="%g" width="%g" height="%g" data-x="%s" data-series="%s" data-interval-start="%s" data-interval-end="%s"%s data-value="%s" role="img" aria-label="%s %s %s, %s to %s"/>`,
		left, top, right-left, bottom-top, coord(at), series, start, end, extra, value, label, aggregation, value, start, end)
}

// roundCoord rounds geometry to hundredths of a view-box unit for compact SVG.
func roundCoord(v float64) float64 {
	return math.Round(v*100) / 100
}

func coord(v float64) string {
	return strconv.FormatFloat(roundCoord(v), 'f', -1, 64)
}

func writeLineGradient(b *strings.Builder, id, color string, visible int) {
	opacity := "0.18"
	if visible > 1 {
		opacity = "0.09"
	}
	fmt.Fprintf(b, `<defs><linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop stop-color="%s" stop-opacity="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></linearGradient></defs>`, id, color, opacity, color)
}

func writeLineRun(b *strings.Builder, id, color, escapedSeries string, points [][2]float64, dashed bool) {
	path := linePath(points)
	attributes := ""
	if dashed {
		attributes = ` stroke-dasharray="6 4"`
	} else {
		fmt.Fprintf(b, `<path class="area" fill="url(#%s)" d="%s V%g H%s Z"/>`, id, path, plotBottom, coord(points[0][0]))
	}
	if escapedSeries != "" {
		attributes += ` data-series="` + escapedSeries + `"`
	} else if len(points) == 1 {
		attributes += ` data-isolated="true"`
	}
	fmt.Fprintf(b, `<path class="line"%s fill="none" stroke-linejoin="round" stroke-linecap="round" style="stroke:%s" d="%s"/>`, attributes, color, path)
}

func linePath(vertices [][2]float64) string {
	path := smoothPath(vertices)
	if len(vertices) == 1 {
		path += " h0.01"
	}
	return path
}

// smoothPath returns a smooth SVG path through the vertices: a monotone
// cubic Bézier (Fritsch–Carlson tangents converted to Bézier control
// points). The curve passes exactly through every vertex and never
// overshoots it, giving rounded joins without data distortion. Zero-width
// segments (duplicate x) draw nothing.
func smoothPath(v [][2]float64) string {
	if len(v) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "M %s %s", coord(v[0][0]), coord(v[0][1]))
	if len(v) == 1 {
		return b.String()
	}
	n := len(v) - 1
	deltas := make([]float64, n)
	for k := 0; k < n; k++ {
		dx := v[k+1][0] - v[k][0]
		if dx != 0 {
			deltas[k] = (v[k+1][1] - v[k][1]) / dx
		}
	}
	tangents := make([]float64, len(v))
	tangents[0] = deltas[0]
	tangents[n] = deltas[n-1]
	for k := 1; k < n; k++ {
		if deltas[k-1]*deltas[k] <= 0 {
			tangents[k] = 0
		} else {
			tangents[k] = (deltas[k-1] * deltas[k]) / (deltas[k-1] + deltas[k])
		}
	}
	started := false
	for k := 0; k < n; k++ {
		dx := v[k+1][0] - v[k][0]
		if dx == 0 {
			continue
		}
		// Additional cubic segments reuse the first SVG command.
		if !started {
			b.WriteString(" C")
			started = true
		}
		fmt.Fprintf(&b, " %s %s %s %s %s %s",
			coord(v[k][0]+dx/3), coord(v[k][1]+tangents[k]*dx/3),
			coord(v[k+1][0]-dx/3), coord(v[k+1][1]-tangents[k+1]*dx/3),
			coord(v[k+1][0]), coord(v[k+1][1]))
	}
	return b.String()
}

// fmtVal formats a chart value compactly with two decimals.
func fmtVal(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}
