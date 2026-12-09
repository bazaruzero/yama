// Package chart renders metric data points as server-side SVG charts.
package chart

import (
	"encoding/base64"
	"fmt"
	"math"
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
	// StackColumns records the shared column mode for a named multi graph.
	StackColumns bool
	// Thresholds are graph-wide reference values in the same units as the data.
	Thresholds []config.Threshold
}

// Series is one named metric series rendered as a line or as columns.
type Series struct {
	// Hidden retains the configured palette position while excluding this series from the plot.
	Hidden bool
	Name   string
	Points []agent.Point
	// ColorHex is an optional #RRGGBB override validated by the graph loader.
	ColorHex string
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

// Render returns an inline SVG line or column chart for the window in opts,
// with UTC time and value axis labels and a legend below
// the chart. All series share one absolute y-axis (no normalization).
// A single series shows a min/max/current legend, and multiple series show a
// legend with each series name and current value. It returns an empty string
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

	if opts.Columns {
		vmin, vmax = min(vmin, 0), max(vmax, 0)
	}
	axis := plotValueAxis(vmin, vmax, opts, opts.Columns)
	left := axis.left
	span := to.Sub(from)
	xOf := func(ts time.Time) float64 { return left + float64(ts.Sub(from))/float64(span)*(plotRight-left) }
	var b strings.Builder
	writeChartStart(&b, from, to, left, opts.CompactYAxis, "")
	writeAxes(&b, axis, xOf, func(k, divisions int) time.Time {
		return from.Add(time.Duration(float64(span) * float64(k) / float64(divisions)))
	}, span >= 12*time.Hour, earliest.Sub(from) >= span/2, earliest)
	panelID := base64.RawURLEncoding.EncodeToString([]byte(opts.Panel))
	var hits []hit
	for i, s := range in {
		if s.Hidden || len(s.Points) == 0 {
			continue
		}
		color := s.colorAt(i)
		plotted := decimate(s.Points)
		name := escapedIdentity(s.Name)
		if opts.Columns {
			for _, p := range plotted {
				hits = append(hits, hit{x: xOf(p.Timestamp), y: axis.y(p.Value), series: name, point: p, color: color})
			}
			continue
		}
		id := fmt.Sprintf("area-%s-%d", panelID, i)
		opacity := "0.18"
		if visible > 1 {
			opacity = "0.09"
		}
		fmt.Fprintf(&b, `<defs><linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop stop-color="%s" stop-opacity="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></linearGradient></defs>`, id, color, opacity, color)
		verts := make([][2]float64, len(plotted))
		for j, p := range plotted {
			x, y := xOf(p.Timestamp), axis.y(p.Value)
			verts[j] = [2]float64{x, y}
			hits = append(hits, hit{x: x, y: y, series: name, point: p})
		}
		path := smoothPath(verts)
		// A short capped stroke marks an isolated observation.
		if len(verts) == 1 {
			path += " h0.01"
		}
		fmt.Fprintf(&b, `<path class="area" fill="url(#%s)" d="%s V%g H%s Z"/>`, id, path, plotBottom, coord(verts[0][0]))
		fmt.Fprintf(&b, `<path class="line" fill="none" stroke-linejoin="round" stroke-linecap="round" style="stroke:%s" d="%s"/>`, color, path)
	}
	if opts.Columns {
		writeMetricColumns(&b, hits, axis)
	} else {
		b.WriteString(`<g fill="transparent">`)
		writeHits(&b, hits, left, plotRight, plotBottom)
		b.WriteString("</g>")
	}
	writeThresholds(&b, axis, opts.Thresholds)
	writeChartEnd(&b)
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
		name := escapedIdentity(s.Name)
		fmt.Fprintf(&b, `<li class="legend-chip" data-series="%s" data-series-index="%d" style="--series-color:%s">`, name, i, s.colorAt(i))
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
	return formatMean(scaledMean(points, func(point agent.Point) float64 { return point.Value }))
}

func formatMean(mean float64) string {
	whole, fraction, _ := strings.Cut(decimalValue(math.Abs(mean)), ".")
	fraction += "000"
	text := whole + "." + fraction[:2]
	if fraction[2] >= '5' {
		// A float with fractional cents is small enough for a uint64 cent
		// count. Use the decimal digits so 1.005 rounds to 1.01.
		cents, _ := strconv.ParseUint(whole+fraction[:2], 10, 64)
		cents++
		text = fmt.Sprintf("%d.%02d", cents/100, cents%100)
	}
	if mean < 0 && text != "0.00" {
		return "-" + text
	}
	return text
}

func scaledMean[T any](readings []T, number func(T) float64) float64 {
	scale := 0.0
	for _, reading := range readings {
		scale = math.Max(scale, math.Abs(number(reading)))
	}
	if scale == 0 {
		return 0
	}
	sum, correction := 0.0, 0.0
	for _, reading := range readings {
		value := number(reading)/scale - correction
		next := sum + value
		correction = (next - sum) - value
		sum = next
	}
	return math.Max(-1, math.Min(1, sum/float64(len(readings)))) * scale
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
	color  string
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
			writeHit(b, h, left, edge, top, lower)
			top = lower
		}
		left = edge
		i = end
	}
}

func writeHit(b *strings.Builder, h hit, left, right, top, bottom float64) {
	ts := utcTimestamp(h.point.Timestamp)
	value := fmtVal(h.point.Value)
	fmt.Fprintf(b, `<rect class="hit" x="%s" y="%s" width="%s" height="%s" data-x="%s" data-series="%s" data-time="%s" data-value="%s" role="img" aria-label="%s %s %s"/>`, coord(left), coord(top), coord(right-left), coord(bottom-top), coord(h.x), h.series, ts, value, h.series, ts, value)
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
