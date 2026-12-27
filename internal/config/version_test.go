package config

import (
	"bytes"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVersionVariants(t *testing.T) {
	path := writeTemp(t, `metrics:
  - name: checkpoint_write_time_ms
    type: counter
    role: any
    pg_version:
      - min: 12
        max: 16
        query: SELECT checkpoint_write_time FROM pg_catalog.pg_stat_bgwriter
      - min: 17
        query: SELECT write_time FROM pg_catalog.pg_stat_checkpointer
  - {name: classic, type: gauge, query: SELECT 1}
  - {name: gap, type: gauge, pg_version: [{min: 18, query: new}, {max: 16, query: old}]}
`)
	cfg, err := LoadMetrics(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Metrics) != 3 {
		t.Fatalf("expected three parents, got %d", len(cfg.Metrics))
	}
	const oldSQL = "SELECT checkpoint_write_time FROM pg_catalog.pg_stat_bgwriter"
	const newSQL = "SELECT write_time FROM pg_catalog.pg_stat_checkpointer"
	for _, tc := range []struct {
		index, major int
		query        string
	}{
		{0, 11, ""}, {0, 12, oldSQL}, {0, 16, oldSQL}, {0, 17, newSQL}, {0, 18, newSQL},
		{1, 0, "SELECT 1"}, {1, 17, "SELECT 1"},
		{2, 0, ""}, {2, 10, "old"}, {2, 17, ""}, {2, 18, "new"},
	} {
		parent := cfg.Metrics[tc.index]
		got, ok := parent.ForVersion(tc.major)
		if ok != (tc.query != "") || got.Query != tc.query || ok && (got.Name != parent.Name || got.Role != RoleAny) {
			t.Errorf("%s on %d: got %q, %t", parent.Name, tc.major, got.Query, ok)
		}
	}
}

func TestInvalidVersionVariant(t *testing.T) {
	for fields, field := range map[string]string{
		"query: secret, pg_version: [{query: other}]":   "pg_version",
		"pg_version: [{query: secret}], pg_version: []": "pg_version",
		"pg_version: null":                                                "pg_version",
		"pg_version: []":                                                  "pg_version",
		"pg_version: {query: secret}":                                     "pg_version",
		"pg_version: [null]":                                              "pg_version",
		"pg_version: [{min: 12}]":                                         "query",
		"pg_version: [{query: null}]":                                     "query",
		"pg_version: [{query: {file: ../secret.sql}}]":                    "query.file",
		"pg_version: [{query: secret, query: secret}]":                    "query",
		"pg_version: [{query: secret, max: 17, max: 18}]":                 "max",
		"pg_version: [{query: secret, min: 17, min: 18}]":                 "min",
		"pg_version: [{query: secret, role: master}]":                     "role",
		"pg_version: [{query: secret, unknown: illegal}]":                 "unknown",
		"pg_version: [{query: secret, min: '12'}]":                        "min",
		"pg_version: [{query: secret, max: 12.0}]":                        "max",
		"pg_version: [{query: secret, max: true}]":                        "max",
		"pg_version: [{query: secret, max: null}]":                        "max",
		"pg_version: [{query: secret, min: 0}]":                           "min",
		"pg_version: [{query: secret, min: -1}]":                          "min",
		"pg_version: [{query: secret, min: 18, max: 17}]":                 "min",
		"pg_version: [{query: secret, min: 17}, {query: other, max: 17}]": "overlap",
		"pg_version: [{query: secret}, {query: other}]":                   "overlap",
		"pg_version: [{query: secret, max: 10}, {query: new, min: 19}, {query: old, min: 8, max: 11}]": "overlap",
	} {
		t.Run(field, func(t *testing.T) {
			path := writeTemp(t, "metrics: [{name: job, enabled: false, type: gauge, "+fields+"}]")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "job", "pg_version", field)
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("SQL disclosed: %v", err)
			}
		})
	}
}

func TestMalformedVersionMappingKeepsSQLPrivate(t *testing.T) {
	for _, fields := range []string{
		"pg_version: {query: &sql SELECT private_string}, name: *sql",
		"name: &sql SELECT private_string, pg_version: {query: *sql}",
	} {
		path := writeTemp(t, "metrics: [{type: gauge, "+fields+"}]")
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path)
		if strings.Contains(err.Error(), "private_string") {
			t.Errorf("SQL disclosed: %v", err)
		}
	}
}

