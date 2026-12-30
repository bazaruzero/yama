// Package config loads and validates the frontend's system and graphs YAML
// configuration files.
package config

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"gopkg.in/yaml.v3"
)

// AgentConfig holds the address of the YAMA agent to visualize and the
// timeout for calls to it.
type AgentConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	// Timeout bounds each call to the agent. nil means unset (defaults to
	// 5s); an explicit non-positive value is rejected.
	Timeout     *Duration `yaml:"timeout"`
	Description string    `yaml:"description"`
	Environment string    `yaml:"environment"`
	Group       string    `yaml:"group"`
	Graphs      string    `yaml:"graphs"`
}

// EffectiveTimeout returns the resolved agent timeout, defaulting to 5s
// when not set.
func (a AgentConfig) EffectiveTimeout() time.Duration {
	if a.Timeout == nil {
		return defaultAgentTimeout
	}
	return a.Timeout.Duration
}

// UIConfig holds the dashboard HTTP settings and log identity.
type UIConfig struct {
	Listen string `yaml:"listen"`
	Name   string `yaml:"name"`
}

func (ui UIConfig) listenPort() (string, error) {
	_, port, err := net.SplitHostPort(ui.Listen)
	if err != nil {
		return "", fmt.Errorf("ui.listen must have the form host:port or :port")
	}
	if port == "" {
		// TCP treats an explicitly empty port as a request for port zero.
		port = "0"
	}
	if _, err := net.LookupPort("tcp", port); err != nil {
		return "", fmt.Errorf("ui.listen requires a valid TCP port or service name")
	}
	return port, nil
}

// RefreshConfig holds the automatic refresh settings.
type RefreshConfig struct {
	// Interval is the htmx panel polling interval. nil means unset
	// (defaults to 5s); an explicit non-positive value is rejected.
	Interval                 *Duration `yaml:"interval"`
	AgentHealthcheckInterval *Duration `yaml:"agent_healthcheck_interval"`
}

// EffectiveInterval returns the resolved refresh interval, defaulting to
// 5s when not set.
func (r RefreshConfig) EffectiveInterval() time.Duration {
	if r.Interval == nil {
		return defaultRefreshInterval
	}
	return r.Interval.Duration
}

// EffectiveAgentHealthcheckInterval returns the directory's independent polling interval.
func (r RefreshConfig) EffectiveAgentHealthcheckInterval() time.Duration {
	if r.AgentHealthcheckInterval == nil {
		return 30 * time.Second
	}
	return r.AgentHealthcheckInterval.Duration
}

// HTTPSConfig holds the resolved dashboard HTTPS input paths.
type HTTPSConfig struct {
	ServerCert string `yaml:"server_cert"`
	ServerKey  string `yaml:"server_key"`
	CACert     string `yaml:"ca_cert,omitempty"`
}

// ExportConfig applies to each complete offline download, including both periods.
type ExportConfig struct {
	MaxSize int64
	Timeout *Duration
}

// EffectiveMaxSize counts bytes in the finished HTML attachment.
func (e ExportConfig) EffectiveMaxSize() int64 {
	if e.MaxSize > 0 {
		return e.MaxSize
	}
	return 1_000_000_000
}

// EffectiveTimeout limits preparation independently of the agent request timeout.
func (e ExportConfig) EffectiveTimeout() time.Duration {
	if e.Timeout != nil {
		return e.Timeout.Duration
	}
	return 30 * time.Minute
}

// SystemConfig is the root of the frontend system configuration file.
type SystemConfig struct {
	Agent   AgentConfig            `yaml:"agent"`
	Agents  map[string]AgentConfig `yaml:"agents"`
	UI      UIConfig               `yaml:"ui"`
	HTTPS   *HTTPSConfig           `yaml:"https,omitempty"`
	Refresh RefreshConfig          `yaml:"refresh"`
	Export  ExportConfig           `yaml:"-"`
	Log     config.LogConfig       `yaml:"-"`
}

// InstanceName returns the dashboard name or the local hostname and configured listen port.
func (cfg *SystemConfig) InstanceName() string {
	if strings.TrimSpace(cfg.UI.Name) != "" {
		return cfg.UI.Name
	}
	host, _ := os.Hostname()
	port, _ := cfg.UI.listenPort()
	return net.JoinHostPort(host, port)
}

