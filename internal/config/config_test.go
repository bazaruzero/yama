package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadAgentDefaults(t *testing.T) {
	path := writeTemp(t, `
postgres:
  host: "db.example.com"
  user: "yama"
`)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Postgres.Port != 5432 {
		t.Errorf("port default: got %d", cfg.Postgres.Port)
	}
	if cfg.Postgres.Database != "postgres" {
		t.Errorf("database default: got %q", cfg.Postgres.Database)
	}
	if cfg.Postgres.SSLMode != "prefer" {
		t.Errorf("sslmode default: got %q", cfg.Postgres.SSLMode)
	}
	if cfg.Postgres.Password != "" {
		t.Errorf("password default without env: got %q", cfg.Postgres.Password)
	}
	if cfg.Collector.Interval.Duration != 10*time.Second {
		t.Errorf("interval default: got %s", cfg.Collector.Interval.Duration)
	}
	if cfg.Collector.QueryTimeout.Duration != 3*time.Second {
		t.Errorf("query_timeout default: got %s", cfg.Collector.QueryTimeout.Duration)
	}
	if cfg.Storage.DataDir != "./data" {
		t.Errorf("data_dir default: got %q", cfg.Storage.DataDir)
	}
	if cfg.API.Listen != ":19260" {
		t.Errorf("api.listen = %q, want :19260", cfg.API.Listen)
	}
}

func TestLoadAgentAPIListen(t *testing.T) {
	for _, tt := range []struct{ name, listen, want string }{
		{"empty", "", ":19260"},
		{"previous loopback address", "127.0.0.1:8080", "127.0.0.1:8080"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, "postgres: {host: pg, user: yama}\napi: {listen: '"+tt.listen+"'}")
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.API.Listen != tt.want {
				t.Errorf("api.listen = %q, want %q", cfg.API.Listen, tt.want)
			}
		})
	}
}

func TestLoadAgentMissingHost(t *testing.T) {
	path := writeTemp(t, "postgres:\n  user: \"yama\"\n")
	_, err := LoadAgent(path)
	if err == nil {
		t.Fatal("expected error for missing host")
	}
}

func TestLoadAgentMissingUser(t *testing.T) {
	path := writeTemp(t, "postgres:\n  host: \"db.example.com\"\n")
	_, err := LoadAgent(path)
	if err == nil {
		t.Fatal("expected error for missing user")
	}
}

func TestLoadAgentPasswordFromEnv(t *testing.T) {
	t.Setenv("PG_PASSWORD", "secret-from-env")
	path := writeTemp(t, `
postgres:
  host: "db.example.com"
  user: "yama"
`)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Postgres.Password != "secret-from-env" {
		t.Errorf("env fallback: got %q", cfg.Postgres.Password)
	}
}

func TestLoadAgentApplicationNameRejectsZeroByte(t *testing.T) {
	path := writeTemp(t, `
postgres:
  host: h
  user: u
  session_params:
    application_name: "yama\0production"
`)
	_, err := LoadAgent(path)
	if err == nil {
		t.Fatal("expected error for a NUL byte in postgres.session_params.application_name")
	}
	for _, want := range []string{fmt.Sprintf("%q", path), "postgres.session_params.application_name", "NUL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to contain %q", err, want)
		}
	}
}

