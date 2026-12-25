package chart

import "strings"

// BinaryUnits returns a fresh list so callers can append a time basis.
func BinaryUnits() []string {
	return []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
}

func (o Options) autoBytes() bool {
	return o.Derived != nil && o.Derived.AutoByteStep != 0
}

// Select on calculated readings in bytes. Keep the graph's configuration
// and the unscaled results available for other windows and selections.
func (o *Options) selectByteUnit(peak float64) string {
	d := *o.Derived
	step := float64(d.AutoByteStep)
	units := BinaryUnits()
	if step == 1000 {
		units = []string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}
	}
	d.ByteDivisor = 1
	for len(units) > 1 && peak >= d.ByteDivisor*step {
		d.ByteDivisor *= step
		units = units[1:]
	}
	d.Unit = units[0] + strings.TrimPrefix(d.Unit, "B")
	o.Derived = &d
	return d.Unit
}

// Fixed conversions already ran before reduction, and their thresholds
// are specified in display units. Only automatic conversions run here.
func (o Options) displayValue(value float64) float64 {
	if o.autoBytes() {
		return o.convert(value)
	}
	return value
}

func (o Options) derivedSummary(mean bool) func(float64) string {
	format := o.derivedFormat(mean)
	return func(value float64) string { return format(o.displayValue(value)) }
}

// Format only at presentation boundaries. Means and plot positions
// retain the unrounded value in the selected display unit.
func (o Options) derivedFormat(mean bool) func(float64) string {
	precision := o.Derived.Precision
	if o.autoBytes() {
		if precision == nil {
			return formatScaled
		}
		return func(value float64) string {
			text := formatDecimalPlaces(value, *precision)
			if value != 0 && strings.Trim(text, "0.") == "" {
				return formatScaled(value)
			}
			return text
		}
	}
	if precision == nil {
		if o.Rate || mean {
			return formatTwoDecimals
		}
		return decimalValue
	}
	return func(value float64) string { return formatDecimalPlaces(value, *precision) }
}

func (o Options) derivedSuffix() string {
	if o.Derived.Unit != "" {
		return " " + o.Derived.Unit
	}
	if o.Rate {
		return "/s"
	}
	return ""
}
