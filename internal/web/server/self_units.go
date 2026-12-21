package server

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bazaruzero/yama/internal/web/chart"
)

func binaryUnits() []string {
	return []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
}

func reclaimedSpace(bytes int64) string {
	return binarySize(float64(bytes))
}

func binarySize(value float64) string {
	units := binaryUnits()
	for value >= 1024 && len(units) > 1 {
		value /= 1024
		units = units[1:]
	}
	return strconv.FormatFloat(math.Round(value*100)/100, 'f', -1, 64) + " " + units[0]
}

// Choose one unit from the visible original samples before aggregating them.
func displayScale(unit string, peak float64) (*chart.UnitScale, float64) {
	name, period, _ := strings.Cut(unit, "/")
	var scale chart.UnitScale
	switch name {
	case "B", "KiB", "MiB", "GiB":
		scale.Step = 1024
		scale.Units = binaryUnits()
	case "ms":
		scale.Step = 1000
		scale.Units = []string{"ns", "µs", "ms", "s"}
		if period != "" {
			// Keep pause time per second in explicit subsecond units.
			scale.Units = scale.Units[:3]
		}
	case "days":
		// Keep a fixed unit while preserving small fractions of a day in
		// new stores, including in the tooltip after a local zoom.
		scale.Step = 1000
		scale.Units = []string{"days"}
	default:
		return nil, 1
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
	return &scale, math.Pow(step, float64(scale.Base-scale.Index))
}

func scaleSelfSeries(unit string, peak float64, series []chart.Series) string {
	scale, factor := displayScale(unit, peak)
	if scale == nil {
		return unit
	}
	for i := range series {
		series[i].UnitScale = scale
		if factor != 1 {
			for j := range series[i].Points {
				series[i].Points[j].Value *= factor
			}
		}
	}
	return scale.Units[scale.Index]
}
