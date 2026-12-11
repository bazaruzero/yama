package chart

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"html"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
)

const nonFiniteStackMessage = "Cannot stack a non-finite total. Change the series selection or time range"

type stackCategory struct {
	key, color                string
	escapedName, escapedLabel string
	visible                   bool
	mean                      valueMean
	min, max                  float64
}

type stackSample struct {
	category     *stackCategory
	value        float64
	lower, upper float64
}

type stackFrame struct {
	time     time.Time
	interval plotInterval
	samples  []stackSample
}

// DynamicPlot collects verified snapshots over one panel window.
type DynamicPlot struct {
	family     string
	opts       Options
	visible    func(string) bool
	plot       *plotAccumulator[*stackCategory]
	categories map[string]*stackCategory
	readings   []plotReading[*stackCategory]
	latest     []dynamic.Observation
	baseType   dynamic.ValueType

	seen, selected, mixed, negative, overflow bool
	originals                                 []dynamic.Snapshot
	observed                                  int
}

// NewDynamicPlot starts a chart for the exact selected bounds. A nil
// predicate selects all observed categories.
func NewDynamicPlot(family string, visible func(string) bool, opts Options) *DynamicPlot {
	return &DynamicPlot{
		family: family, opts: opts, visible: visible,
		plot:       newPlotAccumulator[*stackCategory](opts.From, opts.To),
		categories: make(map[string]*stackCategory),
		originals:  make([]dynamic.Snapshot, 0),
	}
}

// Add appends a verified snapshot in ascending time order.
func (p *DynamicPlot) Add(snapshot dynamic.Snapshot) {
	if snapshot.Timestamp.Before(p.opts.From) || snapshot.Timestamp.After(p.opts.To) {
		return
	}
	p.seen = true
	p.latest = snapshot.Observations
	if len(snapshot.Observations) > 0 {
		p.mixed = p.mixed || p.baseType != "" && p.baseType != snapshot.ValueType
		p.baseType = snapshot.ValueType
	}
	p.readings = p.readings[:0]
	for _, observation := range snapshot.Observations {
		category := p.categories[observation.Key]
		if category == nil {
			name := escapedIdentity(observation.Key)
			category = &stackCategory{
				key: observation.Key, color: stackedColor(p.family, observation.Key), escapedName: name, escapedLabel: name,
				visible: p.visible == nil || p.visible(observation.Key), min: observation.Value, max: observation.Value,
			}
			p.categories[observation.Key] = category
		}
		category.mean.add(observation.Value)
		category.min = math.Min(category.min, observation.Value)
		category.max = math.Max(category.max, observation.Value)
		if category.visible {
			p.negative = p.negative || !p.opts.FamilyLines && observation.Value < 0
			p.readings = append(p.readings, plotReading[*stackCategory]{key: category, value: observation.Value})
		}
	}
	p.selected = p.selected || len(p.readings) != 0
	rankStack(p.readings)
	if !p.opts.FamilyLines {
		p.overflow = p.overflow || !finiteStackTotal(p.readings)
	}
	p.plot.addFrame(snapshot.Timestamp, p.readings)

	if p.originals != nil {
		p.observed += len(snapshot.Observations)
		if len(p.originals) == maxPlotTimes || p.observed > maxPlotValues || len(p.categories) > dynamic.MaxCategories {
			p.originals = nil
		} else {
			p.originals = append(p.originals, snapshot)
		}
	}
}

// HasSelectedReadings reports whether a visible category had an observation.
func (p *DynamicPlot) HasSelectedReadings() bool { return p.selected }

// ZoomSnapshot encodes bounded original coverage when it can be reused by the browser.
func (p *DynamicPlot) ZoomSnapshot(ctx context.Context, sourceID string) ([]byte, error) {
	if p.originals == nil {
		return nil, nil
	}
	return stackedZoomSnapshot(ctx, p.family, p.originals, p.opts, sourceID)
}

// Render draws the visible snapshots for the original window and discards the
// staged view on cancellation.
func (p *DynamicPlot) Render(ctx context.Context) View {
	if ctx.Err() != nil {
		return View{}
	}
	var view View
	switch {
	case !p.opts.From.Before(p.opts.To):
		return chartState(view, "Invalid time range", p.opts)
	case !p.seen:
		return chartState(view, "No data in the selected period", p.opts)
	case len(p.categories) == 0:
		return chartState(view, "No categories observed", p.opts)
	}
	view.Legend = stackedLegend(ctx, p.categories, p.latest)
	if ctx.Err() != nil {
		return View{}
	}
	switch {
	case p.mixed && p.opts.FamilyLines:
		return chartState(view, "Cannot plot mixed value types. Select a shorter range", p.opts)
	case !p.selected:
		return chartState(view, "No selected categories", p.opts)
	case p.mixed:
		return chartState(view, "Cannot stack mixed value types. Select a shorter range", p.opts)
	case p.negative:
		return chartState(view, "Cannot stack negative values. Change the category selection or time range", p.opts)
	case p.overflow:
		return chartState(view, nonFiniteStackMessage, p.opts)
	}
	frames, averaged, fits := p.plot.result()
	if ctx.Err() != nil {
		return View{}
	}
	if !fits {
		return chartState(view, plotSeriesLimitMessage, p.opts)
	}
	if averaged {
		for _, frame := range frames {
			if ctx.Err() != nil {
				return View{}
			}
			rankStack(frame.readings)
		}
	}
	if p.opts.FamilyLines {
		view.Chart = renderDynamicLineSVG(ctx, p.family, frames, p.opts)
		if ctx.Err() != nil {
			return View{}
		}
		return view
	}
	stacks, earliest, high := prepareStack(ctx, frames, func(category *stackCategory) *stackCategory { return category })
	if ctx.Err() != nil {
		return View{}
	}
	if math.IsInf(high, 0) || math.IsNaN(high) {
		return chartState(view, nonFiniteStackMessage, p.opts)
	}
	view.Chart = renderStackSVG(ctx, p.family, stacks, earliest, high, p.opts, decimalValue)
	if ctx.Err() != nil {
		return View{}
	}
	return view
}

