package chart

import (
	"cmp"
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

const maxStackedObservations = 16_000

// StackedView contains an SVG or a state message, plus any observed categories.
type StackedView struct {
	Chart   string
	Legend  string
	Message string
}

type stackCategory struct {
	key, label, color string
	visible           bool
	values            []float64
	min, max          float64
	latest            string
}

type stackSample struct {
	category     *stackCategory
	value        float64
	lower, upper float64
}

type stackFrame struct {
	time    time.Time
	samples []stackSample
	total   float64
}

// RenderStacked draws the verified family snapshots in the inclusive window.
// A nil visible predicate selects all observed categories.
func RenderStacked(family string, snapshots []dynamic.Snapshot, visible func(string) bool, opts Options) StackedView {
	var view StackedView
	state := func(message string) StackedView {
		view.Message = fmt.Sprintf("%s (%s – %s)", message, utcTimestamp(opts.From), utcTimestamp(opts.To))
		return view
	}
	if !opts.From.Before(opts.To) {
		return state("Invalid time range")
	}
	frames := make([]stackFrame, 0, len(snapshots))
	categories := make(map[string]*stackCategory)
	stackValues := make([]float64, 0, dynamic.MaxRows)
	var baseType dynamic.ValueType
	var latest []dynamic.Observation
	var mixed, negative, overflow, selected bool
	var high float64
	earliest := opts.To
	for _, snapshot := range snapshots {
		if snapshot.Timestamp.Before(opts.From) || snapshot.Timestamp.After(opts.To) {
			continue
		}
		latest = snapshot.Observations
		if len(snapshot.Observations) > 0 {
			mixed = mixed || baseType != "" && baseType != snapshot.ValueType
			baseType = snapshot.ValueType
		}
		frame := stackFrame{time: snapshot.Timestamp, samples: make([]stackSample, 0, len(snapshot.Observations))}
		stackValues = stackValues[:0]
		for _, observation := range sortedObservations(snapshot.Observations) {
			category := categories[observation.Key]
			if category == nil {
				category = &stackCategory{
					key: observation.Key, label: escapedIdentity(observation.Key), color: stackedColor(family, observation.Key),
					visible: visible == nil || visible(observation.Key), min: observation.Value, max: observation.Value,
				}
				categories[observation.Key] = category
			}
			category.values = append(category.values, observation.Value)
			category.min = math.Min(category.min, observation.Value)
			category.max = math.Max(category.max, observation.Value)
			if !category.visible {
				continue
			}
			value := observation.Value
			negative = negative || value < 0
			frame.samples = append(frame.samples, stackSample{category: category, value: value})
			stackValues = append(stackValues, value)
		}
		// Sum in drawing order while keeping the samples in key order for reduction.
		slices.Sort(stackValues)
		for i := len(stackValues) - 1; i >= 0; i-- {
			frame.total += stackValues[i]
		}
		if len(frame.samples) > 0 && !selected {
			earliest, selected = frame.time, true
		}
		overflow = overflow || math.IsInf(frame.total, 0)
		high = math.Max(high, frame.total)
		frames = append(frames, frame)
	}
	if len(frames) == 0 {
		return state("No data in the selected period")
	}
	if len(categories) == 0 {
		return state("No categories observed")
	}
	for _, observation := range latest {
		categories[observation.Key].latest = decimalValue(observation.Value)
	}
	view.Legend = stackedLegend(categories)
	switch {
	case !selected:
		return state("No selected categories")
	case mixed:
		return state("Cannot stack mixed value types. Select a shorter range")
	case negative:
		return state("Cannot stack negative values. Change the category selection or time range")
	case overflow:
		return state("Cannot stack a non-finite total. Change the category selection or time range")
	}
	frames = reduceStack(frames)
	if frames == nil {
		return state("Too much detail to stack. Select a shorter range")
	}
	// Reduction compares categories in key order. Rank only the retained samples.
	for i := range frames {
		frame := &frames[i]
		// Stable sorting keeps the exact key order for equal values.
		slices.SortStableFunc(frame.samples, func(a, b stackSample) int { return cmp.Compare(b.value, a.value) })
		var total float64
		for j := range frame.samples {
			sample := &frame.samples[j]
			sample.lower = total
			total += sample.value
			sample.upper = total
		}
	}
	if high == 0 {
		high = 1 // Keep the nonnegative axis usable for a zero-only range.
	}
	view.Chart = renderStackSVG(family, frames, earliest, high, opts, decimalValue)
	return view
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

// FamilyDataAttributes encodes the family identity on a panel or stacked SVG.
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

func stackedLegend(categories map[string]*stackCategory) string {
	keys := make([]string, 0, len(categories))
	for key := range categories {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var b strings.Builder
	b.WriteString(`<ul class="legend" aria-label="Series">`)
	for i, key := range keys {
		category := categories[key]
		fmt.Fprintf(&b, `<li class="legend-chip" data-series="%s" data-series-index="%d" style="--series-color:%s"><button type="button" data-series="%s" aria-pressed="%t"><span class="legend-name">%s</span>`,
			category.label, i, category.color, category.label, category.visible, category.label)
		if category.latest != "" {
			fmt.Fprintf(&b, ` <strong class="legend-current">%s</strong>`, category.latest)
		}
		mean := scaledMean(category.values, func(value float64) float64 { return value })
		fmt.Fprintf(&b, ` <span class="legend-min">min %s</span> <span class="legend-max">max %s</span> <span class="legend-mean">mean %s</span></button></li>`,
			decimalValue(category.min), decimalValue(category.max), formatMean(mean))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

type stackRun struct{ start, end int }

// reduceStack selects a common set of recorded times for the entire stack.
func reduceStack(frames []stackFrame) []stackFrame {
	observations := 0
	widest := 0
	for _, frame := range frames {
		observations += len(frame.samples)
		widest = max(widest, len(frame.samples))
	}
	if len(frames) <= maxPlottedPoints && observations <= maxStackedObservations {
		return frames
	}
	keep := make([]bool, len(frames))
	count, plotted := 0, 0
	mark := func(i int) {
		if !keep[i] {
			keep[i] = true
			count++
			plotted += len(frames[i].samples)
		}
	}
	mark(0)
	mark(len(frames) - 1)
	var runs []stackRun
	lows, highs := make([]int, widest), make([]int, widest)
	start := 0
	finishRun := func(end int) {
		for j := range frames[start].samples {
			mark(lows[j])
			mark(highs[j])
		}
		runs = append(runs, stackRun{start, end})
	}
	for i := range frames {
		if i > 0 && !sameStackMembers(frames[i-1], frames[i]) {
			finishRun(i)
			mark(i - 1)
			mark(i)
			start = i
		}
		for j, sample := range frames[i].samples {
			if i == start {
				lows[j], highs[j] = i, i
				continue
			}
			if (sample.value == 0) != (frames[i-1].samples[j].value == 0) {
				mark(i - 1)
				mark(i)
			}
			if sample.value < frames[lows[j]].samples[j].value {
				lows[j] = i
			}
			if sample.value > frames[highs[j]].samples[j].value {
				highs[j] = i
			}
		}
	}
	finishRun(len(frames))
	if count > maxPlottedPoints || plotted > maxStackedObservations {
		return nil
	}
	// Fill available slots with total extrema from progressively finer buckets
	// within the unchanged membership runs.
	buckets := max(1, (maxPlottedPoints-count)/2)
	for size := (len(frames) + buckets - 1) / buckets; size > 0 && count < maxPlottedPoints; size /= 2 {
		for _, run := range runs {
			for start := run.start; start < run.end && count < maxPlottedPoints; start += size {
				low, high := -1, -1
				for i := start; i < min(start+size, run.end); i++ {
					if keep[i] || len(frames[i].samples) == 0 {
						continue
					}
					if low == -1 || frames[i].total < frames[low].total {
						low = i
					}
					if high == -1 || frames[i].total > frames[high].total {
						high = i
					}
				}
				for _, i := range [...]int{low, high} {
					if i >= 0 && count < maxPlottedPoints && plotted+len(frames[i].samples) <= maxStackedObservations {
						mark(i)
					}
				}
			}
		}
	}
	out := make([]stackFrame, 0, count)
	for i, frame := range frames {
		if keep[i] {
			out = append(out, frame)
		}
	}
	return out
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
	if family == "" || !utf8.ValidString(family) || opts.Panel == "" || !source.ValidID(sourceID) || !opts.From.Before(opts.To) {
		return nil, errors.New("invalid stacked coverage identity or bounds")
	}
	if len(snapshots) > maxPlottedPoints {
		return nil, nil
	}
	coverage := stackedCoverage{1, sourceID, opts.Panel, family, opts.From.UTC(), opts.To.UTC(), make([]dynamic.Snapshot, 0, len(snapshots))}
	observations := 0
	categories := make(map[string]struct{})
	for i, snapshot := range snapshots {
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
		if observations > maxStackedObservations {
			return nil, nil
		}
		for _, observation := range snapshot.Observations {
			categories[observation.Key] = struct{}{}
		}
		if len(categories) > dynamic.MaxCategories {
			return nil, errors.New("too many stacked coverage categories")
		}
		snapshot.Timestamp = snapshot.Timestamp.UTC()
		snapshot.Observations = sortedObservations(snapshot.Observations)
		if snapshot.Observations == nil {
			snapshot.Observations = []dynamic.Observation{}
		}
		coverage.Snapshots = append(coverage.Snapshots, snapshot)
	}
	return json.Marshal(coverage)
}