func TestLoadAgentApplicationName(t *testing.T) {
	tests := []struct {
		name  string
		field string
		env   string
		want  string
	}{
		{
			name:  "file overrides environment",
			field: `session_params: {application_name: '  yama "sales"\db  '}`,
			env:   "service",
			want:  `  yama "sales"\db  `,
		},
		{
			name:  "mixed case name",
			field: `session_params: {APPLICATION_Name: dashboard}`,
			env:   "service",
			want:  "dashboard",
		},
		{
			name:  "empty mapping uses environment",
			field: "session_params: {}",
			env:   "service",
			want:  "service",
		},
		{
			name: "omitted field uses environment",
			env:  `  service 'prod'\db  `,
			want: `  service 'prod'\db  `,
		},
		{
			name:  "empty field uses environment",
			field: `session_params: {application_name: ""}`,
			env:   "service",
			want:  "service",
		},
		{
			name:  "whitespace field uses environment",
			field: `session_params: {application_name: " \t "}`,
			env:   "service",
			want:  "service",
		},
		{
			name: "omitted field and empty environment use default",
			want: "yama monitoring",
		},
		{
			name:  "blank field and environment use default",
			field: `session_params: {application_name: "   "}`,
			env:   "\t ",
			want:  "yama monitoring",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PGAPPNAME", tt.env)
			path := writeTemp(t, "postgres:\n  host: h\n  user: u\n  "+tt.field+"\n")
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.Postgres.ApplicationName; got != tt.want {
				t.Errorf("postgres.session_params.application_name = %q, want %q", got, tt.want)
			}
			if len(cfg.Postgres.SessionParams) != 0 {
				t.Error("expected to inherit all settings except the application name")
			}
			if cfg.Postgres.ConfigFile != path {
				t.Errorf("config file = %q, want %q", cfg.Postgres.ConfigFile, path)
			}
		})
	}
}

func TestLoadAgentMalformedYAML(t *testing.T) {
	path := writeTemp(t, "postgres:\n\tbad indent")
	if _, err := LoadAgent(path); err == nil {
		t.Fatal("expected error for malformed YAML")
	}
}

func TestLoadMetricsValid(t *testing.T) {
	path := writeTemp(t, `
metrics:
  - name: select_1
    query: "SELECT 1"
    type: gauge
  - name: pg_sessions
    query: "SELECT count(*) FROM pg_stat_activity"
    type: gauge
    enabled: false
    interval: 30s
`)
	cfg, err := LoadMetrics(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Metrics) != 2 {
		t.Fatalf("got %d metrics", len(cfg.Metrics))
	}
	if !cfg.Metrics[0].IsEnabled() {
		t.Error("enabled default should be true")
	}
	if cfg.Metrics[1].IsEnabled() {
		t.Error("explicit enabled: false should be false")
	}
	if cfg.Metrics[1].Interval.Duration != 30*time.Second {
		t.Errorf("interval parse: got %s", cfg.Metrics[1].Interval.Duration)
	}
}