const (
	defaultAgentHost       = "localhost"
	defaultAgentPort       = 19260
	defaultAgentTimeout    = 5 * time.Second
	defaultUIListen        = ":19269"
	defaultRefreshInterval = 5 * time.Second
)

// filepath.Abs can turn a URL into /cwd/https:/host/... or its Windows
// equivalent. Require a multi-letter scheme to preserve drive letters.
var privatePath = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]+:[/\\]|:[^/\\]*@|\?`)

// DiagnosticPath hides URLs, userinfo and queries in file diagnostics.
// Always use the original path for file access and ownership checks.
func DiagnosticPath(path string) string {
	if privatePath.MatchString(path) {
		return "[redacted]"
	}
	return path
}

// LogOutputCause keeps a safe cause when the writer's error includes
// sensitive directory, generated file or protected input paths.
func (cfg *SystemConfig) LogOutputCause(err error) error {
	if !cfg.privateLogPath(err.Error()) {
		return err
	}
	for cause := errors.Unwrap(err); cause != nil; cause = errors.Unwrap(cause) {
		if !cfg.privateLogPath(cause.Error()) {
			return fmt.Errorf("log.dir: %w", cause)
		}
	}
	return errors.New("cannot access log.dir (path redacted)")
}

func (cfg *SystemConfig) privateLogPath(message string) bool {
	if h := cfg.HTTPS; h != nil {
		// The writer quotes both paths in a collision, including aliases.
		for _, path := range []string{h.ServerCert, h.ServerKey, h.CACert} {
			if path != "" && strings.Contains(message, strconv.Quote(path)) {
				return true
			}
		}
	}
	return privatePath.MatchString(message)
}

// The caller supplies the display path once. Keep the underlying OS cause.
func fileCause(err error) error {
	if e, ok := errors.AsType[*os.PathError](err); ok {
		return e.Err
	}
	return err
}

// LoadSystem reads and validates the frontend system configuration file,
// applying documented defaults for all optional fields.
func LoadSystem(configPath string) (*SystemConfig, error) {
	data, err := os.ReadFile(configPath)
	path := DiagnosticPath(configPath)
	if err != nil {
		return nil, fmt.Errorf("read system config %q: %w", path, fileCause(err))
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse system config %q: %w", path, config.DashboardYAMLDiagnostic(data, err))
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf("parse system config %q: %w", path, config.DashboardYAMLDiagnostic(data, err))
		}
		return nil, fmt.Errorf("system config %q: expected a single YAML document", path)
	}
	cfg, err := parseSystem(doc.Content[0], configPath)
	if err != nil {
		return nil, fmt.Errorf("parse system config %q: %w", path, err)
	}
	return cfg, nil
}

var logName = regexp.MustCompile(`^[\pL\pM\pN ._(),+-]+%?$`)

// SafeLogName reports whether a configured name can be shown in diagnostics.
// Graphs and queries keep their original names even when logging omits them.
func SafeLogName(name string) bool {
	return logName.MatchString(name)
}

// Graph is a single panel definition from the graphs configuration file.
// OS selects the agent's host instead of the PostgreSQL metric namespace.
// Ungrouped places the panel above categories for an explicit category: false.
// Metric lists stored series names in configuration order.
// MetricColors holds explicit color overrides by full series name.
// Table selects scalar snapshots with optional MetricLabels, or a single
// records snapshot when Records is set.
// A dynamic graph refers to a Family instead.
// FamilyLines displays a dynamic family as independent lines.
// StackedArea selects an area stack for named metrics.
// StackOrder prioritizes exact family keys, or group names when StackGroups is set.
// StackGroups holds the resolved category order and colors for a family area.
// SmoothingPx is the effective area smoothing width in CSS pixels, nil on other panels.
// SmoothingMissing is "break" or "zero" for family areas and empty otherwise.
// Rate displays the per-second increase of each named or dynamic counter.
// Delta displays the increase over each observed interval.
// ResetFamily names an optional gauge reporting per-key reset times.
// StatusMetric names the text history paired with a PostgreSQL family.
// OmittedMetric names the gauge counting members excluded from each snapshot.
// Rank selects family members over the entire verified window.
// IdentityKeys separates structured family keys from their display labels.
// SumMembers totals compatible member changes before display reduction.
// AggregateOnly warns about unknown membership in stored counter totals.
// Derived selects a typed calculation or presentation for a numeric chart.
// Unit is the optional display label for the shared Y axis.
// A nil Transparency uses the chart type's default appearance.
// Thresholds define reference levels on the shared Y axis.
type Graph struct {
	OS               bool              `yaml:"-"`
	Name             string            `yaml:"name"`
	Category         string            `yaml:"category,omitempty"`
	Ungrouped        bool              `yaml:"-"`
	Metric           MetricList        `yaml:"metric"`
	MetricColors     map[string]string `yaml:"-"`
	Table            bool              `yaml:"-"`
	Records          bool              `yaml:"-"`
	MetricLabels     map[string]string `yaml:"-"`
	Description      string            `yaml:"description"`
	Family           string            `yaml:"family"`
	FamilyLines      bool              `yaml:"-"`
	StackedArea      bool              `yaml:"-"`
	StackOrder       []string          `yaml:"stack_order,omitempty"`
	StackGroups      *StackGroups      `yaml:"-"`
	SmoothingPx      *int              `yaml:"smoothing_px,omitempty"`
	SmoothingMissing string            `yaml:"smoothing_missing,omitempty"`
	ColumnChart      bool              `yaml:"column_chart"`
	Rate             bool              `yaml:"rate"`
	Delta            bool              `yaml:"delta"`
	ResetFamily      string            `yaml:"reset_family,omitempty"`
	StatusMetric     string            `yaml:"status_metric,omitempty"`
	OmittedMetric    string            `yaml:"omitted_metric,omitempty"`
	Rank             *FamilyRank       `yaml:"rank,omitempty"`
	IdentityKeys     bool              `yaml:"identity_keys,omitempty"`
	SumMembers       bool              `yaml:"sum_members,omitempty"`
	AggregateOnly    bool              `yaml:"aggregate_only,omitempty"`
	Derived          *Derived          `yaml:"-"`
	Unit             string            `yaml:"unit,omitempty"`
	Transparency     *int              `yaml:"transparency,omitempty"`
	Thresholds       []Threshold       `yaml:"thresholds,omitempty" json:"thresholds,omitempty"`
}

// SharedMetricPrefix returns the common parent and trailing dot for a group of named series.
func (g Graph) SharedMetricPrefix() string {
	if g.Family != "" || len(g.Metric) < 2 {
		return ""
	}
	var parent string
	for i, name := range g.Metric {
		prefix, suffix, ok := strings.CutLast(name, ".")
		if !ok || prefix == "" || suffix == "" || (i > 0 && prefix != parent) {
			return ""
		}
		parent = prefix
	}
	return parent + "."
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
	Categories []string `yaml:"categories,omitempty"`
	Graphs     []Graph  `yaml:"graphs"`
}

// Nodes distinguish omissions from explicit null and prevent YAML coercion.
type graphDefinition struct {
	Source           yaml.Node `yaml:"source"`
	Name             string    `yaml:"name"`
	Format           yaml.Node `yaml:"format"`
	Category         yaml.Node `yaml:"category"`
	Description      string    `yaml:"description"`
	Metric           yaml.Node `yaml:"metric"`
	ColorHex         yaml.Node `yaml:"color_hex"`
	Family           yaml.Node `yaml:"family"`
	ColumnChart      yaml.Node `yaml:"column_chart"`
	Rate             yaml.Node `yaml:"rate"`
	Delta            yaml.Node `yaml:"delta"`
	ResetFamily      yaml.Node `yaml:"reset_family"`
	StatusMetric     yaml.Node `yaml:"status_metric"`
	OmittedMetric    yaml.Node `yaml:"omitted_metric"`
	Rank             yaml.Node `yaml:"rank"`
	IdentityKeys     yaml.Node `yaml:"identity_keys"`
	SumMembers       yaml.Node `yaml:"sum_members"`
	AggregateOnly    yaml.Node `yaml:"aggregate_only"`
	Ratio            yaml.Node `yaml:"ratio"`
	Change           yaml.Node `yaml:"change"`
	Convert          yaml.Node `yaml:"convert"`
	Precision        yaml.Node `yaml:"precision"`
	Unit             yaml.Node `yaml:"unit"`
	Transparency     yaml.Node `yaml:"transparency"`
	Thresholds       yaml.Node `yaml:"thresholds"`
	Chart            yaml.Node `yaml:"chart"`
	StackOrder       yaml.Node `yaml:"stack_order"`
	StackGroups      yaml.Node `yaml:"stack_groups"`
	SmoothingPx      yaml.Node `yaml:"smoothing_px"`
	SmoothingMissing yaml.Node `yaml:"smoothing_missing"`
}

// LoadGraphs reads and validates graph and category declarations.
// A file may declare categories with an empty graph list.
func LoadGraphs(path string) (*GraphsConfig, error) {
	data, err := os.ReadFile(path)
	path = DiagnosticPath(path)
	if err != nil {
		return nil, fmt.Errorf("read graphs config %q: %w", path, fileCause(err))
	}
	var definitions struct {
		Categories yaml.Node         `yaml:"categories"`
		Graphs     []graphDefinition `yaml:"graphs"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&definitions); err != nil {
		return nil, fmt.Errorf("parse graphs config %q: %w", path, config.WithYAMLLocation(err, graphYAMLDiagnostic(data, err)))
	}
	var cfg GraphsConfig
	if definitions.Categories.Kind != 0 {
		cfg.Categories, err = graphCategories(&definitions.Categories)
		if err != nil {
			return nil, fmt.Errorf("graphs config %q: %w", path, err)
		}
	}
	if definitions.Graphs != nil {
		cfg.Graphs = make([]Graph, len(definitions.Graphs))
	}
	byName := make(map[string]*Graph, len(definitions.Graphs))
	for i, definition := range definitions.Graphs {
		if definition.Name == "" {
			return nil, fmt.Errorf("graphs config %q: graph #%d is missing a name", path, i+1)
		}
		if byName[definition.Name] != nil {
			if !SafeLogName(definition.Name) {
				return nil, fmt.Errorf("graphs config %q: graph #%d has a duplicate name", path, i+1)
			}
			return nil, fmt.Errorf("graphs config %q: duplicate graph name %q", path, definition.Name)
		}
		graph, err := definition.graph()
		if err == nil {
			err = definition.loadDerived(&graph)
		}
		if err == nil && definition.StatusMetric.Kind != 0 {
			err = graph.bindFamilyReference(&definition.StatusMetric, "status_metric", &graph.StatusMetric)
		}
		if err == nil && definition.OmittedMetric.Kind != 0 {
			err = graph.bindFamilyReference(&definition.OmittedMetric, "omitted_metric", &graph.OmittedMetric)
		}
		if err == nil && graph.OS {
			err = graph.validateOS()
		}
		if err != nil {
			return nil, graphConfigError(path, definition.Name, i, err)
		}
		cfg.Graphs[i] = graph
		byName[definition.Name] = &cfg.Graphs[i]
	}
	// Inheritance can refer to any named chart in this file, including later ones.
	for i := range definitions.Graphs {
		node := &definitions.Graphs[i].StackGroups
		if node.Kind == 0 {
			continue
		}
		groups, err := resolveStackGroups(node, byName)
		if err != nil {
			return nil, graphConfigError(path, cfg.Graphs[i].Name, i, err)
		}
		cfg.Graphs[i].StackGroups = groups
	}
	return &cfg, nil
}

