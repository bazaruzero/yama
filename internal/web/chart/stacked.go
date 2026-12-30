package chart

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/web/agent"
)

const nonFiniteStackMessage = "Cannot stack a non-finite total. Change the series selection or time range"

type stackCategory struct {
	key, label, color         string
	escapedName, escapedLabel string
	order                     int
	group                     *familyGroup
	visible                   bool
	mean                      valueMean
	min, max                  float64
}

type familyGroup struct {
	name, base string
	priority   int
}

type stackSample struct {
	category     *stackCategory
	delta        deltaInfo
	value        float64
	lower, upper float64
}

type stackFrame struct {
	time          time.Time
	interval      plotInterval
	samples       []stackSample
	emptySnapshot bool
	breakBefore   bool
	rateReset     bool
	gaps          []int
}

// Automatic units compare both raw and plotted totals against exact unit
// boundaries. Keep the original addition order and rounding on legacy charts.
type stackTotal struct {
	automatic bool
	sum       valueMean
	value     float64
}

func (s *stackTotal) add(v float64) {
	if !s.automatic {
		s.value += v
		return
	}
	s.sum.add(v)
	s.value = s.sum.total()
}

// DynamicPlot collects verified snapshots over one panel window.
type DynamicPlot struct {
	family          string
	opts            Options
	visible         func(string) bool
	plot            *plotAccumulator[*stackCategory]
	categories      map[string]*stackCategory
	ordered         []*stackCategory
	ranking         *rankHistory
	ranked          []*stackCategory
	priorities      map[string]*familyGroup
	emptyFrames     []int
	readings        []plotReading[*stackCategory]
	latest          []dynamic.Observation
	baseType        dynamic.ValueType
	previous        time.Time
	rates           dynamicRate
	denominator     dynamicRate
	gauges          map[string][]agent.Point
	changeError     string
	invalidIdentity bool
	stackPeak       float64

	seen, selected, mixed, negative, overflow bool
	originals                                 []dynamic.Snapshot
	observed                                  int
	reportTotals                              *[]reportTotal
}

// NewDynamicPlot starts a chart for the exact selected bounds. A nil
// predicate selects all observed categories.
func NewDynamicPlot(family string, visible func(string) bool, opts Options) *DynamicPlot {
	priorities := make(map[string]*familyGroup, len(opts.StackOrder))
	for index, key := range opts.StackOrder {
		priorities[key] = &familyGroup{name: key, priority: index}
	}
	if groups := opts.StackGroups; groups != nil {
		for _, source := range groups.Categories {
			group := priorities[source.Name]
			if group == nil {
				group = &familyGroup{name: source.Name, priority: len(priorities)}
				priorities[source.Name] = group
			}
			group.base = Series{ColorHex: source.ColorHex}.colorAt(source.MetricIndex)
		}
	}
	p := &DynamicPlot{
		family: family, opts: opts, visible: visible,
		priorities: priorities,
		plot:       newPlotAccumulator[*stackCategory](opts.From, opts.To),
		categories: make(map[string]*stackCategory),
		originals:  make([]dynamic.Snapshot, 0),
	}
	p.plot.aggregation = opts.aggregation()
	if opts.Rank != nil {
		p.ranking = &rankHistory{}
	}
	if opts.Derived != nil || opts.Rank != nil {
		p.originals = nil
	}
	if opts.counter() && p.originals != nil {
		p.rates.coverage = make([][]*float64, 0)
	}
	return p
}

// Keep the reserved prefix and final separator in the canonical key. This
// keeps legacy names distinct and leaves the label (including colons) intact
// in the original snapshot used for local zoom.
func (p *DynamicPlot) members(original []dynamic.Observation) []dynamic.Observation {
	if !p.opts.IdentityKeys {
		return original
	}
	members := slices.Clone(original)
	seen := make(map[string]bool, len(members))
	for i, observation := range members {
		rest, structured := strings.CutPrefix(observation.Key, "v1:")
		if !structured {
			continue
		}
		id, rest, _ := strings.Cut(rest, ":")
		_, label, ok := strings.Cut(rest, ":")
		key := observation.Key[:len(observation.Key)-len(label)]
		if !ok || id == "" || seen[key] {
			p.invalidIdentity = true
			return nil
		}
		seen[key] = true
		members[i].Key = key
	}
	return members
}

