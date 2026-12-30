package chart

import (
	"slices"
	"sort"
	"time"

	"github.com/bazaruzero/yama/internal/web/agent"
)

// NamedReplay shares the live reduction and renderer across a sequence of
// disjoint, ascending pieces. Each piece has all the configured series, so
// coincident timestamps can be merged before advancing to the next piece.
type NamedReplay struct {
	opts    Options
	series  []Series
	cursors []counterCursor
	plot    namedPlot
	pending int
	invalid string
}

// NewNamedReplay takes the configured names, colors and visibility. The
// caller supplies the selected readings one block at a time through Add.
func NewNamedReplay(series []Series, opts Options) *NamedReplay {
	r := &NamedReplay{opts: opts, series: slices.Clone(series), plot: newNamedPlot(opts)}
	if opts.counter() {
		r.cursors = make([]counterCursor, len(series))
	}
	for i := range r.series {
		r.series[i].summary = &seriesSummary{}
	}
	return r
}

// Add retains the original summary independently of the display resolution.
func (r *NamedReplay) Add(block []Series) {
	if r.invalid != "" {
		return
	}
	if r.opts.counter() {
		for i := range block {
			block[i].MissingCurrent = r.series[i].MissingCurrent
		}
	}
	clipped, invalid := namedBlock(block, r.opts, r.cursors)
	if invalid != "" {
		r.invalid = invalid
		return
	}
	if r.opts.StackColumns || r.opts.StackedArea {
		r.plot.addStack(clipped, r.opts)
	} else {
		r.plot.addLines(clipped, r.opts)
	}
	for i, part := range clipped {
		s := &r.series[i]
		s.summary.add(part.Points)
		s.rate = part.rate
		if !r.opts.change() || len(part.Points) > 0 || len(part.Breaks) > 0 {
			s.MissingCurrent = part.MissingCurrent
		}
		if !r.opts.counter() && !r.opts.change() && !r.opts.Sparse || r.plot.invalid != "" {
			continue
		}
		// Raw deltas need each observed start. A reduced chart only uses
		// the contributing endpoints and the positions of gaps and resets.
		if !r.plot.plot.reduced {
			s.pairStarts = append(s.pairStarts, part.pairStarts...)
		}
		s.Points = append(s.Points, part.Points...)
		s.Breaks = append(s.Breaks, part.Breaks...)
		s.rejected = append(s.rejected, part.rejected...)
		r.pending += len(part.Points) + len(part.Breaks) + len(part.rejected)
	}
	if r.pending >= maxPlotValues {
		r.compact()
	}
}

// Keep the first and last contributing instants per occupied interval.
// Coarsening only joins adjacent intervals, so these edges remain sufficient.
// Between two retained instants only the first and last gap or rejection can
// affect a line crossing their boundary or the coverage of either interval.
func (r *NamedReplay) compact() {
	p := r.plot.plot
	for i := range r.series {
		s := &r.series[i]
		if p.reduced {
			s.pairStarts = nil
			s.Points = retainEdges(s.Points, func(point agent.Point) int {
				return sort.Search(len(p.buckets), func(i int) bool { return p.buckets[i].from.After(point.Timestamp) })
			})
		}
		endpoint := func(at time.Time) int {
			return sort.Search(len(s.Points), func(i int) bool { return !s.Points[i].Timestamp.Before(at) })
		}
		s.Breaks = retainEdges(s.Breaks, endpoint)
		s.rejected = retainEdges(s.rejected, endpoint)
	}
	r.pending = 0
}

func retainEdges[T any](items []T, group func(T) int) []T {
	edges := items[:0]
	for i := 0; i < len(items); {
		key := group(items[i])
		j := i + 1
		for j < len(items) && group(items[j]) == key {
			j++
		}
		edges = append(edges, items[i])
		if j > i+1 {
			edges = append(edges, items[j-1])
		}
		i = j
	}
	if len(edges)*2 < cap(edges) {
		return slices.Clone(edges)
	}
	return edges
}

// Render finishes a complete traversal, using the same SVG and legend as
// an uninterrupted selection.
func (r *NamedReplay) Render() View {
	if r.invalid != "" {
		return chartState(View{}, r.invalid, r.opts)
	}
	if r.opts.StackColumns || r.opts.StackedArea {
		return r.plot.renderStack(r.series, r.opts)
	}
	return r.plot.renderLines(r.series, r.opts)
}