func (g *Graph) bindFamilyReference(node *yaml.Node, field string, target *string) error {
	if g.OS || g.Table || g.Family == "" {
		return fmt.Errorf("%s requires a PostgreSQL family chart", field)
	}
	name, ok := graphString(node)
	if !ok || strings.TrimSpace(name) == "" {
		return fmt.Errorf("%s must be a nonempty string", field)
	}
	if name == g.Family || name == g.ResetFamily || name == g.StatusMetric || g.Derived != nil && name == g.Derived.Denominator {
		return fmt.Errorf("%s must differ from the chart's other family inputs", field)
	}
	for _, threshold := range g.Thresholds {
		if name == threshold.Metric {
			return fmt.Errorf("%s must differ from threshold metrics", field)
		}
	}
	*target = name
	return nil
}

func graphConfigError(path, name string, index int, err error) error {
	field := "options"
	if _, ok := err.(unitError); ok {
		field = "unit"
	}
	err = &config.InputError{Index: index + 1, Field: field, Err: err}
	if !SafeLogName(name) {
		return fmt.Errorf("graphs config %q: graph #%d %w", path, index+1, err)
	}
	return fmt.Errorf("graphs config %q: graph %q %w", path, name, err)
}

// Duplicate and unknown graph keys fail strict decoding before
// graph validation can provide the panel index. Never echo their values.
func graphYAMLDiagnostic(data []byte, err error) error {
	var raw struct {
		Graphs []yaml.Node `yaml:"graphs"`
	}
	if yaml.Unmarshal(data, &raw) == nil {
		// Derive the allowed keys from the strict decoder's own schema.
		schema := reflect.TypeFor[graphDefinition]()
		keys := make([]string, schema.NumField())
		for i := range keys {
			keys[i], _, _ = strings.Cut(schema.Field(i).Tag.Get("yaml"), ",")
		}
		for i := range raw.Graphs {
			if _, fieldErr := systemFields(&raw.Graphs[i], fmt.Sprintf("graph #%d", i+1), keys...); fieldErr != nil {
				return fieldErr
			}
		}
	}
	return config.DashboardYAMLDiagnostic(data, err)
}

