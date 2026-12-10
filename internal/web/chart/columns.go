package chart

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

func columnBounds(at, previous, next, left, right float64) (float64, float64) {
	// Leave space between nearby columns and bound the width in sparse ranges.
	half := min(12, 0.42*(at-previous), 0.42*(next-at))
	return max(left, at-half), min(right, at+half)
}

func writeMetricColumns(b *strings.Builder, hits []hit, axis valueAxis, x func(time.Time) float64, format func(float64) string) {
	b.WriteString(`<g class="column-plot">`)
	sort.SliceStable(hits, func(i, j int) bool {
		return hits[i].point.Timestamp.Before(hits[j].point.Timestamp)
	})
	baseline := axis.y(0)
	previous, hitLeft := math.Inf(-1), axis.left
	for i := 0; i < len(hits); {
		time, at := hits[i].point.Timestamp, hits[i].x
		end := i + 1
		for end < len(hits) && hits[end].point.Timestamp.Equal(time) {
			end++
		}
		next, hitRight := math.Inf(1), float64(plotRight)
		if end < len(hits) {
			next = hits[end].x
			hitRight = (at + next) / 2
		}
		left, right := columnBounds(at, previous, next, axis.left, plotRight)
		interval := hits[i].point.interval
		if interval.present() {
			hitLeft, hitRight = intervalEdges(interval, x)
			inset := 0.08 * (hitRight - hitLeft)
			left, right = hitLeft+inset, hitRight-inset
		}
		step := (right - left) / float64(end-i)
		b.WriteString(`<g class="chart-column" fill="transparent"`)
		writePlotTime(b, time, interval)
		b.WriteByte('>')
		for j, reading := range hits[i:end] {
			start := left + float64(j)*step
			y, height := min(baseline, reading.y), math.Abs(reading.y-baseline)
			if height < 1 {
				// Mark zero and readings whose height would be subpixel.
				y, height = max(padTop, min(plotBottom-1, y-0.5)), 1
			}
			fmt.Fprintf(b, `<rect class="metric-bar" data-series="%s" x="%g" y="%g" width="%g" height="%g" fill="%s" fill-opacity="0.7"/>`, reading.series, start, y, step, height, reading.color)
			edge := start + step
			if i+j == end-1 {
				edge = hitRight
			}
			writeHit(b, reading, hitLeft, edge, padTop, plotBottom, format)
			hitLeft = edge
		}
		b.WriteString(`</g>`)
		previous, i = at, end
	}
	b.WriteString(`</g>`)
}
