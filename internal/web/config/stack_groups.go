package config

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// StackGroups describes the category prefix of each family key and the
// inherited categories in source metric order.
type StackGroups struct {
	Separator  string
	Categories []StackGroup
}

// StackGroup carries a category's optional color override. MetricIndex is
// the zero-based position in the full source list for palette fallback.
type StackGroup struct {
	Name        string
	MetricIndex int
	ColorHex    string
}

func resolveStackGroups(node *yaml.Node, byName map[string]*Graph) (*StackGroups, error) {
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	if node.Kind != yaml.MappingNode || node.Tag != "!!map" {
		return nil, fmt.Errorf("stack_groups must be a mapping")
	}
	fields, err := systemFields(node, "stack_groups", "inherit_from", "metric_prefix", "separator", "shades")
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i]
		if key.Tag != "!!str" {
			return nil, fmt.Errorf("invalid field name in stack_groups at line %d", key.Line)
		}
		value, ok := graphString(fields[key.Value])
		if !ok || strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("stack_groups.%s must be a nonblank string", key.Value)
		}
	}
	for _, key := range []string{"inherit_from", "metric_prefix"} {
		if fields[key] == nil {
			return nil, fmt.Errorf("stack_groups.%s is required", key)
		}
	}
	if shades := fields["shades"]; shades != nil && shades.Value != "contrast" {
		return nil, fmt.Errorf("stack_groups.shades must be contrast")
	}
	source := byName[fields["inherit_from"].Value]
	if source == nil || source.Table || source.Family != "" {
		return nil, fmt.Errorf("stack_groups.inherit_from must name a metric chart in this file")
	}
	groups := &StackGroups{Separator: ":"}
	if separator := fields["separator"]; separator != nil {
		groups.Separator = separator.Value
	}
	// A fixed prefix preserves uniqueness because source metrics are distinct.
	prefix := fields["metric_prefix"].Value
	for i, metric := range source.Metric {
		name, ok := strings.CutPrefix(metric, prefix)
		if !ok {
			continue
		}
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("stack_groups.metric_prefix leaves a blank category at source metric %d", i+1)
		}
		if strings.Contains(name, groups.Separator) {
			return nil, fmt.Errorf("stack_groups.separator occurs in the category at source metric %d", i+1)
		}
		groups.Categories = append(groups.Categories, StackGroup{
			Name: name, MetricIndex: i, ColorHex: source.MetricColors[metric],
		})
	}
	if len(groups.Categories) == 0 {
		return nil, fmt.Errorf("stack_groups.metric_prefix matches no source metrics")
	}
	return groups, nil
}
