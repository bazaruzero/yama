// Package chart renders metric data points as server-side SVG line charts.
package chart

import (
	"encoding/base64"
	"fmt"
	"html"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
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

// palette is the fixed series color cycle for multi-series charts. Index 0
// matches the stylesheet accent so a single-series chart keeps its look.
var palette = []string{"#d97d45", "#3f72af", "#5aa469", "#8e6bbf", "#c44e52", "#4c9a9f"}

// seriesColorAt returns the palette color for series index i, cycling.
func seriesColorAt(i int) string {
	return palette[i%len(palette)]
}

// Options controls the rendering of one chart.
type Options struct {
	// From and To define the visible time window (the x axis domain).
	// Points outside the window are excluded.
	From, To time.Time
	// Panel identifies this plot within the dashboard document.
	Panel string
	// CompactYAxis abbreviates the display of Y-axis values.
	CompactYAxis bool
}

// Series is one named metric series rendered as a single line.
type Series struct {
	// Hidden retains the configured palette position while excluding this series from the plot.
	Hidden bool
	Name   string
	Points []agent.Point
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

// Render returns an inline SVG line chart with one line per series for the
// window in opts, with UTC time and value axis labels and a legend below
// the chart. All series share one absolute y-axis (no normalization).
// A single series keeps the stylesheet accent color and shows a
// min/max/current legend; multiple series get distinct palette colors and a
// per-series legend (name and current value). It returns an empty string
// when no series has points in the window; callers render a no-data state.
func Render(series []Series, opts Options) string {
	in := Clip(series, opts)

	vmin, vmax := 0.0, 0.0
	earliest := opts.To
	first := true
	visible := 0
	for _, s := range in {
		if s.Hidden {
			continue
		}
		visible++
		for _, p := range s.Points {
			if p.Timestamp.Before(earliest) {
				earliest = p.Timestamp
			}
			if first {
				vmin, vmax = p.Value, p.Value
				first = false
				continue
			}
			if p.Value < vmin {
				vmin = p.Value
			}
			if p.Value > vmax {
				vmax = p.Value
			}
		}
	}
	if first {
		return ""
	}

	from, to := opts.From, opts.To
	if to.Equal(from) {
		to = from.Add(time.Second)
	}

	// Scale before subtracting extrema so opposite-sign large values and
	// subnormal ranges can share the same tick and projection arithmetic.
	magnitude := math.Max(math.Abs(vmin), math.Abs(vmax))
	scale := 1.0
	if magnitude > 0 {
		_, exponent := math.Frexp(magnitude)
		scale = math.Ldexp(1, exponent-1)
	}
	lo, hi := vmin/scale, vmax/scale
	// Around a constant value, reserve enough space for distinct readable
	// ticks, even when neighboring samples differ by only one ULP.
	if hi-lo < 1e-10 {
		lo -= 0.5
		hi += 0.5
	}
	step := niceStep((hi-lo)/4*scale) / scale
	if step == 0 || math.IsInf(step, 0) {
		step = math.Max((hi-lo)/4, math.SmallestNonzeroFloat64)
	}
	// Keep at least eight percent of the observed span above the peak,
	// then round upward to a readable tick. Data and summaries stay exact.
	lowTick, highTick := math.Floor(lo/step), math.Ceil((hi+(hi-lo)*0.08)/step)
	ymin, ymax := lowTick*step, highTick*step
	// Count intervals separately: incrementing a large tick index by one
	// can fail to advance at float64 precision.
	intervals := int(math.Round(highTick - lowTick))
	ticks := make([]float64, 0, intervals+1)
	for i := 0; i <= intervals; i++ {
		value := (lowTick + float64(i)) * step * scale
		if math.IsInf(value, 0) {
			continue
		}
		ticks = append(ticks, value)
	}
	fullLabels := axisLabels(ticks, false)
	left := padL
	for _, label := range fullLabels {
		// The narrow layout uses 20-unit tabular labels. Allow for a
		// digit's advance and a small gap on each side of the text.
		left = math.Max(left, math.Ceil(12.5*float64(len(label))+8))
	}
	labels := fullLabels
	if opts.CompactYAxis {
		labels = axisLabels(ticks, true)
	}
	plotRight, plotBottom := width-padR, height-padBot
	xOf := func(ts time.Time) float64 { return left + float64(ts.Sub(from))/float64(to.Sub(from))*(plotRight-left) }
	yOf := func(value float64) float64 { return plotBottom - (value/scale-ymin)/(ymax-ymin)*(plotBottom-padTop) }
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="chart" viewBox="0 0 %g %g" xmlns="http://www.w3.org/2000/svg" role="group" aria-label="Metric chart, UTC" data-from="%s" data-to="%s" data-plot-left="%g" data-plot-right="%g" data-plot-top="%g" data-plot-bottom="%g" data-compact="%t">`, width, height, from.UTC().Format(time.RFC3339Nano), to.UTC().Format(time.RFC3339Nano), left, plotRight, padTop, plotBottom, opts.CompactYAxis)
	for i, value := range ticks {
		y := math.Round(yOf(value))
		full, caption := fullLabels[i], labels[i]
		fmt.Fprintf(&b, `<line class="grid" x1="%g" y1="%g" x2="%g" y2="%g"/><text class="label label-y" x="%g" y="%g" text-anchor="end" data-value="%s"`, left, y, plotRight, y, left-6, y+4, full)
		if caption == full {
			fmt.Fprintf(&b, `>%s</text>`, full)
			continue
		}
		fmt.Fprintf(&b, ` role="img" aria-label="%s"><tspan aria-hidden="true">%s</tspan></text>`, full, caption)
	}
	layout, formatAttr, divisions := "15:04", "", 6
	if to.Sub(from) >= 12*time.Hour {
		layout, formatAttr, divisions = "01-02 15:04", ` data-time-format="date-time"`, 2
	}
	for k := 0; k <= divisions; k++ {
		ts := from.Add(time.Duration(float64(to.Sub(from)) * float64(k) / float64(divisions)))
		anchor := "middle"
		if k == 0 {
			anchor = "start"
		} else if k == divisions {
			anchor = "end"
		}
		fmt.Fprintf(&b, `<text class="label label-x" x="%g" y="%g" text-anchor="%s"%s data-time="%s">%s</text>`, math.Round(xOf(ts)), plotBottom+18, anchor, formatAttr, ts.UTC().Format(time.RFC3339Nano), ts.UTC().Format(layout))
	}
	if earliest.Sub(from) >= to.Sub(from)/2 {
		fmt.Fprintf(&b, `<text class="coverage-note" text-anchor="middle" dominant-baseline="middle" x="%.0f" y="%.0f">No earlier samples</text>`, (left+xOf(earliest))/2, (padTop+plotBottom)/2)
	}
	panelID := base64.RawURLEncoding.EncodeToString([]byte(opts.Panel))
	var hits []hit
	for i, s := range in {
		if s.Hidden || len(s.Points) == 0 {
			continue
		}
		id := fmt.Sprintf("area-%s-%d", panelID, i)
		color := seriesColorAt(i)
		opacity := "0.18"
		if visible > 1 {
			opacity = "0.09"
		}
		fmt.Fprintf(&b, `<defs><linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop stop-color="%s" stop-opacity="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></linearGradient></defs>`, id, color, opacity, color)
		plotted := decimate(s.Points)
		verts := make([][2]float64, len(plotted))
		name := html.EscapeString(s.Name)
		for j, p := range plotted {
			x, y := xOf(p.Timestamp), yOf(p.Value)
			verts[j] = [2]float64{x, y}
			hits = append(hits, hit{x, y, name, p})
		}
		path := smoothPath(verts)
		// A short capped stroke marks an isolated observation.
		if len(verts) == 1 {
			path += " h0.01"
		}
		fmt.Fprintf(&b, `<path class="area" fill="url(#%s)" d="%s V%g H%s Z"/>`, id, path, plotBottom, coord(verts[0][0]))
		fmt.Fprintf(&b, `<path class="line" fill="none" stroke-linejoin="round" stroke-linecap="round" style="stroke:%s" d="%s"/>`, color, path)
	}
	b.WriteString(`<g fill="transparent">`)
	writeHits(&b, hits, left, plotRight, plotBottom)
	b.WriteString("</g>")
	fmt.Fprintf(&b, `<line class="crosshair" visibility="hidden" pointer-events="none" y1="%g" y2="%g"/></svg>`, padTop, plotBottom)
	b.WriteString(Legend(in))
	return b.String()
}

// Legend returns the configured chips and the visible series' summaries.
// Pass the same window-clipped points used to render the chart. A multi-series
// panel can also use this legend to change selection while it has no data.
func Legend(series []Series) string {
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
		name := html.EscapeString(s.Name)
		fmt.Fprintf(&b, `<li class="legend-chip" data-series="%s" data-series-index="%d" style="--series-color:%s">`, name, i, seriesColorAt(i))
		if interactive {
			fmt.Fprintf(&b, `<button type="button" data-series="%s" aria-pressed="%t">`, name, !s.Hidden)
		}
		fmt.Fprintf(&b, `<span class="legend-name">%s</span>`, name)
		if !s.Hidden {
			switch {
			case len(s.Points) == 0:
				b.WriteString(` <strong class="legend-current">—</strong>`)
			case visible == 1:
				low, high := s.Points[0].Value, s.Points[0].Value
				for _, p := range s.Points[1:] {
					low = min(low, p.Value)
					high = max(high, p.Value)
				}
				fmt.Fprintf(&b, ` <strong class="legend-current">current %s</strong> <span class="legend-min">min %s</span> <span class="legend-max">max %s</span>`, decimalValue(s.Points[len(s.Points)-1].Value), decimalValue(low), decimalValue(high))
			default:
				fmt.Fprintf(&b, ` <strong class="legend-current">%s</strong>`, decimalValue(s.Points[len(s.Points)-1].Value))
			}
		}
		if !s.Hidden && len(s.Points) > 0 {
			fmt.Fprintf(&b, ` <span class="legend-mean">mean %s</span>`, meanValue(s.Points))
		}
		if interactive {
			b.WriteString("</button>")
		}
		b.WriteString("</li>")
	}
	b.WriteString("</ul>")
	return b.String()
}

