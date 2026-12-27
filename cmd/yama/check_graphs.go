package main

import (
	"github.com/bazaruzero/yama/internal/config"
	web "github.com/bazaruzero/yama/internal/web/config"
)

// Only leaves have history. A group's job name and a multi's parent
// name never become graph inputs.
type declarations map[string]config.MetricOutput

func (d declarations) add(out config.MetricOutput) {
	if out.Type != config.MetricTypeMulti {
		d[out.Name] = out
		return
	}
	for column, kind := range out.Columns {
		d[out.Name+"."+column] = config.MetricOutput{Type: kind}
	}
}

func publishedOutputs(metrics []config.Metric) (declarations, int) {
	d := make(declarations)
	enabled := 0
	for _, m := range metrics {
		if !m.IsEnabled() {
			continue
		}
		enabled++
		if m.Type == config.MetricTypeGroup {
			for _, out := range m.Outputs {
				d.add(out)
			}
		} else {
			d.add(config.MetricOutput{Name: m.Name, Type: m.Type, Columns: m.Columns, ValueType: m.ValueType})
		}
	}
	return d, enabled
}

func (d declarations) numeric(name string, family bool, want string) bool {
	out := d[name]
	kind := out.Type
	if family {
		if kind != config.MetricTypeDynamic {
			return false
		}
		kind = config.MetricType(out.ValueType)
	}
	return (kind == config.MetricTypeGauge || kind == config.MetricTypeCounter) && (want == "" || want == string(kind))
}

// Check every bound PostgreSQL input. The normal graph loader has already
// validated display options and the separate OS catalog.
func (d declarations) check(g web.Graph) (field, cause string) {
	if g.OS {
		return "", ""
	}
	family := g.Family != ""
	want := g.InputType()
	if family {
		if !d.numeric(g.Family, true, want) {
			return "family", "missing or incompatible dynamic family"
		}
		out := d[g.Family]
		if g.StatusMetric != "" && g.StatusMetric != out.StatusMetric {
			return "status_metric", "not the declared family status"
		}
		if g.OmittedMetric != "" && g.OmittedMetric != out.OmittedMetric {
			return "omitted_metric", "not the declared family omission count"
		}
		if g.ResetFamily != "" && !d.numeric(g.ResetFamily, true, "gauge") {
			return "reset_family", "expected a gauge family"
		}
	}
	for _, name := range g.Metric {
		switch {
		case g.Records:
			if d[name].Type != config.MetricTypeRecords {
				return "metric", "expected records"
			}
		case g.Table && d[name].Type == config.MetricTypeText:
		case !d.numeric(name, false, want):
			return "metric", "missing or incompatible scalar"
		}
	}
	if g.Derived != nil && g.Derived.Denominator != "" && !d.numeric(g.Derived.Denominator, family, "counter") {
		return "ratio.denominator", "expected a counter with the numerator's shape"
	}
	for _, threshold := range g.Thresholds {
		if threshold.Metric != "" && !d.numeric(threshold.Metric, false, "gauge") {
			return "thresholds.metric", "expected a scalar gauge"
		}
	}
	return "", ""
}