func (p *DynamicPlot) category(key, label string) *stackCategory {
	category := p.categories[key]
	if category == nil {
		category = &stackCategory{
			key: key, label: key, order: len(p.priorities),
			visible: p.ranking == nil && (p.visible == nil || p.visible(key)),
		}
		if groups := p.opts.StackGroups; groups != nil {
			group, _, _ := strings.Cut(key, groups.Separator)
			category.group = p.priorities[group]
			if category.group == nil {
				category.group = &familyGroup{name: group, priority: len(p.priorities)}
			}
		} else if entry := p.priorities[key]; entry != nil {
			category.order = entry.priority
		}
		p.categories[key] = category
	}
	if label != "" {
		category.label = label
	}
	return category
}

func (p *DynamicPlot) record(category *stackCategory, value float64) {
	if category.mean.count == 0 {
		category.min, category.max = value, value
	}
	category.mean.add(value)
	category.min = math.Min(category.min, value)
	category.max = math.Max(category.max, value)
	if p.ranking != nil || category.visible {
		p.readings = append(p.readings, plotReading[*stackCategory]{key: category, value: value})
	}
}

// Add appends a verified snapshot in ascending time order.
func (p *DynamicPlot) Add(snapshot dynamic.Snapshot) {
	p.add(snapshot, nil, nil)
}

