package config

import (
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/logname"
)

const loggingPostgres = "postgres:\n  host: monitored-db\n  user: monitor\n"

func TestAgentLoggingSettings(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "debug")
	t.Setenv("PGAPPNAME", "pool-label")
	path := writeTemp(t, loggingPostgres+`agent:
  name: ingest-east
log:
  level: error
  output: both
  dir: ./logs
  file_mask: "{date}_{agent.name}_{seq}.txt"
  format: json
  include_sql: true
  slow_query_threshold_pct: 0
  stats:
    enabled: false
    report_interval: 3
  rotation:
    enabled: false
    interval: 2h
    max_size: 27KB
    retention: 2d
    max_total_size: 400MB
    compress: false
`)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatalf("load agent logging settings: %v", err)
	}
	if cfg.Agent.Name != "ingest-east" || cfg.InstanceName() != "ingest-east" {
		t.Errorf("agent name = %q, instance name = %q, want ingest-east", cfg.Agent.Name, cfg.InstanceName())
	}
	if cfg.Postgres.ApplicationName != "pool-label" || cfg.Postgres.Host != "monitored-db" {
		t.Errorf("unexpected PostgreSQL application name %q or host %q", cfg.Postgres.ApplicationName, cfg.Postgres.Host)
	}
	want := LogConfig{
		Level:      "debug",
		Output:     "both",
		Dir:        "./logs",
		FileAgent:  "ingest-east",
		FileMask:   cfg.Log.FileMask,
		Format:     "json",
		IncludeSQL: true,
		Stats:      LogStatsConfig{ReportInterval: 3 * time.Second},
		Rotation: LogRotationConfig{
			Interval:     2 * time.Hour,
			MaxSize:      27_000,
			Retention:    48 * time.Hour,
			MaxTotalSize: 400_000_000,
		},
	}
	if got := cfg.Log.FileMask.Render(logname.Key{Date: "2026-12-15", Seq: 3}); got != "2026-12-15_ingest-east_3.txt" {
		t.Fatalf("custom log name = %q", got)
	}
	if cfg.Log != want {
		t.Errorf("loaded log = %+v, want %+v", cfg.Log, want)
	}
}

func TestExampleLoggingSettings(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	cfg, err := LoadAgent("../../configs/config.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	want := expectedLogDefaults()
	want.Output = "file"
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	want.Dir = "./logs"
	want.FileAgent = host + "-5432"
	want.FileMask = cfg.Log.FileMask
	if got := cfg.Log.FileMask.Render(logname.Key{Date: "2026-12-15", Seq: 1}); got != "yama-"+host+"-5432-2026-12-15-1.log" {
		t.Fatalf("example log name = %q", got)
	}
	if cfg.Agent.Name != "" || cfg.Log != want {
		t.Errorf("example agent name = %q, log = %+v, want empty name and %+v", cfg.Agent.Name, cfg.Log, want)
	}
}

func expectedLogDefaults() LogConfig {
	return LogConfig{
		Level:                 "info",
		Output:                "stderr",
		Format:                "text",
		SlowQueryThresholdPct: 80,
		Stats:                 LogStatsConfig{Enabled: true, ReportInterval: time.Minute},
		Rotation: LogRotationConfig{
			Enabled:      true,
			Interval:     24 * time.Hour,
			MaxSize:      100_000_000,
			Retention:    7 * 24 * time.Hour,
			MaxTotalSize: 1_000_000_000,
			Compress:     true,
		},
	}
}

func TestAgentLoggingDefaultsAndFallback(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	t.Setenv("PGAPPNAME", "pool-label")
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	want := expectedLogDefaults()
	tests := []struct {
		name  string
		extra string
		port  string
	}{
		{"omitted sections", "", "5432"},
		{"empty sections", "agent: {}\nlog: {stats: {}, rotation: {}}\n", "5432"},
		{"blank name and custom port", "  port: 6543\nagent: {name: '  '}\n", "6543"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := LoadAgent(writeTemp(t, loggingPostgres+tt.extra))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := cfg.InstanceName(), net.JoinHostPort(host, tt.port); got != want {
				t.Errorf("instance name = %q, want %q", got, want)
			}
			if cfg.Log != want {
				t.Errorf("default log = %+v, want %+v", cfg.Log, want)
			}
		})
	}
}

