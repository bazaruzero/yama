// Package config loads and validates the agent and metrics YAML files.
package config

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"gopkg.in/yaml.v3"
)

// PostgresConfig holds the connection fields for the monitored database.
type PostgresConfig struct {
	Host            string         `yaml:"host"`
	Port            int            `yaml:"port"`
	Database        string         `yaml:"database"`
	User            string         `yaml:"user"`
	Password        string         `yaml:"password"`
	InlinePassword  bool           `yaml:"-"` // Nonempty password supplied in the settings file.
	SSLMode         string         `yaml:"sslmode"`
	ApplicationName string         `yaml:"-"` // Resolved PostgreSQL startup name.
	SessionParams   []SessionParam `yaml:"-"` // Remaining settings in file order.
	ConfigFile      string         `yaml:"-"` // Path for connection diagnostics.
	// MaxDBConnections caps the number of concurrent PostgreSQL connections.
	// nil means unset (defaults to 1); an explicit value below 1 is rejected.
	MaxDBConnections *int            `yaml:"max_db_connections"`
	ConnectTimeout   Duration        `yaml:"-"`
	Reconnect        ReconnectConfig `yaml:"-"`
}

// ReconnectConfig controls the delay between PostgreSQL connection attempts.
type ReconnectConfig struct {
	InitialDelay Duration
	MaxDelay     Duration
	Jitter       bool
}

func (p *PostgresConfig) loadTiming(timeout, reconnect *yaml.Node) error {
	p.ConnectTimeout = Duration{5 * time.Second}
	p.Reconnect = ReconnectConfig{
		InitialDelay: Duration{2 * time.Second},
		MaxDelay:     Duration{30 * time.Second},
		Jitter:       true,
	}
	if !timeout.IsZero() {
		if err := logDuration(&p.ConnectTimeout.Duration, false)(timeout, "postgres.connect_timeout"); err != nil {
			return err
		}
	}
	fields := logFields{
		"initial_delay": logDuration(&p.Reconnect.InitialDelay.Duration, false),
		"max_delay":     logDuration(&p.Reconnect.MaxDelay.Duration, false),
		"jitter":        logBool(&p.Reconnect.Jitter),
	}
	if err := fields.read(reconnect, "postgres.reconnect"); err != nil {
		return err
	}
	if p.Reconnect.MaxDelay.Duration < p.Reconnect.InitialDelay.Duration {
		return fmt.Errorf("postgres.reconnect.max_delay must be at least postgres.reconnect.initial_delay")
	}
	return nil
}

// EffectiveMaxDBConnections returns the resolved connection ceiling,
// defaulting to 1 when max_db_connections is not set.
func (p PostgresConfig) EffectiveMaxDBConnections() int {
	if p.MaxDBConnections == nil {
		return 1
	}
	return *p.MaxDBConnections
}

// CollectorConfig holds scheduling and query execution settings.
type CollectorConfig struct {
	Interval     Duration `yaml:"interval"`
	QueryTimeout Duration `yaml:"query_timeout"`
}

// StorageConfig holds local storage settings.
type StorageConfig struct {
	DataDir           string `yaml:"data_dir"`
	CompressionMethod string `yaml:"compression_method"`
}

// DefaultCompressionMethod is used when storage.compression_method is omitted.
const DefaultCompressionMethod = "snappy"

// APIConfig holds HTTP API settings.
type APIConfig struct {
	Listen string `yaml:"listen"`
}

// AgentConfig is the root of the agent configuration file.
type AgentConfig struct {
	Housekeeping   HousekeepingConfig   `yaml:"-"`
	SelfMonitoring SelfMonitoringConfig `yaml:"-"`
	OSMetrics      OSMetricsConfig      `yaml:"-"`
	Postgres       PostgresConfig       `yaml:"-"`
	Collector      CollectorConfig      `yaml:"collector"`
	Storage        StorageConfig        `yaml:"-"`
	API            APIConfig            `yaml:"api"`
	Agent          AgentIdentity        `yaml:"-"`
	Log            LogConfig            `yaml:"-"`
	// SQLDir is the configured SQL directory path, empty when omitted.
	SQLDir       string `yaml:"-"`
	storageDir   string
	configDigest [sha256.Size]byte
}