func (p *DynamicPlot) add(snapshot dynamic.Snapshot, other []dynamic.Observation, changes map[string]float64) {
	if p.invalidIdentity || snapshot.Timestamp.Before(p.opts.InputFrom()) || snapshot.Timestamp.After(p.opts.To) {
		return
	}
	if p.ranking != nil {
		p.ranking.snapshots++
		p.ranking.observations += len(snapshot.Observations)
		if p.RankLimitExceeded() {
			return
		}
	}
	if p.opts.counter() && (p.originals != nil || p.opts.SumMembers) {
		snapshot.Observations = sortedObservations(snapshot.Observations)
	}
	members := p.members(snapshot.Observations)
	if p.invalidIdentity {
		return
	}
	if p.opts.change() {
		if p.changeError == "" && changes == nil {
			changes = p.gaugeChanges(snapshot.Timestamp, snapshot.ValueType, members, true)
		}
		if snapshot.Timestamp.Before(p.opts.From) {
			if p.ranking != nil {
				// Count baseline identities without importing their labels or scores.
				for _, member := range members {
					p.category(member.Key, "")
				}
			}
			return
		}
	}
	p.seen = true
	p.ordered = nil
	var previous map[string]rateBaseline
	var previousOther map[string]rateBaseline
	var rateReset bool
	var rejected []*stackCategory
	var elapsed float64
	var rates []*float64
	if p.opts.counter() {
		p.rates.wrongCounter = p.rates.wrongCounter || snapshot.ValueType != dynamic.Counter
		if p.originals != nil {
			rates = make([]*float64, len(members))
		}
		previous = p.rates.advance(members)
		if p.opts.ratio() {
			previousOther = p.denominator.advance(other)
		}
		elapsed = elapsedNanoseconds(p.previous, snapshot.Timestamp)
	}
	if p.opts.counter() || p.opts.Derived != nil {
		p.latest = p.latest[:0]
	} else {
		p.latest = members
	}
	if len(snapshot.Observations) > 0 || p.opts.Derived != nil {
		p.mixed = p.mixed || p.baseType != "" && p.baseType != snapshot.ValueType
		p.baseType = snapshot.ValueType
	}
	p.readings = p.readings[:0]
	var total, otherTotal float64
	var valid int
	var category *stackCategory
	if p.opts.SumMembers && len(members) > 0 {
		category = p.category("Total", "")
	}
	for i, observation := range members {
		if !p.opts.SumMembers {
			category = p.category(observation.Key, snapshot.Observations[i].Key[len(observation.Key):])
		}
		if p.changeError != "" {
			// Keep the selected range's identities available for filtering.
			continue
		}
		if p.opts.counter() {
			baseline, present := previous[observation.Key]
			if !present {
				continue
			}
			value, ok := dynamicPair(baseline, observation.Value, elapsed, p.opts.Rate)
			if !ok {
				if p.ranking != nil {
					rejected = append(rejected, category)
				}
				rateReset = rateReset || category.visible
				continue
			}
			if p.opts.ratio() {
				start, wasPresent := previousOther[observation.Key]
				end, isPresent := p.denominator.previous[observation.Key]
				change, ok := dynamicPair(start, end.value, elapsed, false)
				if !wasPresent || !isPresent || !ok || !p.opts.Derived.SumInputs && change == 0 && value > 0 {
					continue
				}
				if p.opts.SumMembers {
					otherTotal += change
				} else {
					value, ok = percentage(value, change, p.opts.Derived.SumInputs)
					if !ok {
						continue
					}
				}
			}
			observation.Value = value
			if rates != nil {
				rates[i] = &value
			}
			if p.opts.SumMembers {
				total += value
				valid++
				continue
			}
		} else if changes != nil {
			value, ok := changes[observation.Key]
			if !ok {
				continue
			}
			observation.Value = value
		}
		if p.opts.counter() || p.opts.Derived != nil {
			observation.Value = p.opts.convert(observation.Value)
			p.latest = append(p.latest, observation)
		}
		p.record(category, observation.Value)
	}
	partial := valid > 0 && (valid != len(previous) || valid != len(members))
	if p.opts.ratio() && valid > 0 {
		partial = partial || valid != len(previousOther) || valid != len(other)
		var ok bool
		total, ok = percentage(total, otherTotal, p.opts.Derived.SumInputs)
		if !ok {
			valid = 0
		}
	}
	if valid > 0 {
		total = p.opts.convert(total)
		if math.IsInf(total, 0) {
			p.overflow = p.overflow || category.visible
		} else {
			p.latest = append(p.latest, dynamic.Observation{Key: category.key, Value: total})
			p.record(category, total)
		}
	}
	p.previous = snapshot.Timestamp
	empty := len(snapshot.Observations) == 0
	if p.reportTotals != nil {
		// Save this pair before reduction, without retaining member inputs.
		pair := reportTotal{At: snapshot.Timestamp, Empty: empty, Reset: rateReset, Partial: partial, Overflow: valid > 0 && math.IsInf(total, 0)}
		if len(p.latest) != 0 {
			pair.Valid, pair.Value = true, p.latest[0].Value
		}
		*p.reportTotals = append(*p.reportTotals, pair)
		return
	}
	if p.ranking != nil {
		p.observed += len(snapshot.Observations)
		p.ranking.frames = append(p.ranking.frames, rankFrame{
			at: snapshot.Timestamp, readings: slices.Clone(p.readings), rejected: rejected, empty: empty,
		})
		return
	}
	p.addFrame(snapshot.Timestamp, empty, rateReset, partial)

	if p.originals != nil {
		p.observed += len(snapshot.Observations)
		if len(p.originals) == maxPlotTimes || p.observed > maxPlotValues || len(p.categories) > dynamic.MaxCategories || len(snapshot.Observations) > dynamic.MaxRows {
			p.originals = nil
			p.rates.coverage = nil
		} else {
			p.originals = append(p.originals, snapshot)
			if p.opts.counter() {
				p.rates.coverage = append(p.rates.coverage, rates)
			}
		}
	}
}

func (p *DynamicPlot) addFrame(at time.Time, empty, rateReset, partial bool) {
	p.selected = p.selected || len(p.readings) != 0
	p.orderReadings(p.readings)
	if !p.opts.FamilyLines {
		total := stackTotal{automatic: p.opts.automaticUnits()}
		for _, reading := range p.readings {
			p.negative = p.negative || reading.value < 0
			total.add(reading.value)
		}
		p.overflow = p.overflow || math.IsInf(total.value, 0) || math.IsNaN(total.value)
		p.stackPeak = max(p.stackPeak, total.value)
	}
	p.plot.add(plotFrame[*stackCategory]{at: at, readings: p.readings, rateReset: rateReset, partial: partial})
	// An empty snapshot differs from one containing only hidden categories.
	if !p.plot.reduced && empty && !p.opts.Columns && !p.opts.FamilyLines {
		p.emptyFrames = append(p.emptyFrames, len(p.plot.raw)-1)
	}
}

