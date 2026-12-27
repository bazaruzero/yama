package chart

import (
	"math"
	"strconv"
	"strings"
)

// axisLabels formats one caption for each finite tick in values, in order.
func axisLabels(values []float64, compact bool) []string {
	full := make([]string, len(values))
	for i, value := range values {
		if value == 0 {
			value = 0 // Suppress negative zero in axis labels.
		}
		full[i] = decimalValue(value)
	}
	if !compact {
		return full
	}

	labels := make([]string, len(values))
	seen := make(map[string]float64, len(values))
	for precision := 2; precision <= 15; precision++ {
		clear(seen)
		distinct := true
		for i, value := range values {
			label := compactAxisLabel(value, full[i], precision)
			if previous, ok := seen[label]; ok && previous != value {
				distinct = false
				break
			}
			seen[label] = value
			labels[i] = label
		}
		if distinct {
			return labels
		}
	}
	for i, value := range values {
		if math.Abs(value) >= 1e15 {
			full[i] = axisScientific(value)
		}
	}
	return full
}

func axisScientific(value float64) string {
	return strings.Replace(strconv.FormatFloat(value, 'e', -1, 64), "e+", "e", 1)
}

func compactAxisLabel(value float64, full string, precision int) string {
	magnitude := math.Abs(value)
	if magnitude < 1000 {
		return full
	}
	if magnitude >= 1e15 {
		return axisScientific(value)
	}
	sign := ""
	if value < 0 {
		sign, full = "-", full[1:]
	}
	whole, fraction, _ := strings.Cut(full, ".")
	unit := (len(whole) - 1) / 3
	point := len(whole) - 3*unit
	digits := whole + fraction
	cut := point + precision
	// Shift and round the decimal digits directly. The retained integer has
	// at most 18 digits, and a discarded 5 rounds up before restoring the sign.
	if len(digits) > cut {
		retained, _ := strconv.ParseUint(digits[:cut], 10, 64)
		if digits[cut] >= '5' {
			retained++
		}
		digits = strconv.FormatUint(retained, 10)
		point += len(digits) - cut
	}
	suffixes := [...]string{"", "K", "M", "B", "T", "e15"}
	if point == 4 {
		return sign + "1" + suffixes[unit+1]
	}
	scaled := digits[:point]
	if fraction := strings.TrimRight(digits[point:], "0"); fraction != "" {
		scaled += "." + fraction
	}
	return sign + scaled + suffixes[unit]
}
