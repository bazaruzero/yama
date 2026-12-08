package chart

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// RenderMetricStack draws columns for a named metric group in the inclusive window.
// The legend retains every configured series and its original clipped readings.
func RenderMetricStack(series []Series, opts Options) StackedView {
	series = Clip(series, opts)
	view := StackedView{Legend: Legend(series)}
	state := func(message string) StackedView {
		view.Message = fmt.Sprintf("%s (%s – %s)", message, utcTimestamp(opts.From), utcTimestamp(opts.To))
		return view
	}
	if !opts.From.Before(opts.To) {
		return state("Invalid time range")
	}
	var frames []stackFrame
	byTime := make(map[time.Time]int)
	for i, s := range series {
		if s.Hidden || len(s.Points) == 0 {
			continue
		}
		category := &stackCategory{label: escapedIdentity(s.Name), color: s.colorAt(i)}
		for _, point := range s.Points {
			if point.Value < 0 {
				return state("Cannot stack negative values. Change the series selection or time range")
			}
			stamp := point.Timestamp.UTC()
			index, found := byTime[stamp]
			if !found {
				index = len(frames)
				byTime[stamp] = index
				frames = append(frames, stackFrame{time: stamp})
			}
			frame := &frames[index]
			// This series is still at the top if an earlier reading matched
			// the same instant. Replace that segment with the last reading.
			last := len(frame.samples) - 1
			if last >= 0 && frame.samples[last].category == category {
				frame.samples[last].value = point.Value
				continue
			}
			frame.samples = append(frame.samples, stackSample{category: category, value: point.Value})
		}
	}
	if len(frames) == 0 {
		return view
	}
	slices.SortFunc(frames, func(a, b stackFrame) int { return a.time.Compare(b.time) })
	var high float64
	for i := range frames {
		frame := &frames[i]
		for j := range frame.samples {
			sample := &frame.samples[j]
			sample.lower = frame.total
			frame.total += sample.value
			sample.upper = frame.total
		}
		if math.IsInf(frame.total, 0) || math.IsNaN(frame.total) {
			return state("Cannot stack a non-finite total. Change the series selection or time range")
		}
		high = max(high, frame.total)
	}
	frames = reduceStack(frames)
	if frames == nil {
		return state("Too much detail to stack. Select a shorter range")
	}
	if high == 0 {
		high = 1
	}
	opts.Columns = true
	view.Chart = renderStackSVG("", frames, frames[0].time, high, opts, fmtVal)
	return view
}