// HasSelectedReadings reports whether a visible category had an observation.
func (p *DynamicPlot) HasSelectedReadings() bool { return p.ranking == nil && p.selected }

// ZoomSnapshot encodes bounded original coverage when it can be reused by the browser.
func (p *DynamicPlot) ZoomSnapshot(ctx context.Context, sourceID string) ([]byte, error) {
	if p.originals == nil || p.invalidIdentity {
		return nil, nil
	}
	return stackedZoomSnapshot(ctx, p.family, p.originals, p.opts, sourceID, p)
}

// Render draws the visible snapshots for the original window and discards the
// staged view on cancellation.
func (p *DynamicPlot) Render(ctx context.Context) View {
	return p.RenderWithPalette(ctx, nil, "")
}

// RenderWithPalette reuses colors only within a verified source and the
// graph that owns the palette. Pass nil for a standalone rendering.
func (p *DynamicPlot) RenderWithPalette(ctx context.Context, palette *DynamicPalette, sourceID string) View {
	if ctx.Err() != nil || p.FinalizeRank(ctx) != nil {
		return View{}
	}
	var view View
	switch {
	case !p.opts.From.Before(p.opts.To):
		return chartState(view, "Invalid time range", p.opts)
	case p.invalidIdentity:
		return chartState(view, "Invalid or duplicate family identity", p.opts)
	case p.RankLimitExceeded():
		return chartState(view, "Dynamic history exceeds the range limit. Select a shorter range.", p.opts)
	case p.changeError != "" || p.rateTypeMessage() != "" || p.opts.Rank != nil && p.mixed:
		p.prepareColors(ctx, palette, sourceID, nil)
		view.Legend = p.stackedLegend(ctx, p.opts)
		if ctx.Err() != nil {
			return View{}
		}
		return chartState(view, cmp.Or(p.changeError, p.rateTypeMessage(), "Cannot plot mixed value types. Select a shorter range"), p.opts)
	case !p.seen:
		view.NoObservations = true
		return chartState(view, "No data in the selected period", p.opts)
	case len(p.categories) == 0 && p.opts.Rank != nil && p.observed > 0:
		return chartState(view, "No matching series with valid readings", p.opts)
	case len(p.categories) == 0:
		view.NoObservations = true
		return chartState(view, "No categories observed", p.opts)
	}
	opts := p.opts
	frames, averaged, fits := p.plot.result()
	if averaged {
		for _, frame := range frames {
			if ctx.Err() != nil {
				return View{}
			}
			p.orderReadings(frame.readings)
			// Family lines sort descending. Unlike stacks, they have no
			// displayed total to catch a sum overflowing before axis layout.
			if p.opts.FamilyLines && p.opts.Delta && len(frame.readings) > 0 && math.IsInf(frame.readings[0].value, 0) {
				p.overflow = true
			}
		}
	}
	stacks, earliest, high := p.prepareColors(ctx, palette, sourceID, frames)
	if opts.automaticUnits() {
		// Use original calculated readings after ranking and selection.
		var peak, hiddenPeak float64
		for _, c := range p.categories {
			if !c.visible {
				hiddenPeak = max(hiddenPeak, math.Abs(c.min), math.Abs(c.max))
			} else if opts.FamilyLines {
				peak = max(peak, math.Abs(c.min), math.Abs(c.max))
			}
		}
		if opts.FamilyLines {
			view.Unit = opts.selectDisplayUnit(peak, hiddenPeak)
		} else {
			view.Unit = opts.selectStackUnit(p.stackPeak, high, hiddenPeak)
		}
	}
	view.Legend = p.stackedLegend(ctx, opts)
	if ctx.Err() != nil {
		return View{}
	}
	switch {
	case p.mixed && p.opts.FamilyLines:
		return chartState(view, "Cannot plot mixed value types. Select a shorter range", p.opts)
	case p.overflow && p.opts.SumMembers:
		return chartState(view, nonFiniteDeltaMessage, p.opts)
	case !p.selected && (p.opts.counter() || p.opts.change()):
		return chartState(view, "No data in the selected period", p.opts)
	case !p.selected:
		return chartState(view, "No selected categories", p.opts)
	case p.mixed:
		return chartState(view, "Cannot stack mixed value types. Select a shorter range", p.opts)
	case p.negative:
		return chartState(view, "Cannot stack negative values. Change the category selection or time range", p.opts)
	case p.overflow && p.opts.FamilyLines:
		return chartState(view, nonFiniteDeltaMessage, p.opts)
	case p.overflow:
		return chartState(view, nonFiniteStackMessage, p.opts)
	}
	if !fits {
		return chartState(view, plotSeriesLimitMessage, p.opts)
	}
	if p.opts.FamilyLines {
		view.Chart = p.renderDynamicLineSVG(ctx, frames, opts)
		if ctx.Err() != nil {
			return View{}
		}
		return view
	}
	if math.IsInf(high, 0) || math.IsNaN(high) {
		return chartState(view, nonFiniteStackMessage, p.opts)
	}
	if !averaged {
		for _, index := range p.emptyFrames {
			stacks[index].emptySnapshot = true
		}
	}
	p.markChanges(stacks)
	view.Chart = renderStackSVG(ctx, p.family, stacks, earliest, high, opts, decimalValue)
	if ctx.Err() != nil {
		return View{}
	}
	return view
}

