package chart

import (
	"cmp"
	"container/list"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

// Each configured graph has room for a full plot plus a recently absent
// family window. Source changes share this bound, even across many restarts.
const paletteCapacity = maxPlotValues + dynamic.MaxCategories

var familyColors = [...]string{
	"#205bd7", "#ffbf0d", "#ec2041", "#0aa45a", "#963ab8", "#03bad4",
	"#f07410", "#851044", "#a2d02d", "#145b6e", "#54406f", "#ff74b0",
}

type colorIdentity struct{ source, key string }
type colorEntry struct {
	colorIdentity
	group string // nonempty for a retained inherited shade
	index int
}

// DynamicPalette retains exact, source-scoped colors for one configured
// agent and graph. The zero value is ready for concurrent use.
type DynamicPalette struct {
	mu      sync.Mutex
	entries map[colorIdentity]*list.Element
	recent  list.List
}

// ReportColor is one existing assignment for a selectable report identity.
type ReportColor struct {
	Key   string
	Group string `json:",omitempty"`
	Index int
}

func (p *DynamicPalette) ReportColors(source string, keys map[string]bool) []ReportColor {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var colors []ReportColor
	for item := p.recent.Front(); item != nil; item = item.Next() {
		v := item.Value.(colorEntry)
		if v.source == source && keys[v.key] {
			colors = append(colors, ReportColor{Key: v.key, Group: v.group, Index: v.index})
		}
	}
	return colors
}

// LoadReportColors seeds a reader's private palette once, before its first
// render. Subsequent selections also remember newly discovered winners.
func (p *DynamicPalette) LoadReportColors(colors []ReportColor) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.entries != nil {
		return
	}
	p.entries = make(map[colorIdentity]*list.Element, len(colors))
	for _, v := range colors {
		if v.Index < 0 || v.Index >= len(familyColors) || v.Group != "" && v.Index >= len(shadeOffsets) {
			continue
		}
		id := colorIdentity{key: v.Key}
		p.entries[id] = p.recent.PushBack(colorEntry{colorIdentity: id, group: v.Group, index: v.Index})
	}
}

// Include a lightness term in the RGB distance so that the palette also
// favors different brightness levels. The divider check uses the same units.
func colorDistance(a, b string) int {
	x, _ := strconv.ParseUint(a[1:], 16, 24)
	y, _ := strconv.ParseUint(b[1:], 16, 24)
	r := int(x>>16) - int(y>>16)
	g := int(x>>8&255) - int(y>>8&255)
	blue := int(x&255) - int(y&255)
	light := r + 2*g + blue
	return r*r + g*g + blue*blue + light*light/4
}

const lowContrast = 100 * 100

var colorDistances = func() [len(familyColors)][len(familyColors)]int {
	var distances [len(familyColors)][len(familyColors)]int
	for i, a := range familyColors {
		for j, b := range familyColors {
			distances[i][j] = colorDistance(a, b)
		}
	}
	return distances
}()

type colorUses [len(familyColors)]int

