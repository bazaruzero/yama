package chart

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

const (
	plotRight  = width - padR
	plotBottom = height - padBot
)

type valueAxis struct {
	ticks          []float64
	full, captions []string
	left           float64
	y              func(float64) float64
	thresholds     bool
}

type thresholdSpan struct {
	config.Threshold
	from, to time.Time
	changes  bool
}

// Use the same effective values for scale, painting and inspection. A
// successful empty read leaves no span. Repeated observations stay flat.
func (opts Options) visitThresholds(paint bool, emit func(thresholdSpan, float64)) {
	for _, threshold := range opts.Thresholds {
		if threshold.Metric == "" {
			threshold.Value = opts.displayValue(threshold.Value)
			emit(thresholdSpan{Threshold: threshold, from: opts.From, to: opts.To}, 0)
			continue
		}
		var last thresholdSpan
		have := false
		step := func(point agent.Point) {
			if have {
				if last.Value == point.Value {
					return
				}
				last.to, last.changes = point.Timestamp, true
				last.Value = opts.displayValue(last.Value)
				emit(last, opts.displayValue(point.Value))
			}
			threshold.Value = point.Value
			last = thresholdSpan{Threshold: threshold, from: point.Timestamp, to: opts.To}
			have = true
		}
		if paint && opts.GaugeSteps != nil && len(opts.GaugeHistory[threshold.Metric]) > 1 {
			opts.GaugeSteps(threshold.Metric, step)
		} else {
			for _, point := range opts.GaugeHistory[threshold.Metric] {
				step(point)
			}
		}
		if have {
			last.Value = opts.displayValue(last.Value)
			emit(last, 0)
		}
	}
}

type axisOptions struct {
	fit, threeDecimals, stack bool
}

func plotValueAxis(low, high float64, opts Options, layout axisOptions) valueAxis {
	hasThresholds := false
	opts.visitThresholds(false, func(span thresholdSpan, _ float64) {
		hasThresholds = true
		low, high = min(low, span.Value), max(high, span.Value)
	})
	if pair := opts.PairScale; pair != nil && pair.ready {
		axis := pair.axis
		axis.thresholds = hasThresholds
		return axis
	}
	layout.fit = layout.fit || hasThresholds
	if opts.PairScale.Measuring() {
		opts.PairScale.observe(low, high, opts, layout)
		return valueAxis{}
	}
	axis := makeValueAxis(low, high, opts, layout)
	axis.thresholds = hasThresholds
	return axis
}

func makeValueAxis(low, high float64, opts Options, layout axisOptions) valueAxis {
	if layout.stack && low == 0 && high == 0 {
		high = 1 // Keep an all-zero stack on a nonnegative axis.
	}
	// Scale before subtracting extrema so large signed and subnormal values
	// can share the same tick and projection arithmetic.
	magnitude := math.Max(math.Abs(low), math.Abs(high))
	scale := 1.0
	if magnitude > 0 {
		_, exponent := math.Frexp(magnitude)
		scale = math.Ldexp(1, exponent-1)
	}
	lo, hi := low/scale, high/scale
	if hi-lo < 1e-10 {
		lo -= 0.5
		hi += 0.5
	}
	step := niceStep((hi-lo)/4*scale) / scale
	if layout.threeDecimals {
		// Adjacent ticks must stay distinct at the precision of CPU readings.
		step = max(step, 0.001/scale)
	}
	if step == 0 || math.IsInf(step, 0) {
		step = math.Max((hi-lo)/4, math.SmallestNonzeroFloat64)
	}
	// Keep at least eight percent of the observed span above the peak.
	first, last := math.Floor(lo/step), math.Ceil((hi+(hi-lo)*0.08)/step)
	ymin, ymax := first*step, last*step
	y := func(value float64) float64 {
		return plotBottom - (value/scale-ymin)/(ymax-ymin)*(plotBottom-padTop)
	}
	// Increment a separate interval index so very large tick indices advance.
	intervals := int(math.Round(last - first))
	ticks := make([]float64, 0, intervals+1)
	for i := 0; i <= intervals; i++ {
		value := (first + float64(i)) * step * scale
		if layout.threeDecimals {
			value = math.Round(value*1000) / 1000
		} else if opts.Sparse || opts.Derived != nil {
			// Suppress multiplication noise (3 × 0.05). The minimum
			// relative span above keeps distinct ticks well separated.
			if rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'g', 14, 64), 64); err == nil {
				value = rounded
			}
		}
		if !math.IsInf(value, 0) {
			ticks = append(ticks, value)
		}
	}
	full := axisLabels(ticks, false)
	wide := full
	if layout.fit {
		wide = append([]string(nil), full...)
		for i, label := range full {
			// Reserve a usable plot even when the exact decimal would run
			// off the entire canvas. The full value stays in accessible text.
			if len(label) > 24 {
				wide[i] = axisScientific(ticks[i])
			}
		}
	}
	left := padL
	for _, label := range wide {
		left = math.Max(left, math.Ceil(12.5*float64(len(label))+8))
	}
	captions := wide
	if opts.CompactYAxis {
		captions = axisLabels(ticks, true)
		if layout.fit {
			for i, caption := range captions {
				if len(caption) > 24 {
					captions[i] = wide[i]
				}
			}
		}
	}
	return valueAxis{ticks: ticks, full: full, captions: captions, left: left, y: y}
}