const (
	defaultPort            = 5432
	defaultDatabase        = "postgres"
	defaultSSLMode         = "prefer"
	defaultApplicationName = "yama monitoring"
	defaultInterval        = 10 * time.Second
	defaultQueryTimeout    = 3 * time.Second
	defaultDataDir         = "./data"
	defaultListen          = ":19260"
)

// LoadAgent reads and validates the agent configuration file, applying
// documented defaults for all optional fields. Without an inline password it
// reads PG_PASSWORD as a fallback. A blank application name falls back to PGAPPNAME
// before the default is applied.
func LoadAgent(path string) (*AgentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read agent config %q: %w", path, err)
	}
	cfg, err := loadAgentData(path, data)
	// An alias can make a reported field name or path the password itself.
	// Redact errors without rejecting valid legacy configurations.
	if err != nil && hasPasswordAlias(data) {
		return nil, fmt.Errorf("agent config %q: invalid settings with aliased postgres.password", path)
	}
	return cfg, err
}

func loadAgentData(path string, data []byte) (*AgentConfig, error) {
	var file struct {
		AgentConfig `yaml:",inline"`
		SQLDir      yaml.Node `yaml:"sql_dir"`
		Identity    yaml.Node `yaml:"agent"`
		Logging     yaml.Node `yaml:"log"`
		Self        yaml.Node `yaml:"self_monitoring"`
		OS          yaml.Node `yaml:"os_metrics"`
		Policy      yaml.Node `yaml:"housekeeping"`
		StorageNode yaml.Node `yaml:"storage"`
		// Keep nodes to distinguish null from omission and retain session parameter order.
		Postgres struct {
			PostgresConfig `yaml:",inline"`
			ConnectTimeout yaml.Node `yaml:"connect_timeout"`
			Reconnect      yaml.Node `yaml:"reconnect"`
			SessionParams  yaml.Node `yaml:"session_params"`
			LegacyName     yaml.Node `yaml:"application_name"`
		} `yaml:"postgres"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("parse agent config %q: %w", path, yamlDiagnostic(data, err))
	}
	cfg := file.AgentConfig
	cfg.Postgres = file.Postgres.PostgresConfig
	cfg.Postgres.ConfigFile = path
	if cfg.Postgres.Port == 0 {
		cfg.Postgres.Port = defaultPort
	}
	if err := cfg.loadLogging(&file.Identity, &file.Logging, os.Getenv("YAMA_LOG_LEVEL")); err != nil {
		return nil, fmt.Errorf("agent config %q: %w", path, err)
	}
	if err := cfg.SelfMonitoring.load(&file.Self); err != nil {
		return nil, fmt.Errorf("agent config %q: %w", path, err)
	}
	if err := cfg.Housekeeping.load(&file.Policy); err != nil {
		return nil, fmt.Errorf("agent config %q: %w", path, err)
	}
	if !file.SQLDir.IsZero() {
		dir, ok := yamlString(&file.SQLDir)
		if !ok || strings.TrimSpace(dir) == "" {
			return nil, fmt.Errorf("agent config %q: sql_dir must be a nonblank string", path)
		}
		cfg.SQLDir = dir
	}
	if cfg.Postgres.Host == "" {
		return nil, fmt.Errorf("agent config %q: postgres.host is required", path)
	}
	if cfg.Postgres.User == "" {
		return nil, fmt.Errorf("agent config %q: postgres.user is required", path)
	}
	if err := cfg.Postgres.loadTiming(&file.Postgres.ConnectTimeout, &file.Postgres.Reconnect); err != nil {
		return nil, fmt.Errorf("agent config %q: %w", path, err)
	}
	if !file.Postgres.LegacyName.IsZero() {
		return nil, fmt.Errorf("agent config %q: move postgres.application_name to postgres.session_params.application_name", path)
	}
	if err := cfg.Postgres.loadSessionParams(&file.Postgres.SessionParams); err != nil {
		return nil, fmt.Errorf("agent config %q: %w", path, err)
	}
	if cfg.Postgres.Database == "" {
		cfg.Postgres.Database = defaultDatabase
	}
	if cfg.Postgres.SSLMode == "" {
		cfg.Postgres.SSLMode = defaultSSLMode
	}
	if cfg.Postgres.Password != "" {
		cfg.Postgres.InlinePassword = true
		if runtime.GOOS == "linux" {
			// Reject shared passwords before resolving paths or logging the
			// instance name. Either could otherwise disclose the secret.
			if dec.Decode(new(yaml.Node)) != io.EOF {
				return nil, fmt.Errorf("agent config %q: postgres.password import requires a single YAML document", path)
			}
			if _, err := readPasswordDocument(data); err != nil {
				return nil, fmt.Errorf("agent config %q: postgres.password: %w", path, err)
			}
			cfg.configDigest = sha256.Sum256(data)
		}
	} else {
		cfg.Postgres.Password = os.Getenv("PG_PASSWORD")
	}
	if cfg.Postgres.MaxDBConnections != nil && *cfg.Postgres.MaxDBConnections < 1 {
		return nil, fmt.Errorf("agent config %q: postgres.max_db_connections must be at least 1, got %d", path, *cfg.Postgres.MaxDBConnections)
	}
	if err := cfg.loadStorage(&file.StorageNode, path); err != nil {
		return nil, fmt.Errorf("agent config %q: %w", path, err)
	}
	if strings.TrimSpace(cfg.Postgres.ApplicationName) == "" {
		if name := os.Getenv("PGAPPNAME"); strings.TrimSpace(name) != "" {
			cfg.Postgres.ApplicationName = name
		} else {
			cfg.Postgres.ApplicationName = defaultApplicationName
		}
	}
	if cfg.Collector.Interval.Duration == 0 {
		cfg.Collector.Interval = Duration{defaultInterval}
	}
	if cfg.Collector.QueryTimeout.Duration == 0 {
		cfg.Collector.QueryTimeout = Duration{defaultQueryTimeout}
	}
	if cfg.Collector.QueryTimeout.Duration > cfg.Collector.Interval.Duration {
		return nil, fmt.Errorf("agent config %q: collector.query_timeout %s exceeds collector.interval %s", path, cfg.Collector.QueryTimeout.Duration, cfg.Collector.Interval.Duration)
	}
	if err := cfg.OSMetrics.load(&file.OS, cfg.Collector.Interval.Duration); err != nil {
		return nil, fmt.Errorf("agent config %q: %w", path, err)
	}
	if cfg.API.Listen == "" {
		cfg.API.Listen = defaultListen
	}
	return &cfg, nil
}

// MetricType identifies a standalone metric, a group job or one of its outputs.
type MetricType string

const (
	MetricTypeCounter MetricType = "counter"
	MetricTypeGauge   MetricType = "gauge"
	MetricTypeText    MetricType = "text"
	MetricTypeMulti   MetricType = "multi"
	MetricTypeDynamic MetricType = "dynamic"
	MetricTypeGroup   MetricType = "group"
	MetricTypeRecords MetricType = "records" // Group outputs only.
)

// MetricRole restricts a SQL job to one PostgreSQL server role.
type MetricRole string

const (
	RoleAny     MetricRole = ""
	RoleMaster  MetricRole = "master"
	RoleReplica MetricRole = "replica"
)

// Metric is a single metric definition from the metrics configuration file.
type Metric struct {
	Name         string                `yaml:"name"`
	Query        string                `yaml:"query"`
	Type         MetricType            `yaml:"type"`
	Role         MetricRole            `yaml:"role,omitempty"`
	Database     string                `yaml:"database,omitempty"` // Empty selects the configured database.
	Extensions   []string              `yaml:"extensions,omitempty"`
	Columns      map[string]MetricType `yaml:"columns"`
	ValueType    dynamic.ValueType     `yaml:"value_type"`
	KeyColumn    string                `yaml:"key_column"`
	ValueColumn  string                `yaml:"value_column"`
	Outputs      []MetricOutput        `yaml:"outputs"`
	Enabled      *bool                 `yaml:"enabled"`
	ChangesOnly  bool                  `yaml:"changes_only"`
	Interval     Duration              `yaml:"interval"`
	QueryTimeout Duration              `yaml:"query_timeout"`
	queryFile    string
	variants     []versionQuery
}

// QueryFile returns the configured SQL filename, or "" for an inline query.
func (m Metric) QueryFile() string { return m.queryFile }

// IsEnabled reports whether the metric should be collected (default true).
func (m Metric) IsEnabled() bool {
	return m.Enabled == nil || *m.Enabled
}

// EffectiveInterval returns the metric's own interval when set,
// otherwise the global interval.
func (m Metric) EffectiveInterval(global time.Duration) time.Duration {
	if m.Interval.Duration > 0 {
		return m.Interval.Duration
	}
	return global
}

// EffectiveQueryTimeout returns the metric's own query timeout when set,
// otherwise the global query timeout.
func (m Metric) EffectiveQueryTimeout(global time.Duration) time.Duration {
	if m.QueryTimeout.Duration > 0 {
		return m.QueryTimeout.Duration
	}
	return global
}

// MetricsConfig is the root of the metrics configuration file.
type MetricsConfig struct {
	Metrics []Metric `yaml:"metrics"`
}

// Keep query, change filtering and type-specific YAML fields as nodes so
// null is distinguishable from omission and errors identify the metric and field.
type metricDefinition struct {
	Name         string     `yaml:"name"`
	Query        yaml.Node  `yaml:"query"`
	PGVersion    yaml.Node  `yaml:"pg_version"`
	Type         MetricType `yaml:"type"`
	Role         yaml.Node  `yaml:"role"`
	Database     yaml.Node  `yaml:"database"`
	Extensions   yaml.Node  `yaml:"extensions"`
	Enabled      *bool      `yaml:"enabled"`
	ChangesOnly  yaml.Node  `yaml:"changes_only"`
	Interval     Duration   `yaml:"interval"`
	QueryTimeout Duration   `yaml:"query_timeout"`
	Columns      yaml.Node  `yaml:"columns"`
	ValueType    yaml.Node  `yaml:"value_type"`
	KeyColumn    yaml.Node  `yaml:"key_column"`
	ValueColumn  yaml.Node  `yaml:"value_column"`
	Outputs      yaml.Node  `yaml:"outputs"`
	Fields       yaml.Node  `yaml:"fields"`
	RecordKey    yaml.Node  `yaml:"record_key"`
}

func (raw *metricDefinition) hasSelector() bool {
	return !raw.Role.IsZero() || !raw.PGVersion.IsZero() || !raw.Database.IsZero() || !raw.Extensions.IsZero()
}

// effectiveWithSource resolves a metric duration against its global fallback,
// reporting which side won ("metric <own>" or "global <fallback>").
func effectiveWithSource(own, global time.Duration, ownLabel, globalLabel string) (time.Duration, string) {
	if own > 0 {
		return own, "metric " + ownLabel
	}
	return global, "global " + globalLabel
}

// ValidateQueryTimeouts enforces the strict invariant that no metric's
// effective query timeout exceeds its effective collection interval,
// combining per-metric overrides with the agent config's global values.
// It reports the first violating metric with both effective values and
// their sources.
func ValidateQueryTimeouts(agent *AgentConfig, mcfg *MetricsConfig) error {
	for i, m := range mcfg.Metrics {
		timeout, timeoutSrc := effectiveWithSource(m.QueryTimeout.Duration, agent.Collector.QueryTimeout.Duration, "query_timeout", "collector.query_timeout")
		interval, intervalSrc := effectiveWithSource(m.Interval.Duration, agent.Collector.Interval.Duration, "interval", "collector.interval")
		if timeout > interval {
			return &InputError{Field: "query_timeout", Index: i + 1, Err: fmt.Errorf(
				"metrics config: metric %q: effective query_timeout %s (%s) exceeds effective interval %s (%s)",
				m.Name, timeout, timeoutSrc, interval, intervalSrc)}
		}
	}
	return nil
}

// ValidDatabaseName checks a job's literal PostgreSQL database selector.
func ValidDatabaseName(value string) bool {
	return validPostgresName(value)
}

func validPostgresName(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) <= 63 && utf8.ValidString(value) && strings.IndexByte(value, 0) < 0
}

func readExtensions(node *yaml.Node) ([]string, error) {
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.SequenceNode || node.ShortTag() != "!!seq" || len(node.Content) == 0 || len(node.Content) > 32 {
		return nil, fmt.Errorf("extensions must be a sequence of 1 to 32 distinct names")
	}
	names := make([]string, 0, len(node.Content))
	for i, entry := range node.Content {
		name, ok := yamlString(entry)
		if !ok || !validPostgresName(name) {
			return nil, fmt.Errorf("extensions[%d] must be a nonblank UTF-8 string of at most 63 bytes without NUL", i)
		}
		if slices.Contains(names, name) {
			return nil, fmt.Errorf("extensions[%d] duplicates an earlier name", i)
		}
		names = append(names, name)
	}
	return names, nil
}

// LoadMetrics reads and validates the metrics configuration file.
func LoadMetrics(path string) (*MetricsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read metrics config %q: %w", path, err)
	}
	var file struct {
		Metrics []metricDefinition `yaml:"metrics"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("parse metrics config %q: %w", path, yamlDiagnostic(data, err))
	}
	var cfg MetricsConfig
	if file.Metrics != nil {
		cfg.Metrics = make([]Metric, 0, len(file.Metrics))
	}
	names, err := newMetricNames(file.Metrics)
	if err != nil {
		return nil, fmt.Errorf("metrics config %q: %w", path, err)
	}
	for i, raw := range file.Metrics {
		m := Metric{
			Name: raw.Name, Type: raw.Type, Enabled: raw.Enabled,
			Interval: raw.Interval, QueryTimeout: raw.QueryTimeout,
		}
		if m.Name == "" {
			return nil, fmt.Errorf("metrics config %q: metric #%d is missing a name", path, i+1)
		}
		if names.privateValue(m.Name, m.Type == MetricTypeGroup || m.Type == MetricTypeRecords || raw.hasSelector()) {
			return nil, fmt.Errorf("metrics config %q: metric #%d: name must not reuse an anchored SQL query, database or extension", path, i+1)
		}
		if !raw.Fields.IsZero() || !raw.RecordKey.IsZero() {
			return nil, fmt.Errorf("metrics config %q: metric %q: fields and record_key are only valid for records group outputs", path, names.display(m.Name))
		}
		// Only a top-level definition owns its own name.
		if names.owners[m.Name] == m.Name {
			return nil, fmt.Errorf("metrics config %q: duplicate metric name %q", path, names.display(m.Name))
		}
		if node := &raw.Database; !node.IsZero() {
			value, ok := yamlString(node)
			if !ok || !ValidDatabaseName(value) {
				return nil, fmt.Errorf("metrics config %q: metric %q: database must be a nonblank UTF-8 string of at most 63 bytes without NUL", path, names.display(m.Name))
			}
			m.Database = value
		}
		if !raw.Extensions.IsZero() {
			m.Extensions, err = readExtensions(&raw.Extensions)
			if err != nil {
				return nil, fmt.Errorf("metrics config %q: metric %q: %w", path, names.display(m.Name), err)
			}
		}
		if node := &raw.Role; !node.IsZero() {
			value, _ := yamlString(node)
			switch MetricRole(value) {
			case RoleMaster, RoleReplica:
				m.Role = MetricRole(value)
			case "any":
			default:
				return nil, fmt.Errorf("metrics config %q: metric %q: role must be master, replica or any", path, names.display(m.Name))
			}
		}
		if err := raw.applyQuerySource(&m); err != nil {
			return nil, fmt.Errorf("metrics config %q: metric %q: %w", path, names.display(m.Name), err)
		}
		for file := range m.EnabledQueries() {
			if names.privateValue(file, raw.hasSelector()) {
				return nil, fmt.Errorf("metrics config %q: metric %q: query.file must not reuse an anchored SQL query, database or extension", path, names.display(m.Name))
			}
		}
		if !raw.ChangesOnly.IsZero() {
			if m.Type == MetricTypeGroup {
				return nil, fmt.Errorf("metrics config %q: metric %q: changes_only belongs on group outputs", path, m.Name)
			}
			node := resolveYAMLAlias(&raw.ChangesOnly)
			if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!bool" || node.Decode(&m.ChangesOnly) != nil {
				return nil, fmt.Errorf("metrics config %q: metric %q: changes_only must be a YAML boolean", path, m.Name)
			}
		}
		if err := raw.applyTypeFields(&m); err != nil {
			return nil, fmt.Errorf("metrics config %q: %w", path, err)
		}
		if field := names.privateResultField(m, raw.hasSelector()); field != "" {
			return nil, fmt.Errorf("metrics config %q: metric %q: %s must not reuse an anchored SQL query, database or extension", path, names.display(m.Name), field)
		}
		if m.QueryTimeout.Duration < 0 {
			return nil, fmt.Errorf("metrics config %q: metric %q has negative query_timeout %s", path, m.Name, m.QueryTimeout.Duration)
		}
		if err := names.register(m.Name, m.Name, m.Columns); err != nil {
			return nil, fmt.Errorf("metrics config %q: %w", path, err)
		}
		for _, out := range m.Outputs {
			if err := names.register(m.Name, out.Name, out.Columns); err != nil {
				return nil, fmt.Errorf("metrics config %q: %w", path, err)
			}
		}
		cfg.Metrics = append(cfg.Metrics, m)
	}
	return &cfg, nil
}

