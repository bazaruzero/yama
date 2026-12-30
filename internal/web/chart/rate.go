package chart

import (
	"math"
	"slices"
	"sort"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

// namedPlotSeries leaves the original samples available for verified zoom
// coverage. Rates and deltas use only the samples inside this selection.
func namedPlotSeries(series []Series, opts Options) ([]Series, string) {
	return namedBlock(series, opts, nil)
}

func namedBlock(series []Series, opts Options, cursors []counterCursor) ([]Series, string) {
	clipped := Clip(series, opts)
	if opts.change() {
		for i := range clipped {
			if !series[i].savedChanges {
				deriveGaugeChanges(&clipped[i], series[i].Points, opts)
			}
		}
	} else if opts.counter() {
		if invalid := deriveCounterSeries(clipped, opts, cursors); invalid != "" {
			return nil, invalid
		}
	}
	if opts.Derived != nil && opts.Derived.ByteDivisor > 0 {
		for i := range clipped {
			for j := range clipped[i].Points {
				point := &clipped[i].Points[j]
				point.Value = opts.convert(point.Value)
			}
		}
	}
	return clipped, ""
}

// counterCursor preserves only the adjacent operands and gap state across
// cuts. A live selection starts fresh for each series.
type counterCursor struct {
	previous, denominator *agent.Point
	lastRatio             time.Time
	breakBefore           bool
}

func deriveCounterSeries(clipped []Series, opts Options, cursors []counterCursor) string {
	remaining := maxPlotValues
	for i := range clipped {
		if !clipped[i].Hidden {
			var fresh counterCursor
			cursor := &fresh
			if cursors != nil {
				cursor = &cursors[i]
			}
			if opts.ratio() {
				cursor.deriveRatio(&clipped[i], opts)
				continue
			}
			// Sorting after subtraction would detach observed starts and
			// sorting before it would invent pairs across a clock reversal.
			if opts.Delta && !slices.IsSortedFunc(clipped[i].Points, func(a, b agent.Point) int {
				return a.Timestamp.Compare(b.Timestamp)
			}) {
				return "Cannot plot deltas. Counter timestamps are out of order"
			}
			cursor.deriveChanges(&clipped[i], opts.Rate, remaining)
			remaining -= len(clipped[i].pairStarts)
		}
	}
	return ""
}

// deriveChanges replaces the clipped copy in place with one result per valid pair.
func (c *counterCursor) deriveChanges(series *Series, perSecond bool, remaining int) {
	series.rate = perSecond
	samples := series.Points
	series.Points = samples[:0]
	if len(samples) == 0 {
		return
	}
	var previous agent.Point
	if c.previous == nil {
		previous, samples = samples[0], samples[1:]
	} else {
		previous = *c.previous
	}
	for _, sample := range samples {
		elapsed := elapsedNanoseconds(previous.Timestamp, sample.Timestamp)
		start := previous.Timestamp
		value, valid := counterChange(sample.Value-previous.Value, elapsed, perSecond)
		previous = sample
		series.MissingCurrent = !valid
		if series.MissingCurrent {
			if !perSecond {
				// A duplicate can coincide with a valid endpoint. Its bucket
				// loses coverage there, but the next valid pair starts a new run.
				series.rejected = append(series.rejected, sample.Timestamp)
				c.breakBefore = true
			} else if elapsed > 0 {
				series.Breaks = append(series.Breaks, sample.Timestamp)
			}
			continue
		}
		if c.breakBefore {
			series.Breaks = append(series.Breaks, sample.Timestamp)
			c.breakBefore = false
		}
		// A dense plot needs only reset times. Retain starts up to the
		// raw plot budget across all visible series.
		if !perSecond && len(series.pairStarts) < remaining {
			series.pairStarts = append(series.pairStarts, start)
		}
		sample.Value = value
		series.Points = append(series.Points, sample)
	}
	c.previous = &previous
}

func counterChange(increase, elapsed float64, perSecond bool) (float64, bool) {
	if elapsed <= 0 || increase < 0 {
		return 0, false
	}
	if perSecond {
		increase = ratePerSecond(increase, elapsed)
	}
	return max(0, increase), !math.IsNaN(increase) && !math.IsInf(increase, 0)
}

func elapsedNanoseconds(from, to time.Time) float64 {
	seconds := to.Unix() - from.Unix()
	nanos := to.Nanosecond() - from.Nanosecond()
	// Borrow before converting to float64 to retain nanosecond differences
	// across a second boundary and support spans beyond time.Duration.
	if nanos < 0 {
		seconds--
		nanos += int(time.Second)
	}
	return float64(seconds)*float64(time.Second) + float64(nanos)
}

func ratePerSecond(delta, elapsedNanos float64) float64 {
	if math.Mod(elapsedNanos, float64(time.Second)) == 0 {
		return delta / (elapsedNanos / float64(time.Second))
	}
	return scaledQuotient(delta, elapsedNanos, float64(time.Second))
}

// Scale before dividing so that rounding an intermediate fraction cannot
// move a halfway value below the display boundary. If the product overflows,
// scale the denominator instead.
func scaledQuotient(numerator, denominator, scale float64) float64 {
	scaled := numerator * scale
	if math.IsInf(scaled, 0) {
		return numerator / (denominator / scale)
	}
	return scaled / denominator
}

func (s Series) rateBreakBetween(previous, next plottedPoint) bool {
	if len(s.Breaks) == 0 {
		return false
	}
	from, to := previous.Timestamp, next.Timestamp
	if previous.interval.present() {
		// A midpoint can obscure a reset between the actual contributing
		// rates in adjacent intervals. Check those endpoints too.
		compare := func(p agent.Point, at time.Time) int { return p.Timestamp.Compare(at) }
		end, _ := slices.BinarySearchFunc(s.Points, previous.interval.to, compare)
		start, _ := slices.BinarySearchFunc(s.Points, next.interval.from, compare)
		if end > 0 && (len(s.rejected) > 0 || s.Points[end-1].Timestamp.Before(from)) {
			from = s.Points[end-1].Timestamp
		}
		if start < len(s.Points) && (len(s.rejected) > 0 || s.Points[start].Timestamp.After(to)) {
			to = s.Points[start].Timestamp
		}
	}
	i := sort.Search(len(s.Breaks), func(i int) bool { return s.Breaks[i].After(from) })
	return i < len(s.Breaks) && !s.Breaks[i].After(to)
}

func readingFormat(counter bool) func(float64) string {
	if counter {
		return decimalValue
	}
	return fmtVal
}
