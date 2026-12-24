package config

import (
	"fmt"
	"strings"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/records"
	"gopkg.in/yaml.v3"
)

// MetricOutput describes a named result column of a group query.
type MetricOutput struct {
	Name          string                `yaml:"name"`
	Type          MetricType            `yaml:"type"`
	ChangesOnly   bool                  `yaml:"changes_only"`
	Columns       map[string]MetricType `yaml:"columns"`
	ValueType     dynamic.ValueType     `yaml:"value_type"`
	StatusMetric  string                `yaml:"status_metric"`
	MemberLimit   int                   `yaml:"member_limit,omitempty"`
	OmittedMetric string                `yaml:"omitted_metric,omitempty"`
	Fields        []records.Field       `yaml:"fields,omitempty"`
	RecordKey     string                `yaml:"record_key,omitempty"`
}

func (m *Metric) readOutputs(node *yaml.Node) error {
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.SequenceNode || node.ShortTag() != "!!seq" || len(node.Content) == 0 {
		return fmt.Errorf("outputs must be a non-empty sequence")
	}
	m.Outputs = make([]MetricOutput, len(node.Content))
	text := make(map[string]bool)
	limits := make(map[string]int) // Zero until a family binds the gauge.
	for i, entry := range node.Content {
		if err := m.Outputs[i].read(entry, fmt.Sprintf("outputs[%d]", i)); err != nil {
			return err
		}
		if out := m.Outputs[i]; out.Type == MetricTypeText {
			text[out.Name] = true
		} else if out.Type == MetricTypeGauge && out.ChangesOnly {
			limits[out.Name] = 0
		}
	}
	// Allow either declaration order. Only the count can be shared.
	for i, out := range m.Outputs {
		if out.StatusMetric != "" {
			if out.Type != MetricTypeDynamic || !text[out.StatusMetric] {
				return fmt.Errorf("outputs[%d].status_metric requires a dynamic output and a unique sibling text output", i)
			}
			delete(text, out.StatusMetric)
		}
		if out.OmittedMetric != "" {
			limit, ok := limits[out.OmittedMetric]
			if !ok {
				return fmt.Errorf("outputs[%d].omitted_metric requires a sibling gauge with changes_only enabled", i)
			}
			if limit != 0 && limit != out.MemberLimit {
				return fmt.Errorf("outputs[%d].member_limit must match other outputs sharing omitted_metric", i)
			}
			limits[out.OmittedMetric] = out.MemberLimit
		}
	}
	return nil
}

func (out *MetricOutput) read(node *yaml.Node, path string) error {
	var kind string
	reference := func(target *string) func(*yaml.Node, string) error {
		return func(node *yaml.Node, field string) error {
			value, _ := yamlString(node)
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("%s must be a nonblank string", field)
			}
			*target = value
			return nil
		}
	}
	fields := logFields{
		"name":           logString(&out.Name),
		"type":           logString(&kind),
		"changes_only":   logBool(&out.ChangesOnly),
		"columns":        out.readColumns,
		"fields":         out.readFields,
		"record_key":     reference(&out.RecordKey),
		"status_metric":  reference(&out.StatusMetric),
		"omitted_metric": reference(&out.OmittedMetric),
		"member_limit": func(node *yaml.Node, field string) error {
			node = resolveYAMLAlias(node)
			if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!int" || node.Decode(&out.MemberLimit) != nil ||
				out.MemberLimit < 1 || out.MemberLimit > dynamic.MaxRows {
				return fmt.Errorf("%s must be an integer from 1 to %d", field, dynamic.MaxRows)
			}
			return nil
		},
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
		if out.Fields != nil || out.RecordKey != "" {
			return fmt.Errorf("%s.fields and record_key are only valid for records outputs", path)
		}
	case MetricTypeRecords:
		if _, err := records.ValidateSchema(out.RecordKey, out.Fields); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	default:
		return fmt.Errorf("%s.type must be gauge, counter, text, multi, dynamic or records", path)
	}
	if (out.Type == MetricTypeMulti) != (out.Columns != nil) {
		return fmt.Errorf("%s.columns is required for multi outputs only", path)
	}
	if (out.Type == MetricTypeDynamic) != (out.ValueType != "") {
		return fmt.Errorf("%s.value_type is required for dynamic outputs only", path)
	}
	if (out.MemberLimit != 0 || out.OmittedMetric != "") && (out.Type != MetricTypeDynamic || out.MemberLimit == 0 || out.OmittedMetric == "") {
		return fmt.Errorf("%s.member_limit and omitted_metric must be paired on a dynamic output", path)
	}
	return nil
}

