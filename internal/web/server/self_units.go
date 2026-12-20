package server

import (
	"math"
	"slices"
	"strings"

	"github.com/bazaruzero/yama/internal/web/chart"
)

// The agent client validates the request bounds and fetchSelf includes only
// visible samples in peak. Choose one unit before the renderer averages them.
func scaleSelfSeries(unit string, peak float64, series []chart.Series) string {
	name, period, _ := strings.Cut(unit, "/")
	var scale chart.UnitScale
	switch name {
	case "KiB", "MiB", "GiB":
		scale.Step = 1024
		scale.Units = []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	case "ms":
		scale.Step = 1000
		scale.Units = []string{"ns", "µs", "ms", "s"}
		if period != "" {
			// Keep pause time per second in explicit subsecond units.
			scale.Units = scale.Units[:3]
		}
	default:
		return unit
	}
	scale.Base = slices.Index(scale.Units, name)
	if period != "" {
		for i := range scale.Units {
			scale.Units[i] += "/" + period
		}
	}
	scale.Index = scale.Base
	step := float64(scale.Step)
	for peak >= step && scale.Index+1 < len(scale.Units) {
		peak /= step
		scale.Index++
	}
	for peak > 0 && peak < 1 && scale.Index > 0 {
		peak *= step
		scale.Index--
	}
	factor := math.Pow(step, float64(scale.Base-scale.Index))
	for i := range series {
		series[i].UnitScale = &scale
		if factor != 1 {
			for j := range series[i].Points {
				series[i].Points[j].Value *= factor
			}
		}
	}
	return scale.Units[scale.Index]
}