func compareStackOrder(a, b *stackCategory) int {
	if a.group != nil {
		// Compare unknown groups before their keys. For example, A:x
		// belongs next to A even though A- sorts before A:x.
		return cmp.Or(cmp.Compare(a.group.priority, b.group.priority),
			cmp.Compare(a.group.name, b.group.name), cmp.Compare(a.key, b.key))
	}
	if order := cmp.Compare(a.order, b.order); order != 0 {
		return order
	}
	return cmp.Compare(a.key, b.key)
}

func (p *DynamicPlot) orderReadings(readings []plotReading[*stackCategory]) {
	slices.SortFunc(readings, func(a, b plotReading[*stackCategory]) int {
		if !p.opts.Columns && !p.opts.FamilyLines {
			return compareStackOrder(a.key, b.key)
		}
		if order := cmp.Compare(b.value, a.value); order != 0 {
			return order
		}
		return cmp.Compare(a.key.key, b.key.key)
	})
}

// An interval sum can exceed every individual delta stack. Interval
// means, in contrast, can combine peaks that never occurred together.
func (opts *Options) selectStackUnit(peak, high, hiddenPeak float64) string {
	if opts.Delta && high > peak && !math.IsInf(high, 0) {
		peak = high
	}
	return opts.selectDisplayUnit(peak, hiddenPeak)
}

func prepareStack[K comparable](ctx context.Context, frames []plotFrame[K], automatic bool, category func(K) *stackCategory) ([]stackFrame, time.Time, float64) {
	stacks := make([]stackFrame, len(frames))
	var earliest time.Time
	var selected bool
	var high float64
	for i, frame := range frames {
		if ctx.Err() != nil {
			return nil, time.Time{}, 0
		}
		stack := stackFrame{time: frame.at, interval: frame.interval, rateReset: frame.rateReset}
		if len(frame.readings) != 0 {
			if !selected {
				earliest, selected = frame.at, true
				if frame.interval.present() {
					earliest = frame.interval.from
				}
			}
			stack.samples = make([]stackSample, 0, len(frame.readings))
		}
		total := stackTotal{automatic: automatic}
		for _, reading := range frame.readings {
			if ctx.Err() != nil {
				return nil, time.Time{}, 0
			}
			lower := total.value
			total.add(reading.value)
			stack.samples = append(stack.samples, stackSample{
				category: category(reading.key), value: reading.value, lower: lower, upper: total.value,
			})
		}
		high = math.Max(high, total.value)
		stacks[i] = stack
	}
	return stacks, earliest, high
}

func chartState(view View, message string, opts Options) View {
	view.Message = fmt.Sprintf("%s (%s – %s)", message, utcTimestamp(opts.From), utcTimestamp(opts.To))
	return view
}

