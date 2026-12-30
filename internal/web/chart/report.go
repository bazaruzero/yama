package chart

import (
	"context"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/web/agent"
)

// FamilyHistory preserves chronological input order, including resets tied
// with a counter sample and unmatched denominators that break continuity.
type FamilyHistory struct {
	Frames []reportFrame `json:",omitempty"`
	Totals []reportTotal `json:",omitempty"`
}

type reportFrame struct {
	Sample   dynamic.Snapshot  `json:",omitzero"`
	Other    *dynamic.Snapshot `json:",omitempty"`
	Reset    bool              `json:",omitempty"`
	Filtered bool              `json:",omitempty"`
	Missing  []int             `json:",omitempty"` // Change endpoints without a usable baseline.
}

type reportTotal struct {
	At                                     time.Time
	Value                                  float64
	Valid, Empty, Reset, Partial, Overflow bool
}

// FamilyCapture receives the same verified stream as the live plot. Keep
// eligibility and baselines between pieces, never the emitted history.
type FamilyCapture struct {
	plot    *DynamicPlot
	history FamilyHistory
	keys    map[string]bool
}

func NewFamilyCapture(family string, opts Options) *FamilyCapture {
	c := &FamilyCapture{plot: NewDynamicPlot(family, nil, opts), keys: make(map[string]bool)}
	if opts.SumMembers {
		c.plot.reportTotals = &c.history.Totals
		c.plot.originals = nil
	}
	return c
}

func (c *FamilyCapture) AddReset(s dynamic.Snapshot) {
	if c.plot.opts.SumMembers {
		c.plot.AddReset(s)
		return
	}
	c.history.Frames = append(c.history.Frames, reportFrame{Sample: s, Reset: true})
}

func (c *FamilyCapture) Add(s dynamic.Snapshot) {
	c.AddRatio(&s, nil)
}

func (c *FamilyCapture) AddRatio(primary, other *dynamic.Snapshot) {
	p := c.plot
	if p.opts.SumMembers {
		if other == nil {
			p.Add(*primary)
		} else {
			p.AddRatio(primary, other)
		}
		return
	}
	f := reportFrame{Other: other}
	if primary != nil {
		f.Sample = *primary
		for i, member := range p.members(primary.Observations) {
			// Include the identity if any possible end label matches. Earlier
			// labels and values may still contribute to its selected score.
			label := primary.Observations[i].Key[len(member.Key):]
			if label == "" {
				label = member.Key
			}
			match := p.opts.Rank == nil || strings.Contains(label, p.opts.Rank.Contains)
			if match && !primary.Timestamp.Before(p.opts.From) {
				c.keys[member.Key] = true
			}
		}
	}
	c.history.Frames = append(c.history.Frames, f)
}

func (c *FamilyCapture) Finish(ctx context.Context) (*FamilyHistory, map[string]bool, error) {
	h, err := c.Take()
	if err == nil {
		err = c.Prepare(ctx, h)
	}
	if err != nil {
		return nil, nil, err
	}
	return h, c.Keys(), nil
}

// Take detaches one verified piece for private staging. Do not publish
// it until Prepare has applied the final eligibility set.
func (c *FamilyCapture) Take() (*FamilyHistory, error) {
	if c.plot.invalidIdentity || c.plot.rateTypeMessage() != "" {
		return nil, agent.ErrNumericType
	}
	h := c.history
	c.history = FamilyHistory{}
	return &h, nil
}

// Keys returns the identities that could qualify in at least one selection.
func (c *FamilyCapture) Keys() map[string]bool {
	if c.plot.opts.SumMembers {
		return map[string]bool{"Total": len(c.plot.categories) > 0}
	}
	return c.keys
}

// Prepare filters a detached piece before publication. Visit in chronological
// order so a signed change can use a baseline from a previous piece.
func (c *FamilyCapture) Prepare(ctx context.Context, h *FamilyHistory) error {
	p := c.plot
	if p.opts.SumMembers {
		return ctx.Err()
	}
	var result FamilyHistory
	for _, f := range h.Frames {
		if err := ctx.Err(); err != nil {
			return err
		}
		if f.Other != nil {
			other := *f.Other
			other.Observations = c.companion(other.Observations)
			f.Other = &other
		}
		if f.Reset {
			f.Sample.Observations = c.companion(f.Sample.Observations)
		} else if f.Sample.ValueType != "" {
			members := p.members(f.Sample.Observations)
			var changes map[string]float64
			if p.opts.change() {
				changes = p.gaugeChanges(f.Sample.Timestamp, f.Sample.ValueType, members, false)
				if p.changeError != "" {
					return agent.ErrNumericType
				}
				if f.Sample.Timestamp.Before(p.opts.From) {
					continue
				}
			}
			var selected []dynamic.Observation
			for i, m := range members {
				if !c.keys[m.Key] {
					continue
				}
				obs := f.Sample.Observations[i]
				if changes != nil {
					var valid bool
					obs.Value, valid = changes[m.Key]
					if !valid {
						f.Missing = append(f.Missing, len(selected))
					}
				}
				selected = append(selected, obs)
			}
			f.Filtered = len(members) > 0 && len(selected) == 0
			f.Sample.Observations = selected
		}
		if p.invalidIdentity {
			return agent.ErrNumericType
		}
		result.Frames = append(result.Frames, f)
	}
	*h = result
	return ctx.Err()
}

