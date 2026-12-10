package config

import (
	"strconv"
	"strings"
	"testing"
)

func TestSQLDirectoryConfig(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantDir string
		wantErr bool
	}{
		{name: "omitted"},
		{name: "relative directory can be absent during parsing", yaml: "sql_dir: ./missing-sql-dir\n", wantDir: "./missing-sql-dir"},
		{name: "preserves spaces in a path", yaml: "sql_dir: ' /var/lib/sql queries '\n", wantDir: " /var/lib/sql queries "},
		{name: "string alias", yaml: "sql_dir: *host\n", wantDir: "example"},
		{name: "explicit null", yaml: "sql_dir: null\n", wantErr: true},
		{name: "implicit null", yaml: "sql_dir:\n", wantErr: true},
		{name: "empty string", yaml: "sql_dir: ''\n", wantErr: true},
		{name: "whitespace string", yaml: "sql_dir: '   '\n", wantErr: true},
		{name: "integer", yaml: "sql_dir: 12\n", wantErr: true},
		{name: "boolean", yaml: "sql_dir: true\n", wantErr: true},
		{name: "list", yaml: "sql_dir: [./sql]\n", wantErr: true},
		{name: "mapping", yaml: "sql_dir: {path: ./sql}\n", wantErr: true},
		{name: "duplicate", yaml: "sql_dir: ./sql\nsql_dir: ./other\n", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, "postgres:\n  host: &host example\n  user: yama\n"+tt.yaml)
			cfg, err := LoadAgent(path)
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "sql_dir") {
					t.Fatalf("expected error naming the config and sql_dir, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SQLDir != tt.wantDir {
				t.Errorf("SQLDir = %q, want %q", cfg.SQLDir, tt.wantDir)
			}
		})
	}
}

func TestMetricQuerySource(t *testing.T) {
	tests := []struct {
		name     string
		yaml     string
		disabled bool
		wantSQL  string
		wantFile string
		wantErr  string
	}{
		{name: "inline", yaml: "    query: SELECT 1\n", wantSQL: "SELECT 1"},
		{name: "inline filename", yaml: "    query: we.sql\n", wantSQL: "we.sql"},
		{name: "inline block", yaml: "    query: |\n      SELECT 1\n      UNION ALL SELECT 2\n", wantSQL: "SELECT 1\nUNION ALL SELECT 2\n"},
		{name: "inline alias", yaml: "    query: *metric_name\n", wantSQL: "example.sql"},
		{name: "inline whitespace retained", yaml: "    query: '   '\n", wantSQL: "   "},
		{name: "flow mapping", yaml: "    query: {file: we.sql}\n", wantFile: "we.sql"},
		{name: "block mapping", yaml: "    query:\n      file: missing.sql\n", wantFile: "missing.sql"},
		{name: "filename alias", yaml: "    query: {file: *metric_name}\n", wantFile: "example.sql"},
		{name: "disabled missing file", yaml: "    query: {file: missing.sql}\n", disabled: true, wantFile: "missing.sql"},
		{name: "missing query", disabled: true, wantErr: "query"},
		{name: "null query", yaml: "    query: null\n", disabled: true, wantErr: "query"},
		{name: "empty inline query", yaml: "    query: ''\n", wantErr: "query"},
		{name: "query number", yaml: "    query: 42\n", wantErr: "query"},
		{name: "query list", yaml: "    query: [SELECT 1]\n", wantErr: "query"},
		{name: "empty mapping", yaml: "    query: {}\n", disabled: true, wantErr: "query"},
		{name: "duplicate file key", yaml: "    query: {file: we.sql, file: other.sql}\n", disabled: true, wantErr: "query.file"},
		{name: "unknown query key", yaml: "    query: {filename: we.sql}\n", disabled: true, wantErr: "filename"},
		{name: "extra query key", yaml: "    query: {file: we.sql, extra: something}\n", disabled: true, wantErr: "extra"},
		{name: "null filename", yaml: "    query: {file: null}\n", disabled: true, wantErr: "query.file"},
		{name: "empty filename", yaml: "    query: {file: ''}\n", wantErr: "query.file"},
		{name: "blank filename", yaml: "    query: {file: '   '}\n", wantErr: "query.file"},
		{name: "numeric filename", yaml: "    query: {file: 42}\n", disabled: true, wantErr: "query.file"},
		{name: "list filename", yaml: "    query: {file: [we.sql]}\n", wantErr: "query.file"},
		{name: "mapping filename", yaml: "    query: {file: {name: we.sql}}\n", wantErr: "query.file"},
		{name: "wrong suffix", yaml: "    query: {file: we.txt}\n", disabled: true, wantErr: "query.file"},
		{name: "absolute path", yaml: "    query: {file: /we.sql}\n", wantErr: "query.file"},
		{name: "rooted Windows path", yaml: `    query: {file: '\we.sql'}` + "\n", wantErr: "query.file"},
		{name: "drive relative", yaml: "    query: {file: 'C:we.sql'}\n", wantErr: "query.file"},
		{name: "drive absolute", yaml: `    query: {file: 'C:\we.sql'}` + "\n", wantErr: "query.file"},
		{name: "nested Unix path", yaml: "    query: {file: sub/we.sql}\n", wantErr: "query.file"},
		{name: "nested Windows path", yaml: `    query: {file: 'sub\we.sql'}` + "\n", wantErr: "query.file"},
		{name: "parent traversal", yaml: "    query: {file: ../we.sql}\n", disabled: true, wantErr: "query.file"},
		{name: "NUL", yaml: `    query: {file: "we\0.sql"}` + "\n", wantErr: "query.file"},
		{name: "alternate data stream", yaml: "    query: {file: 'we.dat:query.sql'}\n", wantErr: "query.file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := "metrics:\n  - name: &metric_name example.sql\n    type: gauge\n"
			if tt.disabled {
				content += "    enabled: false\n"
			}
			path := writeTemp(t, content+tt.yaml)
			cfg, err := LoadMetrics(path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "example.sql") || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error naming the config, metric and %s, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Metrics) != 1 {
				t.Fatalf("got %d metrics, want 1", len(cfg.Metrics))
			}
			got := cfg.Metrics[0]
			if got.Query != tt.wantSQL || got.queryFile != tt.wantFile {
				t.Errorf("query = %q, query file = %q, want %q and %q", got.Query, got.queryFile, tt.wantSQL, tt.wantFile)
			}
			if got.IsEnabled() == tt.disabled {
				t.Errorf("IsEnabled() = %t, want %t", got.IsEnabled(), !tt.disabled)
			}
		})
	}
}
