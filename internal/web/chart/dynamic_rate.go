package chart

import (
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
	if !p.opts.counter() || snapshot.Timestamp.Before(p.opts.From) || snapshot.Timestamp.After(p.opts.To) {
		return
	}
	if snapshot.ValueType != dynamic.Gauge {
		p.rates.wrongReset = true
		return
	}
	markers := p.members(snapshot.Observations)
	if p.invalidIdentity || !p.seen || !snapshot.Timestamp.After(p.previous) {
		return
	}
	// Keep membership so smoothing can distinguish a rejected pair from
	// an ordinary absence. A later sparse marker cannot undo this evidence.
	// Subtract the whole seconds first so the baseline cannot round up
	// to a marker on the next second boundary.
	seconds := float64(p.previous.Unix())
	fraction := float64(p.previous.Nanosecond()) / 1e9
	for _, marker := range markers {
		if baseline, ok := p.rates.previous[marker.Key]; ok && marker.Value-seconds > fraction {
			baseline.reset = true
			p.rates.previous[marker.Key] = baseline
		}
	}
}

func (p *DynamicPlot) rateTypeMessage() string {
	mode := "Rates"
	if p.opts.Delta {
		mode = "Deltas"
	} else if p.opts.ratio() {
		mode = "Ratios"
	}
	switch {
	case p.rates.wrongCounter && p.mixed:
		return "Cannot plot mixed value types. " + mode + " require a counter family"
	case p.rates.wrongCounter:
		return mode + " require a counter family"
	case p.rates.wrongReset:
		return mode + " require a gauge reset family"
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

func dynamicPair(before rateBaseline, value, elapsed float64, perSecond bool) (float64, bool) {
	if before.reset {
		return 0, false
	}
	return counterChange(value-before.value, elapsed, perSecond)
}
