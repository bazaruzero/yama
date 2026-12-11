package chart

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

type stackVertex struct {
	index                   int
	x, left, right, low, hi float64
	zero, narrow            bool
}

func renderStackSVG(ctx context.Context, family string, frames []stackFrame, earliest time.Time, high float64, opts Options, formatValue func(float64) string) string {
	if ctx.Err() != nil {
		return ""
	}
	low, high := thresholdBounds(0, high, opts.Thresholds)
	if low == 0 && high == 0 {
		high = 1 // Keep the nonnegative axis usable when the entire range is zero.
	}
	axis := makeValueAxis(low, high, opts.CompactYAxis, true)
	var b strings.Builder
	x := writeFrameAxes(&b, axis, family, earliest, opts, frames[0].interval.present())
	hitMode := stackAreaHits
	if opts.Columns {
		hitMode = stackBarHits
		b.WriteString(`<g class="stack-plot column-plot">`)
		writeStackBars(ctx, &b, frames, axis, x)
	} else {
		b.WriteString(`<g class="stack-plot">`)
		writeStackArea(ctx, &b, frames, axis, x)
	}
	if ctx.Err() != nil {
		return ""
	}
	writeFrameHits(ctx, &b, frames, axis, x, hitMode, formatValue)
	if ctx.Err() != nil {
		return ""
	}
	b.WriteString(`</g>`)
	writeThresholds(&b, axis, opts)
	writeChartEnd(&b)
	return b.String()
}

func writeFrameAxes(b *strings.Builder, axis valueAxis, family string, earliest time.Time, opts Options, averaged bool) func(time.Time) float64 {
	from, to := opts.From, opts.To
	elapsed := func(t time.Time) float64 {
		return float64(t.Unix()-from.Unix())*1e9 + float64(t.Nanosecond()-from.Nanosecond())
	}
	span := elapsed(to)
	x := func(t time.Time) float64 { return axis.left + elapsed(t)/span*(plotRight-axis.left) }
	tickAt := func(k, divisions int) time.Time {
		if k == divisions {
			return to
		}
		offset := span * float64(k) / float64(divisions)
		if offset < float64(math.MaxInt64) {
			return from.Add(time.Duration(offset))
		}
		// Very wide calendar selections can exceed time.Duration.
		seconds, fraction := math.Modf(offset / 1e9)
		return time.Unix(from.Unix()+int64(seconds), int64(from.Nanosecond())+int64(fraction*1e9))
	}
	writeChartStart(b, from, to, axis.left, opts.CompactYAxis, family, averaged)
	writeAxes(b, axis, x, tickAt, span >= float64(12*time.Hour), elapsed(earliest) >= span/2, earliest, opts.Rate)
	return x
}

func writeStackBars(ctx context.Context, b *strings.Builder, frames []stackFrame, axis valueAxis, x func(time.Time) float64) {
	for i, frame := range frames {
		if ctx.Err() != nil {
			return
		}
		if len(frame.samples) == 0 {
			continue
		}
		at := plotPosition(frame.time, frame.interval, x)
		previous, next := math.Inf(-1), math.Inf(1)
		if i > 0 {
			previous = x(frames[i-1].time)
		}
		if i+1 < len(frames) {
			next = x(frames[i+1].time)
		}
		left, right := columnBounds(at, previous, next, axis.left, plotRight)
		if frame.interval.present() {
			left, right = intervalEdges(frame.interval, x)
			inset := 0.08 * (right - left)
			left, right = left+inset, right-inset
		}
		collapsed := !frame.interval.present() && coord(left) == coord(right)
		b.WriteString(`<g class="chart-column stack-column"`)
		writePlotTime(b, frame.time, frame.interval)
		b.WriteByte('>')
		for _, sample := range frame.samples {
			if ctx.Err() != nil {
				return
			}
			if sample.value == 0 {
				continue // The hit region still exposes the recorded zero.
			}
			category := sample.category
			low, hi := axis.y(sample.lower), axis.y(sample.upper)
			switch {
			case low == hi:
				writeStackZero(b, category, at, hi)
			case collapsed:
				writeStackMark(b, category, at, low, hi)
			default:
				fmt.Fprintf(b, `<rect class="stack-layer stack-bar" data-series="%s" x="%g" y="%g" width="%g" height="%g" fill="%s" fill-opacity="0.7"/>`,
					category.escapedName, left, hi, right-left, low-hi, category.color)
			}
		}
		b.WriteString(`</g>`)
	}
}

