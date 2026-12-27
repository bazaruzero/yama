package config

import (
	"fmt"
	"math"
	"strings"

	"gopkg.in/yaml.v3"
)

// Threshold defines a horizontal reference line in the graph's Y-axis units.
type Threshold struct {
	Value     float64 `yaml:"value" json:"value"`
	Metric    string  `yaml:"metric,omitempty" json:"metric,omitempty"`
	Label     string  `yaml:"label" json:"label"`
	ColorHex  string  `yaml:"color_hex" json:"color_hex"`
	LineStyle string  `yaml:"line_style" json:"line_style"`
}

// HasSampledThresholds identifies charts that need setting history for each window.
func (g Graph) HasSampledThresholds() bool {
	for _, threshold := range g.Thresholds {
		if threshold.Metric != "" {
			return true
		}
	}
	return false
}

func graphThresholds(list *yaml.Node, os bool) ([]Threshold, error) {
	if list.Kind == 0 {
		return nil, nil
	}
	if list.Kind == yaml.AliasNode {
		list = list.Alias
	}
	if list.Kind != yaml.SequenceNode || list.Tag != "!!seq" {
		return nil, fmt.Errorf("thresholds must be a sequence")
	}

	thresholds := make([]Threshold, 0, len(list.Content))
	for i, entry := range list.Content {
		threshold, err := graphThresholdEntry(entry)
		if err != nil {
			return nil, fmt.Errorf("thresholds entry %d: %w", i+1, err)
		}
		if os && threshold.Metric != "" {
			return nil, fmt.Errorf("thresholds entry %d: metric requires a PostgreSQL chart", i+1)
		}
		thresholds = append(thresholds, threshold)
	}
	return thresholds, nil
}

func graphThresholdEntry(entry *yaml.Node) (Threshold, error) {
	if entry.Kind == yaml.AliasNode {
		entry = entry.Alias
	}
	if entry.Kind != yaml.MappingNode || entry.Tag != "!!map" {
		return Threshold{}, fmt.Errorf("must be a mapping")
	}

	threshold := Threshold{ColorHex: "#6B7280", LineStyle: "dashed"}
	seen := make(map[string]bool, 4)
	for i := 0; i < len(entry.Content); i += 2 {
		key, value := entry.Content[i], entry.Content[i+1]
		field, ok := graphString(key)
		if !ok || !identifier.MatchString(field) {
			return Threshold{}, fmt.Errorf("invalid field name at line %d", key.Line)
		}
		if seen[field] {
			return Threshold{}, fmt.Errorf("duplicate field %q", field)
		}
		seen[field] = true

		switch field {
		case "value":
			if value.Kind == yaml.AliasNode {
				value = value.Alias
			}
			if value.Kind != yaml.ScalarNode || (value.Tag != "!!int" && value.Tag != "!!float") ||
				value.Decode(&threshold.Value) != nil || math.IsNaN(threshold.Value) || math.IsInf(threshold.Value, 0) {
				return Threshold{}, fmt.Errorf("value must be a finite number")
			}
		case "metric":
			name, ok := graphString(value)
			if !ok || strings.TrimSpace(name) == "" {
				return Threshold{}, fmt.Errorf("metric must be a nonempty string")
			}
			threshold.Metric = name
		case "label":
			label, ok := graphString(value)
			if !ok {
				return Threshold{}, fmt.Errorf("label must be a string")
			}
			threshold.Label = strings.TrimSpace(label)
		case "color_hex":
			color, err := graphColor(value)
			if err != nil {
				return Threshold{}, err
			}
			threshold.ColorHex = color
		case "line_style":
			style, ok := graphString(value)
			if !ok || (style != "solid" && style != "dashed") {
				return Threshold{}, fmt.Errorf("line_style must be dashed or solid")
			}
			threshold.LineStyle = style
		default:
			return Threshold{}, unknownGraphField(key)
		}
	}
	if seen["value"] && seen["metric"] {
		return Threshold{}, fmt.Errorf("cannot use both value and metric")
	}
	if !seen["value"] && !seen["metric"] {
		return Threshold{}, fmt.Errorf("missing value or metric")
	}
	return threshold, nil
}
