package config

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestGroupConfig(t *testing.T) {
	for _, tc := range []struct{ name, query, file string }{
		{"inline", "SELECT shared", ""},
		{"file", "{file: shared.sql}", "shared.sql"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeStartupFile(t, filepath.Join(dir, "shared.sql"), "SELECT shared")
			agentPath, metricsPath := startupConfigPaths(t, fmt.Sprintf("sql_dir: %q\n", dir), fmt.Sprintf(`metrics:
  - name: shared
    type: group
    query: %s
    interval: 5s
    query_timeout: 5
    outputs:
      - {name: current, type: gauge}
      - {name: commits, type: counter, changes_only: false}
      - {name: role, type: text, changes_only: true}
      - {name: stats, type: multi, columns: {total: counter, active: gauge}, changes_only: true}
      - {name: "Waits ", type: dynamic, value_type: gauge, changes_only: true}
  - {name: standalone, type: gauge, query: SELECT 1, columns: null}
  - name: disabled
    type: group
    query: {file: missing.sql}
    enabled: false
    outputs: [{name: other, type: dynamic, value_type: counter}]
`, tc.query))
			_, cfg, err := Load(agentPath, metricsPath, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Metrics) != 3 {
				t.Fatalf("got %d jobs, want one per top-level definition", len(cfg.Metrics))
			}
			m, standalone, disabled := cfg.Metrics[0], cfg.Metrics[1], cfg.Metrics[2]
			if m.Name != "shared" || m.Type != MetricTypeGroup || !m.IsEnabled() || m.QueryFile() != tc.file || m.Query != "SELECT shared" ||
				m.EffectiveInterval(time.Minute) != 5*time.Second || m.EffectiveQueryTimeout(time.Second) != 5*time.Second {
				t.Errorf("unexpected group: %+v", m)
			}
			want := []MetricOutput{
				{Name: "current", Type: MetricTypeGauge},
				{Name: "commits", Type: MetricTypeCounter},
				{Name: "role", Type: MetricTypeText, ChangesOnly: true},
				{Name: "stats", Type: MetricTypeMulti, Columns: map[string]MetricType{"total": "counter", "active": "gauge"}, ChangesOnly: true},
				{Name: "Waits ", Type: MetricTypeDynamic, ValueType: "gauge", ChangesOnly: true},
			}
			if !reflect.DeepEqual(m.Outputs, want) {
				t.Errorf("outputs = %+v, want %+v", m.Outputs, want)
			}
			if standalone.Type != MetricTypeGauge || standalone.Query != "SELECT 1" || standalone.Columns != nil || standalone.Outputs != nil {
				t.Errorf("unexpected standalone definition: %+v", standalone)
			}
			if disabled.IsEnabled() || disabled.Query != "" || disabled.EffectiveInterval(time.Minute) != time.Minute ||
				disabled.EffectiveQueryTimeout(time.Second) != time.Second {
				t.Errorf("unexpected disabled group: %+v", disabled)
			}
		})
	}

	t.Run("inherited timeout exceeds disabled group interval", func(t *testing.T) {
		agent, metrics := startupConfigPaths(t, "collector: {query_timeout: 4s}\n", `metrics:
  - {name: shared, type: group, enabled: false, interval: 2, query: SELECT 1, outputs: [{name: a, type: gauge}]}
`)
		_, _, err := Load(agent, metrics, nil)
		requireStartupError(t, err, metrics, "shared", "collector.query_timeout", "4s", "metric interval", "2s")
	})
}

