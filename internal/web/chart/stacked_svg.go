package chart

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
)

type stackVertex struct {
	x       string
	low, hi float64
	start   bool
}

func renderStackSVG(ctx context.Context, family string, frames []stackFrame, earliest time.Time, high float64, opts Options, formatValue func(float64) string) string {
	if ctx.Err() != nil {
		return ""
	}
	axis := plotValueAxis(0, opts.displayValue(high), opts, axisOptions{fit: true, stack: true})
	if opts.PairScale.Measuring() {
		return ""
	}
	if frames[0].interval.present() {
		formatValue = decimalValue
	}
	if opts.automaticUnits() {
		formatValue = opts.derivedFormat(false)
		// Only these prepared frames belong to this render. The original
		// readings and legend statistics remain in their input units.
		for _, frame := range frames {
			if ctx.Err() != nil {
				return ""
			}
			var lower float64
			for i := range frame.samples {
				sample := &frame.samples[i]
				sample.value = opts.displayValue(sample.value)
				sample.lower = lower
				sample.upper = opts.displayValue(sample.upper)
				lower = sample.upper
			}
		}
	}
	var b strings.Builder
	x := writeFrameAxes(&b, axis, family, earliest, opts, frames[0].interval.present())
	hitMode := stackAreaHits
	if opts.Columns {
		hitMode = stackBarHits
		b.WriteString(`<g class="stack-plot column-plot">`)
		writeStackBars(ctx, &b, frames, axis, x, family != "")
	} else {
		b.WriteString(`<g class="stack-plot"`)
		if pair := opts.PairScale; pair != nil && opts.AreaSmoothing {
			fmt.Fprintf(&b, ` data-pair-low="%g" data-pair-high="%g"`, pair.low, pair.high)
		}
		b.WriteByte('>')
		if opts.AreaSmoothing {
			writeAreaBase(ctx, &b, frames)
		}
		writeStackArea(ctx, &b, frames, axis, x, family != "")
		if opts.Sparse || opts.automaticUnits() || opts.counter() && family != "" {
			for i, frame := range frames {
				if frame.interval.present() || i > 0 && !frame.breakBefore || i+1 < len(frames) && !frames[i+1].breakBefore {
					continue
				}
				// An isolated observation has no area span to paint.
				for _, sample := range frame.samples {
					if sample.value == 0 && opts.Sparse {
						writeStackZero(&b, sample.category, x(frame.time), axis.y(sample.upper))
					} else if sample.value != 0 {
						writeStackMark(&b, sample.category, x(frame.time), axis.y(sample.lower), axis.y(sample.upper))
					}
				}
			}
		}
	}
	if ctx.Err() != nil {
		return ""
	}
	writeFrameHits(ctx, &b, frames, axis, x, hitMode, hitFormat{value: formatValue, paired: opts.PairScale != nil})
	if ctx.Err() != nil {
		return ""
	}
	b.WriteString(`</g>`)
	writeThresholds(&b, axis, opts)
	writeChartEnd(&b)
	return b.String()
}

// The browser pairs each bottom-to-top [order, value] with the corresponding
// top-to-bottom hit. This keeps exact readings even for rounded hit text and
// avoids repeating category names. Keep positions without hits as well. In
// interval mode the next start (or chart end) supplies the other edge.
func writeAreaBase(ctx context.Context, b *strings.Builder, frames []stackFrame) {
	type position struct {
		Time        string       `json:"time"`
		BreakBefore bool         `json:"breakBefore,omitempty"`
		RateReset   bool         `json:"rateReset,omitempty"`
		Gaps        []int        `json:"gaps,omitempty"`
		Samples     [][2]float64 `json:"samples,omitempty"`
	}
	b.WriteString(`<metadata class="area-base">[`)
	for i, frame := range frames {
		if ctx.Err() != nil {
			return
		}
		at := frame.time
		if frame.interval.present() {
			at = frame.interval.from
		}
		row := position{Time: utcTimestamp(at), BreakBefore: frame.breakBefore, RateReset: frame.rateReset,
			Gaps: frame.gaps, Samples: make([][2]float64, len(frame.samples))}
		for j, sample := range frame.samples {
			if ctx.Err() != nil {
				return
			}
			row.Samples[j] = [2]float64{float64(sample.category.order), sample.value}
		}
		// Timestamps, ranks and validated finite stack readings only.
		data, _ := json.Marshal(row)
		if i != 0 {
			b.WriteByte(',')
		}
		b.Write(data)
	}
	b.WriteString(`]</metadata>`)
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
	writeChartStart(b, from, to, axis.left, opts.CompactYAxis, family, intervalAggregation(averaged, opts.aggregation()))
	writeAxes(b, axis, x, tickAt, span >= float64(12*time.Hour), elapsed(earliest) >= span/2, earliest, opts)
	return x
}