func (d graphDefinition) graph() (Graph, error) {
	graph := Graph{Name: d.Name, Description: d.Description}
	if d.Source.Kind != 0 {
		if source, ok := graphString(&d.Source); !ok || source != "os" {
			return Graph{}, fmt.Errorf("source must be os or omitted")
		}
		graph.OS = true
	}
	if d.Format.Kind != 0 {
		format, ok := graphString(&d.Format)
		if !ok || (format != "chart" && format != "table" && format != "records") {
			return Graph{}, fmt.Errorf("format must be chart, table or records")
		}
		graph.Records = format == "records"
		graph.Table = format == "table" || graph.Records
		if graph.Records && graph.OS {
			return Graph{}, fmt.Errorf("format records cannot use source")
		}
	}
	if graph.Table {
		for _, field := range []struct {
			name string
			node *yaml.Node
		}{
			{"status_metric", &d.StatusMetric}, {"omitted_metric", &d.OmittedMetric},
			{"family", &d.Family}, {"chart", &d.Chart}, {"column_chart", &d.ColumnChart},
			{"rate", &d.Rate}, {"delta", &d.Delta}, {"reset_family", &d.ResetFamily}, {"unit", &d.Unit},
			{"identity_keys", &d.IdentityKeys}, {"sum_members", &d.SumMembers}, {"aggregate_only", &d.AggregateOnly},
			{"transparency", &d.Transparency}, {"thresholds", &d.Thresholds},
			{"color_hex", &d.ColorHex}, {"stack_order", &d.StackOrder}, {"smoothing_px", &d.SmoothingPx},
			{"stack_groups", &d.StackGroups}, {"smoothing_missing", &d.SmoothingMissing},
		} {
			if field.node.Kind != 0 {
				format, _ := graphString(&d.Format)
				return Graph{}, fmt.Errorf("format %s cannot use %s", format, field.name)
			}
		}
	}
	if d.Category.Kind != 0 {
		if category, ok := graphString(&d.Category); ok {
			graph.Category = strings.TrimSpace(category)
		} else {
			var grouped bool
			if graphBool(&d.Category, "category", &grouped) != nil || grouped {
				return Graph{}, fmt.Errorf("category must be a string or false")
			}
			graph.Ungrouped = true
		}
	}
	thresholds, err := graphThresholds(&d.Thresholds, graph.OS)
	if err != nil {
		return Graph{}, err
	}
	graph.Thresholds = thresholds
	if err := graphBool(&d.ColumnChart, "column_chart", &graph.ColumnChart); err != nil {
		return Graph{}, err
	}
	if err := graphBool(&d.Rate, "rate", &graph.Rate); err != nil {
		return Graph{}, err
	}
	if err := graphBool(&d.Delta, "delta", &graph.Delta); err != nil {
		return Graph{}, err
	}
	if graph.Delta && graph.Rate {
		return Graph{}, fmt.Errorf("cannot enable both delta and rate")
	}
	if graph.Delta && graph.OS {
		return Graph{}, fmt.Errorf("delta conversion is not supported for OS metrics")
	}
	if d.Unit.Kind != 0 {
		unit, ok := graphString(&d.Unit)
		if !ok {
			return Graph{}, fmt.Errorf("unit must be a string")
		}
		graph.Unit = strings.TrimSpace(unit)
	}
	if d.Transparency.Kind != 0 {
		transparency := &d.Transparency
		if transparency.Kind == yaml.AliasNode {
			transparency = transparency.Alias
		}
		var percent int
		if transparency.Kind != yaml.ScalarNode || transparency.Tag != "!!int" ||
			transparency.Decode(&percent) != nil || percent < 0 || percent > 100 {
			return Graph{}, fmt.Errorf("transparency must be an integer from 0 to 100")
		}
		graph.Transparency = &percent
	}
	metric := &d.Metric
	if metric.Kind == yaml.AliasNode {
		metric = metric.Alias
	}
	if d.ColorHex.Kind != 0 {
		name, scalar := graphString(metric)
		if d.Family.Kind != 0 || !scalar {
			return Graph{}, fmt.Errorf("color_hex requires a scalar metric")
		}
		color, err := graphColor(&d.ColorHex)
		if err != nil {
			return Graph{}, err
		}
		graph.MetricColors = map[string]string{name: color}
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
		graph.FamilyLines = graph.OS && d.Chart.Kind == 0
		if d.Chart.Kind != 0 {
			mode, ok := graphString(&d.Chart)
			if !ok || (mode != "line" && mode != previewStackedArea && mode != previewStackedBar) {
				return Graph{}, fmt.Errorf("chart must be line, stacked_area, or stacked_bar for a family")
			}
			if mode == "line" {
				if d.ColumnChart.Kind != 0 {
					return Graph{}, fmt.Errorf("chart: line cannot be combined with column_chart")
				}
				graph.FamilyLines = true
			} else if d.ColumnChart.Kind == 0 {
				graph.ColumnChart = mode == previewStackedBar
			}
		}
	} else if d.Chart.Kind != 0 {
		mode, ok := graphString(&d.Chart)
		if !ok || mode != previewStackedArea {
			return Graph{}, fmt.Errorf("chart must be stacked_area for a metric graph")
		}
		if d.ColumnChart.Kind != 0 {
			return Graph{}, fmt.Errorf("chart: stacked_area cannot be combined with column_chart for a metric graph")
		}
		graph.StackedArea = true
	}
	if err := graphBool(&d.IdentityKeys, "identity_keys", &graph.IdentityKeys); err != nil {
		return Graph{}, err
	}
	if err := graphBool(&d.SumMembers, "sum_members", &graph.SumMembers); err != nil {
		return Graph{}, err
	}
	if d.Rank.Kind != 0 {
		if graph.OS || graph.Table || graph.Family == "" || graph.SumMembers {
			return Graph{}, fmt.Errorf("rank requires a PostgreSQL family chart without sum_members")
		}
		graph.Rank, err = parseFamilyRank(&d.Rank)
		if err != nil {
			return Graph{}, err
		}
	}
	if err := graphBool(&d.AggregateOnly, "aggregate_only", &graph.AggregateOnly); err != nil {
		return Graph{}, err
	}
	if graph.IdentityKeys && (graph.OS || graph.Family == "") {
		return Graph{}, fmt.Errorf("identity_keys requires a PostgreSQL family chart")
	}
	if graph.SumMembers && (graph.OS || graph.Family == "" || !(graph.Rate || graph.Delta || d.Ratio.Kind != 0)) {
		return Graph{}, fmt.Errorf("sum_members requires a PostgreSQL family chart with rate: true, delta: true or ratio")
	}
	if graph.AggregateOnly && (graph.OS || graph.Family != "" || !(graph.Rate || graph.Delta)) {
		return Graph{}, fmt.Errorf("aggregate_only requires a named PostgreSQL metric chart with rate: true or delta: true")
	}
	if d.ResetFamily.Kind != 0 {
		if graph.OS || graph.Family == "" || !(graph.Rate || graph.Delta || d.Ratio.Kind != 0) {
			return Graph{}, fmt.Errorf("reset_family requires a PostgreSQL family chart with rate: true, delta: true or ratio")
		}
		reset, ok := graphString(&d.ResetFamily)
		if !ok || strings.TrimSpace(reset) == "" || reset == graph.Family {
			return Graph{}, fmt.Errorf("reset_family must be a nonempty string naming a different family")
		}
		graph.ResetFamily = reset
	}
	familyArea := graph.Family != "" && !graph.FamilyLines && !graph.ColumnChart
	if d.StackGroups.Kind != 0 && !familyArea {
		return Graph{}, fmt.Errorf("stack_groups requires a stacked area family graph")
	}
	if familyArea {
		graph.SmoothingMissing = "break"
	}
	if d.SmoothingMissing.Kind != 0 {
		if !familyArea {
			return Graph{}, fmt.Errorf("smoothing_missing requires a stacked area family graph")
		}
		policy, ok := graphString(&d.SmoothingMissing)
		if !ok || (policy != "break" && policy != "zero") {
			return Graph{}, fmt.Errorf("smoothing_missing must be break or zero")
		}
		graph.SmoothingMissing = policy
	}
	if d.StackOrder.Kind != 0 {
		if !familyArea {
			return Graph{}, fmt.Errorf("stack_order requires a stacked area family graph")
		}
		graph.StackOrder, err = graphStackOrder(&d.StackOrder)
		if err != nil {
			return Graph{}, err
		}
	}
	if graph.StackedArea || familyArea {
		px := 11
		if width := &d.SmoothingPx; width.Kind != 0 {
			if width.Kind == yaml.AliasNode {
				width = width.Alias
			}
			if width.Kind != yaml.ScalarNode || width.Tag != "!!int" || width.Decode(&px) != nil || px < 0 {
				return Graph{}, fmt.Errorf("smoothing_px must be a nonnegative integer")
			}
		}
		graph.SmoothingPx = &px
	} else if d.SmoothingPx.Kind != 0 {
		return Graph{}, fmt.Errorf("smoothing_px requires a stacked area graph")
	}
	if graph.Family != "" {
		return graph, nil
	}
	if metric.Kind == yaml.SequenceNode {
		if graph.Records {
			return Graph{}, fmt.Errorf("format records requires a single metric name")
		}
		if err := graph.loadMetricList(metric); err != nil {
			return Graph{}, err
		}
	} else if metric.Kind != 0 {
		if err := metric.Decode(&graph.Metric); err != nil {
			return Graph{}, err
		}
	}
	if len(graph.Metric) == 0 {
		return Graph{}, fmt.Errorf("is missing a metric")
	}
	seriesSeen := make(map[string]bool, len(graph.Metric))
	for i, series := range graph.Metric {
		if series == "" || (graph.Table && strings.TrimSpace(series) == "") {
			return Graph{}, fmt.Errorf("has an empty metric name")
		}
		if seriesSeen[series] {
			if !SafeLogName(series) {
				return Graph{}, fmt.Errorf("has a duplicate name at metric entry %d", i+1)
			}
			return Graph{}, fmt.Errorf("has duplicate metric name %q", series)
		}
		seriesSeen[series] = true
	}
	return graph, nil
}

