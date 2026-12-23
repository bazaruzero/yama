package config

import (
	"fmt"
	"strings"
	"testing"
)

func TestMetricRole(t *testing.T) {
	for field, want := range map[string]MetricRole{
		"": RoleAny, ", role: master": RoleMaster, ", role: replica": RoleReplica,
		", role: any": RoleAny, ", role: *value": RoleMaster,
	} {
		agent, metrics := startupConfigPaths(t, "", "metrics: [{name: &value master, type: multi, columns: {role: gauge}, query: SELECT 1"+field+"}]")
		_, cfg, err := Load(agent, metrics, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.Metrics[0].Role; got != want {
			t.Errorf("field %q: got role %q, want %q", field, got, want)
		}
	}
}

func TestInvalidMetricRole(t *testing.T) {
	for _, field := range []string{"role: primary", "role: Master", "role: ' master'", "role: ''", "role: null", "role: true", "role: [master]", "role: 2", "role: *sql", "role: master, role: any"} {
		t.Run(field, func(t *testing.T) {
			agent, metrics := startupConfigPaths(t, "", "metrics: [{name: job, type: gauge, enabled: false, query: &sql SELECT-private, "+field+"}]")
			_, _, err := Load(agent, metrics, nil)
			requireStartupError(t, err, metrics, "job", "role")
			if err != nil && strings.Contains(err.Error(), "SELECT-private") {
				t.Errorf("diagnostic exposed the SQL: %v", err)
			}
		})
	}
	for _, fields := range []string{
		"type: gauge, query: {file: missing.sql, role: any}",
		"type: group, query: SELECT 1, outputs: [{name: child, type: gauge, role: any}]",
	} {
		agent, metrics := startupConfigPaths(t, "", "metrics: [{name: parent, enabled: false, "+fields+"}]")
		_, _, err := Load(agent, metrics, nil)
		requireStartupError(t, err, metrics, "parent", "role")
	}
}

func TestRoleGroupSQLFile(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		agent, metrics := startupConfigPaths(t, "", fmt.Sprintf("metrics: [{name: parent, enabled: %t, type: group, role: replica, query: {file: missing.sql}, outputs: [{name: value, type: multi, columns: {role: counter}}]}]", enabled))
		_, _, err := Load(agent, metrics, nil)
		if enabled {
			requireStartupError(t, err, "missing.sql")
		} else if err != nil {
			t.Fatal(err)
		}
	}
}

func TestDuplicateRoleIdentifiesParent(t *testing.T) {
	for _, duplicate := range []string{"role", "*key"} {
		agent, metrics := startupConfigPaths(t, "", `metrics:
  - name: &job "worker jobs"
    type: gauge
    enabled: false
    query: SELECT 1
    &key role: master
    `+duplicate+": replica\n")
		_, _, err := Load(agent, metrics, nil)
		requireStartupError(t, err, metrics, "worker jobs", "role")
	}
}

func TestSelectorSQLAliasesStayPrivate(t *testing.T) {
	for _, tc := range []struct{ name, defs, parent, field string }{
		{"role name", "{name: &sql SELECT private, type: gauge, role: master, query: *sql}", "#1", "name"},
		{"variant column", "{name: job, type: multi, pg_version: [{query: &sql SELECT 1 AS ok /*private*/}], columns: {*sql : gauge}}", "job", "columns"},
		{"explicit any", "{name: job, type: multi, role: any, query: &sql SELECT private, columns: {*sql : counter}}", "job", "columns"},
		{"dynamic key", "{name: job, type: dynamic, role: master, query: &sql SELECT private, value_type: gauge, key_column: *sql, value_column: v}", "job", "key_column"},
		{"dynamic value", "{name: job, type: dynamic, pg_version: [{query: &sql SELECT private}], value_type: gauge, key_column: k, value_column: *sql}", "job", "value_column"},
		{"malformed column", "{name: job, type: multi, role: master, columns: {&sql private: invalid}, query: *sql}", "job", "column"},
		{"role SQL in other job", "{name: job, type: gauge, role: replica, query: &sql SELECT private}, {name: *sql, type: gauge, query: SELECT 1}", "#2", "name"},
		{"other SQL in role job", "{name: job, type: gauge, query: &sql SELECT private}, {name: *sql, type: gauge, role: master, query: SELECT 1}", "#2", "name"},
		{"group output", "{name: job, type: group, role: replica, query: &sql SELECT private, outputs: [{name: *sql, type: gauge}]}", "job", "outputs[0].name"},
		{"group column", "{name: job, type: group, role: master, query: &sql SELECT private, outputs: [{name: child, type: multi, columns: {*sql : gauge}}]}", "job", "outputs[0].columns"},
		{"file", "{name: job, type: gauge, query: &sql private.sql}, {name: other, role: master, type: gauge, query: {file: *sql}}", "other", "query.file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics: ["+tc.defs+"]")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, tc.parent, tc.field)
			if strings.Contains(err.Error(), "private") {
				t.Errorf("SQL disclosed: %v", err)
			}
		})
	}
}

func TestRoleErrorsKeepSQLPrivate(t *testing.T) {
	for _, defs := range []string{
		"  - {name: other, type: gauge, query: &sql SELECT private_text}\n  - {name: *sql, type: gauge, query: {role: any}}",
		"  - name: &job SELECT private_text\n    type: gauge\n    query: *job\n    role: replica\n    role: master",
		"  - name: &job private_text\n    type: gauge\n    query: *job\n    role: replica\n    role: master",
	} {
		agent, metrics := startupConfigPaths(t, "", "metrics:\n"+defs+"\n")
		_, _, err := Load(agent, metrics, nil)
		requireStartupError(t, err, metrics, "role")
		if err != nil && strings.Contains(err.Error(), "private_text") {
			t.Errorf("role diagnostic exposed SQL: %v", err)
		}
	}
}
