package chart

import (
	"math"
	"time"
)

const maxPlotTimes = 3_000
const maxPlotValues = 48_000

type plotReading[K comparable] struct {
	key   K
	value float64
}

type plotInterval struct{ from, to time.Time }

type plotFrame[K comparable] struct {
	at        time.Time // Original instant or midpoint of an interval.
	interval  plotInterval
	readings  []plotReading[K]
	rateReset bool // A visible counter pair was rejected at this position.
	partial   bool // A member total excluded one or more observations.
}

type plotBucket[K comparable] struct {
	pairs     int // Candidate family pairs, excluding the selection baseline.
	from      time.Time
	values    map[K]plotValue
	rateReset bool
	partial   bool
}

type plotValue struct {
	valueMean
	maximum float64
	// Source frame ordinals retain continuity at bucket edges without
	// keeping a list of every gap in a dense family history.
	first, last int
}

func (v *plotValue) add(reading float64, frame int) {
	if v.count == 0 {
		v.first = frame
	}
	v.last = frame
	if v.count == 0 || reading > v.maximum {
		v.maximum = reading
	}
	v.valueMean.add(reading)
}

func (v *plotValue) merge(other plotValue) {
	if v.count == 0 {
		v.first = other.first
	}
	v.last = other.last
	if v.count == 0 || other.maximum > v.maximum {
		v.maximum = other.maximum
	}
	v.valueMean.merge(other.valueMean)
}

func (v plotValue) result(aggregation string) float64 {
	switch aggregation {
	case "max":
		return v.maximum
	case "sum":
		return v.total()
	default:
		return v.average()
	}
}

type plotAccumulator[K comparable] struct {
	from, to    time.Time
	aggregation string
	raw         []plotFrame[K]
	buckets     []plotBucket[K]
	bucket      int  // Interval containing the latest ordered input frame.
	frame       int  // Counts empty input frames too.
	reduced     bool // With no buckets, the selected identities cannot fit.
	values      int  // Original values, or occupied interval/series pairs once reduced.
}

func newPlotAccumulator[K comparable](from, to time.Time) *plotAccumulator[K] {
	return &plotAccumulator[K]{from: from.UTC(), to: to.UTC()}
}

// addFrame accepts one frame per unique time, in ascending order. The caller
// supplies the visible observations and validates each reading before adding it.
func (p *plotAccumulator[K]) addFrame(at time.Time, readings []plotReading[K]) {
	p.add(plotFrame[K]{at: at, readings: readings})
}

func (p *plotAccumulator[K]) add(frame plotFrame[K]) {
	if frame.at.Before(p.from) || frame.at.After(p.to) {
		return
	}
	if !p.reduced {
		if len(p.raw) < maxPlotTimes && len(frame.readings) <= maxPlotValues-p.values {
			frame.readings = append([]plotReading[K](nil), frame.readings...)
			p.raw = append(p.raw, frame)
			p.values += len(frame.readings)
			return
		}
		p.reduced = true
		p.values = 0
		width := initialPlotWidth(p.from, p.to)
		p.buckets = append(p.buckets, plotBucket[K]{from: p.from})
		for edge := p.from.Add(width); edge.Before(p.to); edge = edge.Add(width) {
			p.buckets = append(p.buckets, plotBucket[K]{from: edge})
		}
		originals := p.raw
		p.raw = nil
		for _, frame := range originals {
			p.addIntervalFrame(frame)
		}
	}
	p.addIntervalFrame(frame)
}

func initialPlotWidth(from, to time.Time) time.Duration {
	// Split the position budget into seconds and nanoseconds to cover the
	// entire RFC3339 calendar, including spans larger than a time.Duration.
	for scale := time.Nanosecond; ; scale *= 10 {
		for _, factor := range [...]time.Duration{1, 2, 5} {
			width := scale * factor
			limit := offsetPlotTime(from, int64(width/time.Second)*maxPlotTimes, int64(width%time.Second)*maxPlotTimes)
			if !limit.Before(to) {
				return width
			}
		}
	}
}

func offsetPlotTime(at time.Time, seconds, nanoseconds int64) time.Time {
	return time.Unix(at.Unix()+seconds, int64(at.Nanosecond())+nanoseconds).UTC()
}

func (b plotInterval) midpoint() time.Time {
	seconds := b.to.Unix() - b.from.Unix()
	nanos := int64(b.to.Nanosecond() - b.from.Nanosecond())
	if nanos < 0 {
		seconds--
		nanos += int64(time.Second)
	}
	return offsetPlotTime(b.from, seconds/2, (seconds%2*int64(time.Second)+nanos)/2)
}

func (p *plotAccumulator[K]) addIntervalFrame(frame plotFrame[K]) {
	p.frame++
	if len(p.buckets) == 0 {
		return
	}
	// The final endpoint has no following bucket, so it stays inclusive.
	for p.bucket+1 < len(p.buckets) && !frame.at.Before(p.buckets[p.bucket+1].from) {
		p.bucket++
	}
	bucket := &p.buckets[p.bucket]
	if p.frame > 1 {
		bucket.pairs++
	}
	bucket.rateReset = bucket.rateReset || frame.rateReset
	bucket.partial = bucket.partial || frame.partial
	if len(frame.readings) == 0 {
		return
	}
	if bucket.values == nil {
		bucket.values = make(map[K]plotValue)
	}
	for _, reading := range frame.readings {
		value, present := bucket.values[reading.key]
		if !present {
			if len(bucket.values) == maxPlotValues {
				p.buckets = nil
				return
			}
			p.values++
		}
		value.add(reading.value, p.frame)
		bucket.values[reading.key] = value
	}
	// Fold a full frame before coarsening to keep the same merge order for
	// every series regardless of the order of readings within that frame.
	for p.values > maxPlotValues && len(p.buckets) > 1 {
		p.coarsen()
	}
	if p.values > maxPlotValues {
		p.buckets = nil
	}
}