// RenderStacked draws a verified family history in the inclusive window.
func RenderStacked(family string, snapshots []dynamic.Snapshot, visible func(string) bool, opts Options) View {
	plot := NewDynamicPlot(family, visible, opts)
	for _, snapshot := range snapshots {
		plot.Add(snapshot)
	}
	return plot.Render(context.Background())
}

func sortedObservations(observations []dynamic.Observation) []dynamic.Observation {
	compare := func(a, b dynamic.Observation) int { return cmp.Compare(a.Key, b.Key) }
	if slices.IsSortedFunc(observations, compare) {
		return observations
	}
	sorted := slices.Clone(observations)
	slices.SortFunc(sorted, compare)
	return sorted
}

var identityEscapes = strings.NewReplacer("\r", "&#13;", "\n", "&#10;", "\t", "&#9;")

func escapedIdentity(text string) string {
	// Character references preserve raw identity across HTML newline handling.
	return identityEscapes.Replace(html.EscapeString(text))
}

// FamilyDataAttributes encodes the family identity on a panel or SVG.
func FamilyDataAttributes(family string) string {
	if !strings.ContainsRune(family, 0) {
		return `data-family="` + escapedIdentity(family) + `"`
	}
	// HTML parsing replaces NUL even in character references. Keep exact bytes
	// in a separate JSON string for the browser to read when that occurs.
	exact, _ := json.Marshal(family)
	return `data-family="` + escapedIdentity(strings.ReplaceAll(family, "\x00", "\uFFFD")) +
		`" data-family-identity="` + escapedIdentity(string(exact)) + `"`
}