func TestLoadMetricsQueryTimeoutParsing(t *testing.T) {
	path := writeTemp(t, `
metrics:
  - name: as_string
    query: "SELECT 1"
    type: gauge
    query_timeout: 30s
  - name: as_seconds
    query: "SELECT 1"
    type: gauge
    query_timeout: 2
`)
	cfg, err := LoadMetrics(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := cfg.Metrics[0].QueryTimeout.Duration; got != 30*time.Second {
		t.Errorf("string duration: got %s", got)
	}
	if got := cfg.Metrics[1].QueryTimeout.Duration; got != 2*time.Second {
		t.Errorf("integer seconds: got %s", got)
	}
}

func TestLoadMetricsUnknownFieldRejected(t *testing.T) {
	path := writeTemp(t, `
metrics:
  - name: bad
    query: "SELECT 1"
    type: gauge
    query_timout: 5s
`)
	_, err := LoadMetrics(path)
	if err == nil {
		t.Fatal("expected error for unknown metric field")
	}
	if !strings.Contains(err.Error(), "query_timout") {
		t.Errorf("error does not identify the unknown field: %v", err)
	}
}

func TestLoadMetricsUnknownType(t *testing.T) {
	path := writeTemp(t, `
metrics:
  - name: bad
    query: "SELECT 1"
    type: histogram
`)
	if _, err := LoadMetrics(path); err == nil {
		t.Fatal("expected error for unknown metric type")
	}
}

func TestLoadMetricsDuplicateNames(t *testing.T) {
	path := writeTemp(t, `
metrics:
  - name: dup
    query: "SELECT 1"
    type: gauge
  - name: dup
    query: "SELECT 2"
    type: counter
`)
	if _, err := LoadMetrics(path); err == nil {
		t.Fatal("expected error for duplicate metric names")
	}
}

func TestLoadMetricsMultiValidation(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name: "valid multi with mixed column types",
			content: `
metrics:
  - name: db_stats
    query: "SELECT 1 AS commits, 2 AS hit_ratio"
    type: multi
    columns:
      commits: counter
      hit_ratio: gauge
`,
		},
		{
			name: "multi without columns",
			content: `
metrics:
  - name: db_stats
    query: "SELECT 1"
    type: multi
`,
			wantErr: `metric "db_stats" of type multi requires a non-empty columns map`,
		},
		{
			name: "multi with empty columns map",
			content: `
metrics:
  - name: db_stats
    query: "SELECT 1"
    type: multi
    columns: {}
`,
			wantErr: `metric "db_stats" of type multi requires a non-empty columns map`,
		},
		{
			name: "columns on gauge rejected",
			content: `
metrics:
  - name: plain
    query: "SELECT 1"
    type: gauge
    columns:
      x: counter
`,
			wantErr: `metric "plain": columns is only valid for type multi`,
		},
		{
			name: "columns on counter rejected",
			content: `
metrics:
  - name: plain
    query: "SELECT 1"
    type: counter
    columns:
      x: gauge
`,
			wantErr: `metric "plain": columns is only valid for type multi`,
		},
		{
			name: "unknown column type rejected",
			content: `
metrics:
  - name: db_stats
    query: "SELECT 1"
    type: multi
    columns:
      commits: counter
      weird: histogram
`,
			wantErr: `metric "db_stats" column "weird" has unknown type "histogram"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, tt.content)
			_, err := LoadMetrics(path)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("LoadMetrics succeeded, want error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("error = %q, want it to name the file %q", err, path)
			}
		})
	}
}

func TestLoadMetricsSubSeriesCollisions(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name: "declared metric after multi sub-series",
			content: `
metrics:
  - name: db_stats
    query: "SELECT 1 AS commits"
    type: multi
    columns:
      commits: counter
  - name: db_stats.commits
    query: "SELECT 2"
    type: gauge
`,
			wantErr: `db_stats.commits`,
		},
		{
			name: "declared metric before multi sub-series",
			content: `
metrics:
  - name: db_stats.reads
    query: "SELECT 2"
    type: gauge
  - name: db_stats
    query: "SELECT 1 AS reads"
    type: multi
    columns:
      reads: counter
`,
			wantErr: `db_stats.reads`,
		},
		{
			name: "two multis deriving the same sub-series via dotted columns",
			content: `
metrics:
  - name: a
    query: "SELECT 1 AS b"
    type: multi
    columns:
      b.c: counter
  - name: a.b
    query: "SELECT 1 AS c"
    type: multi
    columns:
      c: gauge
`,
			wantErr: `a.b.c`,
		},
		{
			name: "distinct parents with same column name accepted",
			content: `
metrics:
  - name: db_stats
    query: "SELECT 1 AS commits"
    type: multi
    columns:
      commits: counter
  - name: table_stats
    query: "SELECT 1 AS commits"
    type: multi
    columns:
      commits: counter
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, tt.content)
			_, err := LoadMetrics(path)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("LoadMetrics succeeded, want error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("error = %q, want it to name the file %q", err, path)
			}
		})
	}
}

func TestEffectiveInterval(t *testing.T) {
	global := 10 * time.Second
	noOverride := Metric{Name: "a"}
	if got := noOverride.EffectiveInterval(global); got != 10*time.Second {
		t.Errorf("without override: got %s", got)
	}
	override := Metric{Name: "b", Interval: Duration{30 * time.Second}}
	if got := override.EffectiveInterval(global); got != 30*time.Second {
		t.Errorf("with override: got %s", got)
	}
}

func TestLoadMetricsNegativeQueryTimeout(t *testing.T) {
	path := writeTemp(t, `
metrics:
  - name: neg
    query: "SELECT 1"
    type: gauge
    query_timeout: -5s
`)
	_, err := LoadMetrics(path)
	if err == nil {
		t.Fatal("expected error for negative query_timeout")
	}
	if !strings.Contains(err.Error(), "neg") || !strings.Contains(err.Error(), "query_timeout") {
		t.Errorf("error does not name metric and field: %v", err)
	}
}