func intervalAggregation(reduced bool, mode string) string {
	if !reduced {
		return ""
	}
	if mode == "max" || mode == "sum" {
		return mode
	}
	return "mean"
}

func writeChartStart(b *strings.Builder, from, to time.Time, left float64, compact bool, family, aggregation string) {
	label := "Metric chart, UTC"
	switch aggregation {
	case "max":
		label = "Metric chart, interval maxima, UTC"
	case "sum":
		label = "Metric chart, interval sums, UTC"
	case "mean":
		label = "Metric chart, interval means, UTC"
	}
	fmt.Fprintf(b, `<svg class="chart" viewBox="0 0 %g %g" xmlns="http://www.w3.org/2000/svg" role="group" aria-label="%s" data-from="%s" data-to="%s" data-plot-left="%g" data-plot-right="%g" data-plot-top="%g" data-plot-bottom="%g" data-compact="%t"`, width, height, label, utcTimestamp(from), utcTimestamp(to), left, plotRight, padTop, plotBottom, compact)
	if aggregation != "" {
		b.WriteString(` data-resolution="interval"`)
		if aggregation != "mean" {
			fmt.Fprintf(b, ` data-aggregation="%s"`, aggregation)
		}
	}
	if family != "" {
		b.WriteByte(' ')
		b.WriteString(FamilyDataAttributes(family))
	}
	b.WriteByte('>')
}

func timeScale(from, to time.Time, left float64) (func(time.Time) float64, func(int, int) time.Time) {
	span := to.Sub(from)
	x := func(ts time.Time) float64 { return left + float64(ts.Sub(from))/float64(span)*(plotRight-left) }
	tickAt := func(k, divisions int) time.Time {
		if k == divisions {
			return to
		}
		return from.Add(time.Duration(float64(span) * float64(k) / float64(divisions)))
	}
	return x, tickAt
}

// EmptyFrame draws the selected time axis without a value domain or data marks.
func EmptyFrame(from, to time.Time) string {
	return emptyFrame(from, to, valueAxis{}, false)
}

// EmptyFrame keeps the other period's value axis beside an empty state.
func (p *PairScale) EmptyFrame(from, to time.Time) string {
	return emptyFrame(from, to, p.axis, p.opts.CompactYAxis)
}

func emptyFrame(from, to time.Time, axis valueAxis, compact bool) string {
	var b strings.Builder
	left := max(padL, axis.left)
	fmt.Fprintf(&b, `<svg class="empty-chart" viewBox="0 0 %g %g" xmlns="http://www.w3.org/2000/svg" role="group" aria-label="Time axis, UTC" pointer-events="none" data-from="%s" data-to="%s" data-plot-left="%g" data-plot-right="%g" data-plot-top="%g" data-plot-bottom="%g"`, width, height, utcTimestamp(from), utcTimestamp(to), left, plotRight, padTop, plotBottom)
	x, tickAt := timeScale(from, to, left)
	if axis.y != nil {
		fmt.Fprintf(&b, ` data-compact="%t">`, compact)
		writeAxes(&b, axis, x, tickAt, to.Sub(from) >= 12*time.Hour, false, time.Time{}, Options{})
	} else {
		b.WriteByte('>')
		const divisions = 4
		for i := 0; i <= divisions; i++ {
			y := padTop + float64(i)*(plotBottom-padTop)/divisions
			fmt.Fprintf(&b, `<line class="grid" x1="%g" y1="%g" x2="%g" y2="%g"/>`, padL, y, plotRight, y)
		}
		writeTimeLabels(&b, x, tickAt, to.Sub(from) >= 12*time.Hour)
	}
	b.WriteString("</svg>")
	return b.String()
}