func TestLogFilenameFallback(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ extra, port string }{
		{"", "5432"},
		{"  port: 6543\nagent: {name: ' '}\n", "6543"},
	} {
		cfg, err := LoadAgent(writeTemp(t, loggingPostgres+tc.extra+"log: {output: file, dir: .}"))
		if err != nil {
			t.Fatal(err)
		}
		got := cfg.Log.FileMask.Render(logname.Key{Date: "2026-12-15", Seq: 10})
		if got != "yama-"+host+"-"+tc.port+"-2026-12-15-10.log" || cfg.InstanceName() != host+":"+tc.port {
			t.Errorf("file = %s, instance = %s", got, cfg.InstanceName())
		}
	}
	cfg, err := LoadAgent(writeTemp(t, loggingPostgres+"agent: {name: 'my instance'}\n"))
	if err != nil || cfg.InstanceName() != "my instance" {
		t.Errorf("stderr identity: %v", err)
	}
}

func TestAgentLoggingExplicitLevelAndUnitBoundaries(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	path := writeTemp(t, loggingPostgres+`log:
  level: error
  slow_query_threshold_pct: 100
  stats: {report_interval: 1.5s}
  rotation:
    interval: 9223372036
    retention: 106751d
    max_size: 9223372036854775807B
    max_total_size: 2GB
`)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Log.Level != "error" || cfg.Log.SlowQueryThresholdPct != 100 || cfg.Log.Stats.ReportInterval != 1500*time.Millisecond {
		t.Errorf("unexpected log settings: %+v", cfg.Log)
	}
	want := LogRotationConfig{
		Enabled:      true,
		Interval:     9_223_372_036 * time.Second,
		Retention:    106751 * 24 * time.Hour,
		MaxSize:      9_223_372_036_854_775_807,
		MaxTotalSize: 2_000_000_000,
		Compress:     true,
	}
	if cfg.Log.Rotation != want {
		t.Errorf("rotation = %+v, want %+v", cfg.Log.Rotation, want)
	}
}