func TestGroupAvailabilityBinding(t *testing.T) {
	const family = "{name: sizes, type: dynamic, value_type: gauge, status_metric: "
	const status = "{name: state, type: text, changes_only: true}"
	for _, tc := range []struct {
		name, outputs string
		valid         bool
	}{
		{"later sibling", family + "state}, " + status, true},
		{"earlier sibling", status + ", " + family + "state}", true},
		{"missing", family + "missing}", false},
		{"outside", family + "other}", false},
		{"self", family + "sizes}", false},
		{"shared", family + "state}, " + status + ", {name: counts, type: dynamic, value_type: counter, status_metric: state}", false},
		{"numeric sibling", family + "state}, {name: state, type: gauge}", false},
		{"blank", family + "'  '}", false},
		{"null", family + "null}", false},
		{"number", family + "2}, {name: '2', type: text}", false},
		{"private alias", family + "*sql}", false},
		{"wrong type", "{name: sizes, type: counter, status_metric: state}, " + status, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - {name: other, type: text, query: SELECT 1}\n  - {name: shared, enabled: false, type: group, query: &sql private_sql, outputs: ["+tc.outputs+"]}\n")
			cfg, err := LoadMetrics(path)
			if tc.valid {
				if err != nil {
					t.Fatal(err)
				}
				for _, out := range cfg.Metrics[1].Outputs {
					if out.Name == "sizes" && out.StatusMetric != "state" {
						t.Fatal("family lost status binding")
					}
				}
				return
			}
			requireStartupError(t, err, path, "shared", "status_metric")
			if strings.Contains(err.Error(), "private_sql") {
				t.Errorf("status error exposed SQL: %v", err)
			}
		})
	}
	path := writeTemp(t, "metrics:\n  - {name: standalone, type: dynamic, value_type: gauge, query: SELECT 1, key_column: k, value_column: v, status_metric: state}\n")
	_, err := LoadMetrics(path)
	requireStartupError(t, err, path, "standalone", "status_metric")
}

func TestGroupOmissionBinding(t *testing.T) {
	const gauge = "{name: skipped, type: gauge, changes_only: true}"
	const family = "{name: sizes, type: dynamic, value_type: gauge, "
	const paired = "member_limit: 256, omitted_metric: skipped}"
	for _, tc := range []struct{ name, outputs, field string }{
		{"later sibling", family + paired + ", " + gauge, ""},
		{"smallest limit", gauge + ", " + family + "member_limit: 1, omitted_metric: skipped}", ""},
		{"shared", family + paired + ", " + gauge + ", {name: hits, type: dynamic, value_type: counter, " + paired, ""},
		{"missing count", family + "member_limit: 1}", "omitted_metric"},
		{"missing limit", family + "omitted_metric: skipped}, " + gauge, "member_limit"},
		{"wrong scope", "{name: size, type: gauge, " + paired + ", " + gauge, "member_limit"},
		{"outside group", family + "member_limit: 1, omitted_metric: other}", "omitted_metric"},
		{"not gauge", family + paired + ", {name: skipped, type: counter, changes_only: true}", "omitted_metric"},
		{"not sparse", family + paired + ", {name: skipped, type: gauge}", "omitted_metric"},
		{"different limits", family + paired + ", " + gauge + ", {name: hits, type: dynamic, value_type: counter, member_limit: 1, omitted_metric: skipped}", "member_limit"},
		{"null reference", family + "member_limit: 1, omitted_metric: null}", "omitted_metric"},
		{"non-string", family + "member_limit: 1, omitted_metric: 1}, {name: '1', type: gauge, changes_only: true}", "omitted_metric"},
		{"blank", family + "member_limit: 1, omitted_metric: '   '}", "omitted_metric"},
		{"private alias", family + "member_limit: 1, omitted_metric: *sql}", "omitted_metric"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, enabled := range []bool{true, false} {
				path := writeTemp(t, fmt.Sprintf(`metrics:
  - {name: other, type: gauge, query: SELECT 1, changes_only: true}
  - {name: shared, enabled: %t, type: group, query: &sql private_sql, outputs: [%s]}
`, enabled, tc.outputs))
				_, err := LoadMetrics(path)
				if tc.field == "" {
					if err != nil {
						t.Fatal(err)
					}
					continue
				}
				requireStartupError(t, err, path, "shared", tc.field)
				if strings.Contains(err.Error(), "private_sql") {
					t.Errorf("exposed SQL: %v", err)
				}
			}
		})
	}
	for _, limit := range []string{"null", "-1", "0", "257", "'1'", "1.0", "[2]", "true"} {
		t.Run(limit, func(t *testing.T) {
			path := writeTemp(t, "metrics: [{name: shared, enabled: false, type: group, query: SELECT 1, outputs: ["+gauge+", "+family+"member_limit: "+limit+", omitted_metric: skipped}]}]")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "shared", "member_limit")
		})
	}
	for _, field := range []string{"member_limit", "omitted_metric"} {
		path := writeTemp(t, "metrics: [{name: standalone, type: dynamic, enabled: false, query: SELECT 1, key_column: k, value_column: v, value_type: gauge, "+field+": null}]")
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path, "standalone", field)
	}
}

