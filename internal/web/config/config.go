// Package config loads and validates the frontend's system and graphs YAML
// configuration files.
package config

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// AgentConfig holds the address of the YAMA agent to visualize and the
// timeout for calls to it.
type AgentConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	// Timeout bounds each call to the agent. nil means unset (defaults to
	// 5s); an explicit non-positive value is rejected.
	Timeout *Duration `yaml:"timeout"`
}

// EffectiveTimeout returns the resolved agent timeout, defaulting to 5s
// when not set.
func (a AgentConfig) EffectiveTimeout() time.Duration {
	if a.Timeout == nil {
		return defaultAgentTimeout
	}
	return a.Timeout.Duration
}

// UIConfig holds the dashboard HTTP settings.
type UIConfig struct {
	Listen string `yaml:"listen"`
}

// RefreshConfig holds the automatic refresh settings.
type RefreshConfig struct {
	// Interval is the htmx panel polling interval. nil means unset
	// (defaults to 10s); an explicit non-positive value is rejected.
	Interval *Duration `yaml:"interval"`
}

// EffectiveInterval returns the resolved refresh interval, defaulting to
// 10s when not set.
func (r RefreshConfig) EffectiveInterval() time.Duration {
	if r.Interval == nil {
		return defaultRefreshInterval
	}
	return r.Interval.Duration
}

// SystemConfig is the root of the frontend system configuration file.
type SystemConfig struct {
	Agent   AgentConfig   `yaml:"agent"`
	UI      UIConfig      `yaml:"ui"`
	Refresh RefreshConfig `yaml:"refresh"`
}

const (
	defaultAgentHost       = "localhost"
	defaultAgentPort       = 8080
	defaultAgentTimeout    = 5 * time.Second
	defaultUIListen        = ":8081"
	defaultRefreshInterval = 10 * time.Second
)

// LoadSystem reads and validates the frontend system configuration file,
// applying documented defaults for all optional fields.
func LoadSystem(path string) (*SystemConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read system config %q: %w", path, err)
	}
	var cfg SystemConfig
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse system config %q: %w", path, err)
	}
	if cfg.Agent.Host == "" {
		cfg.Agent.Host = defaultAgentHost
	}
	if cfg.Agent.Port == 0 {
		cfg.Agent.Port = defaultAgentPort
	}
	if cfg.Agent.Timeout != nil && cfg.Agent.Timeout.Duration <= 0 {
		return nil, fmt.Errorf("system config %q: agent.timeout must be a positive duration, got %s", path, cfg.Agent.Timeout.Duration)
	}
	if cfg.UI.Listen == "" {
		cfg.UI.Listen = defaultUIListen
	}
	if cfg.Refresh.Interval != nil && cfg.Refresh.Interval.Duration <= 0 {
		return nil, fmt.Errorf("system config %q: refresh.interval must be a positive duration, got %s", path, cfg.Refresh.Interval.Duration)
	}
	return &cfg, nil
}

// Graph is a single panel definition from the graphs configuration file.
// Metric references one or more stored series names: a scalar string or a
// list of strings, freely mixable (plain metrics and multi-metric
// sub-series alike). A dynamic graph refers to a Family instead.
type Graph struct {
	Name        string     `yaml:"name"`
	Metric      MetricList `yaml:"metric"`
	Description string     `yaml:"description"`
	Family      string     `yaml:"family"`
	ColumnChart bool       `yaml:"column_chart"`
}

const (
	previewStackedBar  = "stacked_bar"
	previewStackedArea = "stacked_area"
)

// MetricList is a graph's metric reference list. It unmarshals from either
// a scalar string (one series) or a list of strings.
type MetricList []string

// UnmarshalYAML implements yaml.Unmarshaler, accepting a scalar string or a
// list of strings; any other YAML type is rejected.
func (m *MetricList) UnmarshalYAML(value *yaml.Node) error {
	switch {
	case value.Kind == yaml.ScalarNode && value.Tag == "!!str":
		*m = MetricList{value.Value}
		return nil
	case value.Kind == yaml.SequenceNode:
		out := make(MetricList, 0, len(value.Content))
		for _, el := range value.Content {
			if el.Kind != yaml.ScalarNode || el.Tag != "!!str" {
				return fmt.Errorf("invalid metric entry %q: must be a string", el.Value)
			}
			out = append(out, el.Value)
		}
		*m = out
		return nil
	default:
		return fmt.Errorf("invalid metric value: must be a string or a list of strings")
	}
}

// GraphsConfig is the root of the graphs configuration file.
type GraphsConfig struct {
	Graphs []Graph `yaml:"graphs"`
}