func (out *MetricOutput) readFields(node *yaml.Node, path string) error {
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" || len(node.Content) == 0 {
		return fmt.Errorf("%s must be a non-empty mapping", path)
	}
	// A map would lose both declaration order and duplicate names.
	for i := 0; i < len(node.Content); i += 2 {
		name, _ := yamlString(node.Content[i])
		kind, _ := yamlString(node.Content[i+1])
		out.Fields = append(out.Fields, records.Field{Name: name, Type: kind})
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
			return fmt.Errorf("%s: duplicate column %q", path, safeColumnField(key))
		}
		kind, _ := yamlString(node.Content[i+1])
		if MetricType(kind) != MetricTypeGauge && MetricType(kind) != MetricTypeCounter {
			return fmt.Errorf("%s: column %q must be gauge or counter", path, safeColumnField(key))
		}
		out.Columns[name] = MetricType(kind)
	}
	return nil
}

// The anchor itself can be a column key or type referenced by a later query.
func safeColumnField(node *yaml.Node) string {
	if node.Anchor != "" {
		return "<invalid>"
	}
	return safeFieldName(node)
}

// Track the owning job for every declared and derived name, even when disabled.
type metricNames struct {
	owners         map[string]string
	anchoredValues map[string]bool // value indicates use by a job with selectors
}

// YAML resolves aliases in job names before validation. Index query and selector
// anchors so they cannot become job identifiers in diagnostics or logs.
func newMetricNames(definitions []metricDefinition) (metricNames, error) {
	names := metricNames{owners: make(map[string]string), anchoredValues: make(map[string]bool)}
	index := func(value *yaml.Node) {
		names.anchoredValues[value.Value] = true
	}
	for i := range definitions {
		raw := &definitions[i]
		query := resolveYAMLAlias(&raw.Query)
		if query.Kind == yaml.ScalarNode {
			// Legacy scalar jobs may share their SQL and name unless
			// another job also uses this value with a selector.
			if query.Anchor != "" && query.Value != "" {
				names.anchoredValues[query.Value] = raw.hasSelector() || names.anchoredValues[query.Value]
			}
		} else if err := visitPrivateAnchors(query, query.Kind != yaml.MappingNode, index); err != nil {
			return metricNames{}, fmt.Errorf("metric #%d: %w", i+1, err)
		}
		for _, field := range []*yaml.Node{&raw.Database, &raw.PGVersion, &raw.Outputs} {
			if err := visitPrivateAnchors(field, field == &raw.Database, index); err != nil {
				return metricNames{}, fmt.Errorf("metric #%d: %w", i+1, err)
			}
		}
		for _, entry := range extensionNodes(&raw.Extensions) {
			if err := visitPrivateAnchors(entry, true, index); err != nil {
				return metricNames{}, fmt.Errorf("metric #%d: extensions: %w", i+1, err)
			}
		}
	}
	return names, nil
}

// Keep selector SQL, databases and extensions out of names and file metadata,
// including references from a different parent.
func (names metricNames) privateValue(value string, restricted bool) bool {
	selected, anchored := names.anchoredValues[value]
	return anchored && (selected || restricted)
}

// Check decoded identifiers so YAML merges cannot bypass the check. These
// names may appear in diagnostics for mismatched result shapes.
func (names metricNames) privateResultField(m Metric, selected bool) string {
	if names.privateValue(m.KeyColumn, selected) {
		return "key_column"
	}
	if names.privateValue(m.ValueColumn, selected) {
		return "value_column"
	}
	for column := range m.Columns {
		if names.privateValue(column, selected) {
			return "columns"
		}
	}
	for i, out := range m.Outputs {
		if names.privateValue(out.Name, selected || out.Type == MetricTypeRecords) {
			return fmt.Sprintf("outputs[%d].name", i)
		}
		for _, field := range out.Fields {
			if names.privateValue(field.Name, true) {
				return fmt.Sprintf("outputs[%d].fields", i)
			}
		}
		for column := range out.Columns {
			if names.privateValue(column, selected) {
				return fmt.Sprintf("outputs[%d].columns", i)
			}
		}
	}
	return ""
}

// An output name or child key in a collision can also alias a private value.
func (names metricNames) display(name string) string {
	for value := range names.anchoredValues {
		if strings.Contains(name, value) {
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
