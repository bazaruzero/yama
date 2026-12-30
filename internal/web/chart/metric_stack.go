package chart

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"
)

// RenderMetricStack draws stacked columns or areas for named series in the inclusive window.
// The legend retains every configured series and its original clipped readings.
func RenderMetricStack(series []Series, opts Options) View {
	series, invalid := namedPlotSeries(series, opts)
	if invalid != "" {
		return chartState(View{}, invalid, opts)
	}
	p := newNamedPlot(opts)
	p.addStack(series, opts)
	return p.renderStack(series, opts)
}

func (p *namedPlot) addStack(series []Series, opts Options) {
	if p.invalid != "" || !opts.From.Before(opts.To) {
		return
	}
	visitNamedFrames(series, func(stamp time.Time, readings []plotReading[int]) bool {
		total := stackTotal{automatic: opts.automaticUnits()}
		for i, reading := range readings {
			if reading.value < 0 {
				p.invalid = "Cannot stack negative values. Change the series selection or time range"
				return false
			}
			if i+1 == len(readings) || readings[i+1].key != reading.key {
				total.add(reading.value)
			} else {
				// The legend still summarizes overwritten readings.
				p.overwrittenPeak = max(p.overwrittenPeak, reading.value)
			}
		}
		if math.IsInf(total.value, 0) || math.IsNaN(total.value) {
			p.invalid = nonFiniteStackMessage
			return false
		}
		p.peak = max(p.peak, total.value)
		p.plot.addFrame(stamp, readings)
		return true
	})
}

func (p *namedPlot) renderStack(series []Series, opts Options) View {
	if !opts.From.Before(opts.To) {
		return chartState(View{Legend: Legend(series)}, "Invalid time range", opts)
	}
	if p.invalid != "" {
		return chartState(View{Legend: namedLegend(series, false, opts)}, p.invalid, opts)
	}
	frames, averaged, fits := p.plot.result()
	if !fits {
		return chartState(View{Legend: namedLegend(series, false, opts)}, plotSeriesLimitMessage, opts)
	}
	if len(frames) == 0 {
		return View{Legend: namedLegend(series, true, opts)}
	}
	categories := make([]stackCategory, len(series))
	for i, s := range series {
		categories[i] = stackCategory{
			key: s.Name, order: i, color: s.colorAt(i),
			escapedName: escapedIdentity(s.Name), escapedLabel: escapedIdentity(s.displayLabel()),
		}
	}
	for i, frame := range frames {
		if averaged {
			slices.SortFunc(frame.readings, func(a, b plotReading[int]) int { return cmp.Compare(a.key, b.key) })
			continue
		}
		// Each raw segment uses the last reading for its series at this instant.
		unique := frame.readings[:0]
		for j, reading := range frame.readings {
			if j+1 == len(frame.readings) || frame.readings[j+1].key != reading.key {
				unique = append(unique, reading)
			}
		}
		frames[i].readings = unique
	}
	ctx := context.Background()
	stacks, earliest, high := prepareStack(ctx, frames, opts.automaticUnits(), func(index int) *stackCategory { return &categories[index] })
	var view View
	if opts.automaticUnits() {
		view.Unit = opts.selectStackUnit(p.peak, high, p.overwrittenPeak)
	}
	view.Legend = namedLegend(series, false, opts)
	if math.IsInf(high, 0) || math.IsNaN(high) {
		return chartState(view, nonFiniteStackMessage, opts)
	}
	if opts.Delta {
		for i, frame := range stacks {
			for j, sample := range frame.samples {
				stacks[i].samples[j].delta = series[sample.category.order].deltaInfo(frame.time, frame.interval, opts.To)
			}
		}
	}
	opts.Columns = !opts.StackedArea
	if opts.StackedArea && (opts.counter() || opts.change() || opts.Sparse) {
		markAreaBreaks(stacks, series)
	}
	format := readingFormat(opts.counter())
	if opts.Sparse {
		format = formatScaled
	}
	view.Chart = renderStackSVG(ctx, "", stacks, earliest, high, opts, format)
	return view
}

func markAreaBreaks(frames []stackFrame, series []Series) {
	// Only a series present at both ends can bridge a reset or missing baseline.
	// An absent endpoint already tapers to zero without interrupting peers.
	for i := 1; i < len(frames); i++ {
		left, right := frames[i-1], frames[i]
		var previous, next plottedPoint
		previous.Timestamp, previous.interval = left.time, left.interval
		next.Timestamp, next.interval = right.time, right.interval
		for _, sample := range left.samples {
			if !series[sample.category.order].rateBreakBetween(previous, next) {
				continue
			}
			_, found := slices.BinarySearchFunc(right.samples, sample.category, func(s stackSample, c *stackCategory) int {
				return compareStackOrder(s.category, c)
			})
			if found {
				frames[i].breakBefore = true
				break
			}
		}
	}
}