func writeStackBars(ctx context.Context, b *strings.Builder, frames []stackFrame, axis valueAxis, x func(time.Time) float64, dynamic bool) {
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
		var edges stackDividers
		var below *stackCategory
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
				if dynamic {
					if path := edges.between(below, category); path != nil {
						fmt.Fprintf(path, "M %g %g L %g %g ", left, low, right, low)
					}
					below = category
				}
			}
		}
		edges.write(b, "0.7")
		b.WriteString(`</g>`)
	}
}

// Batch shared edges by stroke. Inherited colors can be white themselves.
type stackDividers struct{ white, dark strings.Builder }

func (d *stackDividers) between(below, above *stackCategory) *strings.Builder {
	if below == nil || colorDistance(below.color, above.color) >= lowContrast {
		return nil
	}
	if colorDistance(below.color, "#ffffff") < lowContrast || colorDistance(above.color, "#ffffff") < lowContrast {
		return &d.dark
	}
	return &d.white
}

func (d *stackDividers) write(b *strings.Builder, opacity string) {
	write := func(path *strings.Builder, stroke string) {
		if path.Len() != 0 {
			fmt.Fprintf(b, `<path class="stack-divider" pointer-events="none" aria-hidden="true" fill="none" stroke="%s" stroke-width="0.9" vector-effect="non-scaling-stroke" style="stroke-opacity:var(--plot-opacity,%s)" d="%s"/>`, stroke, opacity, strings.TrimSpace(path.String()))
		}
	}
	write(&d.white, "#fff")
	write(&d.dark, "#555")
}

func writeStackArea(ctx context.Context, b *strings.Builder, frames []stackFrame, axis valueAxis, x func(time.Time) float64, dynamic bool) {
	// Adjacent spans must share the very same projected coordinate. If
	// rounding would collapse two instants, keep both at full precision.
	type position struct{ left, at, right string }
	positions := make([]position, len(frames))
	var previousX float64
	for i, frame := range frames {
		if ctx.Err() != nil {
			return
		}
		p := &positions[i]
		if frame.interval.present() {
			left, right := intervalEdges(frame.interval, x)
			at := (left + right) / 2
			p.left, p.at, p.right = coord(left), coord(at), coord(right)
			if p.left == p.at || p.at == p.right {
				p.left, p.at, p.right = decimalValue(left), decimalValue(at), decimalValue(right)
			}
		} else {
			at := x(frame.time)
			p.at = coord(at)
			if i > 0 && coord(previousX) == p.at {
				positions[i-1].at, p.at = decimalValue(previousX), decimalValue(at)
			}
			previousX = at
		}
	}
	vertices := make(map[*stackCategory][]stackVertex)
	var edges stackDividers
	walkAreaSpans(ctx, frames, func(span areaSpan) {
		left, right := positions[span.from], positions[span.to]
		x1, x2 := left.at, right.at
		if span.fromEdge {
			x1 = left.left
		}
		if span.toEdge {
			x2 = right.right
		}
		var previous *stackCategory
		walkAreaLayers(ctx, frames[span.from].samples, frames[span.to].samples, func(category *stackCategory, low1, low2, high1, high2 float64) {
			if dynamic {
				if path := edges.between(previous, category); path != nil {
					fmt.Fprintf(path, "M %s %s L %s %s ", x1, coord(axis.y(low1)), x2, coord(axis.y(low2)))
				}
				previous = category
			}
			points := vertices[category]
			if !span.joined || high1 == low1 {
				points = append(points, stackVertex{x: x1, low: low1, hi: high1, start: true})
			}
			vertices[category] = append(points, stackVertex{x: x2, low: low2, hi: high2})
		})
	})
	if ctx.Err() != nil {
		return
	}
	for _, category := range slices.SortedFunc(maps.Keys(vertices), compareStackOrder) {
		points := vertices[category]
		start := 0
		for end := 1; end <= len(points); end++ {
			if ctx.Err() != nil {
				return
			}
			if end == len(points) || points[end].start {
				writeStackSegment(ctx, b, category, points[start:end], axis)
				start = end
			}
		}
	}
	edges.write(b, "1")
}

// A span connects two frame centers or extends one mean to the outer
// edge of its interval. Both painting and color selection visit these spans.
type areaSpan struct {
	from, to         int
	fromEdge, toEdge bool
	joined           bool
}