func graphCategories(list *yaml.Node) ([]string, error) {
	line := list.Line
	if list.Kind == yaml.AliasNode {
		list = list.Alias
	}
	if list.Kind != yaml.SequenceNode || list.Tag != "!!seq" {
		return nil, &config.InputError{Field: "categories", Line: line, Err: fmt.Errorf("categories must be a sequence")}
	}
	names := make([]string, 0, len(list.Content))
	seen := make(map[string]bool, len(list.Content))
	for i, entry := range list.Content {
		name, ok := graphString(entry)
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return nil, &config.InputError{Field: "categories", Line: entry.Line,
				Err: fmt.Errorf("categories entry %d must be a nonblank string", i+1)}
		}
		if seen[name] {
			return nil, &config.InputError{Field: "categories", Line: entry.Line,
				Err: fmt.Errorf("categories entry %d duplicates an earlier name", i+1)}
		}
		seen[name] = true
		names = append(names, name)
	}
	return names, nil
}

func graphStackOrder(list *yaml.Node) ([]string, error) {
	if list.Kind == yaml.AliasNode {
		list = list.Alias
	}
	if list.Kind != yaml.SequenceNode || list.Tag != "!!seq" {
		return nil, fmt.Errorf("stack_order must be a sequence")
	}
	order := make([]string, 0, len(list.Content))
	seen := make(map[string]bool, len(list.Content))
	for i, entry := range list.Content {
		key, ok := graphString(entry)
		if !ok || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("stack_order entry %d must be a nonblank string", i+1)
		}
		if seen[key] {
			return nil, fmt.Errorf("stack_order entry %d duplicates an earlier key", i+1)
		}
		seen[key] = true
		order = append(order, key)
	}
	return order, nil
}