// prepareColors uses the displayed readings, including interval means. The
// ordered slice also supplies the legend and the response's local coverage.
func (p *DynamicPlot) prepareColors(ctx context.Context, palette *DynamicPalette, source string, frames []plotFrame[*stackCategory]) ([]stackFrame, time.Time, float64) {
	var stacks []stackFrame
	var earliest time.Time
	var high float64
	if !p.opts.FamilyLines {
		stacks, earliest, high = prepareStack(ctx, frames, p.opts.automaticUnits(), func(c *stackCategory) *stackCategory { return c })
		if (p.opts.counter() || p.opts.change()) && !p.opts.Columns {
			// A baseline or reset supplies no area endpoint. Leave the same
			// gap in the color adjacency walk, rendering and smoothing data.
			for i := 1; i < len(stacks); i++ {
				stacks[i].breakBefore = len(stacks[i-1].samples) == 0 || len(stacks[i].samples) == 0
				// Adjacent interval means can hide a gap in just one layer.
				// Keep the others continuous under independent smoothing.
				if p.opts.AreaSmoothing && p.plot.reduced {
					for j, sample := range stacks[i].samples {
						if p.plot.smoothingGapAfter(i-1, sample.category) {
							stacks[i].gaps = append(stacks[i].gaps, j)
						}
					}
				}
			}
		}
	}
	neighbors := make(map[*stackCategory][]*stackCategory)
	var previous *stackCategory
	visit := func(c *stackCategory) {
		if previous != nil {
			neighbors[previous] = append(neighbors[previous], c)
			neighbors[c] = append(neighbors[c], previous)
		}
		previous = c
	}
	if !p.opts.Columns && !p.opts.FamilyLines {
		// Only shared edges of painted spans count, including tapers and
		// half intervals at the edges of each run.
		walkAreaSpans(ctx, stacks, func(span areaSpan) {
			previous = nil
			walkAreaLayers(ctx, stacks[span.from].samples, stacks[span.to].samples, func(c *stackCategory, _, _, _, _ float64) { visit(c) })
		})
	} else {
		for _, frame := range frames {
			if ctx.Err() != nil {
				return nil, time.Time{}, 0
			}
			previous = nil
			for _, reading := range frame.readings {
				if p.opts.FamilyLines || reading.value > 0 {
					visit(reading.key)
				}
			}
		}
	}
	ordered := make([]*stackCategory, 0, len(p.categories))
	for _, c := range p.categories {
		if ctx.Err() != nil {
			return nil, time.Time{}, 0
		}
		c.escapedName, c.escapedLabel = escapedIdentity(c.key), escapedIdentity(c.label)
		ordered = append(ordered, c)
	}
	if p.opts.StackGroups != nil {
		slices.SortFunc(ordered, compareStackOrder)
		for i, c := range ordered {
			// Give the browser's smoothing pass a complete numeric order
			// even when several unmatched groups share one priority.
			c.order = i
		}
	} else {
		slices.SortFunc(ordered, func(a, b *stackCategory) int { return cmp.Compare(a.key, b.key) })
	}
	palette.assign(ctx, source, ordered, neighbors)
	if ctx.Err() == nil {
		p.ordered = ordered
		if p.ranked != nil {
			// Rank the legend only. The palette and area order are unchanged.
			p.ordered = p.ranked
		}
	}
	return stacks, earliest, high
}

func (used *colorUses) choose(neighbors []*stackCategory, assigned map[*stackCategory]int, recent colorUses) int {
	// Keep good local contrast before reusing a color. Favor the worst
	// contact, then frequent neighbors. Cap the benefit of very large
	// differences so equally clear choices follow the palette order.
	best, leastConflicts, bestScore := 0, math.MaxInt, -1
	for i, count := range used {
		nearest, total, contacts, conflicts := 65000, 0, 0, 0
		for _, neighbor := range neighbors {
			if j, ok := assigned[neighbor]; ok {
				var d int
				if neighbor.inheritsColor() {
					d = colorDistance(familyColors[i], neighbor.color)
				} else {
					d = colorDistances[i][j]
				}
				d = min(65000, d)
				if d < lowContrast {
					conflicts++
				}
				nearest = min(nearest, d)
				total += d
				contacts++
			}
		}
		score := nearest + total/max(1, contacts)
		if cmp.Or(cmp.Compare(conflicts, leastConflicts), cmp.Compare(count, used[best]),
			cmp.Compare(bestScore, score), cmp.Compare(recent[i], recent[best])) < 0 {
			best, leastConflicts, bestScore = i, conflicts, score
		}
	}
	return best
}

func (c *stackCategory) inheritsColor() bool {
	return c.group != nil && c.group.base != ""
}

// Replace the closest lightness slot with the exact parent. Visit the
// others in alternating wide steps, wrapping for very light or dark bases.
var shadeOffsets = [...]int{0, 2, -2, 4, -4, 1, -1, 3, -3}

type shadeUses [len(shadeOffsets)]int