func writeStackArea(ctx context.Context, b *strings.Builder, frames []stackFrame, axis valueAxis, x func(time.Time) float64) {
	vertices := make(map[*stackCategory][]stackVertex)
	left := x(frames[0].time)
	for i, frame := range frames {
		if ctx.Err() != nil {
			return
		}
		at := plotPosition(frame.time, frame.interval, x)
		right, nextLeft := at, at
		if frame.interval.present() {
			left, right = intervalEdges(frame.interval, x)
		} else if i+1 < len(frames) {
			next := frames[i+1]
			nextLeft = x(next.time)
			if !sameStackMembers(frame, next) {
				// Move every layer at one boundary when membership or rank changes.
				right = (at + nextLeft) / 2
				nextLeft = right
			}
		}
		for _, sample := range frame.samples {
			if ctx.Err() != nil {
				return
			}
			vertices[sample.category] = append(vertices[sample.category], stackVertex{
				index: i, x: at, left: left, right: right, low: axis.y(sample.lower), hi: axis.y(sample.upper),
				zero: sample.value == 0, narrow: frame.interval.present() && coord(left) == coord(right),
			})
		}
		left = nextLeft
	}
	if ctx.Err() != nil {
		return
	}
	for _, category := range slices.SortedFunc(maps.Keys(vertices), func(a, b *stackCategory) int { return cmp.Compare(a.key, b.key) }) {
		points := vertices[category]
		start := 0
		for end := 1; end <= len(points); end++ {
			if ctx.Err() != nil {
				return
			}
			if end == len(points) || points[end].index != points[end-1].index+1 {
				writeStackSegment(ctx, b, category, points[start:end])
				start = end
			}
		}
	}
}

func writeStackSegment(ctx context.Context, b *strings.Builder, category *stackCategory, points []stackVertex) {
	first := points[0]
	// A single observation needs a mark if its band rounds to one SVG coordinate.
	if len(points) > 1 || first.narrow || coord(first.left) != coord(first.right) {
		fmt.Fprintf(b, `<path class="stack-layer" data-series="%s" fill="%s" fill-opacity="0.7" d="M %s %s`, category.escapedName, category.color, first.formatX(first.left), coord(first.hi))
		for i, point := range points {
			if ctx.Err() != nil {
				return
			}
			if i > 0 {
				fmt.Fprintf(b, " L %s %s", point.formatX(point.left), coord(point.hi))
			}
			if point.right > point.left {
				fmt.Fprintf(b, " L %s %s", point.formatX(point.right), coord(point.hi))
			}
		}
		for i := len(points) - 1; i >= 0; i-- {
			if ctx.Err() != nil {
				return
			}
			point := points[i]
			if point.right > point.left {
				fmt.Fprintf(b, " L %s %s", point.formatX(point.right), coord(point.low))
			}
			fmt.Fprintf(b, " L %s %s", point.formatX(point.left), coord(point.low))
		}
		b.WriteString(` Z"/>`)
	} else if first.low != first.hi {
		writeStackMark(b, category, first.x, first.low, first.hi)
	}
	for _, point := range points {
		if ctx.Err() != nil {
			return
		}
		if point.zero || point.low == point.hi {
			writeStackZero(b, category, point.x, point.hi)
		}
	}
}

