package chart

import "math"

// PairScale collects the bounds of two local renders before either is drawn.
// The zero value measures in input units. Resolve fixes the projection for
// both periods without sharing their readings or effective threshold spans.
type PairScale struct {
	// OSPeak is selected by the OS catalog in source units.
	OSPeak float64

	low, high, peak, hiddenPeak float64
	seen, ready                 bool
	layout                      axisOptions
	opts                        Options
	axis                        valueAxis
}

// Measuring is false for ordinary renders and resolved comparisons.
func (p *PairScale) Measuring() bool { return p != nil && !p.ready }

func (p *PairScale) observe(low, high float64, opts Options, layout axisOptions) {
	if !p.seen {
		p.low, p.high, p.seen = low, high, true
		p.opts = Options{CompactYAxis: opts.CompactYAxis, Sparse: opts.Sparse, Derived: opts.Derived}
		p.layout = layout
	}
	p.low, p.high = min(p.low, low), max(p.high, high)
	p.peak = max(p.peak, opts.unitPeak)
	p.layout.fit = p.layout.fit || layout.fit
}

// Resolve uses the shared OS conversion factor (one for PostgreSQL graphs).
func (p *PairScale) Resolve(osFactor float64) {
	p.ready = true
	if !p.seen {
		return
	}
	if p.opts.automaticUnits() {
		// A finer duration unit must accommodate both sets of thresholds
		// and any unplotted legend statistics, even on the smaller plot.
		p.opts.selectDisplayUnit(p.peak, max(p.hiddenPeak, math.Abs(p.low), math.Abs(p.high)))
	}
	p.low, p.high = p.opts.displayValue(p.low)*osFactor, p.opts.displayValue(p.high)*osFactor
	p.axis = makeValueAxis(p.low, p.high, p.opts, p.layout)
}