func TestVersionVariantAliases(t *testing.T) {
	for _, defs := range []string{
		"  - {name: x, type: text, pg_version: &variants [{query: &sql SELECT secret}]}\n  - {name: *sql, type: group, pg_version: *variants, outputs: [{name: v, type: text}]}",
		"  - {name: &sql secret, type: gauge, pg_version: [{query: *sql, min: 0}]}",
		"  - {name: &sql secret, type: gauge, pg_version: [{query: *sql}], pg_version: []}",
	} {
		path := writeTemp(t, "metrics:\n"+defs+"\n")
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path)
		if strings.Contains(err.Error(), "secret") {
			t.Errorf("SQL disclosed: %v", err)
		}
	}
}

func TestVersionVariantAliasCannotBecomeJobName(t *testing.T) {
	for _, defs := range []string{
		"  - {name: setup, type: gauge, enabled: false, pg_version: [{min: 17, query: &sql SELECT private_string}]}\n  - {name: *sql, type: text, role: master, pg_version: [{min: 18, query: {file: missing.sql}}]}",
		"  - {name: setup, type: gauge, pg_version: [{query: &sql SELECT private_string}]}\n  - {name: *sql, type: text, query: ordinary}",
		"  - {name: setup, type: gauge, query: &sql SELECT private_string}\n  - {name: *sql, type: text, pg_version: [{query: ordinary}]}",
		"  - {name: &sql SELECT private_string, type: gauge, pg_version: [{query: *sql}]}",
	} {
		agent, path := startupConfigPaths(t, "", "metrics:\n"+defs+"\n")
		_, _, err := Load(agent, path, nil)
		requireStartupError(t, err, path, "name")
		if strings.Contains(err.Error(), "private_string") {
			t.Errorf("SQL disclosed: %v", err)
		}
	}
}

func TestVersionSQLAliasCannotBecomeFileDiagnostic(t *testing.T) {
	agent, path := startupConfigPaths(t, "", "metrics: [{name: job, type: gauge, pg_version: [{max: 16, query: &sql private.sql}, {min: 17, query: {file: *sql}}]}]")
	_, _, err := Load(agent, path, nil)
	requireStartupError(t, err, path, "job", "query.file")
	if strings.Contains(err.Error(), "private.sql") {
		t.Errorf("SQL disclosed: %v", err)
	}
}

func TestVersionVariantFiles(t *testing.T) {
	dir := t.TempDir()
	agent, metrics := startupConfigPaths(t, fmt.Sprintf("sql_dir: %q\nlog: {include_sql: true}\n", dir), `metrics:
  - name: job
    type: group
    role: replica
    interval: 8s
    pg_version:
      - {max: 12, query: &file {file: future.sql}}
      - {min: 13, max: 15, query: SELECT inline1}
      - {min: 16, max: 16, query: SELECT inline2}
      - {min: 17, query: *file}
    outputs: [{name: v, type: gauge, changes_only: true}]
  - {name: off, enabled: false, type: gauge, pg_version: [{query: {file: missing.sql}}]}
`)
	_, _, err := Load(agent, metrics, nil)
	requireStartupError(t, err, metrics, "job", "query.file", "future.sql")
	writeStartupFile(t, filepath.Join(dir, "future.sql"), "SELECT private")
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	_, cfg, err := Load(agent, metrics, log)
	if err != nil {
		t.Fatal(err)
	}
	for _, major := range []int{17, 16, 12} {
		m, ok := cfg.Metrics[0].ForVersion(major)
		if !ok || m.Name != "job" || m.Role != RoleReplica || m.Interval.Duration != 8*time.Second || len(m.Outputs) != 1 || !m.Outputs[0].ChangesOnly {
			t.Fatalf("missing parent contract for %d: %+v", major, m)
		}
		if major == 16 {
			if m.Query != "SELECT inline2" || m.QueryFile() != "" {
				t.Errorf("incorrect inline variant: %+v", m)
			}
		} else if m.Query != "SELECT private" || m.QueryFile() != "future.sql" {
			t.Errorf("incorrect file variant: %+v", m)
		}
	}
	got := logs.String()
	if !strings.Contains(got, "files=1 metrics=1") || strings.Count(got, "inline1") != 1 || strings.Count(got, "inline2") != 1 || strings.Count(got, "file=future.sql size_bytes=14") != 2 || strings.Contains(got, "private") || strings.Contains(got, "missing.sql") {
		t.Errorf("startup events: %s", got)
	}
}

func TestVersionVariantStorageConflict(t *testing.T) {
	t.Chdir(t.TempDir())
	agent, metrics := startupConfigPaths(t, "agent: {name: test}\nsql_dir: data/yama-test\n", "metrics: [{name: job, type: gauge, pg_version: [{max: 16, query: simple}, {min: 17, query: {file: future.sql}}]}]")
	_, _, err := Load(agent, metrics, nil)
	requireStartupError(t, err, metrics, "storage.data_dir", "query.file")
}
