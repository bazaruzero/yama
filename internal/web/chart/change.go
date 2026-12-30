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
	var c GaugeChangeCapture
	c.derive(s, original, opts)
}

// GaugeChangeCapture carries only potential baselines across input pieces.
type GaugeChangeCapture struct {
	queue []agent.Point
}

func (c *GaugeChangeCapture) derive(s *Series, original []agent.Point, opts Options) {
	s.Points = s.Points[:0]
	for _, point := range original {
		if point.Timestamp.Before(opts.InputFrom()) || point.Timestamp.After(opts.To) {
			continue
		}
		var valid bool
		c.queue, point.Value, valid = opts.gaugeChange(c.queue, point)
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

// GaugeChanges retains signed differences and unavailable endpoints only.
// Neither the original levels nor their lead-in history leave the server.
type GaugeChanges struct {
	Values  []agent.Point
	Missing []time.Time
}

func CaptureGaugeChanges(original []agent.Point, opts Options) *GaugeChanges {
	return new(GaugeChangeCapture).Add(original, opts)
}

// Add returns signed results for this piece without exposing source levels.
func (c *GaugeChangeCapture) Add(original []agent.Point, opts Options) *GaugeChanges {
	var s Series
	c.derive(&s, original, opts)
	return &GaugeChanges{Values: s.Points, Missing: s.Breaks}
}

// LoadChanges restores a selection's gaps and latest validity. The usual
// conversion, unit selection and reduction still happen at render time.
func (s *Series) LoadChanges(changes *GaugeChanges, opts Options) {
	s.Points = changes.Values
	s.savedChanges = true
	for _, at := range changes.Missing {
		if !at.Before(opts.From) && !at.After(opts.To) {
			s.Breaks = append(s.Breaks, at)
		}
	}
	if len(s.Breaks) > 0 {
		s.MissingCurrent = true
		for _, point := range s.Points {
			if point.Timestamp.After(s.Breaks[len(s.Breaks)-1]) && !point.Timestamp.After(opts.To) {
				s.MissingCurrent = false
				break
			}
		}
	}
}

// Rebuild the live set at each successful snapshot. A missing identity
// loses its queue, even if it reappears under the same label.
func (p *DynamicPlot) gaugeChanges(at time.Time, kind dynamic.ValueType, members []dynamic.Observation, live bool) map[string]float64 {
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
		if live && (retained > dynamic.MaxObservations || len(queue) > dynamic.MaxSnapshots) {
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
