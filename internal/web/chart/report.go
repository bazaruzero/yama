package chart

import (
	"context"
	"encoding/json"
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

// FamilyCapture receives the same verified stream as the live plot. Only
// Finish produces a portable history, after label filtering and calculations.
type FamilyCapture struct {
	plot                           *DynamicPlot
	history                        FamilyHistory
	keys                           map[string]bool
	bytes, observations, snapshots int
}

func NewFamilyCapture(family string, opts Options) *FamilyCapture {
	c := &FamilyCapture{plot: NewDynamicPlot(family, nil, opts), keys: make(map[string]bool)}
	if opts.SumMembers {
		c.plot.reportTotals = &c.history.Totals
		c.plot.originals = nil
	}
	return c
}

func (c *FamilyCapture) count(s dynamic.Snapshot) {
	// A split history can be larger than any one bounded HTTP response.
	raw, _ := json.Marshal(s)
	c.bytes += len(raw)
	c.observations += len(s.Observations)
}

// RankLimitExceeded also bounds unranked inputs across split responses.
func (c *FamilyCapture) RankLimitExceeded() bool {
	return c.snapshots > dynamic.MaxSnapshots || c.observations > dynamic.MaxObservations ||
		c.bytes > dynamic.MaxHistoryBytes || len(c.keys) > maxPlotValues
}

func (c *FamilyCapture) AddReset(s dynamic.Snapshot) {
	c.count(s)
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
	if other != nil {
		c.count(*other)
	}
	if primary != nil {
		c.count(*primary)
		c.snapshots++
	}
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
			c.keys[member.Key] = c.keys[member.Key] || match && !primary.Timestamp.Before(p.opts.From)
		}
	}
	c.history.Frames = append(c.history.Frames, f)
}

func (c *FamilyCapture) Finish(ctx context.Context) (*FamilyHistory, map[string]bool, error) {
	p := c.plot
	if c.RankLimitExceeded() {
		return nil, nil, agent.ErrDynamicRange
	}
	if p.invalidIdentity || p.rateTypeMessage() != "" {
		return nil, nil, agent.ErrNumericType
	}
	if p.opts.SumMembers {
		return &c.history, map[string]bool{"Total": len(p.categories) > 0}, ctx.Err()
	}
	for k, eligible := range c.keys {
		if !eligible {
			delete(c.keys, k)
		}
	}
	var result FamilyHistory
	for _, f := range c.history.Frames {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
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
				changes = p.gaugeChanges(f.Sample.Timestamp, f.Sample.ValueType, members)
				if p.changeError != "" {
					return nil, nil, agent.ErrNumericType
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
			return nil, nil, agent.ErrNumericType
		}
		result.Frames = append(result.Frames, f)
	}
	return &result, c.keys, nil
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
			frames := p.ranking.frames
			frames[len(frames)-1].empty = false
		}
	}
	return p.FinalizeRank(ctx)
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
