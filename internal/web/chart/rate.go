package chart

import (
	"math"
	"slices"
	"sort"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

// namedPlotSeries leaves the original samples available for verified zoom
// coverage. Rates use only the samples inside this selection.
func namedPlotSeries(series []Series, opts Options) []Series {
	clipped := Clip(series, opts)
	if !opts.Rate {
		return clipped
	}
	for i := range clipped {
		if !clipped[i].Hidden {
			deriveRates(&clipped[i])
		}
	}
	return clipped
}

// deriveRates replaces the clipped copy in place with one rate per valid pair.
func deriveRates(series *Series) {
	series.rate = true
	samples := series.Points
	series.Points = samples[:0]
	if len(samples) < 2 {
		return
	}
	previous := samples[0]
	for _, sample := range samples[1:] {
		elapsed := elapsedNanoseconds(previous.Timestamp, sample.Timestamp)
		delta := sample.Value - previous.Value
		previous = sample
		if elapsed <= 0 {
			series.currentRateMissing = true
			continue
		}
		rate := ratePerSecond(delta, elapsed)
		series.currentRateMissing = delta < 0 || math.IsNaN(rate) || math.IsInf(rate, 0)
		if series.currentRateMissing {
			series.rateBreaks = append(series.rateBreaks, sample.Timestamp)
			continue
		}
		sample.Value = max(0, rate)
		series.Points = append(series.Points, sample)
	}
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
	// Keep the interval in nanoseconds to avoid rounding short durations
	// before division. Large deltas can overflow the scaled numerator.
	scaled := delta * float64(time.Second)
	if math.IsInf(scaled, 0) {
		return delta / (elapsedNanos / float64(time.Second))
	}
	return scaled / elapsedNanos
}

func (s Series) rateBreakBetween(previous, next plottedPoint) bool {
	if len(s.rateBreaks) == 0 {
		return false
	}
	from, to := previous.Timestamp, next.Timestamp
	if previous.interval.present() {
		// A midpoint can obscure a reset between the actual contributing
		// rates in adjacent intervals. Check those endpoints too.
		compare := func(p agent.Point, at time.Time) int { return p.Timestamp.Compare(at) }
		end, _ := slices.BinarySearchFunc(s.Points, previous.interval.to, compare)
		start, _ := slices.BinarySearchFunc(s.Points, next.interval.from, compare)
		if end > 0 && s.Points[end-1].Timestamp.Before(from) {
			from = s.Points[end-1].Timestamp
		}
		if start < len(s.Points) && s.Points[start].Timestamp.After(to) {
			to = s.Points[start].Timestamp
		}
	}
	i := sort.Search(len(s.rateBreaks), func(i int) bool { return s.rateBreaks[i].After(from) })
	return i < len(s.rateBreaks) && !s.rateBreaks[i].After(to)
}

func readingFormat(rate bool) func(float64) string {
	if rate {
		return decimalValue
	}
	return fmtVal
}
