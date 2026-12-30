package chart

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

// A ranked panel cannot reduce frames until the winners are known.
// Keep calculated values and reset identities, never whole agent replies.
type rankHistory struct {
	snapshots, observations int
	frames                  []rankFrame
	report                  bool // An offline source can supply another bounded pass.
}

type rankFrame struct {
	at       time.Time
	readings []plotReading[*stackCategory]
	rejected []*stackCategory
	empty    bool
}

// RankLimitExceeded covers the combined primary input across all verified
// subranges, including lookback observations and unusable pairs.
func (p *DynamicPlot) RankLimitExceeded() bool {
	r := p.ranking
	return r != nil && !r.report && (r.snapshots > dynamic.MaxSnapshots || r.observations > dynamic.MaxObservations || len(p.categories) > maxPlotValues)
}

// FinalizeRank selects the winners after all snapshots and before sampled
// thresholds. Replaying their readings keeps the normal resolution policy.
func (p *DynamicPlot) FinalizeRank(ctx context.Context) error {
	r := p.ranking
	if r == nil || p.invalidIdentity || p.RankLimitExceeded() {
		return nil
	}
	rule := p.opts.Rank
	type candidate struct {
		category *stackCategory
		score    float64
	}
	candidates := make([]candidate, 0, len(p.categories))
	for _, c := range p.categories {
		if err := ctx.Err(); err != nil {
			return err
		}
		if c.mean.count == 0 || !strings.Contains(c.label, rule.Contains) {
			continue
		}
		score := c.max
		if rule.By == "mean" {
			score = c.mean.average()
		}
		candidates = append(candidates, candidate{c, score})
	}
	slices.SortFunc(candidates, func(a, b candidate) int {
		if order := cmp.Compare(b.score, a.score); order != 0 {
			return order
		}
		return cmp.Compare(a.category.key, b.category.key)
	})
	winners := candidates[:min(len(candidates), rule.Limit)]
	selected := make(map[string]*stackCategory, len(winners))
	order := make([]*stackCategory, 0, len(winners))
	for _, winner := range winners {
		c := winner.category
		c.visible = p.visible == nil || p.visible(c.key)
		selected[c.key] = c
		order = append(order, c)
	}
	if p.mixed || p.changeError != "" || p.rateTypeMessage() != "" {
		// Keep the legend controls but publish no calculated readings.
		p.categories, p.ranked, p.ranking = selected, order, nil
		return nil
	}
	// Commit a complete replay only. A canceled request has no selected
	// readings and cannot trigger threshold reads or publish a partial result.
	staged := *p
	staged.plot = newPlotAccumulator[*stackCategory](p.opts.From, p.opts.To)
	staged.plot.aggregation = p.opts.aggregation()
	staged.categories, staged.ranked, staged.ranking = selected, order, nil
	for _, frame := range r.frames {
		if err := ctx.Err(); err != nil {
			return err
		}
		staged.addWinnerFrame(frame)
	}
	*p = staged
	return nil
}

// A second offline pass has fresh baselines. Match its readings to the
// winning identities while preserving the original statistics and labels.
func (p *DynamicPlot) addWinnerFrame(frame rankFrame) {
	p.readings = p.readings[:0]
	for _, reading := range frame.readings {
		if winner := p.categories[reading.key.key]; winner != nil && winner.visible {
			reading.key = winner
			p.readings = append(p.readings, reading)
		}
	}
	reset := slices.ContainsFunc(frame.rejected, func(c *stackCategory) bool {
		winner := p.categories[c.key]
		return winner != nil && winner.visible
	})
	p.addFrame(frame.at, frame.empty, reset, false)
}
