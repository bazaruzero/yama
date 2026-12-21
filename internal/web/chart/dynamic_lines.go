package chart

import (
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

func renderDynamicLineSVG(ctx context.Context, family string, frames []plotFrame[*stackCategory], opts Options) string {
	hitFrames := make([]stackFrame, len(frames))
	var earliest time.Time
	found := false
	var low, high float64
	for i, frame := range frames {
		if ctx.Err() != nil {
			return ""
		}
		hits := stackFrame{time: frame.at, interval: frame.interval}
		if len(frame.readings) > 0 {
			if !found {
				earliest, found = frame.at, true
				if frame.interval.present() {
					earliest = frame.interval.from
				}
				low, high = frame.readings[0].value, frame.readings[0].value
			}
			hits.samples = make([]stackSample, len(frame.readings))
		}
		for j, reading := range frame.readings {
			if ctx.Err() != nil {
				return ""
			}
			value := reading.value
			low, high = min(low, value), max(high, value)
			// Frame hit regions expect bottom-to-top order. Each line
			// reading is centered on its own value.
			hits.samples[len(frame.readings)-1-j] = stackSample{
				category: reading.key, value: value, lower: value, upper: value,
			}
		}
		hitFrames[i] = hits
	}

	axis := plotValueAxis(low, high, opts, true, false)
	var b strings.Builder
	x := writeFrameAxes(&b, axis, family, earliest, opts, frames[0].interval.present())
	writeDynamicLinePaths(ctx, &b, opts.Panel, hitFrames, axis, x)
	if ctx.Err() != nil {
		return ""
	}
	b.WriteString(`<g>`)
	format := decimalValue
	if opts.Sparse || opts.UnitScale != nil {
		format = formatScaled
	}
	writeFrameHits(ctx, &b, hitFrames, axis, x, familyLineHits, format)
	if ctx.Err() != nil {
		return ""
	}
	b.WriteString(`</g>`)
	writeThresholds(&b, axis, opts)
	writeChartEnd(&b)
	return b.String()
}

func writeLineHitRegions(ctx context.Context, samples []stackSample, axis valueAxis, writeHit func(stackSample, float64, float64)) {
	yOf := func(sample stackSample) float64 { return roundCoord(axis.y(sample.value)) }
	top := padTop
	for first := len(samples) - 1; first >= 0; {
		if ctx.Err() != nil {
			return
		}
		y := yOf(samples[first])
		next := first - 1
		for next >= 0 && yOf(samples[next]) == y {
			if ctx.Err() != nil {
				return
			}
			next--
		}
		bottom := plotBottom
		if next >= 0 {
			bottom = (y + yOf(samples[next])) / 2
		}
		// Divide the band into equal targets for readings drawn at the same position.
		height := (bottom - top) / float64(first-next)
		for j := first; j > next; j-- {
			if ctx.Err() != nil {
				return
			}
			upper := top + float64(first-j)*height
			lower := top + float64(first-j+1)*height
			writeHit(samples[j], upper, lower)
		}
		top, first = bottom, next
	}
}

type dynamicLineVertex struct {
	frame int
	point [2]float64
}

func writeDynamicLinePaths(ctx context.Context, b *strings.Builder, panel string, frames []stackFrame, axis valueAxis, x func(time.Time) float64) {
	points := make(map[*stackCategory][]dynamicLineVertex)
	for i, frame := range frames {
		if ctx.Err() != nil {
			return
		}
		at := plotPosition(frame.time, frame.interval, x)
		for _, sample := range frame.samples {
			if ctx.Err() != nil {
				return
			}
			points[sample.category] = append(points[sample.category], dynamicLineVertex{i, [2]float64{at, axis.y(sample.value)}})
		}
	}
	if ctx.Err() != nil {
		return
	}
	panelID := base64.RawURLEncoding.EncodeToString([]byte(panel))
	var run [][2]float64
	for index, category := range slices.SortedFunc(maps.Keys(points), func(a, b *stackCategory) int { return cmp.Compare(a.key, b.key) }) {
		id := fmt.Sprintf("area-%s-%d", panelID, index)
		writeLineGradient(b, id, category.color, len(points))
		vertices := points[category]
		run = run[:0]
		for i, vertex := range vertices {
			if ctx.Err() != nil {
				return
			}
			run = append(run, vertex.point)
			// Collapsed time coordinates cannot form a curve segment. Start a
			// new run so both readings keep a visible stroke.
			if i+1 == len(vertices) || vertices[i+1].frame != vertex.frame+1 ||
				category.gapAcross(frames[vertex.frame].interval) ||
				vertices[i+1].point[0] == vertex.point[0] {
				writeLineRun(b, id, category.color, category.escapedName, run, false)
				run = run[:0]
			}
		}
	}
}

// A gap interrupts adjacent bucket means only when the last observation
// before the gap and the next one straddle their shared boundary.
func (c *stackCategory) gapAcross(left plotInterval) bool {
	if !left.present() || len(c.gaps) == 0 {
		return false
	}
	i, _ := slices.BinarySearchFunc(c.gaps, left.to, func(gap plotInterval, boundary time.Time) int {
		return gap.to.Compare(boundary)
	})
	return i < len(c.gaps) && c.gaps[i].from.Before(left.to)
}
