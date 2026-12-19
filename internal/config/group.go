package config

import (
	"fmt"
	"strings"

	"github.com/bazaruzero/yama/internal/dynamic"
	"gopkg.in/yaml.v3"
)

// MetricOutput describes a named result column of a group query.
type MetricOutput struct {
	Name        string                `yaml:"name"`
	Type        MetricType            `yaml:"type"`
	ChangesOnly bool                  `yaml:"changes_only"`
	Columns     map[string]MetricType `yaml:"columns"`
	ValueType   dynamic.ValueType     `yaml:"value_type"`
}

func (m *Metric) readOutputs(node *yaml.Node) error {
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.SequenceNode || node.ShortTag() != "!!seq" || len(node.Content) == 0 {
		return fmt.Errorf("outputs must be a non-empty sequence")
	}
	m.Outputs = make([]MetricOutput, len(node.Content))
	for i, entry := range node.Content {
		if err := m.Outputs[i].read(entry, fmt.Sprintf("outputs[%d]", i)); err != nil {
			return err
		}
	}
	return nil
}

func (out *MetricOutput) read(node *yaml.Node, path string) error {
	var kind string
	fields := logFields{
		"name":         logString(&out.Name),
		"type":         logString(&kind),
		"changes_only": logBool(&out.ChangesOnly),
		"columns":      out.readColumns,
		"value_type": func(node *yaml.Node, field string) error {
			value, _ := yamlString(node)
			out.ValueType = dynamic.ValueType(value)
			if out.ValueType != dynamic.Gauge && out.ValueType != dynamic.Counter {
				return fmt.Errorf("%s must be gauge or counter", field)
			}
			return nil
		},
	}
	if err := fields.read(node, path); err != nil {
		return err
	}
	if strings.TrimSpace(out.Name) == "" {
		return fmt.Errorf("%s.name must be a nonblank string", path)
	}
	out.Type = MetricType(kind)
	switch out.Type {
	case MetricTypeGauge, MetricTypeCounter, MetricTypeText, MetricTypeMulti, MetricTypeDynamic:
	default:
		return fmt.Errorf("%s.type must be gauge, counter, text, multi or dynamic", path)
	}
	if (out.Type == MetricTypeMulti) != (out.Columns != nil) {
		return fmt.Errorf("%s.columns is required for multi outputs only", path)
	}
	if (out.Type == MetricTypeDynamic) != (out.ValueType != "") {
		return fmt.Errorf("%s.value_type is required for dynamic outputs only", path)
	}
	return nil
}

func (out *MetricOutput) readColumns(node *yaml.Node, path string) error {
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" || len(node.Content) == 0 {
		return fmt.Errorf("%s must be a non-empty mapping", path)
	}
	out.Columns = make(map[string]MetricType, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i]
		name, ok := yamlString(key)
		if !ok || strings.TrimSpace(name) == "" {
			return fmt.Errorf("%s keys must be nonblank strings", path)
		}
		if _, exists := out.Columns[name]; exists {
			return fmt.Errorf("%s: duplicate column %q", path, safeFieldName(key))
		}
		kind, _ := yamlString(node.Content[i+1])
		if MetricType(kind) != MetricTypeGauge && MetricType(kind) != MetricTypeCounter {
			return fmt.Errorf("%s: column %q must be gauge or counter", path, safeFieldName(key))
		}
		out.Columns[name] = MetricType(kind)
	}
	return nil
}

// Track the owning job for every declared and derived name, even when disabled.
type metricNames struct {
	owners      map[string]string
	anchoredSQL map[string]bool
}

// YAML resolves aliases in job names before validation. Index inline query
// anchors so they cannot become group identifiers in diagnostics or logs.
func newMetricNames(definitions []metricDefinition) metricNames {
	names := metricNames{owners: make(map[string]string), anchoredSQL: make(map[string]bool)}
	for i := range definitions {
		query := resolveYAMLAlias(&definitions[i].Query)
		if query.Anchor != "" && query.Kind == yaml.ScalarNode && query.Value != "" {
			names.anchoredSQL[query.Value] = true
		}
	}
	return names
}

// An output name or child key in a collision can also alias an inline query.
func (names metricNames) display(name string) string {
	for sql := range names.anchoredSQL {
		if strings.Contains(name, sql) {
			return "<aliased name>"
		}
	}
	return name
}

func (names metricNames) register(owner, name string, columns map[string]MetricType) error {
	add := func(series string) error {
		if previous, exists := names.owners[series]; exists {
			return fmt.Errorf("metric %q: name %q collides with metric %q", names.display(owner), names.display(series), names.display(previous))
		}
		names.owners[series] = owner
		return nil
	}
	if err := add(name); err != nil {
		return err
	}
	for col := range columns {
		if err := add(name + "." + col); err != nil {
			return err
		}
	}
	return nil
}
