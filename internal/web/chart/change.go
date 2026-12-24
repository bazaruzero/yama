package chart

import (
	"math"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
)

func (o Options) change() bool { return o.Derived != nil && o.Derived.Lookback > 0 }

// InputFrom includes the oldest possible baseline for the first selected
// endpoint. Other charts use only observations in the displayed window.
func (o Options) InputFrom() time.Time {
	if !o.change() {
		return o.From
	}
	return o.From.Add(-o.Derived.Lookback - o.Derived.Tolerance)
}

// Retain the newest eligible sample and the points still too recent for
// this target. The target moves forward with every observation.
func (o Options) gaugeChange(queue []agent.Point, point agent.Point) ([]agent.Point, float64, bool) {
	target := point.Timestamp.Add(-o.Derived.Lookback)
	queue = append(queue, point)
	for len(queue) > 1 && !queue[1].Timestamp.After(target) {
		queue = queue[1:]
	}
	base := queue[0]
	if base.Timestamp.After(target) || base.Timestamp.Before(target.Add(-o.Derived.Tolerance)) {
		return queue, 0, false
	}
	value := point.Value - base.Value
	if o.Derived.Per > 0 {
		value = scaledQuotient(value, elapsedNanoseconds(base.Timestamp, point.Timestamp), float64(o.Derived.Per))
	}
	return queue, value, !math.IsNaN(value) && !math.IsInf(value, 0)
}

func deriveGaugeChanges(s *Series, original []agent.Point, opts Options) {
	s.Points = s.Points[:0]
	var queue []agent.Point
	for _, point := range original {
		if point.Timestamp.Before(opts.InputFrom()) || point.Timestamp.After(opts.To) {
			continue
		}
		var valid bool
		queue, point.Value, valid = opts.gaugeChange(queue, point)
		if point.Timestamp.Before(opts.From) {
			continue
		}
		s.MissingCurrent = !valid
		if !valid {
			s.Breaks = append(s.Breaks, point.Timestamp)
			continue
		}
		s.Points = append(s.Points, point)
	}
}

// Rebuild the live set at each successful snapshot. A missing identity
// loses its queue, even if it reappears under the same label.
func (p *DynamicPlot) gaugeChanges(at time.Time, kind dynamic.ValueType, members []dynamic.Observation) map[string]float64 {
	if kind != dynamic.Gauge {
		p.changeError = "Signed changes require a gauge family"
		return nil
	}
	previous := p.gauges
	p.gauges = make(map[string][]agent.Point, len(members))
	changes := make(map[string]float64, len(members))
	retained := 0
	for _, member := range members {
		queue, value, valid := p.opts.gaugeChange(previous[member.Key], agent.Point{Timestamp: at, Value: member.Value})
		retained += len(queue)
		if retained > dynamic.MaxObservations || len(queue) > dynamic.MaxSnapshots {
			p.gauges = nil
			p.changeError = "Gauge history exceeds the range limit. Select a shorter lookback."
			return nil
		}
		p.gauges[member.Key] = queue
		if valid {
			changes[member.Key] = value
		}
	}
	return changes
}

func (o Options) convert(value float64) float64 {
	if o.Derived != nil && o.Derived.ByteDivisor > 0 {
		return value / o.Derived.ByteDivisor
	}
	return value
}