func TestAgentLoggingRejectsInvalidSettings(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	tests := []struct {
		name  string
		yaml  string
		field string
	}{
		{"null agent", "agent: null", "agent"},
		{"unknown identity key", "agent: {label: local}", "agent.label"},
		{"null name", "agent: {name: null}", "agent.name"},
		{"numeric name", "agent: {name: 42}", "agent.name"},
		{"null log", "log: null", "log"},
		{"sequence log", "log: []", "log"},
		{"unknown log key", "log: {console: true}", "log.console"},
		{"dashboard graph fields", "graphs: [{secret: value}]", "graphs"},
		{"duplicate log key", "log: {level: info, level: debug}", "log.level"},
		{"invalid level", "log: {level: warn}", "log.level"},
		{"invalid output", "log: {output: stdout}", "log.output"},
		{"invalid format", "log: {format: yaml}", "log.format"},
		{"obsolete file", "log: {file: actual.log}", "log.file"},
		{"blank directory", "log: {output: both, dir: ' '}", "log.dir"},
		{"missing directory", "log: {output: file}", "log.dir"},
		{"numeric directory", "log: {dir: 42}", "log.dir"},
		{"null directory", "log: {dir: null}", "log.dir"},
		{"nul directory", "log: {output: file, dir: \"a\\0b\"}", "log.dir"},
		{"blank mask", "log: {file_mask: ''}", "log.file_mask"},
		{"null mask", "log: {file_mask: null}", "log.file_mask"},
		{"numeric mask", "log: {file_mask: 10}", "log.file_mask"},
		{"incomplete mask", "log: {output: file, dir: logs, file_mask: '{date}-{seq}'}", "log.file_mask"},
		{"unsafe mask", "log: {file_mask: '../secret-{date}-{agent.name}-{seq}'}", "log.file_mask"},
		{"unsafe identity", "agent: {name: '../secret'}\nlog: {output: file, dir: .}", "agent.name"},
		{"surrounding spaces", "agent: {name: ' east '}\nlog: {output: both, dir: .}", "agent.name"},
		{"string bool", `log: {include_sql: "true"}`, "log.include_sql"},
		{"legacy bool spelling", "log: {include_sql: yes}", "log.include_sql"},
		{"null bool", "log: {include_sql: null}", "log.include_sql"},
		{"negative threshold", "log: {slow_query_threshold_pct: -1}", "log.slow_query_threshold_pct"},
		{"above maximum threshold", "log: {slow_query_threshold_pct: 101}", "log.slow_query_threshold_pct"},
		{"float threshold", "log: {slow_query_threshold_pct: 100.0}", "log.slow_query_threshold_pct"},
		{"quoted threshold", `log: {slow_query_threshold_pct: "80"}`, "log.slow_query_threshold_pct"},
		{"null stats", "log: {stats: null}", "log.stats"},
		{"unknown stats key", "log: {stats: {interval: 1m}}", "log.stats.interval"},
		{"null enabled", "log: {stats: {enabled: null}}", "log.stats.enabled"},
		{"numeric enablement", "log: {stats: {enabled: 1}}", "log.stats.enabled"},
		{"zero reporting", "log: {stats: {report_interval: 0}}", "log.stats.report_interval"},
		{"quoted seconds", `log: {stats: {report_interval: "1"}}`, "log.stats.report_interval"},
		{"reporting seconds overflow", "log: {stats: {report_interval: 9223372037}}", "log.stats.report_interval"},
		{"days outside retention", "log: {stats: {report_interval: 1d}}", "log.stats.report_interval"},
		{"null rotation", "log: {rotation: null}", "log.rotation"},
		{"unknown rotation key", "log: {rotation: {max_bytes: 1GB}}", "log.rotation.max_bytes"},
		{"disabled rotation with zero interval", "log: {rotation: {enabled: false, interval: 0s}}", "log.rotation.interval"},
		{"negative rotation interval", "log: {rotation: {interval: -2}}", "log.rotation.interval"},
		{"duration overflow", "log: {rotation: {interval: 999999999999h}}", "log.rotation.interval"},
		{"fractional retention days", "log: {rotation: {retention: 1.5d}}", "log.rotation.retention"},
		{"signed retention days", "log: {rotation: {retention: +1d}}", "log.rotation.retention"},
		{"retention days overflow", "log: {rotation: {retention: 106752d}}", "log.rotation.retention"},
		{"size limit overflow", "log: {rotation: {max_size: 9223372037GB}}", "log.rotation.max_size"},
		{"byte count overflow", "log: {rotation: {max_total_size: 9223372036854775808B}}", "log.rotation.max_total_size"},
		{"unitless size", "log: {rotation: {max_size: 200}}", "log.rotation.max_size"},
		{"fractional size", "log: {rotation: {max_size: 1.5MB}}", "log.rotation.max_size"},
		{"zero size", "log: {rotation: {max_size: 0B}}", "log.rotation.max_size"},
		{"signed size", "log: {rotation: {max_size: +2MB}}", "log.rotation.max_size"},
		{"binary size", "log: {rotation: {max_size: 1MiB}}", "log.rotation.max_size"},
		{"empty size", `log: {rotation: {max_size: ""}}`, "log.rotation.max_size"},
		{"null compression", "log: {rotation: {compress: null}}", "log.rotation.compress"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, loggingPostgres+tt.yaml+"\n")
			_, err := LoadAgent(path)
			if err == nil {
				t.Fatalf("accepted invalid %s", tt.field)
			}
			if !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), tt.field) || strings.Contains(err.Error(), "secret") {
				t.Fatalf("error = %q, want file %q and field %s", err, path, tt.field)
			}
		})
	}
}

func TestAgentLoggingRejectsInvalidLevelOverride(t *testing.T) {
	t.Run("invalid environment", func(t *testing.T) {
		t.Setenv("YAMA_LOG_LEVEL", "verbose")
		path := writeTemp(t, loggingPostgres)
		_, err := LoadAgent(path)
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "YAMA_LOG_LEVEL") {
			t.Fatalf("error = %v, want file %q and YAMA_LOG_LEVEL", err, path)
		}
	})
	t.Run("invalid YAML with valid environment", func(t *testing.T) {
		t.Setenv("YAMA_LOG_LEVEL", "debug")
		path := writeTemp(t, loggingPostgres+"log: {level: verbose}\n")
		_, err := LoadAgent(path)
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "log.level") {
			t.Fatalf("error = %v, want file %q and log.level", err, path)
		}
	})
}
