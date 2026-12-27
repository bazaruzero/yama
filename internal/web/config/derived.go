package config

import (
	"fmt"
	"math"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type unitError string

func (e unitError) Error() string { return string(e) }

// Derived holds validated options for a typed PostgreSQL chart.
// A ratio uses a counter denominator or, with SumInputs, the sum of both
// counters. A change has a positive Lookback. ByteDivisor selects a fixed
// conversion. Automatic scales use a byte base or a duration input unit.
type Derived struct {
	Denominator              string
	SumInputs                bool
	Lookback, Tolerance, Per time.Duration
	ByteDivisor              float64
	AutoByteStep             int
	AutoDurationUnit         time.Duration
	Precision                *int
	Unit                     string
}

// InputType is empty when either consistent numeric type is acceptable.
func (g Graph) InputType() string {
	switch {
	case g.Rate || g.Delta || g.Derived != nil && g.Derived.Denominator != "":
		return "counter"
	case g.Derived != nil && g.Derived.Lookback > 0:
		return "gauge"
	}
	return ""
}

func (d graphDefinition) loadDerived(g *Graph) error {
	field := ""
	switch {
	case d.Ratio.Kind != 0:
		field = "ratio"
	case d.Change.Kind != 0:
		field = "change"
	case d.Convert.Kind != 0:
		field = "convert"
	case d.Precision.Kind != 0:
		field = "precision"
	default:
		return nil
	}
	if g.OS || g.Table {
		return fmt.Errorf("%s requires a PostgreSQL numeric chart", field)
	}
	for _, name := range g.Metric {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("%s requires nonempty metric names", field)
		}
	}
	calc := &Derived{}
	var unit string
	if d.Ratio.Kind != 0 {
		if g.Rate || g.Delta || d.Change.Kind != 0 || d.Convert.Kind != 0 {
			return fmt.Errorf("ratio cannot be combined with rate, delta, change or convert")
		}
		fields, err := derivedFields(&d.Ratio, "ratio", "denominator", "mode", "numerator_unit", "denominator_unit")
		if err != nil {
			return err
		}
		name, mode := derivedString(fields["denominator"]), derivedString(fields["mode"])
		if strings.TrimSpace(name) == "" || name == g.Family || len(g.Metric) > 0 && name == g.Metric[0] || name == g.ResetFamily {
			return fmt.Errorf("ratio.denominator must name a different input from the numerator and reset_family")
		}
		if mode != "total" && mode != "sum" {
			return fmt.Errorf("ratio.mode must be total or sum")
		}
		base := derivedString(fields["numerator_unit"])
		if strings.TrimSpace(base) == "" || base != derivedString(fields["denominator_unit"]) {
			return unitError("ratio.numerator_unit and ratio.denominator_unit must be matching nonempty strings")
		}
		calc.Denominator, calc.SumInputs = name, mode == "sum"
		unit = "%"
	}
	if d.Change.Kind != 0 {
		if g.Rate || g.Delta {
			return fmt.Errorf("change cannot be combined with rate or delta")
		}
		fields, err := derivedFields(&d.Change, "change", "lookback", "tolerance", "per")
		if err != nil {
			return err
		}
		for _, item := range []struct {
			name  string
			value *time.Duration
		}{
			{"lookback", &calc.Lookback}, {"tolerance", &calc.Tolerance}, {"per", &calc.Per},
		} {
			node := fields[item.name]
			if node == nil && item.name != "lookback" {
				continue
			}
			duration, err := time.ParseDuration(derivedString(node))
			if err != nil || duration < 0 || duration == 0 && item.name != "tolerance" {
				return fmt.Errorf("change.%s must be a positive duration (tolerance may be zero)", item.name)
			}
			*item.value = duration
		}
		if calc.Tolerance > math.MaxInt64-calc.Lookback {
			return fmt.Errorf("change.lookback plus tolerance exceeds the duration limit")
		}
	}
	if d.Convert.Kind != 0 {
		fields, err := derivedFields(&d.Convert, "convert", "from", "to")
		if err != nil {
			return err
		}
		from := derivedString(fields["from"])
		unit = derivedString(fields["to"])
		switch unit {
		case "MB":
			calc.ByteDivisor = 1e6
		case "GB":
			calc.ByteDivisor = 1e9
		case "auto_iec", "auto_si":
			if d.Unit.Kind != 0 {
				return unitError("unit must be omitted for automatic byte conversion")
			}
			calc.AutoByteStep = 1000
			if unit == "auto_iec" {
				calc.AutoByteStep = 1024
			}
			unit = "B"
		case "auto_duration":
			switch from {
			case "nanoseconds":
				calc.AutoDurationUnit, unit = time.Nanosecond, "ns"
			case "microseconds":
				calc.AutoDurationUnit, unit = time.Microsecond, "µs"
			case "milliseconds":
				calc.AutoDurationUnit, unit = time.Millisecond, "ms"
			case "seconds":
				calc.AutoDurationUnit, unit = time.Second, "s"
			default:
				return fmt.Errorf("convert.from must be nanoseconds, microseconds, milliseconds or seconds for auto_duration")
			}
			if d.Unit.Kind != 0 {
				return unitError("unit must be omitted for automatic duration conversion")
			}
		default:
			return fmt.Errorf("convert.to must be MB, GB, auto_iec, auto_si or auto_duration")
		}
		if calc.AutoDurationUnit == 0 && from != "bytes" {
			return fmt.Errorf("convert.from must be bytes")
		}
		if g.Rate {
			unit += "/s"
		}
	} else if g.Rate && g.Unit != "" {
		// On a precision-only rate the label is shared by the axis,
		// thresholds, legend and inspection. Supply the time basis once.
		base, basis, hasBasis := strings.Cut(g.Unit, "/")
		if !hasBasis {
			g.Unit += "/s"
		} else if strings.TrimSpace(base) == "" || basis != "s" && basis != "second" {
			return unitError("unit for a rate with precision must name a base unit or end in /s or /second")
		}
	}
	if calc.AutoByteStep == 0 && calc.AutoDurationUnit == 0 &&
		(g.ColumnChart || g.StackedArea || g.Family != "" && !g.FamilyLines || len(g.Metric) > 1) {
		return fmt.Errorf("%s requires a single PostgreSQL metric line or a family with chart: line", field)
	}
	if calc.Per > 0 {
		basis := calc.Per.String()
		switch calc.Per {
		case time.Second:
			basis = "s"
		case time.Minute:
			basis = "min"
		case time.Hour:
			basis = "h"
		}
		if unit != "" {
			unit += "/" + basis
		} else if g.Unit != "" && !strings.HasSuffix(g.Unit, "/"+basis) {
			return unitError("unit must include the change.per time basis")
		}
	}
	if unit != "" {
		if d.Unit.Kind != 0 && g.Unit != unit {
			return unitError("unit must match the calculated display unit " + unit)
		}
		g.Unit = unit
	}
	if p := &d.Precision; p.Kind != 0 {
		if p.Kind == yaml.AliasNode {
			p = p.Alias
		}
		var precision int
		if p.Kind != yaml.ScalarNode || p.Tag != "!!int" || p.Decode(&precision) != nil || precision < 0 || precision > 6 {
			return fmt.Errorf("precision must be an integer from 0 to 6")
		}
		calc.Precision = &precision
	}
	calc.Unit = g.Unit
	g.Derived = calc
	return nil
}

func derivedFields(node *yaml.Node, scope string, allowed ...string) (map[string]*yaml.Node, error) {
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	if node.Tag != "!!map" {
		return nil, fmt.Errorf("%s must be a mapping", scope)
	}
	return systemFields(node, scope, allowed...)
}

func derivedString(node *yaml.Node) string {
	if node != nil {
		if value, ok := graphString(node); ok {
			return value
		}
	}
	return ""
}