func rankStack(readings []plotReading[*stackCategory]) {
	slices.SortFunc(readings, func(a, b plotReading[*stackCategory]) int {
		if order := cmp.Compare(b.value, a.value); order != 0 {
			return order
		}
		return cmp.Compare(a.key.key, b.key.key)
	})
}

func finiteStackTotal[K comparable](readings []plotReading[K]) bool {
	var total float64
	for _, reading := range readings {
		total += reading.value
	}
	return !math.IsInf(total, 0) && !math.IsNaN(total)
}

func prepareStack[K comparable](ctx context.Context, frames []plotFrame[K], category func(K) *stackCategory) ([]stackFrame, time.Time, float64) {
	stacks := make([]stackFrame, len(frames))
	var earliest time.Time
	var selected bool
	var high float64
	for i, frame := range frames {
		if ctx.Err() != nil {
			return nil, time.Time{}, 0
		}
		stack := stackFrame{time: frame.at, interval: frame.interval}
		if len(frame.readings) != 0 {
			if !selected {
				earliest, selected = frame.at, true
				if frame.interval.present() {
					earliest = frame.interval.from
				}
			}
			stack.samples = make([]stackSample, 0, len(frame.readings))
		}
		var total float64
		for _, reading := range frame.readings {
			if ctx.Err() != nil {
				return nil, time.Time{}, 0
			}
			lower := total
			total += reading.value
			stack.samples = append(stack.samples, stackSample{
				category: category(reading.key), value: reading.value, lower: lower, upper: total,
			})
		}
		high = math.Max(high, total)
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

func stackedColor(family, key string) string {
	hash := fnv.New32a()
	hash.Write([]byte(family))
	hash.Write([]byte{0})
	hash.Write([]byte(key))
	sum := hash.Sum32()
	mixed := sum ^ sum>>16
	// Derive all three channels from the identity to avoid repeating a short color cycle.
	return fmt.Sprintf("hsl(%d %d%% %d%%)", mixed%360, 52+(mixed>>16)%17, 40+(mixed>>24)%15)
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

func stackedLegend(ctx context.Context, categories map[string]*stackCategory, latest []dynamic.Observation) string {
	current := make(map[string]float64, len(latest))
	for _, observation := range latest {
		current[observation.Key] = observation.Value
	}
	keys := make([]string, 0, len(categories))
	for key := range categories {
		if ctx.Err() != nil {
			return ""
		}
		keys = append(keys, key)
	}
	if ctx.Err() != nil {
		return ""
	}
	slices.Sort(keys)
	var b strings.Builder
	b.WriteString(`<ul class="legend" aria-label="Series">`)
	for i, key := range keys {
		if ctx.Err() != nil {
			return ""
		}
		category := categories[key]
		fmt.Fprintf(&b, `<li class="legend-chip" data-series="%s" data-series-index="%d" style="--series-color:%s"><button type="button" data-series="%s" aria-pressed="%t"><span class="legend-name">%s</span>`,
			category.escapedName, i, category.color, category.escapedName, category.visible, category.escapedLabel)
		if value, found := current[key]; found {
			fmt.Fprintf(&b, ` <strong class="legend-current">%s</strong>`, decimalValue(value))
		}
		fmt.Fprintf(&b, ` <span class="legend-min">min %s</span> <span class="legend-max">max %s</span> <span class="legend-mean">mean %s</span></button></li>`,
			decimalValue(category.min), decimalValue(category.max), formatTwoDecimals(category.mean.average()))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

func sameStackMembers(a, b stackFrame) bool {
	if len(a.samples) != len(b.samples) {
		return false
	}
	for i := range a.samples {
		if a.samples[i].category != b.samples[i].category {
			return false
		}
	}
	return true
}

type stackedCoverage struct {
	Version   int                `json:"version"`
	SourceID  string             `json:"sourceId"`
	Panel     string             `json:"panel"`
	Family    string             `json:"family"`
	From      time.Time          `json:"from"`
	To        time.Time          `json:"to"`
	Snapshots []dynamic.Snapshot `json:"snapshots"`
}

// StackedZoomSnapshot encodes complete original coverage. Oversize verified
// ranges return nil, requiring a fetch when a narrower period is selected.
func StackedZoomSnapshot(family string, snapshots []dynamic.Snapshot, opts Options, sourceID string) ([]byte, error) {
	return stackedZoomSnapshot(context.Background(), family, snapshots, opts, sourceID)
}

func stackedZoomSnapshot(ctx context.Context, family string, snapshots []dynamic.Snapshot, opts Options, sourceID string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if family == "" || !utf8.ValidString(family) || opts.Panel == "" || !source.ValidID(sourceID) || !opts.From.Before(opts.To) {
		return nil, errors.New("invalid stacked coverage identity or bounds")
	}
	if len(snapshots) > maxPlotTimes {
		return nil, nil
	}
	coverage := stackedCoverage{1, sourceID, opts.Panel, family, opts.From.UTC(), opts.To.UTC(), make([]dynamic.Snapshot, 0, len(snapshots))}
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
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(coverage)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	return payload, err
}
