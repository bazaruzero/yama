package chart

import (
	"math"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
)

func percentage(a, b float64, sum bool) (float64, bool) {
	if sum {
		b += a
	}
	if b <= 0 || math.IsInf(b, 0) {
		return 0, false
	}
	value := scaledQuotient(a, b, 100)
	return value, !math.IsNaN(value) && !math.IsInf(value, 0)
}

// Compare consecutive intervals from the original series, before any
// display reduction. An extra sample on either side breaks alignment.
func (c *counterCursor) deriveRatio(s *Series, opts Options) {
	a := s.Points
	b := Clip([]Series{{Points: s.Denominator}}, opts)[0].Points
	if len(a) == 0 && len(b) == 0 {
		return
	}
	a = withBaseline(a, &c.previous)
	b = withBaseline(b, &c.denominator)
	s.Points = nil
	s.MissingCurrent = true
	for i, j := 1, 1; i < len(a) && j < len(b); {
		at := a[i].Timestamp
		switch at.Compare(b[j].Timestamp) {
		case -1:
			i++
			continue
		case 1:
			j++
			continue
		}
		start := a[i-1].Timestamp
		if start.Equal(b[j-1].Timestamp) {
			elapsed := elapsedNanoseconds(start, at)
			numerator, okA := counterChange(a[i].Value-a[i-1].Value, elapsed, false)
			denominator, okB := counterChange(b[j].Value-b[j-1].Value, elapsed, false)
			if value, ok := percentage(numerator, denominator, opts.Derived.SumInputs); ok && okA && okB {
				if !c.lastRatio.IsZero() && !c.lastRatio.Equal(start) {
					s.Breaks = append(s.Breaks, at)
				}
				s.Points = append(s.Points, agent.Point{Timestamp: at, Value: value})
				c.lastRatio = at
				s.MissingCurrent = i != len(a)-1 || j != len(b)-1
			}
		}
		i++
		j++
	}
}

func withBaseline(points []agent.Point, baseline **agent.Point) []agent.Point {
	if *baseline != nil {
		points = append([]agent.Point{**baseline}, points...)
	}
	if len(points) > 0 {
		last := points[len(points)-1]
		*baseline = &last
	}
	return points
}

// AddRatio accepts a verified denominator snapshot and the numerator at
// the same instant, if present. An unmatched point advances the window
// with no evidence on the other side, invalidating both adjacent pairs.
// An unmatched numerator goes through Add.
func (p *DynamicPlot) AddRatio(first, second *dynamic.Snapshot) {
	if second.ValueType != dynamic.Counter || first != nil && !first.Timestamp.Equal(second.Timestamp) {
		p.rates.wrongCounter = true
		// Keep the numerator's identities and type history for the error
		// state without accepting any incompatible denominator values.
		if first != nil {
			p.Add(*first)
		}
		return
	}
	if first == nil {
		if p.ranking != nil {
			// A denominator-only timestamp invalidates both adjacent pairs.
			// Retain no synthetic primary frames across verified splits.
			p.members(second.Observations)
			p.rates.previous, p.denominator.previous, p.latest = nil, nil, nil
			return
		}
		first = &dynamic.Snapshot{Timestamp: second.Timestamp, ValueType: dynamic.Counter}
	}
	p.add(*first, p.members(second.Observations), nil)
}