func graphBool(node *yaml.Node, field string, value *bool) error {
	if node.Kind == 0 {
		return nil
	}
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	if node.Kind != yaml.ScalarNode || node.Tag != "!!bool" || node.Decode(value) != nil {
		return fmt.Errorf("%s must be a boolean", field)
	}
	return nil
}

func (g *Graph) loadMetricList(list *yaml.Node) error {
	g.Metric = make(MetricList, 0, len(list.Content))
	overrides := &g.MetricColors
	if g.Table {
		overrides = &g.MetricLabels
	}
	for i, entry := range list.Content {
		switch {
		case entry.Kind == yaml.ScalarNode && entry.Tag == "!!str":
			g.Metric = append(g.Metric, entry.Value)
		case entry.Kind == yaml.MappingNode:
			name, override, err := graphMetricObject(entry, g.Table)
			if err != nil {
				return fmt.Errorf("metric entry %d: %w", i+1, err)
			}
			g.Metric = append(g.Metric, name)
			if override != "" {
				if *overrides == nil {
					*overrides = make(map[string]string)
				}
				(*overrides)[name] = override
			}
		default:
			return fmt.Errorf("metric entry %d must be a string or an object", i+1)
		}
	}
	return nil
}

func graphMetricObject(entry *yaml.Node, table bool) (name, override string, err error) {
	seen := make(map[string]bool, 2)
	for i := 0; i < len(entry.Content); i += 2 {
		key := entry.Content[i]
		field, ok := graphString(key)
		if !ok || !identifier.MatchString(field) {
			return "", "", fmt.Errorf("invalid field name at line %d", key.Line)
		}
		if seen[field] {
			return "", "", fmt.Errorf("duplicate field %q", field)
		}
		seen[field] = true
		value := entry.Content[i+1]
		switch field {
		case "name":
			name, ok = graphString(value)
			if !ok || strings.TrimSpace(name) == "" {
				return "", "", fmt.Errorf("name must be a nonblank string")
			}
		case "color_hex":
			if table {
				return "", "", fmt.Errorf("format table cannot use color_hex")
			}
			override, err = graphColor(value)
			if err != nil {
				return "", "", err
			}
		case "display_name":
			if !table {
				return "", "", fmt.Errorf("display_name requires format table")
			}
			label, ok := graphString(value)
			override = strings.TrimSpace(label)
			if !ok || override == "" {
				return "", "", fmt.Errorf("display_name must be a nonblank string")
			}
		default:
			return "", "", unknownGraphField(key)
		}
	}
	if !seen["name"] {
		return "", "", fmt.Errorf("missing name")
	}
	return name, override, nil
}

