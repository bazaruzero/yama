package config

import (
	"fmt"
	"slices"

	"github.com/bazaruzero/yama/internal/osmetrics"
)

func (g Graph) validateOS() error {
	if g.Rate {
		return fmt.Errorf("rate conversion is not supported for OS metrics")
	}
	if g.ColumnChart {
		return fmt.Errorf("column_chart and stacked bar charts are not supported for OS metrics")
	}
	unit := osmetrics.Unit(g.Family)
	if g.Family != "" {
		if !osmetrics.IsFamily(g.Family) {
			return fmt.Errorf("unknown OS family")
		}
		if !g.FamilyLines {
			return fmt.Errorf("OS family requires a line chart")
		}
	} else {
		group := osmetrics.Group(g.Metric[0])
		unit = osmetrics.Unit(g.Metric[0])
		for i, name := range g.Metric {
			if osmetrics.Group(name) == "" || osmetrics.IsFamily(name) || g.Table != (osmetrics.Group(name) == "host_info") {
				return fmt.Errorf("metric entry %d is invalid for this OS panel format", i+1)
			}
			if !g.Table && (group != osmetrics.Group(name) || unit != osmetrics.Unit(name)) {
				return fmt.Errorf("metric entry %d must use the same OS group and unit", i+1)
			}
		}
		if g.StackedArea && (group != "cpu" || unit != "%" || slices.Contains(g.Metric, "cpu.total")) {
			return fmt.Errorf("chart stacked_area requires individual CPU modes and excludes cpu.total")
		}
	}
	if g.Unit != "" && g.Unit != unit {
		return fmt.Errorf("unit conflicts with OS measurements (expected %s)", unit)
	}
	return nil
}
