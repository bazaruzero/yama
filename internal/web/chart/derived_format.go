package chart

// Format only at presentation boundaries. Means and plot positions
// retain the unrounded value in the selected display unit.
func (o Options) derivedFormat(mean bool) func(float64) string {
	precision := o.Derived.Precision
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
