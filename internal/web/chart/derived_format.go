package chart

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// BinaryUnits returns a fresh list so callers can append a time basis.
func BinaryUnits() []string {
	return []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
}

func (o Options) automaticUnits() bool {
	return o.Derived != nil && (o.Derived.AutoByteStep != 0 || o.Derived.AutoDurationUnit != 0)
}

// Keep the original input scale and time basis available for other views.
func (o *Options) selectDisplayUnit(peak, hiddenPeak float64) string {
	if pair := o.PairScale; pair != nil {
		if pair.Measuring() {
			// Only a valid plot contributes its peak, at axis layout.
			// Hidden statistics remain in the legend even without a plot.
			o.unitPeak = peak
			pair.hiddenPeak = max(pair.hiddenPeak, hiddenPeak)
			return o.Derived.Unit
		}
		if pair.seen {
			o.Derived, o.displayDivisor = pair.opts.Derived, pair.opts.displayDivisor
			return o.Derived.Unit
		}
	}
	d := *o.Derived
	if peak == 0 {
		return d.Unit
	}
	var unit string
	if d.AutoDurationUnit != 0 {
		unit, o.displayDivisor = durationScale(peak, d.AutoDurationUnit)
		if o.displayDivisor < 1 && o.durationOverflow(hiddenPeak) {
			o.displayDivisor = 1
			return d.Unit
		}
	} else {
		unit, o.displayDivisor = byteScale(peak, float64(d.AutoByteStep))
	}
	if _, basis, ok := strings.Cut(d.Unit, "/"); ok {
		unit += "/" + basis
	}
	d.Unit = unit
	o.Derived = &d
	return d.Unit
}

// Smaller units amplify magnitudes. Keep the original scale if any
// threshold or hidden legend statistic would become infinite.
func (o Options) durationOverflow(hiddenPeak float64) bool {
	if math.IsInf(o.displayValue(hiddenPeak), 0) {
		return true
	}
	for _, threshold := range o.Thresholds {
		if threshold.Metric == "" {
			if math.IsInf(o.displayValue(threshold.Value), 0) {
				return true
			}
			continue
		}
		for _, point := range o.GaugeHistory[threshold.Metric] {
			if math.IsInf(o.displayValue(point.Value), 0) {
				return true
			}
		}
	}
	return false
}

func byteScale(peak, step float64) (string, float64) {
	units := BinaryUnits()
	if step == 1000 {
		units = []string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}
	}
	divisor := 1.0
	for len(units) > 1 && peak >= divisor*step {
		divisor *= step
		units = units[1:]
	}
	return units[0], divisor
}

func durationScale(peak float64, input time.Duration) (string, float64) {
	// Compare in input units. Converting the peak to nanoseconds can
	// overflow, and chaining fractional factors can shift a boundary.
	for _, unit := range [...]struct {
		size time.Duration
		name string
	}{
		{24 * time.Hour, "d"}, {time.Hour, "h"}, {time.Minute, "min"},
		{time.Second, "s"}, {time.Millisecond, "ms"}, {time.Microsecond, "µs"},
	} {
		divisor := float64(unit.size) / float64(input)
		if peak >= divisor {
			return unit.name, divisor
		}
	}
	return "ns", float64(time.Nanosecond) / float64(input)
}

// Fixed conversions already ran before reduction, and their thresholds
// are specified in display units. Only automatic conversions run here.
func (o Options) displayValue(value float64) float64 {
	// Shift the shortest input decimal for finer units. Even multiplying
	// by 1000 can move a tie below its midpoint (0.5005 ms to 500.5 µs).
	var shift string
	switch o.displayDivisor {
	case 0, 1:
		return value
	case 1e-3:
		shift = "e3"
	case 1e-6:
		shift = "e6"
	case 1e-9:
		shift = "e9"
	default:
		// Coarser duration divisors are integers. Divide fractional
		// inputs as decimals so a tie like 71.1 s stays at 1.185 min.
		if o.Derived != nil && o.Derived.AutoDurationUnit != 0 && value != math.Trunc(value) {
			if input, ok := new(big.Rat).SetString(decimalValue(value)); ok {
				scaled, _ := input.Quo(input, big.NewRat(int64(o.displayDivisor), 1)).Float64()
				return scaled
			}
		}
		return value / o.displayDivisor
	}
	// A range error yields signed infinity, detected by durationOverflow.
	scaled, _ := strconv.ParseFloat(decimalValue(value)+shift, 64)
	return scaled
}

func (o Options) derivedSummary(mean bool) func(float64) string {
	format := o.derivedFormat(mean)
	return func(value float64) string { return format(o.displayValue(value)) }
}

// Format only at presentation boundaries. Means and plot positions
// retain the unrounded value in the selected display unit.
func (o Options) derivedFormat(mean bool) func(float64) string {
	precision := o.Derived.Precision
	if o.automaticUnits() {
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