func TestEffectiveQueryTimeout(t *testing.T) {
	global := 3 * time.Second
	noOverride := Metric{Name: "a"}
	if got := noOverride.EffectiveQueryTimeout(global); got != 3*time.Second {
		t.Errorf("without override: got %s", got)
	}
	longer := Metric{Name: "b", QueryTimeout: Duration{30 * time.Second}}
	if got := longer.EffectiveQueryTimeout(global); got != 30*time.Second {
		t.Errorf("with longer override: got %s", got)
	}
	shorter := Metric{Name: "c", QueryTimeout: Duration{500 * time.Millisecond}}
	if got := shorter.EffectiveQueryTimeout(global); got != 500*time.Millisecond {
		t.Errorf("with shorter override: got %s", got)
	}
}

func TestDurationIntegerSeconds(t *testing.T) {
	path := writeTemp(t, `
postgres:
  host: h
  user: u
collector:
  interval: 20
`)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Collector.Interval.Duration != 20*time.Second {
		t.Errorf("integer seconds: got %s", cfg.Collector.Interval.Duration)
	}
}

func TestMaxDBConnectionsDefaultIsOne(t *testing.T) {
	path := writeTemp(t, "postgres:\n  host: h\n  user: u\n")
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Postgres.MaxDBConnections != nil {
		t.Errorf("unset field should stay nil, got %d", *cfg.Postgres.MaxDBConnections)
	}
	if got := cfg.Postgres.EffectiveMaxDBConnections(); got != 1 {
		t.Errorf("effective default: got %d, want 1", got)
	}
}

func TestMaxDBConnectionsExplicitValues(t *testing.T) {
	for _, v := range []int{1, 5} {
		path := writeTemp(t, fmt.Sprintf("postgres:\n  host: h\n  user: u\n  max_db_connections: %d\n", v))
		cfg, err := LoadAgent(path)
		if err != nil {
			t.Fatalf("max_db_connections=%d: unexpected error: %v", v, err)
		}
		if got := cfg.Postgres.EffectiveMaxDBConnections(); got != v {
			t.Errorf("max_db_connections=%d: effective got %d", v, got)
		}
	}
}

func TestMaxDBConnectionsInvalidValues(t *testing.T) {
	for _, v := range []int{0, -3} {
		path := writeTemp(t, fmt.Sprintf("postgres:\n  host: h\n  user: u\n  max_db_connections: %d\n", v))
		_, err := LoadAgent(path)
		if err == nil {
			t.Fatalf("max_db_connections=%d: expected error", v)
		}
		if !strings.Contains(err.Error(), "postgres.max_db_connections") {
			t.Errorf("max_db_connections=%d: error does not name the field: %v", v, err)
		}
	}
}

func TestLoadAgentGlobalTimeoutExceedsInterval(t *testing.T) {
	path := writeTemp(t, `
postgres:
  host: h
  user: u
collector:
  interval: 10s
  query_timeout: 15s
`)
	_, err := LoadAgent(path)
	if err == nil {
		t.Fatal("expected error for query_timeout > interval")
	}
	msg := err.Error()
	if !strings.Contains(msg, "collector.query_timeout") || !strings.Contains(msg, "collector.interval") {
		t.Errorf("error does not name both settings: %v", msg)
	}
	if !strings.Contains(msg, "15s") || !strings.Contains(msg, "10s") {
		t.Errorf("error does not include both values: %v", msg)
	}
}

func TestLoadAgentGlobalTimeoutEqualsInterval(t *testing.T) {
	path := writeTemp(t, `
postgres:
  host: h
  user: u
collector:
  interval: 15s
  query_timeout: 15s
`)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatalf("equality should be accepted: %v", err)
	}
	if cfg.Collector.QueryTimeout.Duration != 15*time.Second || cfg.Collector.Interval.Duration != 15*time.Second {
		t.Errorf("values: timeout=%s interval=%s", cfg.Collector.QueryTimeout.Duration, cfg.Collector.Interval.Duration)
	}
}