func resolveYAMLAlias(node *yaml.Node) *yaml.Node {
	if node.Kind == yaml.AliasNode {
		return node.Alias
	}
	return node
}

func yamlString(node *yaml.Node) (string, bool) {
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.ScalarNode || node.ShortTag() != "!!str" {
		return "", false
	}
	return node.Value, true
}

func readQuery(node *yaml.Node, sql, filename *string) error {
	if node.IsZero() {
		return fmt.Errorf("missing a query")
	}
	if query, ok := yamlString(node); ok {
		if query == "" {
			return fmt.Errorf("query must not be empty")
		}
		*sql = query
		return nil
	}

	query := resolveYAMLAlias(node)
	if query.Kind != yaml.MappingNode || query.ShortTag() != "!!map" {
		return fmt.Errorf("query must be an inline SQL string or a mapping with a file key")
	}
	// The outer decoder's KnownFields check does not inspect YAML nodes.
	var file *yaml.Node
	for i := 0; i < len(query.Content); i += 2 {
		key, ok := yamlString(query.Content[i])
		if !ok {
			return fmt.Errorf("query mapping key must be the string file")
		}
		if key != "file" {
			return fmt.Errorf("query: unknown field %q (expected file)", safeFieldName(query.Content[i]))
		}
		if file != nil {
			return fmt.Errorf("query.file is specified more than once")
		}
		file = query.Content[i+1]
	}
	if file == nil {
		return fmt.Errorf("query mapping requires a file key")
	}
	name, ok := yamlString(file)
	if !ok || strings.TrimSpace(name) == "" {
		return fmt.Errorf("query.file must be a nonblank string")
	}
	// Check both path separator styles and Windows drive/stream syntax on every OS.
	if strings.ContainsAny(name, "/\\:\x00") || !strings.HasSuffix(name, ".sql") {
		return fmt.Errorf("query.file must be a single filename ending in .sql")
	}
	*filename = name
	return nil
}