func groupShade(base string, index int) string {
	if index == 0 {
		return base
	}
	rgb, _ := strconv.ParseUint(base[1:], 16, 24)
	r, g, b := float64(rgb>>16), float64(rgb>>8&255), float64(rgb&255)
	light := (min(r, g, b) + max(r, g, b)) / 2
	const first, step, slots = 36, 22, len(shadeOffsets)
	nearest := min(slots-1, max(0, int(math.Round((light-first)/step))))
	target := float64(first + step*((nearest+shadeOffsets[index]+slots)%slots))
	// Preserve HSL hue and saturation by scaling each channel's distance
	// from the midpoint to the available range at the new lightness.
	scale := min(target, 255-target) / max(0.5, min(light, 255-light))
	channel := func(c float64) int { return int(math.Round(target + (c-light)*scale)) }
	return fmt.Sprintf("#%02x%02x%02x", channel(r), channel(g), channel(b))
}

// Reserve all known colors before picking new ones. Hidden categories keep
// their identity, but only visible neighbors influence the contact score.
func (p *DynamicPalette) assign(ctx context.Context, source string, ordered []*stackCategory, neighbors map[*stackCategory][]*stackCategory) {
	if p != nil {
		p.mu.Lock()
		defer p.mu.Unlock()
	}
	assigned := make(map[*stackCategory]int, len(ordered))
	var used, recent colorUses
	shades := make(map[string]shadeUses)
	if p != nil {
		// Break ties against recent choices so categories first seen in
		// separate windows can still be distinguished when they overlap.
		limit := dynamic.MaxCategories
		if len(ordered) > 0 && ordered[0].group != nil {
			// Reserve absent siblings for as long as their assignments live.
			limit = paletteCapacity
		}
		item := p.recent.Front()
		for i := 0; item != nil && i < limit; i++ {
			if ctx.Err() != nil {
				return
			}
			entry := item.Value.(colorEntry)
			if entry.source == source {
				if entry.group != "" {
					counts := shades[entry.group]
					counts[entry.index]++
					shades[entry.group] = counts
				} else if i < dynamic.MaxCategories {
					recent[entry.index]++
				}
			}
			item = item.Next()
		}
		for _, c := range ordered {
			if ctx.Err() != nil {
				return
			}
			if item := p.entries[colorIdentity{source, c.key}]; item != nil {
				index := item.Value.(colorEntry).index
				assigned[c] = index
				if !c.inheritsColor() {
					used[index]++
				}
			}
		}
	}
	// Choose inherited shades in group order before scoring automatic
	// colors against their actual neighbors, including inherited colors.
	for _, c := range ordered {
		if ctx.Err() != nil {
			return
		}
		if !c.inheritsColor() {
			continue
		}
		index, known := assigned[c]
		if !known {
			counts := shades[c.group.name]
			index = slices.Index(counts[:], slices.Min(counts[:]))
			counts[index]++
			shades[c.group.name] = counts
			assigned[c] = index
		}
		c.color = groupShade(c.group.base, index)
	}
	for _, visible := range []bool{true, false} {
		for _, c := range ordered {
			if ctx.Err() != nil {
				return
			}
			if c.visible != visible || c.inheritsColor() {
				continue
			}
			index, known := assigned[c]
			if !known {
				index = used.choose(neighbors[c], assigned, recent)
				assigned[c] = index
				used[index]++
			}
			c.color = familyColors[index]
		}
	}
	if p == nil {
		return
	}
	// Install visible keys last so a huge filtered history cannot evict
	// any of the keys that fit on the plot.
	if p.entries == nil {
		p.entries = make(map[colorIdentity]*list.Element)
	}
	var cachedSource string
	for _, visible := range []bool{false, true} {
		for _, c := range ordered {
			if ctx.Err() != nil {
				return
			}
			if c.visible != visible {
				continue
			}
			id := colorIdentity{source, c.key}
			if item := p.entries[id]; item != nil {
				p.recent.MoveToFront(item)
				continue
			}
			if cachedSource == "" {
				// The source selector can share storage with the full request query.
				cachedSource = strings.Clone(source)
			}
			id.source = cachedSource
			if len(p.entries) == paletteCapacity {
				old := p.recent.Remove(p.recent.Back()).(colorEntry)
				delete(p.entries, old.colorIdentity)
			}
			entry := colorEntry{colorIdentity: id, index: assigned[c]}
			if c.inheritsColor() {
				entry.group = c.group.name
			}
			p.entries[id] = p.recent.PushFront(entry)
		}
	}
}