func TestGroupConfigRejectsInvalidDefinitions(t *testing.T) {
	const valid = "outputs: [{name: a, type: gauge}]"
	for _, tc := range []struct{ name, fields, want string }{
		{"missing", "", "outputs"},
		{"empty", "outputs: []", "outputs"},
		{"null", "outputs: null", "outputs"},
		{"mapping", "outputs: {a: gauge}", "outputs"},
		{"null output", "outputs: [null]", "outputs"},
		{"scalar output", "outputs: [a]", "outputs"},
		{"unknown field", valid + "\n    unknown_option: 1", "unknown_option"},
		{"duplicate field", valid + "\n    " + valid, "outputs"},
		{"invalid duration", valid + "\n    query_timeout: invalid", "query_timeout"},
		{"changes false", valid + "\n    changes_only: false", "changes_only"},
		{"changes null", valid + "\n    changes_only: null", "changes_only"},
		{"columns", valid + "\n    columns: null", "columns"},
		{"value type", valid + "\n    value_type: counter", "value_type"},
		{"key alias", valid + "\n    key_column: key", "key_column"},
		{"value alias", valid + "\n    value_column: value", "value_column"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: shared\n    type: group\n    query: SELECT 1\n    enabled: false\n    "+tc.fields+"\n")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "shared", tc.want)
		})
	}

	for _, tc := range []struct{ kind, extra string }{
		{"gauge", ""}, {"counter", ""}, {"text", ""}, {"multi", ", columns: {a: gauge}"},
		{"dynamic", ", value_type: gauge, key_column: k, value_column: v"},
	} {
		t.Run(tc.kind+" rejects outputs", func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - {name: legacy, type: "+tc.kind+", query: SELECT 1, outputs: null"+tc.extra+"}\n")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "legacy", "outputs")
		})
	}
}

func TestGroupConfigRejectsInvalidOutputs(t *testing.T) {
	for _, tc := range []struct{ name, fields, want string }{
		{"missing name", "type: gauge", "name"},
		{"blank name", "name: '  ', type: gauge", "name"},
		{"null name", "name: null, type: gauge", "name"},
		{"numeric name", "name: 1, type: gauge", "name"},
		{"missing type", "name: a", "type"},
		{"null type", "name: a, type: null", "type"},
		{"nested group", "name: a, type: group", "type"},
		{"unknown type", "name: a, type: *sql", "type"},
		{"duplicate field", "name: a, type: text, type: gauge", "type"},
		{"null filter", "name: a, type: text, changes_only: null", "changes_only"},
		{"quoted filter", "name: a, type: gauge, changes_only: 'true'", "changes_only"},
		{"invalid filter", "name: a, type: counter, changes_only: 1", "changes_only"},
		{"missing columns", "name: a, type: multi", "columns"},
		{"empty columns", "name: a, type: multi, columns: {}", "columns"},
		{"null columns", "name: a, type: multi, columns: null", "columns"},
		{"sequence columns", "name: a, type: multi, columns: [b]", "columns"},
		{"null child", "name: a, type: multi, columns: {b: null}", "columns"},
		{"null key", "name: a, type: multi, columns: {null: gauge}", "columns"},
		{"duplicate key", "name: a, type: multi, columns: {b: gauge, b: counter}", "columns"},
		{"text child", "name: a, type: multi, columns: {b: text}", "columns"},
		{"scalar columns", "name: a, type: gauge, columns: null", "columns"},
		{"dynamic columns", "name: a, type: dynamic, value_type: gauge, columns: {b: gauge}", "columns"},
		{"missing value type", "name: a, type: dynamic", "value_type"},
		{"null value type", "name: a, type: dynamic, value_type: null", "value_type"},
		{"text value type", "name: a, type: dynamic, value_type: text", "value_type"},
		{"misplaced value type", "name: a, type: text, value_type: null", "value_type"},
		{"valid value type on scalar", "name: a, type: text, value_type: gauge", "value_type"},
		{"empty value type", "name: a, type: text, value_type: ''", "value_type"},
		{"SQL alias as key", "name: a, type: gauge, *sql : true", "outputs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: shared\n    type: group\n    enabled: false\n    query: &sql private_sql\n    outputs: [{"+tc.fields+"}]\n")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "shared", tc.want)
			if strings.Contains(err.Error(), "private_sql") {
				t.Errorf("error exposes SQL: %v", err)
			}
		})
	}
	for _, field := range []string{"query", "enabled", "interval", "query_timeout", "key_column", "value_column", "outputs", "typo"} {
		t.Run(field, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: shared\n    type: group\n    enabled: false\n    query: SELECT 1\n    outputs: [{name: a, type: dynamic, value_type: gauge, "+field+": null}]\n")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "shared", field)
		})
	}
}