func (raw *metricDefinition) applyTypeFields(m *Metric) error {
	if m.Type != MetricTypeGroup && !raw.Outputs.IsZero() {
		return fmt.Errorf("metric %q: outputs is only valid for type group", m.Name)
	}
	if m.Type == MetricTypeDynamic {
		if err := raw.applyDynamicFields(m); err != nil {
			return fmt.Errorf("metric %q: %w", m.Name, err)
		}
		return nil
	}
	for _, field := range []struct {
		name string
		node *yaml.Node
	}{
		{"value_type", &raw.ValueType}, {"key_column", &raw.KeyColumn}, {"value_column", &raw.ValueColumn},
	} {
		if !field.node.IsZero() {
			return fmt.Errorf("metric %q: %s is only valid for type dynamic", m.Name, field.name)
		}
	}
	if m.Type == MetricTypeText || m.Type == MetricTypeGroup {
		if !raw.Columns.IsZero() {
			return fmt.Errorf("metric %q: columns is only valid for type multi", m.Name)
		}
		if m.Type == MetricTypeGroup {
			if err := m.readOutputs(&raw.Outputs); err != nil {
				return fmt.Errorf("metric %q: %w", m.Name, err)
			}
		}
		return nil
	}
	if err := raw.Columns.Decode(&m.Columns); err != nil {
		return fmt.Errorf("metric %q: columns: invalid column mapping", m.Name)
	}
	switch m.Type {
	case MetricTypeCounter, MetricTypeGauge:
		if m.Columns != nil {
			return fmt.Errorf("metric %q: columns is only valid for type multi", m.Name)
		}
	case MetricTypeMulti:
		if len(m.Columns) == 0 {
			return fmt.Errorf("metric %q of type multi requires a non-empty columns map", m.Name)
		}
		for col, colType := range m.Columns {
			if colType != MetricTypeCounter && colType != MetricTypeGauge {
				// Decode resolves aliases and merges. Only show identifiers
				// that occur literally in this column's YAML entry.
				for i := 0; i < len(raw.Columns.Content); i += 2 {
					key, value := raw.Columns.Content[i], raw.Columns.Content[i+1]
					if key.Kind == yaml.ScalarNode && key.Value == col {
						return fmt.Errorf("metric %q column %q has unknown type %q (must be counter or gauge)", m.Name, safeColumnField(key), safeColumnField(value))
					}
				}
				return fmt.Errorf("metric %q: columns: unknown type (must be counter or gauge)", m.Name)
			}
		}
	default:
		return fmt.Errorf("metric %q has unknown type (must be counter, gauge, text, multi, dynamic, or group)", m.Name)
	}
	return nil
}

