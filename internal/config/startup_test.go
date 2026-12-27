package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const startupAgentYAML = "postgres:\n  host: example\n  user: yama\n"

func writeStartupFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func startupConfigPaths(t *testing.T, dirYAML, metricsYAML string) (string, string) {
	t.Helper()
	configDir := t.TempDir()
	agentPath := filepath.Join(configDir, "config.yaml")
	metricsPath := filepath.Join(configDir, "metrics.yaml")
	writeStartupFile(t, agentPath, startupAgentYAML+dirYAML)
	writeStartupFile(t, metricsPath, metricsYAML)
	return agentPath, metricsPath
}

func requireStartupError(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected startup error containing %q", parts)
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("startup error %q does not contain %q", err, part)
		}
	}
}

func TestLoadInlineAndDisabledFileWithoutSQLDir(t *testing.T) {
	agentPath, metricsPath := startupConfigPaths(t, "", `metrics:
  - name: inline
    type: gauge
    query: absent.sql
  - name: block
    type: counter
    query: |
      SELECT 1
  - name: disabled
    type: gauge
    enabled: false
    query: {file: absent.sql}
`)
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	_, metrics, err := Load(agentPath, metricsPath, log)
	if err != nil {
		t.Fatal(err)
	}
	if got := metrics.Metrics; len(got) != 3 || got[0].Query != "absent.sql" || got[1].Query != "SELECT 1\n" || got[2].IsEnabled() {
		t.Errorf("unexpected metrics: %+v", got)
	}
	if logs.Len() != 0 {
		t.Errorf("inline startup emitted SQL file diagnostics: %s", &logs)
	}
}

const disabledFileYAML = `metrics:
  - name: disabled
    type: gauge
    enabled: false
    query: {file: absent.sql}
`