// gapAfter checks consecutive occupied buckets for a missing reading
// between the last contribution on the left and the first on the right.
func (p *plotAccumulator[K]) gapAfter(i int, key K) bool {
	return p.reduced && p.buckets[i].values[key].last+1 != p.buckets[i+1].values[key].first
}

// A mean that spans a gap still includes every valid rate. Keep it out
// of both neighbors' smoothing windows, even if the edges are continuous.
func (p *plotAccumulator[K]) smoothingGapAfter(i int, key K) bool {
	left, right := p.buckets[i].values[key], p.buckets[i+1].values[key]
	return left.count > 0 && (left.last+1 != right.first ||
		left.last-left.first+1 != left.count || right.last-right.first+1 != right.count)
}

func (p *plotAccumulator[K]) coarsen() {
	// Keep every other start to double the width, with the final edge still
	// clipped to the selection. Reuse the lower bucket of each pair.
	next := p.buckets[:(len(p.buckets)+1)/2]
	p.values = 0
	for i := range next {
		lower := p.buckets[2*i]
		if 2*i+1 < len(p.buckets) {
			upper := p.buckets[2*i+1]
			lower.pairs += upper.pairs
			lower.rateReset = lower.rateReset || upper.rateReset
			lower.partial = lower.partial || upper.partial
			if lower.values == nil {
				lower.values = upper.values
			} else {
				for key, value := range upper.values {
					earlier := lower.values[key]
					earlier.merge(value)
					lower.values[key] = earlier
				}
			}
		}
		next[i] = lower
		p.values += len(lower.values)
	}
	clear(p.buckets[len(next):])
	p.buckets = next
	p.bucket /= 2
}

func (p *plotAccumulator[K]) result() (frames []plotFrame[K], reduced bool, fits bool) {
	if !p.reduced {
		return p.raw, false, true
	}
	if len(p.buckets) == 0 {
		return nil, true, false
	}
	frames = make([]plotFrame[K], len(p.buckets))
	for i, bucket := range p.buckets {
		interval := plotInterval{from: bucket.from, to: p.to}
		if i+1 < len(p.buckets) {
			interval.to = p.buckets[i+1].from
		}
		frame := plotFrame[K]{at: interval.midpoint(), interval: interval, rateReset: bucket.rateReset}
		if len(bucket.values) > 0 {
			frame.readings = make([]plotReading[K], 0, len(bucket.values))
			for key, value := range bucket.values {
				frame.readings = append(frame.readings, plotReading[K]{key: key, value: value.result(p.aggregation)})
			}
		}
		frames[i] = frame
	}
	return frames, true, true
}

// valueMean represents a compensated sum of finite values scaled by a power of
// two. Binary scaling preserves representable halfway values through adds and
// merges. The count weights summaries with different numbers of samples.
type valueMean struct {
	count, exponent         int
	maxAbs, sum, correction float64
}

func (m *valueMean) add(v float64) {
	m.count++
	if v == 0 {
		return
	}
	m.expandScale(math.Abs(v))
	m.addScaled(math.Ldexp(v, -m.exponent))
}

func (m *valueMean) merge(other valueMean) {
	if m.count == 0 {
		*m = other
		return
	}
	m.count += other.count
	if other.maxAbs == 0 {
		return
	}
	m.expandScale(other.maxAbs)
	shift := other.exponent - m.exponent
	m.addScaled(math.Ldexp(other.sum, shift))
	m.addScaled(math.Ldexp(other.correction, shift))
}

func (m *valueMean) expandScale(maxAbs float64) {
	if maxAbs <= m.maxAbs {
		return
	}
	m.maxAbs = maxAbs
	_, exponent := math.Frexp(maxAbs)
	exponent-- // The largest power of two at or below maxAbs.
	if exponent != m.exponent {
		shift := m.exponent - exponent
		m.sum = math.Ldexp(m.sum, shift)
		m.correction = math.Ldexp(m.correction, shift)
		m.exponent = exponent
	}
}

func (m *valueMean) addScaled(v float64) {
	next := m.sum + v
	if math.Abs(m.sum) >= math.Abs(v) {
		m.correction += (m.sum - next) + v
	} else {
		m.correction += (v - next) + m.sum
	}
	m.sum = next
}

func (m valueMean) total() float64 {
	return math.Ldexp(m.sum+m.correction, m.exponent)
}

func (m valueMean) average() float64 {
	if m.maxAbs == 0 {
		return 0
	}
	// Bound the normalized mean before restoring its exponent so rounding
	// at the top of the finite range stays finite.
	limit := math.Ldexp(m.maxAbs, -m.exponent)
	mean := (m.sum + m.correction) / float64(m.count)
	return math.Ldexp(max(-limit, min(limit, mean)), m.exponent)
}