func unknownGraphField(key *yaml.Node) error {
	// An alias may reference a private scalar elsewhere in the file.
	if key.Kind == yaml.AliasNode {
		return fmt.Errorf("unknown field at line %d", key.Line)
	}
	return fmt.Errorf("unknown field %q", key.Value)
}

func graphColor(node *yaml.Node) (string, error) {
	color, ok := graphString(node)
	if ok && len(color) == 7 && color[0] == '#' {
		if _, err := hex.DecodeString(color[1:]); err == nil {
			return color, nil
		}
	}
	return "", fmt.Errorf("color_hex must be a string with # followed by six hexadecimal digits")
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
	if value.Kind == yaml.ScalarNode && (value.Tag == "!!str" || value.Tag == "!!int") {
		text := value.Value
		if _, err := strconv.ParseInt(text, 10, 64); err == nil {
			// Use ParseDuration for integer seconds too, so overflow is rejected.
			text += "s"
		} else if value.Tag == "!!int" {
			return fmt.Errorf("invalid duration at line %d", value.Line)
		}
		dur, err := time.ParseDuration(text)
		if err != nil {
			return fmt.Errorf("invalid duration at line %d (use e.g. \"30s\" or seconds as integer)", value.Line)
		}
		d.Duration = dur
		return nil
	}
	return fmt.Errorf("invalid duration value")
}