func (p *DynamicPlot) stackedLegend(ctx context.Context, opts Options) string {
	valid := p.rateTypeMessage() == "" && p.changeError == "" && !((p.opts.Derived != nil || p.opts.Rank != nil) && p.mixed)
	format, mean := decimalValue, formatTwoDecimals
	if opts.Derived != nil {
		suffix := escapedIdentity(opts.derivedSuffix())
		label, average := opts.derivedSummary(false), opts.derivedSummary(true)
		format = func(v float64) string { return label(v) + suffix }
		mean = func(v float64) string { return average(v) + suffix }
	} else if opts.Rate {
		format = func(v float64) string { return formatTwoDecimals(v) + "/s" }
		mean = format
	} else if opts.Sparse || opts.UnitScale != nil {
		format, mean = formatScaled, formatScaled
	}
	current := make(map[string]float64, len(p.latest))
	for _, observation := range p.latest {
		current[observation.Key] = observation.Value
	}
	var b strings.Builder
	b.WriteString(`<ul class="legend" aria-label="Series">`)
	for i, category := range p.ordered {
		if ctx.Err() != nil {
			return ""
		}
		title := ""
		if opts.IdentityKeys && category.escapedName != category.escapedLabel {
			title = ` title="` + category.escapedName + `"`
		}
		fmt.Fprintf(&b, `<li class="legend-chip" data-series="%s" data-series-index="%d" style="--series-color:%s"><button type="button" data-series="%s" aria-pressed="%t"%s><span class="legend-name">%s</span>`,
			category.escapedName, i, category.color, category.escapedName, category.visible, title, category.escapedLabel)
		if value, found := current[category.key]; valid && found {
			fmt.Fprintf(&b, ` <strong class="legend-current">%s</strong>`, format(value))
		}
		if valid && category.mean.count > 0 {
			fmt.Fprintf(&b, ` <span class="legend-min">min %s</span> <span class="legend-max">max %s</span> <span class="legend-mean">mean %s</span>`,
				format(category.min), format(category.max), mean(category.mean.average()))
		}
		b.WriteString(`</button></li>`)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

type stackedCoverage struct {
	UnitScale      *UnitScale         `json:"unitScale,omitempty"`
	Version        int                `json:"version"`
	SourceID       string             `json:"sourceId"`
	Panel          string             `json:"panel"`
	Family         string             `json:"family"`
	From           time.Time          `json:"from"`
	To             time.Time          `json:"to"`
	StackOrder     []string           `json:"stackOrder"`
	CategoryColors [][2]string        `json:"categoryColors"`
	Snapshots      []dynamic.Snapshot `json:"snapshots"`
	Rates          [][]*float64       `json:"rates,omitzero"`
	Deltas         [][]*float64       `json:"deltas,omitzero"`
}

// StackedZoomSnapshot encodes complete original coverage. Oversize verified
// ranges return nil, requiring a fetch when a narrower period is selected.
func StackedZoomSnapshot(family string, snapshots []dynamic.Snapshot, opts Options, sourceID string) ([]byte, error) {
	return stackedZoomSnapshot(context.Background(), family, snapshots, opts, sourceID, nil)
}

func stackedZoomSnapshot(ctx context.Context, family string, snapshots []dynamic.Snapshot, opts Options, sourceID string, plot *DynamicPlot) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if family == "" || !utf8.ValidString(family) || opts.Panel == "" || !source.ValidID(sourceID) || !opts.From.Before(opts.To) {
		return nil, errors.New("invalid stacked coverage identity or bounds")
	}
	if opts.GaugeHistory != nil || opts.Derived != nil || opts.Rank != nil || len(snapshots) > maxPlotTimes {
		return nil, nil
	}
	coverage := stackedCoverage{
		UnitScale: opts.UnitScale,
		Version:   1, SourceID: sourceID, Panel: opts.Panel, Family: family,
		From: opts.From.UTC(), To: opts.To.UTC(), Snapshots: make([]dynamic.Snapshot, 0, len(snapshots)),
	}
	observations := 0
	categories := make(map[string]struct{})
	for i, snapshot := range snapshots {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if snapshot.Timestamp.Before(opts.From) || snapshot.Timestamp.After(opts.To) ||
			i > 0 && !snapshot.Timestamp.After(snapshots[i-1].Timestamp) {
			return nil, errors.New("unordered or out-of-range stacked coverage timestamp")
		}
		if snapshot.ValueType != dynamic.Gauge && snapshot.ValueType != dynamic.Counter {
			return nil, errors.New("invalid stacked coverage value type")
		}
		if err := dynamic.ValidateObservations(snapshot.Observations); err != nil {
			return nil, err
		}
		observations += len(snapshot.Observations)
		if observations > maxPlotValues {
			return nil, nil
		}
		for _, observation := range snapshot.Observations {
			categories[observation.Key] = struct{}{}
		}
		if len(categories) > dynamic.MaxCategories {
			return nil, nil
		}
		snapshot.Timestamp = snapshot.Timestamp.UTC()
		snapshot.Observations = sortedObservations(snapshot.Observations)
		if snapshot.Observations == nil {
			snapshot.Observations = []dynamic.Observation{}
		}
		coverage.Snapshots = append(coverage.Snapshots, snapshot)
	}
	// A standalone coverage request has no preceding render. Reconstruct
	// the same raw view only after validating the bounds and original data.
	if plot == nil {
		plot = NewDynamicPlot(family, nil, opts)
		for _, snapshot := range coverage.Snapshots {
			plot.Add(snapshot)
		}
	}
	if plot.invalidIdentity || plot.rateTypeMessage() != "" {
		return nil, nil
	}
	if opts.Delta {
		coverage.Deltas = plot.rates.coverage
	} else {
		coverage.Rates = plot.rates.coverage
	}
	if plot.ordered == nil {
		plot.prepareColors(ctx, nil, sourceID, plot.plot.raw)
	}
	// Color pairs follow the legend. Only grouped areas also use that
	// order for the stack. Hidden identities remain in both lists.
	coverage.CategoryColors = make([][2]string, 0, len(categories))
	for _, c := range plot.ordered {
		coverage.CategoryColors = append(coverage.CategoryColors, [2]string{c.key, c.color})
	}
	if !opts.Columns && !opts.FamilyLines {
		ordered := plot.ordered
		if opts.StackGroups == nil && len(opts.StackOrder) > 0 {
			ordered = slices.Clone(ordered)
			slices.SortFunc(ordered, compareStackOrder)
		}
		coverage.StackOrder = make([]string, 0, len(categories))
		for _, c := range ordered {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			coverage.StackOrder = append(coverage.StackOrder, c.key)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(coverage)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	return payload, err
}
