package config

import (
	"strings"
	"testing"
)

func TestMetricDatabase(t *testing.T) {
	limit := strings.Repeat("é", 31) + "x"
	path := writeTemp(t, `metrics:
  - {name: basic, type: counter, query: SELECT 1}
  - {name: scalar, type: text, database: " DB ' = ; ", query: SELECT 1}
  - {name: disabled, enabled: false, database: "`+limit+`", type: multi, columns: {database: gauge}, query: SELECT 1}
  - name: grouped
    database: warehouse
    type: group
    role: replica
    pg_version:
      - {max: 15, query: SELECT 1}
      - {min: 16, query: {file: local.sql}}
    outputs: [{name: child, type: gauge}]
`)
	cfg, err := LoadMetrics(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"", " DB ' = ; ", limit, "warehouse"} {
		for _, major := range []int{15, 16} {
			m, ok := cfg.Metrics[i].ForVersion(major)
			if !ok || m.Database != want {
				t.Errorf("job %d v%d: database = %q, want %q", i, major, m.Database, want)
			}
		}
	}
}

func TestInvalidMetricDatabase(t *testing.T) {
	for _, field := range []string{"", "null", "true", "2", "''", "'  '", "[private]", "{private: value}", `"private\0"`, "'" + strings.Repeat("é", 32) + "'", "private, database: duplicate"} {
		path := writeTemp(t, "metrics: [{name: worker, enabled: false, type: gauge, query: SELECT 1, database: "+field+"}]")
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path, "worker", "database")
		if strings.Contains(err.Error(), "private") {
			t.Errorf("disclosed database: %v", err)
		}
	}
	for _, defs := range []string{
		"type: gauge, pg_version: [{database: private, query: SELECT 1}]",
		"type: group, query: SELECT 1, outputs: [{name: child, type: gauge, database: private}]",
		"type: text, query: {file: q.sql, database: private}",
	} {
		path := writeTemp(t, "metrics: [{name: worker, enabled: false, "+defs+"}]")
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path, "worker", "database")
		if strings.Contains(err.Error(), "private") {
			t.Errorf("disclosed database: %v", err)
		}
	}
}

func TestDatabaseAliasesKeepDiagnosticsPrivate(t *testing.T) {
	for _, fields := range []string{
		"database: &db private, name: *db, type: gauge, query: SELECT 1",
		"name: &db private, database: *db, type: gauge, query: SELECT 1",
		"name: &db private, database: *db, database: other, type: gauge, query: SELECT 1",
		"name: &db private, database: *db, type: gauge, query: SELECT 1, wrong: 1",
		"name: &sql private, database: sales, type: gauge, query: *sql",
		"database: &db private, name: group, query: SELECT 1, type: group, outputs: [{name: *db, type: gauge}]",
	} {
		path := writeTemp(t, "metrics: [{"+fields+"}]")
		_, err := LoadMetrics(path)
		if err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("unsafe alias in %s: %v", fields, err)
		}
	}
	path := writeTemp(t, "metrics: [{name: orders, database: orders, type: gauge, query: SELECT 1}]")
	if _, err := LoadMetrics(path); err != nil {
		t.Fatal(err)
	}
}

func TestMalformedSelectorAliasesStayPrivate(t *testing.T) {
	for _, fields := range []string{
		"pg_version: [{database: &db private_target, query: SELECT 1}], name: *db, type: gauge",
		"pg_version: [{query: {file: local.sql, database: &db private_target}}], name: *db, type: gauge",
		"outputs: [{name: child, type: gauge, database: &db private_target}], name: *db, type: group, query: SELECT 1",
		"query: {file: local.sql, database: &db private_target}, name: *db, type: text",
		"database: [&db private_target], name: *db, type: text, query: SELECT 1",
		"name: &db private_target, type: gauge, database: {bad: *db}, query: SELECT 1",
		"name: &db private_target, type: gauge, database: [*db], query: SELECT 1, wrong: private_value",
		"name: worker, type: gauge, query: {&db private_target: q.sql}, database: *db",
		"name: worker, type: gauge, &db private_target: 1, database: *db, query: SELECT 1",
		"name: worker, type: group, outputs: [{name: child, type: gauge, &db private_target: 1}], database: *db, query: SELECT 1",
		"name: worker, type: gauge, pg_version: [{&sql private_sql: value, query: *sql}]",
		"name: worker, type: gauge, &sql private_sql: value, query: *sql, database: sales",
		"outputs: [{name: child, type: gauge, query: &sql private_sql}], name: *sql, type: group, query: SELECT 1",
	} {
		path := writeTemp(t, "metrics: [{"+fields+"}]")
		_, err := LoadMetrics(path)
		if err == nil || strings.Contains(err.Error(), "private_") || !strings.Contains(err.Error(), path) {
			t.Errorf("unsafe diagnostic for %s: %v", fields, err)
		}
	}
}

func TestDatabaseAliasIdentifiers(t *testing.T) {
	path := writeTemp(t, `metrics:
  - {name: gauge, database: &db sales, type: gauge, query: SELECT 1}
  - name: group
    type: group
    database: *db
    query: SELECT 1
    outputs:
      - {name: data, type: multi, columns: {database: &type gauge, query: *type}}
`)
	cfg, err := LoadMetrics(path)
	if err != nil || cfg.Metrics[1].Database != "sales" || cfg.Metrics[1].Outputs[0].Columns["database"] != MetricTypeGauge {
		t.Fatalf("ordinary database alias or field name rejected: %v", err)
	}
	path = writeTemp(t, "metrics: [{name: worker, type: gauge, query: {filename: test.sql}, database: sales}]")
	_, err = LoadMetrics(path)
	requireStartupError(t, err, path, "worker", "filename")
}

func TestDatabaseKeyAliasesStayPrivate(t *testing.T) {
	for _, tc := range []struct{ label, value string }{
		{"name", "private_target"},
		{"postgres", "{private_target: 1}"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			path := writeTemp(t, `metrics:
  - {name: seed, database: &`+tc.label+` database, type: gauge, query: SELECT 1}
  - {*`+tc.label+` : `+tc.value+`, name: worker, type: gauge, query: SELECT 1, wrong: true}
`)
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "worker", "database", "wrong")
			if strings.Contains(err.Error(), "private_target") {
				t.Errorf("disclosed database through key alias: %v", err)
			}
		})
	}
}

func TestDatabaseCollectionAliasesStayPrivate(t *testing.T) {
	for _, definitions := range []string{
		"{name: worker, type: gauge, query: &q {private_target: 1}}, {name: other, type: text, database: *q, query: SELECT 1}",
		"{name: worker, type: gauge, query: &q {private_target: 1}}, {name: other, type: gauge, pg_version: [{database: *q, query: SELECT 1}]}",
		"{query: {? {database: &db private_target}: 1}, name: *db, type: text}",
		"{name: &db private_target, query: {? {database: *db}: 1}, type: text, wrong: 1, role: master}",
		"&job {name: private_target, type: gauge, query: SELECT 1, private_field: 1}, {name: other, database: *job, type: gauge, query: SELECT 1}",
	} {
		path := writeTemp(t, "metrics: ["+definitions+"]")
		_, err := LoadMetrics(path)
		if err == nil || strings.Contains(err.Error(), "private_") || !strings.Contains(err.Error(), path) {
			t.Errorf("unsafe collection alias diagnostic for %s: %v", definitions, err)
		}
	}
}