func TestLoadChecksConfiguredSQLDirWithoutEnabledFiles(t *testing.T) {
	dir := t.TempDir()
	notDir := filepath.Join(dir, "regular")
	writeStartupFile(t, notDir, "")
	for _, tt := range []struct {
		name   string
		path   string
		reason string
	}{
		{"missing", filepath.Join(dir, "missing"), "no such file or directory"},
		{"regular file", notDir, "not a directory"},
		{"valid", dir, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			agentPath, metricsPath := startupConfigPaths(t, "sql_dir: "+strconv.Quote(tt.path)+"\n", disabledFileYAML)
			var logs bytes.Buffer
			log := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
			_, _, err := Load(agentPath, metricsPath, log)
			if tt.reason != "" {
				if tt.name == "missing" && err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Errorf("error does not wrap os.ErrNotExist: %v", err)
				}
				requireStartupError(t, err, strconv.Quote(agentPath), "sql_dir", strconv.Quote(tt.path))
				if tt.name == "regular file" {
					requireStartupError(t, err, tt.reason)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var entry struct {
				Level   string `json:"level"`
				SQLDir  string `json:"sql_dir"`
				Files   *int   `json:"files"`
				Metrics *int   `json:"metrics"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatalf("expected exactly one SQL summary, logs: %q: %v", &logs, err)
			}
			if entry.Level != "INFO" || entry.SQLDir != tt.path || entry.Files == nil || *entry.Files != 0 || entry.Metrics == nil || *entry.Metrics != 0 {
				t.Errorf("unexpected SQL summary: %s", &logs)
			}
		})
	}
}

func TestLoadValidatesDisabledDefinitionsBeforeReadingFiles(t *testing.T) {
	const metrics = `metrics:
  - name: required
    type: gauge
    query: {file: absent.sql}
  - name: disabled
    type: gauge
    enabled: false
`
	for _, tt := range []struct {
		name   string
		fields string
		want   string
	}{
		{"structure", "    query: {file: ../bad.sql}\n", "query.file"},
		{"effective timeout", "    query: SELECT 1\n    interval: 2s\n", "effective query_timeout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			agentPath, metricsPath := startupConfigPaths(t, "", metrics+tt.fields)
			_, _, err := Load(agentPath, metricsPath, slog.Default())
			requireStartupError(t, err, strconv.Quote(metricsPath), "disabled", tt.want)
		})
	}
}

const requiredFileYAML = `metrics:
  - name: required
    type: gauge
    query: {file: sample.sql}
`

func TestLoadRequiresSQLDirForEnabledFiles(t *testing.T) {
	agentPath, metricsPath := startupConfigPaths(t, "", requiredFileYAML)
	_, _, err := Load(agentPath, metricsPath, slog.Default())
	requireStartupError(t, err, strconv.Quote(metricsPath), "required", "query.file", "sample.sql", "sql_dir", strconv.Quote(agentPath))
}

func TestLoadRequiredSQLFileFailureAndRecovery(t *testing.T) {
	dir := t.TempDir()
	agentPath, metricsPath := startupConfigPaths(t, "sql_dir: "+strconv.Quote(dir)+"\n", requiredFileYAML)
	file := filepath.Join(dir, "sample.sql")
	log := slog.New(slog.DiscardHandler)
	_, _, err := Load(agentPath, metricsPath, log)
	requireStartupError(t, err, strconv.Quote(metricsPath), "required", "query.file", strconv.Quote(file))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error does not wrap os.ErrNotExist: %v", err)
	}

	writeStartupFile(t, file, "SELECT \xff")
	_, _, err = Load(agentPath, metricsPath, log)
	requireStartupError(t, err, strconv.Quote(metricsPath), "required", "query.file", strconv.Quote(file), "UTF-8")

	writeStartupFile(t, file, "SELECT 8\n")
	_, loaded, err := Load(agentPath, metricsPath, log)
	if err != nil {
		t.Fatal(err)
	}
	writeStartupFile(t, file, "SQL syntax is checked by PostgreSQL\n")
	_, reloaded, err := Load(agentPath, metricsPath, log)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Metrics[0].Query; got != "SELECT 8\n" {
		t.Errorf("original query = %q, want retained text", got)
	}
	if got := reloaded.Metrics[0].Query; got != "SQL syntax is checked by PostgreSQL\n" {
		t.Errorf("reloaded query = %q, want edited text", got)
	}
}

func TestLoadSQLFilesForAllMetricTypes(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	if err := os.Mkdir("sql", 0700); err != nil {
		t.Fatal(err)
	}
	agentPath, metricsPath := startupConfigPaths(t, "sql_dir: ./sql\n", `metrics:
  - name: counter
    type: counter
    query: {file: scalar.sql}
  - name: gauge
    type: gauge
    query: {file: scalar.sql}
  - name: multi
    type: multi
    columns: {value: gauge}
    query:
      file: multi.sql
  - name: dynamic
    type: dynamic
    value_type: counter
    key_column: category
    value_column: value
    query:
      file: dynamic.sql
`)
	writeStartupFile(t, "sql/scalar.sql", "SELECT 8\n")
	writeStartupFile(t, "sql/multi.sql", "SELECT 9 AS value\n")
	writeStartupFile(t, "sql/dynamic.sql", "SELECT 'key' AS category, 10 AS value\n")
	_, metrics, err := Load(agentPath, metricsPath, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"SELECT 8\n", "SELECT 8\n", "SELECT 9 AS value\n", "SELECT 'key' AS category, 10 AS value\n"}
	if len(metrics.Metrics) != len(want) {
		t.Fatalf("loaded %d metrics, want %d", len(metrics.Metrics), len(want))
	}
	for i, m := range metrics.Metrics {
		if m.Query != want[i] {
			t.Errorf("%s: query = %q, want %q", m.Name, m.Query, want[i])
		}
	}
}

func TestLoadSharedSQLFileLogsAndMetricSettings(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	if err := os.Mkdir("sql", 0700); err != nil {
		t.Fatal(err)
	}
	const payload = "\ufeffSELECT 8 AS private_query_marker\r\n"
	writeStartupFile(t, "sql/shared.sql", payload)
	agentPath, metricsPath := startupConfigPaths(t, "sql_dir: ./sql\n", `metrics:
  - name: first
    type: gauge
    interval: 4s
    query_timeout: 1s
    query: {file: shared.sql}
  - name: second
    type: gauge
    interval: 6s
    query_timeout: 2s
    query: {file: shared.sql}
  - name: disabled
    type: gauge
    enabled: false
    query: {file: shared.sql}
`)
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	_, metrics, err := Load(agentPath, metricsPath, log)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct{ interval, timeout time.Duration }{
		{4 * time.Second, time.Second}, {6 * time.Second, 2 * time.Second},
	} {
		m := metrics.Metrics[i]
		if m.Query != "SELECT 8 AS private_query_marker\r\n" || m.Interval.Duration != want.interval || m.QueryTimeout.Duration != want.timeout {
			t.Errorf("unexpected loaded metric: %+v", m)
		}
	}
	if strings.Contains(logs.String(), "private_query_marker") {
		t.Errorf("SQL payload appeared in logs: %s", &logs)
	}
	summaries := 0
	debugCounts := make(map[string]int)
	for _, line := range bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n")) {
		var entry struct {
			Level     string `json:"level"`
			SQLDir    string `json:"sql_dir"`
			Files     int    `json:"files"`
			Metrics   int    `json:"metrics"`
			Metric    string `json:"metric"`
			File      string `json:"file"`
			SizeBytes int    `json:"size_bytes"`
		}
		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatalf("parse log line %q: %v", line, err)
		}
		switch entry.Level {
		case "INFO":
			summaries++
			if entry.SQLDir != filepath.Join(cwd, "sql") || entry.Files != 1 || entry.Metrics != 2 {
				t.Errorf("unexpected SQL summary: %s", line)
			}
		case "DEBUG":
			debugCounts[entry.Metric]++
			if entry.File != "shared.sql" || entry.SizeBytes != len(payload) {
				t.Errorf("unexpected SQL reference metadata: %s", line)
			}
		default:
			t.Errorf("unexpected SQL log record: %s", line)
		}
	}
	if summaries != 1 || len(debugCounts) != 2 || debugCounts["first"] != 1 || debugCounts["second"] != 1 {
		t.Errorf("want one summary and one DEBUG record per enabled metric, got %s", &logs)
	}
}

func TestStartupSQLLogging(t *testing.T) {
	for _, tc := range []struct {
		level      slog.Level
		include    bool
		wantInline int
	}{
		{slog.LevelInfo, true, 0},
		{slog.LevelDebug, false, 0},
		{slog.LevelDebug, true, 1},
	} {
		dir := t.TempDir()
		writeStartupFile(t, filepath.Join(dir, "sample.sql"), "SELECT file_secret")
		agentPath, metricsPath := startupConfigPaths(t, "sql_dir: "+strconv.Quote(dir)+"\nlog: {include_sql: "+strconv.FormatBool(tc.include)+"}\n", requiredFileYAML+`  - name: inline
    type: gauge
    query: |
      SELECT
        inline_literal
  - name: hidden
    enabled: false
    type: gauge
    query: SELECT disabled_secret
`)
		var logs bytes.Buffer
		logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: tc.level}))
		if _, _, err := Load(agentPath, metricsPath, logger); err != nil {
			t.Fatal(err)
		}
		got := logs.String()
		if strings.Contains(got, "file_secret") || strings.Contains(got, "disabled_secret") ||
			strings.Count(got, "inline_literal") != tc.wantInline || strings.Count(got, `"msg":"inline_sql"`) != tc.wantInline ||
			!strings.Contains(got, `"msg":"sql_files_loaded"`) ||
			(strings.Contains(got, `"msg":"sql_file_loaded"`) != (tc.level == slog.LevelDebug)) {
			t.Errorf("level=%v opt-in=%v: unexpected records %s", tc.level, tc.include, got)
		}
	}
}

func TestStartupYAMLErrorsOmitValues(t *testing.T) {
	for _, tc := range []struct{ agent, metrics, field string }{
		{"  port: secret\n", requiredFileYAML, "port"},
		{"  password: {secret: true}\n", requiredFileYAML, "password"},
		{"  password: &pwd secret_token\nlog: {*pwd : info}\n", requiredFileYAML, "log"},
		{"", "metrics:\n  - {name: m, query: &sql secret_token, type: gauge}\n  - {name: n, query: {*sql : x}, type: gauge}\n", "query"},
		{"", "metrics:\n  - {name: m, query: &sql SELECT secret, type: multi, columns: {*sql : typo}}\n", "column"},
		{"", "metrics:\n  - {name: m, query: &sql secret_token, type: multi, columns: {*sql : typo}}\n", "column"},
		{"", "metrics:\n  - {name: m, query: &sql secret_token, type: multi, columns: {c: *sql}}\n", "type"},
		{"log: {SELECT secret: true}\n", requiredFileYAML, "log"},
		{"", "metrics:\n  - {name: m, query: &sql SELECT secret, type: *sql}\n", "type"},
		{"", "metrics:\n  - {name: m, query: {SELECT secret: 1}, type: gauge}\n", "query"},
		{"", "metrics:\n  - {name: m, query: SELECT, type: multi, columns: {c: SELECT secret}}\n", "type"},
		{"", "metrics:\n  - {name: m, query: SELECT, type: dynamic, value_type: SELECT secret}\n", "value_type"},
		{"collector:\n  interval: secret\n", requiredFileYAML, "interval"},
		{"", requiredFileYAML + "    enabled: secret\n", "enabled"},
		{"", requiredFileYAML + "    columns: secret\n", "columns"},
	} {
		agentPath, metricsPath := startupConfigPaths(t, tc.agent, tc.metrics)
		_, _, err := Load(agentPath, metricsPath, nil)
		requireStartupError(t, err, tc.field)
		if strings.Contains(err.Error(), "secret") {
			t.Errorf("unsafe error: %v", err)
		}
	}
}

func TestStartupValidYAMLAliases(t *testing.T) {
	agent, metrics := startupConfigPaths(t, "agent: {name: &key level}\nlog: {*key : info}\n", `metrics:
  - name: &col example
    type: &kind gauge
    query: SELECT 1
  - name: multi
    type: multi
    query: SELECT 1 AS example
    columns: {*col : *kind}
  - name: &file file
    type: gauge
    enabled: false
    query: {*file : missing.sql}
`)
	cfg, defs, err := Load(agent, metrics, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Log.Level != "info" || defs.Metrics[1].Columns["example"] != MetricTypeGauge || defs.Metrics[2].QueryFile() != "missing.sql" {
		t.Fatal("valid aliases did not resolve")
	}
}