func TestValidateQueryTimeoutsPerMetricViolation(t *testing.T) {
	agent := &AgentConfig{Collector: CollectorConfig{
		Interval:     Duration{10 * time.Second},
		QueryTimeout: Duration{3 * time.Second},
	}}
	mcfg := &MetricsConfig{Metrics: []Metric{
		{Name: "bloat_ratio", Query: "SELECT 1", Type: MetricTypeGauge, QueryTimeout: Duration{15 * time.Second}},
	}}
	err := ValidateQueryTimeouts(agent, mcfg)
	if err == nil {
		t.Fatal("expected error for per-metric timeout exceeding interval")
	}
	msg := err.Error()
	if !strings.Contains(msg, "bloat_ratio") {
		t.Errorf("error does not name the metric: %v", msg)
	}
	if !strings.Contains(msg, "15s") || !strings.Contains(msg, "10s") {
		t.Errorf("error does not include both effective values: %v", msg)
	}
}

func TestValidateQueryTimeoutsGlobalTimeoutVsMetricInterval(t *testing.T) {
	agent := &AgentConfig{Collector: CollectorConfig{
		Interval:     Duration{10 * time.Second},
		QueryTimeout: Duration{5 * time.Second},
	}}
	mcfg := &MetricsConfig{Metrics: []Metric{
		{Name: "fast", Query: "SELECT 1", Type: MetricTypeGauge, Interval: Duration{2 * time.Second}},
	}}
	err := ValidateQueryTimeouts(agent, mcfg)
	if err == nil {
		t.Fatal("expected error for global timeout exceeding metric interval")
	}
	msg := err.Error()
	if !strings.Contains(msg, "fast") {
		t.Errorf("error does not name the metric: %v", msg)
	}
	if !strings.Contains(msg, "5s") || !strings.Contains(msg, "2s") {
		t.Errorf("error does not include both effective values: %v", msg)
	}
	if !strings.Contains(msg, "global collector.query_timeout") || !strings.Contains(msg, "metric interval") {
		t.Errorf("error does not tag value sources: %v", msg)
	}
}

func TestValidateQueryTimeoutsEqualityAccepted(t *testing.T) {
	agent := &AgentConfig{Collector: CollectorConfig{
		Interval:     Duration{10 * time.Second},
		QueryTimeout: Duration{3 * time.Second},
	}}
	mcfg := &MetricsConfig{Metrics: []Metric{
		{Name: "edge", Query: "SELECT 1", Type: MetricTypeGauge, Interval: Duration{3 * time.Second}},
	}}
	if err := ValidateQueryTimeouts(agent, mcfg); err != nil {
		t.Errorf("effective equality should be accepted: %v", err)
	}
}

func TestValidateQueryTimeoutsDefaultsPass(t *testing.T) {
	agent := &AgentConfig{Collector: CollectorConfig{
		Interval:     Duration{defaultInterval},
		QueryTimeout: Duration{defaultQueryTimeout},
	}}
	mcfg := &MetricsConfig{Metrics: []Metric{
		{Name: "plain", Query: "SELECT 1", Type: MetricTypeGauge},
	}}
	if err := ValidateQueryTimeouts(agent, mcfg); err != nil {
		t.Errorf("defaults should pass: %v", err)
	}
}

func TestValidateQueryTimeoutsFirstOffenderReported(t *testing.T) {
	agent := &AgentConfig{Collector: CollectorConfig{
		Interval:     Duration{10 * time.Second},
		QueryTimeout: Duration{3 * time.Second},
	}}
	mcfg := &MetricsConfig{Metrics: []Metric{
		{Name: "first_bad", Query: "SELECT 1", Type: MetricTypeGauge, QueryTimeout: Duration{11 * time.Second}},
		{Name: "second_bad", Query: "SELECT 1", Type: MetricTypeGauge, QueryTimeout: Duration{12 * time.Second}},
	}}
	err := ValidateQueryTimeouts(agent, mcfg)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "first_bad") {
		t.Errorf("error should name the first offending metric: %v", err)
	}
}

func TestExampleConfigLoads(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "config.yaml.example")
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatalf("example config failed to load: %v", err)
	}
	if got := cfg.Postgres.EffectiveMaxDBConnections(); got != 1 {
		t.Errorf("example config effective max connections: got %d, want 1", got)
	}
}