// Nodes distinguish omissions from explicit null and prevent YAML coercion.
type graphDefinition struct {
	Name        string    `yaml:"name"`
	Description string    `yaml:"description"`
	Metric      yaml.Node `yaml:"metric"`
	Family      yaml.Node `yaml:"family"`
	ColumnChart yaml.Node `yaml:"column_chart"`
	Chart       yaml.Node `yaml:"chart"`
}

// LoadGraphs reads and validates the graphs configuration file. An empty
// graphs list is accepted and renders an empty dashboard.
func LoadGraphs(path string) (*GraphsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read graphs config %q: %w", path, err)
	}
	var definitions struct {
		Graphs []graphDefinition `yaml:"graphs"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&definitions); err != nil {
		return nil, fmt.Errorf("parse graphs config %q: %w", path, err)
	}
	var cfg GraphsConfig
	if definitions.Graphs != nil {
		cfg.Graphs = make([]Graph, 0, len(definitions.Graphs))
	}
	seen := make(map[string]bool, len(definitions.Graphs))
	for i, definition := range definitions.Graphs {
		if definition.Name == "" {
			return nil, fmt.Errorf("graphs config %q: graph #%d is missing a name", path, i+1)
		}
		if seen[definition.Name] {
			return nil, fmt.Errorf("graphs config %q: duplicate graph name %q", path, definition.Name)
		}
		seen[definition.Name] = true
		graph, err := definition.graph()
		if err != nil {
			return nil, fmt.Errorf("graphs config %q: graph %q %w", path, definition.Name, err)
		}
		cfg.Graphs = append(cfg.Graphs, graph)
	}
	return &cfg, nil
}

func (d graphDefinition) graph() (Graph, error) {
	graph := Graph{Name: d.Name, Description: d.Description}
	if d.ColumnChart.Kind != 0 {
		columns := &d.ColumnChart
		if columns.Kind == yaml.AliasNode {
			columns = columns.Alias
		}
		if columns.Kind != yaml.ScalarNode || columns.Tag != "!!bool" || columns.Decode(&graph.ColumnChart) != nil {
			return Graph{}, fmt.Errorf("column_chart must be a boolean")
		}
	}
	if d.Family.Kind != 0 {
		if d.Metric.Kind != 0 {
			return Graph{}, fmt.Errorf("cannot combine metric and family")
		}
		var ok bool
		graph.Family, ok = graphString(&d.Family)
		if !ok || strings.TrimSpace(graph.Family) == "" {
			return Graph{}, fmt.Errorf("family must be a nonempty string")
		}
		if d.Chart.Kind != 0 {
			mode, ok := graphString(&d.Chart)
			if !ok || (mode != previewStackedBar && mode != previewStackedArea) {
				return Graph{}, fmt.Errorf("chart must be stacked_bar or stacked_area for a family")
			}
			if d.ColumnChart.Kind == 0 {
				graph.ColumnChart = mode == previewStackedBar
			}
		}
		return graph, nil
	}
	if d.Chart.Kind != 0 {
		return Graph{}, fmt.Errorf("chart requires a family")
	}
	if d.Metric.Kind != 0 {
		if err := d.Metric.Decode(&graph.Metric); err != nil {
			return Graph{}, err
		}
	}
	if len(graph.Metric) == 0 {
		return Graph{}, fmt.Errorf("is missing a metric")
	}
	seriesSeen := make(map[string]bool, len(graph.Metric))
	for _, series := range graph.Metric {
		if series == "" {
			return Graph{}, fmt.Errorf("has an empty metric name")
		}
		if seriesSeen[series] {
			return Graph{}, fmt.Errorf("has duplicate metric name %q", series)
		}
		seriesSeen[series] = true
	}
	return graph, nil
}

func graphString(node *yaml.Node) (string, bool) {
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	return node.Value, node.Kind == yaml.ScalarNode && node.Tag == "!!str"
}

// Duration is a time.Duration that unmarshals from either a duration string
// ("30s", "5m") or an integer number of seconds.
type Duration struct {
	time.Duration
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		if secs, err := strconv.ParseInt(value.Value, 10, 64); err == nil {
			d.Duration = time.Duration(secs) * time.Second
			return nil
		}
		dur, err := time.ParseDuration(value.Value)
		if err != nil {
			return fmt.Errorf("invalid duration %q (use e.g. \"30s\" or seconds as integer)", value.Value)
		}
		d.Duration = dur
		return nil
	}
	return fmt.Errorf("invalid duration value")
}