func writeAxes(b *strings.Builder, axis valueAxis, x func(time.Time) float64, tickAt func(int, int) time.Time, long, note bool, earliest time.Time, opts Options) {
	for i, value := range axis.ticks {
		y := math.Round(axis.y(value))
		full, caption := axis.full[i], axis.captions[i]
		fmt.Fprintf(b, `<line class="grid" x1="%g" y1="%g" x2="%g" y2="%g"/><text class="label label-y" x="%g" y="%g" text-anchor="end" data-value="%s"`, axis.left, y, plotRight, y, axis.left-6, y+4, full)
		if caption == full {
			fmt.Fprintf(b, `>%s</text>`, full)
			continue
		}
		fmt.Fprintf(b, ` role="img" aria-label="%s"><tspan aria-hidden="true">%s</tspan></text>`, full, caption)
	}
	writeTimeLabels(b, x, tickAt, long)
	if note {
		message := "No earlier samples"
		if opts.Delta {
			message = "No earlier valid deltas"
		} else if opts.Rate {
			message = "No earlier rates"
		}
		fmt.Fprintf(b, `<text class="coverage-note" text-anchor="middle" dominant-baseline="middle" x="%.0f" y="%.0f">%s</text>`, (axis.left+x(earliest))/2, (padTop+plotBottom)/2, message)
	}
}

func writeTimeLabels(b *strings.Builder, x func(time.Time) float64, tickAt func(int, int) time.Time, long bool) {
	layout, formatAttr, divisions := "15:04", "", 6
	if long {
		layout, formatAttr, divisions = "01-02 15:04", ` data-time-format="date-time"`, 2
	}
	for k := 0; k <= divisions; k++ {
		ts := tickAt(k, divisions).UTC()
		anchor := "middle"
		if k == 0 {
			anchor = "start"
		} else if k == divisions {
			anchor = "end"
		}
		fmt.Fprintf(b, `<text class="label label-x" x="%g" y="%g" text-anchor="%s"%s data-time="%s">%s</text>`, math.Round(x(ts)), plotBottom+18, anchor, formatAttr, ts.Format(time.RFC3339Nano), ts.Format(layout))
	}
}

func writeThresholds(b *strings.Builder, axis valueAxis, opts Options) {
	if !axis.thresholds {
		return
	}
	x, _ := timeScale(opts.From, opts.To, axis.left)
	b.WriteString(`<g class="threshold-lines">`)
	opts.visitThresholds(true, func(threshold thresholdSpan, next float64) {
		caption := decimalValue(threshold.Value)
		if opts.Derived != nil {
			caption = opts.derivedFormat(false)(threshold.Value) + opts.derivedSuffix()
		} else if opts.Rate {
			caption += "/s"
		}
		if threshold.Label != "" {
			caption = threshold.Label + " · " + caption
		}
		caption = escapedIdentity(caption)
		y := coord(axis.y(threshold.Value))
		left, right := coord(x(threshold.from)), coord(x(threshold.to))
		fmt.Fprintf(b, `<line class="threshold-line" x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1.5" vector-effect="non-scaling-stroke" pointer-events="none" tabindex="0" role="img" aria-label="%s" data-threshold-caption="%s"`,
			left, right, y, y, threshold.ColorHex, caption, caption)
		if opts.GaugeHistory != nil || opts.automaticUnits() || opts.PairScale != nil {
			fmt.Fprintf(b, ` data-threshold-value="%g"`, threshold.Value)
		}
		if threshold.changes {
			b.WriteString(` data-until-step=""`)
		}
		if left == right {
			b.WriteString(` stroke-linecap="round"`)
		}
		if threshold.LineStyle == "dashed" {
			b.WriteString(` stroke-dasharray="7 5"`)
		}
		b.WriteString(`/>`)
		if threshold.changes {
			nextY := coord(axis.y(next))
			fmt.Fprintf(b, `<line class="threshold-step" x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1.5" vector-effect="non-scaling-stroke" pointer-events="none" aria-hidden="true"`, right, right, y, nextY, threshold.ColorHex)
			if threshold.LineStyle == "dashed" {
				b.WriteString(` stroke-dasharray="7 5"`)
			}
			b.WriteString(`/>`)
		}
	})
	b.WriteString(`</g>`)
}

func writeChartEnd(b *strings.Builder) {
	fmt.Fprintf(b, `<line class="crosshair" visibility="hidden" pointer-events="none" y1="%g" y2="%g"/></svg>`, padTop, plotBottom)
}

func utcTimestamp(stamp time.Time) string {
	return stamp.UTC().Format(time.RFC3339Nano)
}