// A companion supplies evidence for a primary identity only. Its display
// label and any unrelated keys are unnecessary for every selectable window.
func (c *FamilyCapture) companion(rows []dynamic.Observation) []dynamic.Observation {
	var selected []dynamic.Observation
	for _, member := range c.plot.members(rows) {
		if c.keys[member.Key] {
			selected = append(selected, member)
		}
	}
	return selected
}

// Replay rebuilds the original calculation and ranking for the selection.
func (h *FamilyHistory) Replay(ctx context.Context, p *DynamicPlot) error {
	if err := h.appendTo(ctx, p); err != nil {
		return err
	}
	return p.FinalizeRank(ctx)
}

// ReplayBlocks consumes the verified selection in order. A ranked graph
// scores the full range before a second pass draws only its winners.
// Neither pass retains the calculated frames of earlier blocks.
func (p *DynamicPlot) ReplayBlocks(ctx context.Context, visit func(func(*FamilyHistory) error) error) error {
	if p.ranking == nil {
		return visit(func(h *FamilyHistory) error { return h.appendTo(ctx, p) })
	}
	score := p.ranking
	score.report = true
	if err := visit(func(h *FamilyHistory) error {
		err := h.appendTo(ctx, p)
		score.frames = nil
		return err
	}); err != nil {
		return err
	}
	if err := p.FinalizeRank(ctx); err != nil {
		return err
	}
	if len(p.ranked) == 0 || p.mixed || p.changeError != "" || p.rateTypeMessage() != "" {
		return ctx.Err()
	}
	scan := NewDynamicPlot(p.family, nil, p.opts)
	scan.ranking.report = true
	return visit(func(h *FamilyHistory) error {
		if err := h.appendTo(ctx, scan); err != nil {
			return err
		}
		for _, frame := range scan.ranking.frames {
			if err := ctx.Err(); err != nil {
				return err
			}
			p.addWinnerFrame(frame)
		}
		scan.ranking.frames = nil
		return nil
	})
}

func (h *FamilyHistory) appendTo(ctx context.Context, p *DynamicPlot) error {
	p.originals = nil // The report itself supplies coverage for subsequent zooms.
	for _, pair := range h.Totals {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !pair.At.Before(p.opts.From) && !pair.At.After(p.opts.To) {
			p.addTotal(pair)
		}
	}
	for _, f := range h.Frames {
		if err := ctx.Err(); err != nil {
			return err
		}
		s := f.Sample
		at := s.Timestamp
		if f.Other != nil {
			at = f.Other.Timestamp
		}
		if at.Before(p.opts.From) || at.After(p.opts.To) {
			continue
		}
		switch {
		case f.Reset:
			p.AddReset(s)
		case s.ValueType == "":
			p.AddRatio(nil, f.Other)
		case f.Other != nil:
			p.AddRatio(&s, f.Other)
		case p.opts.change():
			changes := make(map[string]float64, len(s.Observations))
			missing := f.Missing
			for i, m := range p.members(s.Observations) {
				if len(missing) > 0 && missing[0] == i {
					missing = missing[1:]
					continue
				}
				changes[m.Key] = m.Value
			}
			p.add(s, nil, changes)
		default:
			p.Add(s)
		}
		if f.Filtered {
			// An excluded population still has a type and must not produce
			// an empty-snapshot tooltip on a ranked area.
			p.observed++
			p.mixed = p.mixed || p.baseType != "" && p.baseType != s.ValueType
			p.baseType = s.ValueType
			if p.ranking == nil || len(p.ranking.frames) == 0 {
				return agent.ErrNumericType
			}
			frames := p.ranking.frames
			frames[len(frames)-1].empty = false
		}
	}
	return ctx.Err()
}

func (p *DynamicPlot) addTotal(pair reportTotal) {
	p.latest = p.latest[:0]
	p.readings = p.readings[:0]
	if !pair.Empty {
		category := p.category("Total", "")
		if p.seen && pair.Valid {
			p.record(category, pair.Value)
			p.latest = append(p.latest, dynamic.Observation{Key: "Total", Value: pair.Value})
		}
		p.overflow = p.overflow || p.seen && pair.Overflow && category.visible
		pair.Reset = pair.Reset && category.visible
	}
	// The first selected frame establishes a baseline, even after a reset.
	p.addFrame(pair.At, pair.Empty, p.seen && pair.Reset, p.seen && pair.Partial)
	p.seen = true
}
