package chart

import (
	"sort"
	"time"
)

const nonFiniteDeltaMessage = "Cannot plot a non-finite interval sum. Select a shorter range"

func (o Options) ratio() bool { return o.Derived != nil && o.Derived.Denominator != "" }

func (o Options) counter() bool { return o.Rate || o.Delta || o.ratio() }

func (o Options) aggregation() string {
	if o.Delta {
		return "sum"
	}
	return o.Aggregation
}

// Keep observed bounds separate from display intervals. Raw deltas still
// occupy the later timestamp, even for series with different cadences.
type deltaInfo struct {
	start        string
	sum, partial bool
}

func (d deltaInfo) label(end string) (string, string) {
	extra, period := "", end
	if d.start != "" {
		extra, period = ` data-observed-start="`+d.start+`"`, d.start+" to "+end
	}
	if d.partial {
		extra += ` data-partial="true"`
		period += " partial"
	}
	return extra, period
}

func (s Series) deltaInfo(at time.Time, interval plotInterval, end time.Time) deltaInfo {
	if interval.present() {
		i := sort.Search(len(s.rejected), func(i int) bool { return !s.rejected[i].Before(interval.from) })
		partial := i < len(s.rejected) && (s.rejected[i].Before(interval.to) || interval.to.Equal(end) && s.rejected[i].Equal(end))
		return deltaInfo{sum: true, partial: partial}
	}
	i := sort.Search(len(s.Points), func(i int) bool { return !s.Points[i].Timestamp.Before(at) })
	if i >= len(s.pairStarts) {
		return deltaInfo{}
	}
	return deltaInfo{start: utcTimestamp(s.pairStarts[i])}
}

func (p *DynamicPlot) markChanges(frames []stackFrame) {
	if !p.opts.Delta && !p.opts.SumMembers {
		return
	}
	for i := range frames {
		for j := range frames[i].samples {
			sample := &frames[i].samples[j]
			if p.plot.reduced {
				bucket := p.plot.buckets[i]
				sample.delta = deltaInfo{sum: p.opts.Delta, partial: bucket.partial || bucket.values[sample.category].count < bucket.pairs}
			} else {
				sample.delta.partial = p.plot.raw[i].partial
				if p.opts.Delta && i > 0 {
					sample.delta.start = utcTimestamp(frames[i-1].time)
				}
			}
		}
	}
}