func TestGroupConfigParentNameAliases(t *testing.T) {
	for _, tc := range []struct{ name, definitions string }{
		{"invalid outputs", "  - {query: &sql SELECT private_sql, name: *sql, type: group, outputs: []}"},
		{"valid outputs", "  - {query: &sql SELECT private_sql, name: *sql, type: group, outputs: [{name: a, type: gauge}]}"},
		{"merged query with invalid outputs", "  - {<<: {query: &sql SELECT private_sql}, name: *sql, type: group, query: *sql, outputs: []}"},
		{"merged query with valid outputs", "  - {<<: {query: &sql SELECT private_sql}, name: *sql, type: group, query: *sql, outputs: [{name: a, type: gauge}]}"},
		{"another query", `  - {name: other, type: gauge, query: &sql SELECT private_sql}
  - {name: *sql, type: group, query: SELECT 1, outputs: [{name: a, type: gauge}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n"+tc.definitions+"\n")
			_, err := LoadMetrics(path)
			if err != nil && strings.Contains(err.Error(), "private_sql") {
				t.Fatal("group validation exposed the SQL alias")
			}
			requireStartupError(t, err, path, "name")
		})
	}

	t.Run("non-query name alias and shared query", func(t *testing.T) {
		path := writeTemp(t, `metrics:
  - {name: legacy, type: multi, query: &sql SELECT 1, columns: {&label shared: gauge}}
  - {name: *label, type: group, query: *sql, outputs: [{name: a, type: gauge}]}
`)
		cfg, err := LoadMetrics(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Metrics) != 2 || cfg.Metrics[1].Name != "shared" || cfg.Metrics[1].Query != "SELECT 1" {
			t.Fatal("valid aliases did not resolve")
		}
	})
}

func TestGroupConfigNameCollisions(t *testing.T) {
	t.Run("aliased SQL stays private", func(t *testing.T) {
		path := writeTemp(t, `metrics:
  - name: shared
    type: group
    query: &sql SELECT private_sql
    outputs: [{name: *sql, type: gauge}, {name: *sql, type: text}]
`)
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path, "shared", "collides")
		if strings.Contains(err.Error(), "private_sql") {
			t.Errorf("collision exposes SQL: %v", err)
		}
	})
	const group = "  - {name: shared, type: group, query: SELECT 1, enabled: false, outputs: [{name: stats, type: multi, columns: {a.b: gauge}}]}\n"
	for _, tc := range []struct{ name, other, collision string }{
		{"standalone", "name: stats, type: gauge", "stats"},
		{"standalone child", "name: stats.a, type: multi, columns: {b: gauge}", "stats.a.b"},
		{"standalone with child name", "name: stats.a.b, type: text", "stats.a.b"},
		{"group", "name: stats.a.b, type: group, outputs: [{name: other, type: text}]", "stats.a.b"},
		{"output", "name: other, type: group, outputs: [{name: stats.a.b, type: counter}]", "stats.a.b"},
		{"parent", "name: other, type: group, outputs: [{name: shared, type: text}]", "shared"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			other := "  - {query: SELECT 2, " + tc.other + "}\n"
			for _, defs := range []string{group + other, other + group} {
				path := writeTemp(t, "metrics:\n"+defs)
				_, err := LoadMetrics(path)
				requireStartupError(t, err, path, tc.collision, "shared")
			}
		})
	}
	for _, outputs := range []string{
		"{name: conflict, type: gauge}",
		"{name: duplicate, type: gauge}, {name: duplicate, type: text}",
		"{name: a, type: multi, columns: {b: gauge}}, {name: a.b, type: text}",
	} {
		t.Run("within group", func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - {name: conflict, type: group, query: SELECT 1, outputs: ["+outputs+"]}\n")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "conflict", "collides")
		})
	}
}