func (raw *metricDefinition) applyDynamicFields(m *Metric) error {
	if !raw.Columns.IsZero() {
		return fmt.Errorf("columns is only valid for type multi")
	}
	if err := raw.ValueType.Decode(&m.ValueType); err != nil {
		return fmt.Errorf("value_type: invalid field type")
	}
	if m.ValueType != dynamic.Counter && m.ValueType != dynamic.Gauge {
		return fmt.Errorf("value_type must be counter or gauge")
	}
	if err := raw.KeyColumn.Decode(&m.KeyColumn); err != nil {
		return fmt.Errorf("key_column: invalid field type")
	}
	if strings.TrimSpace(m.KeyColumn) == "" {
		return fmt.Errorf("key_column must be a nonblank alias")
	}
	if err := raw.ValueColumn.Decode(&m.ValueColumn); err != nil {
		return fmt.Errorf("value_column: invalid field type")
	}
	if strings.TrimSpace(m.ValueColumn) == "" {
		return fmt.Errorf("value_column must be a nonblank alias")
	}
	if m.KeyColumn == m.ValueColumn {
		return fmt.Errorf("value_column must differ from key_column")
	}
	return nil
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
			return fmt.Errorf("line %d: invalid duration", value.Line)
		}
		d.Duration = dur
		return nil
	}
	return fmt.Errorf("line %d: invalid duration", value.Line)
}