func (p stackVertex) formatX(x float64) string {
	if p.narrow {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return coord(x)
}

func writeStackMark(b *strings.Builder, category *stackCategory, at, low, hi float64) {
	fmt.Fprintf(b, `<line class="stack-mark" data-series="%s" x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="3" stroke-linecap="round" vector-effect="non-scaling-stroke"/>`,
		category.escapedName, coord(at), coord(at), coord(low), coord(hi), category.color)
}

func writeStackZero(b *strings.Builder, category *stackCategory, at, y float64) {
	fmt.Fprintf(b, `<circle class="stack-zero" data-series="%s" cx="%s" cy="%s" r="2.5" fill="%s"/>`, category.escapedName, coord(at), coord(y), category.color)
}

type frameHitMode int

const (
	stackAreaHits frameHitMode = iota
	stackBarHits
	familyLineHits
)

func writeFrameHits(ctx context.Context, b *strings.Builder, frames []stackFrame, axis valueAxis, x func(time.Time) float64, hitMode frameHitMode, formatValue func(float64) string) {
	left := axis.left
	for i, frame := range frames {
		if ctx.Err() != nil {
			return
		}
		at := plotPosition(frame.time, frame.interval, x)
		edge := plotRight
		if frame.interval.present() {
			left, edge = intervalEdges(frame.interval, x)
		} else if i+1 < len(frames) {
			mid := (at + x(frames[i+1].time)) / 2
			// Adjacent nanosecond samples can project to the same float64 x.
			edge = max(left+1e-6, min(plotRight-float64(len(frames)-i-1)*1e-6, mid))
		}
		if len(frame.samples) > 0 {
			writeFrameHitRegions(ctx, b, frame, axis, left, edge, at, hitMode, formatValue)
		}
		// Empty snapshots reserve a column with no hit targets.
		left = edge
	}
}

func writeFrameHitRegions(ctx context.Context, b *strings.Builder, frame stackFrame, axis valueAxis, left, right, at float64, hitMode frameHitMode, formatValue func(float64) string) {
	stamp := utcTimestamp(frame.time)
	writeHit := func(sample stackSample, upper, lower float64) {
		name, label := sample.category.escapedName, sample.category.escapedLabel
		if frame.interval.present() {
			writeIntervalHit(b, name, label, at, left, right, upper, lower, frame.interval, sample.value)
			return
		}
		value := formatValue(sample.value)
		fmt.Fprintf(b, `<rect class="hit" fill="transparent" x="%g" y="%g" width="%g" height="%g" data-x="%s" data-series="%s" data-time="%s" data-value="%s" role="img" aria-label="%s %s %s"/>`,
			left, upper, right-left, lower-upper, coord(at), name, stamp, value, label, stamp, value)
	}
	switch hitMode {
	case familyLineHits:
		writeLineHitRegions(ctx, frame.samples, axis, writeHit)
		return
	case stackBarHits:
		writeBarHitRegions(ctx, frame.samples, axis, frame.interval.present(), writeHit)
		return
	}
	upper := padTop
	minHeight := math.Min(2, (plotBottom-padTop)/float64(len(frame.samples)))
	center := func(sample stackSample) float64 { return (axis.y(sample.lower) + axis.y(sample.upper)) / 2 }
	for j := len(frame.samples) - 1; j >= 0; j-- {
		if ctx.Err() != nil {
			return
		}
		sample := frame.samples[j]
		lower := plotBottom
		if j > 0 {
			mid := (center(sample) + center(frame.samples[j-1])) / 2
			// Preserve a distinct hit area even for coincident zero-height layers.
			lower = max(upper+minHeight, min(plotBottom-float64(j)*minHeight, mid))
		}
		writeHit(sample, upper, lower)
		upper = lower
	}
}

func writeBarHitRegions(ctx context.Context, samples []stackSample, axis valueAxis, fullInterval bool, writeHit func(stackSample, float64, float64)) {
	var marks []stackSample
	for j := len(samples) - 1; j >= 0; j-- {
		if ctx.Err() != nil {
			return
		}
		sample := samples[j]
		upper, lower := axis.y(sample.upper), axis.y(sample.lower)
		if upper == lower {
			marks = append(marks, sample)
			continue
		}
		if j == len(samples)-1 {
			upper = padTop
		}
		if fullInterval && lower == axis.y(0) {
			lower = plotBottom
		}
		writeHit(sample, upper, lower)
	}
	if len(marks) == 0 {
		return
	}
	// Give coincident markers separate targets in the headroom above the stack.
	headroom := axis.y(samples[len(samples)-1].upper) - padTop
	if fullInterval && len(marks) == len(samples) {
		headroom = plotBottom - padTop
	}
	for i, sample := range marks {
		if ctx.Err() != nil {
			return
		}
		upper := padTop + headroom*float64(i)/float64(len(marks))
		lower := padTop + headroom*float64(i+1)/float64(len(marks))
		writeHit(sample, upper, lower)
	}
}