func walkAreaSpans(ctx context.Context, frames []stackFrame, visit func(areaSpan)) {
	// Raw snapshots, even empty ones, contribute a position. In interval
	// mode a wholly unobserved bucket separates two independent runs.
	occupied := func(frame stackFrame) bool {
		return !frame.interval.present() || len(frame.samples) > 0
	}
	for i, frame := range frames {
		if ctx.Err() != nil {
			return
		}
		if !occupied(frame) {
			continue
		}
		previous := i > 0 && occupied(frames[i-1]) && !frame.breakBefore
		next := i+1 < len(frames) && occupied(frames[i+1]) && !frames[i+1].breakBefore
		if frame.interval.present() && !previous {
			visit(areaSpan{from: i, to: i, fromEdge: true})
		}
		if next {
			visit(areaSpan{from: i, to: i + 1, joined: previous || frame.interval.present()})
		} else if frame.interval.present() {
			visit(areaSpan{from: i, to: i, toEdge: true, joined: true})
		}
	}
}

// Merge two ordered frames in one pass. An absent layer leaves that
// endpoint's cumulative height unchanged, including when lower layers move.
func walkAreaLayers(ctx context.Context, left, right []stackSample, visit func(*stackCategory, float64, float64, float64, float64)) {
	var low1, low2 float64
	for len(left) > 0 || len(right) > 0 {
		if ctx.Err() != nil {
			return
		}
		var category *stackCategory
		if len(right) == 0 || len(left) > 0 && compareStackOrder(left[0].category, right[0].category) <= 0 {
			category = left[0].category
		} else {
			category = right[0].category
		}
		high1, high2 := low1, low2
		if len(left) > 0 && left[0].category == category {
			high1, left = left[0].upper, left[1:]
		}
		if len(right) > 0 && right[0].category == category {
			high2, right = right[0].upper, right[1:]
		}
		if high1 == low1 && high2 == low2 {
			continue
		}
		visit(category, low1, low2, high1, high2)
		low1, low2 = high1, high2
	}
}

func writeStackSegment(ctx context.Context, b *strings.Builder, category *stackCategory, points []stackVertex, axis valueAxis) {
	fmt.Fprintf(b, `<path class="stack-layer" data-series="%s" fill="%s" fill-opacity="1" d="M %s %s`,
		category.escapedName, category.color, points[0].x, coord(axis.y(points[0].hi)))
	for _, point := range points[1:] {
		if ctx.Err() != nil {
			return
		}
		fmt.Fprintf(b, " L %s %s", point.x, coord(axis.y(point.hi)))
	}
	for i := len(points) - 1; i >= 0; i-- {
		if ctx.Err() != nil {
			return
		}
		fmt.Fprintf(b, " L %s %s", points[i].x, coord(axis.y(points[i].low)))
	}
	b.WriteString(` Z"/>`)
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

func writeFrameHits(ctx context.Context, b *strings.Builder, frames []stackFrame, axis valueAxis, x func(time.Time) float64, hitMode frameHitMode, format hitFormat) {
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
			writeFrameHitRegions(ctx, b, frame, axis, left, edge, at, hitMode, format)
		} else if frame.emptySnapshot {
			stamp := utcTimestamp(frame.time)
			fmt.Fprintf(b, `<rect class="hit empty-hit" fill="transparent" x="%g" y="%g" width="%g" height="%g" data-x="%s" data-time="%s" role="img" aria-label="%s No observations"/>`,
				left, padTop, edge-left, plotBottom-padTop, coord(at), stamp, stamp)
		}
		left = edge
	}
}

func writeFrameHitRegions(ctx context.Context, b *strings.Builder, frame stackFrame, axis valueAxis, left, right, at float64, hitMode frameHitMode, format hitFormat) {
	stamp := utcTimestamp(frame.time)
	writeHit := func(sample stackSample, upper, lower float64) {
		name, label := sample.category.escapedName, sample.category.escapedLabel
		value, precision := format.reading(sample.value)
		if frame.interval.present() {
			aggregation := "mean"
			if sample.delta.sum {
				aggregation = "sum"
			}
			writeIntervalHit(b, name, label, at, left, right, upper, lower, frame.interval, aggregation, value, precision, sample.delta.partial)
			return
		}
		extra, period := sample.delta.label(stamp)
		fmt.Fprintf(b, `<rect class="hit" fill="transparent" x="%g" y="%g" width="%g" height="%g" data-x="%s" data-series="%s" data-time="%s"%s data-value="%s" role="img" aria-label="%s %s %s"/>`,
			left, upper, right-left, lower-upper, coord(at), name, stamp, extra+precision, value, label, period, value)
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
