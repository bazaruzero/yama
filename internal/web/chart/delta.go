package chart

import (
	"sort"
	"time"
)

const nonFiniteDeltaMessage = "Cannot plot a non-finite interval sum. Select a shorter range"

func (o Options) counter() bool { return o.Rate || o.Delta }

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
	if d.start == "" {
		return "", end
	}
	return ` data-observed-start="` + d.start + `"`, d.start + " to " + end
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

func (p *DynamicPlot) markDeltas(frames []stackFrame) {
	if !p.opts.Delta {
		return
	}
	for i := range frames {
		for j := range frames[i].samples {
			sample := &frames[i].samples[j]
			if p.plot.reduced {
				bucket := p.plot.buckets[i]
				sample.delta = deltaInfo{sum: true, partial: bucket.values[sample.category].count < bucket.pairs}
			} else if i > 0 {
				sample.delta.start = utcTimestamp(frames[i-1].time)
			}
		}
	}
}