var yamlLine = regexp.MustCompile(`\bline ([0-9]+):`)

var decoderLine = regexp.MustCompile(`^yaml: (?:unmarshal errors:\n  )?line ([0-9]+):`)

// WithYAMLLocation retains only a decoder-supplied line prefix alongside
// the service diagnostic. Never extract numbers from user-provided text.
func WithYAMLLocation(decodeErr, diagnostic error) error {
	if match := decoderLine.FindStringSubmatch(decodeErr.Error()); match != nil {
		if line, err := strconv.Atoi(match[1]); err == nil && line > 0 {
			return &InputError{Line: line, Err: diagnostic}
		}
	}
	return diagnostic
}

var fieldName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9-]*$`)

// Show ordinary misspellings. Both an alias and its anchor can expose a
// password, database, extension or inline query when used as a mapping key.
func safeFieldName(node *yaml.Node) string {
	if node.Kind == yaml.AliasNode || node.Anchor != "" {
		switch key, _ := yamlString(node); key {
		case "role", "pg_version", "database", "extensions":
			return key
		}
		return "<invalid>"
	}
	if node.Kind != yaml.ScalarNode || !fieldName.MatchString(node.Value) {
		return "<invalid>"
	}
	return node.Value
}

func yamlDiagnostic(data []byte, err error) error {
	return WithYAMLLocation(err, yamlDiagnosticFor(data, err, false))
}

// A list may be shared by several jobs. Its entries (or a malformed
// replacement for the list) must stay private in diagnostics.
func extensionNodes(node *yaml.Node) []*yaml.Node {
	node = resolveYAMLAlias(node)
	if node.Kind == yaml.SequenceNode {
		return node.Content
	}
	return []*yaml.Node{node}
}

// Even a malformed selector may supply another field through a YAML alias.
// An aliased collection in a private scalar field can expose its contents
// through another job's error. Reject it before displaying any identifiers.
func visitPrivateAnchors(root *yaml.Node, private bool, visit func(*yaml.Node)) (err error) {
	type position struct {
		node    *yaml.Node
		private bool
	}
	seen := make(map[position]bool)
	var walk func(*yaml.Node, bool)
	walk = func(node *yaml.Node, private bool) {
		node = resolveYAMLAlias(node)
		if node.Anchor != "" {
			pos := position{node, private}
			if seen[pos] {
				return
			}
			seen[pos] = true
			if private && node.Kind != yaml.ScalarNode {
				err = fmt.Errorf("database, extension name or inline query cannot reference a YAML collection")
				return
			}
			if private && node.Value != "" {
				visit(node)
			}
		}
		for i, child := range node.Content {
			if private || node.Kind != yaml.MappingNode || i%2 == 0 {
				// A malformed mapping key may contain its own selectors.
				walk(child, private)
			} else {
				switch key, _ := yamlString(node.Content[i-1]); key {
				case "columns", "fields":
					// Names in result schemas are ordinary identifiers.
				case "database":
					walk(child, true)
				case "extensions":
					for _, entry := range extensionNodes(child) {
						walk(entry, true)
					}
				case "query":
					walk(child, resolveYAMLAlias(child).Kind != yaml.MappingNode)
				default:
					walk(child, false)
				}
			}
		}
	}
	walk(root, private)
	return err
}

// DashboardYAMLDiagnostic reports a system or graphs decoder error without
// exposing scalar values or traversing agent-specific configuration sections.
func DashboardYAMLDiagnostic(data []byte, err error) error {
	return yamlDiagnosticFor(data, err, true)
}

// Decoder errors can include the scalar itself, including credentials and SQL.
// Recover the location from the input tree without rendering any values.
func yamlDiagnosticFor(data []byte, err error, dashboard bool) error {
	match := yamlLine.FindStringSubmatch(err.Error())
	if match == nil {
		return fmt.Errorf("invalid YAML")
	}
	line, _ := strconv.Atoi(match[1])
	var root yaml.Node
	if yaml.Unmarshal(data, &root) != nil {
		return fmt.Errorf("line %d: invalid YAML", line)
	}
	privateNames := make(map[*yaml.Node]bool)
	if !dashboard {
		if err := visitPrivateAnchors(&root, false, func(value *yaml.Node) { privateNames[value] = true }); err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
	}
	var fields []string
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		for i, child := range n.Content {
			if n.Kind != yaml.MappingNode {
				walk(child)
				continue
			}
			if i%2 != 0 {
				continue
			}
			value := n.Content[i+1]
			if child.Line == line || value.Line == line {
				fields = append(fields, safeFieldName(child))
			}
			// An alias's Value holds its arbitrary anchor label.
			if child.Kind != yaml.ScalarNode {
				continue
			}
			// Only descend into sections defined by the schema. Keys
			// inside malformed scalar values are private data too.
			if dashboard {
				if n == root.Content[0] && child.Value == "graphs" && value.Kind == yaml.SequenceNode {
					walk(value)
				}
				continue
			}
			if n == root.Content[0] && child.Value == "metrics" && value.Kind == yaml.SequenceNode {
				for _, metric := range value.Content {
					before := len(fields)
					walk(metric)
					if len(fields) == before || metric.Kind != yaml.MappingNode {
						continue
					}
					// Only a literal name can identify the failing job safely.
					for i := 0; i < len(metric.Content); i += 2 {
						if key := metric.Content[i]; key.Kind == yaml.ScalarNode && key.Value == "name" {
							name := metric.Content[i+1]
							display := safeFieldName(name)
							selector := slices.Contains(fields[before:], "role") || slices.Contains(fields[before:], "pg_version") ||
								slices.Contains(fields[before:], "database") || slices.Contains(fields[before:], "extensions")
							if privateNames[name] {
								display = "<aliased name>"
							} else if selector && name.Kind == yaml.ScalarNode && name.ShortTag() == "!!str" {
								display = strconv.Quote(name.Value)
							}
							fields = append(fields, "metric "+display)
							break
						}
					}
				}
				continue
			}
			switch child.Value {
			case "postgres", "metrics", "collector", "api", "storage", "agent", "log", "stats", "rotation":
				walk(value)
			}
		}
	}
	walk(&root)
	if len(fields) == 0 {
		return fmt.Errorf("line %d: invalid YAML value", line)
	}
	return fmt.Errorf("line %d: invalid YAML field or value (%s)", line, strings.Join(fields, ", "))
}
