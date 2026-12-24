package chart

import (
	"math"

	"github.com/bazaruzero/yama/internal/dynamic"
)

// dynamicRate keeps only the baselines from the last successful frame.
type dynamicRate struct {
	previous                 map[string]rateBaseline
	coverage                 [][]*float64
	wrongCounter, wrongReset bool
}

type rateBaseline struct {
	value float64
	reset bool
}

// AddReset accepts companion observations in chronological order, before
// any counter snapshot collected at the same instant.
func (p *DynamicPlot) AddReset(snapshot dynamic.Snapshot) {
	if !p.opts.Rate || snapshot.Timestamp.Before(p.opts.From) || snapshot.Timestamp.After(p.opts.To) {
		return
	}
	if snapshot.ValueType != dynamic.Gauge {
		p.rates.wrongReset = true
		return
	}
	if !p.seen || !snapshot.Timestamp.After(p.previous) {
		return
	}
	// Keep membership so smoothing can distinguish a rejected pair from
	// an ordinary absence. A later sparse marker cannot undo this evidence.
	// Subtract the whole seconds first so the baseline cannot round up
	// to a marker on the next second boundary.
	seconds := float64(p.previous.Unix())
	fraction := float64(p.previous.Nanosecond()) / 1e9
	for _, marker := range snapshot.Observations {
		if baseline, ok := p.rates.previous[marker.Key]; ok && marker.Value-seconds > fraction {
			baseline.reset = true
			p.rates.previous[marker.Key] = baseline
		}
	}
}

func (p *DynamicPlot) rateTypeMessage() string {
	switch {
	case p.rates.wrongCounter && p.mixed:
		return "Cannot plot mixed value types. Rates require a counter family"
	case p.rates.wrongCounter:
		return "Rates require a counter family"
	case p.rates.wrongReset:
		return "Rates require a gauge reset family"
	default:
		return ""
	}
}

func (r *dynamicRate) advance(observations []dynamic.Observation) map[string]rateBaseline {
	previous := r.previous
	r.previous = make(map[string]rateBaseline, len(observations))
	for _, observation := range observations {
		r.previous[observation.Key] = rateBaseline{value: observation.Value}
	}
	return previous
}

func dynamicPair(before rateBaseline, value, elapsed float64) (float64, bool) {
	if before.reset || elapsed <= 0 || value < before.value {
		return 0, false
	}
	rate := ratePerSecond(value-before.value, elapsed)
	return max(0, rate), !math.IsNaN(rate) && !math.IsInf(rate, 0)
}