const maxPlottedPoints = 1000

func decimalValue(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// meanValue uses all selected-window readings, before display decimation.
// Scaling and compensated summation avoid overflow and reduce rounding loss.
func meanValue(points []agent.Point) string {
	scale := 0.0
	for _, point := range points {
		scale = math.Max(scale, math.Abs(point.Value))
	}
	if scale == 0 {
		return "0"
	}
	sum, correction := 0.0, 0.0
	for _, point := range points {
		value := point.Value/scale - correction
		next := sum + value
		correction = (next - sum) - value
		sum = next
	}
	mean := math.Max(-1, math.Min(1, sum/float64(len(points)))) * scale
	text := strconv.FormatFloat(math.Round(mean), 'f', 0, 64)
	if text == "-0" {
		return "0"
	}
	return text
}

// decimate keeps the endpoints and the extrema in each occupied time bucket.
// Input comes from the agent in ascending time order. Scale and legend
// calculations use the original points; this reduction only affects drawing.
func decimate(points []agent.Point) []agent.Point {
	if len(points) <= maxPlottedPoints {
		return points
	}
	first, last := points[0].Timestamp, points[len(points)-1].Timestamp
	const buckets = (maxPlottedPoints - 2) / 2
	span := float64(last.Sub(first))
	bucketOf := func(p agent.Point) int {
		if span == 0 {
			return 0
		}
		return min(buckets-1, int(float64(p.Timestamp.Sub(first))/span*buckets))
	}
	out := make([]agent.Point, 1, maxPlottedPoints)
	out[0] = points[0]
	for i := 1; i < len(points)-1; {
		bucket := bucketOf(points[i])
		low, high := i, i
		i++
		for i < len(points)-1 && bucketOf(points[i]) == bucket {
			if points[i].Value < points[low].Value {
				low = i
			}
			if points[i].Value > points[high].Value {
				high = i
			}
			i++
		}
		out = append(out, points[min(low, high)])
		if low != high {
			out = append(out, points[max(low, high)])
		}
	}
	return append(out, points[len(points)-1])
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
	point  agent.Point
}

// writeHits partitions time at adjacent sample midpoints. At shared times,
// vertical midpoints select the closest value. The browser uses native SVG
// hit testing, including on the empty margins before and after the samples.
func writeHits(b *strings.Builder, hits []hit, left, right, bottom float64) {
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].x == hits[j].x {
			return hits[i].y < hits[j].y
		}
		return hits[i].x < hits[j].x
	})
	for i := 0; i < len(hits); {
		end := i + 1
		for end < len(hits) && hits[end].x == hits[i].x {
			end++
		}
		edge := right
		if end < len(hits) {
			edge = math.Round((hits[i].x+hits[end].x)*50) / 100
		}
		top := padTop
		for j := i; j < end; j++ {
			h := hits[j]
			lower := bottom
			if j+1 < end {
				lower = math.Round((h.y+hits[j+1].y)*50) / 100
			}
			ts := h.point.Timestamp.UTC().Format(time.RFC3339Nano)
			value := fmtVal(h.point.Value)
			fmt.Fprintf(b, `<rect class="hit" x="%s" y="%s" width="%s" height="%s" data-x="%s" data-series="%s" data-time="%s" data-value="%s" role="img" aria-label="%s %s %s"/>`, coord(left), coord(top), coord(edge-left), coord(lower-top), coord(h.x), h.series, ts, value, h.series, ts, value)
			top = lower
		}
		left = edge
		i = end
	}
}

// coord rounds geometry to hundredths of a view-box unit for compact SVG.
func coord(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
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
