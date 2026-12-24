package chart

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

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
}

func plotValueAxis(low, high float64, opts Options, fit, threeDecimals bool) valueAxis {
	low, high = thresholdBounds(low, high, opts.Thresholds)
	return makeValueAxis(low, high, opts, fit || len(opts.Thresholds) > 0, threeDecimals)
}

func thresholdBounds(low, high float64, thresholds []config.Threshold) (float64, float64) {
	for _, threshold := range thresholds {
		low = min(low, threshold.Value)
		high = max(high, threshold.Value)
	}
	return low, high
}

func makeValueAxis(low, high float64, opts Options, fit, threeDecimals bool) valueAxis {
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
	if threeDecimals {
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
		if threeDecimals {
			value = math.Round(value*1000) / 1000
		} else if opts.Sparse {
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
	if fit {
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
		if fit {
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
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="empty-chart" viewBox="0 0 %g %g" xmlns="http://www.w3.org/2000/svg" role="group" aria-label="Time axis, UTC" pointer-events="none" data-from="%s" data-to="%s" data-plot-left="%g" data-plot-right="%g" data-plot-top="%g" data-plot-bottom="%g">`, width, height, utcTimestamp(from), utcTimestamp(to), padL, plotRight, padTop, plotBottom)
	const divisions = 4
	for i := 0; i <= divisions; i++ {
		y := padTop + float64(i)*(plotBottom-padTop)/divisions
		fmt.Fprintf(&b, `<line class="grid" x1="%g" y1="%g" x2="%g" y2="%g"/>`, padL, y, plotRight, y)
	}
	x, tickAt := timeScale(from, to, padL)
	writeTimeLabels(&b, x, tickAt, to.Sub(from) >= 12*time.Hour)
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
	if len(opts.Thresholds) == 0 {
		return
	}
	b.WriteString(`<g class="threshold-lines">`)
	for _, threshold := range opts.Thresholds {
		caption := decimalValue(threshold.Value)
		if opts.Rate {
			caption += "/s"
		}
		if threshold.Label != "" {
			caption = threshold.Label + " · " + caption
		}
		caption = escapedIdentity(caption)
		y := coord(axis.y(threshold.Value))
		fmt.Fprintf(b, `<line class="threshold-line" x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1.5" vector-effect="non-scaling-stroke" pointer-events="none" tabindex="0" role="img" aria-label="%s" data-threshold-caption="%s"`,
			coord(axis.left), coord(plotRight), y, y, threshold.ColorHex, caption, caption)
		if threshold.LineStyle == "dashed" {
			b.WriteString(` stroke-dasharray="7 5"`)
		}
		b.WriteString(`/>`)
	}
	b.WriteString(`</g>`)
}

func writeChartEnd(b *strings.Builder) {
	fmt.Fprintf(b, `<line class="crosshair" visibility="hidden" pointer-events="none" y1="%g" y2="%g"/></svg>`, padTop, plotBottom)
}

func utcTimestamp(stamp time.Time) string {
	return stamp.UTC().Format(time.RFC3339Nano)
}
