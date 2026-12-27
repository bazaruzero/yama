package config

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func TestLoadDynamicMetrics(t *testing.T) {
	for _, valueType := range []dynamic.ValueType{dynamic.Gauge, dynamic.Counter} {
		t.Run(string(valueType), func(t *testing.T) {
			path := writeTemp(t, fmt.Sprintf(`metrics:
  - name: Wait.Activité
    type: dynamic
    value_type: %s
    key_column: " Alias "
    value_column: "Alias"
    query: SELECT 1
    interval: 5s
    query_timeout: 2s
`, valueType))
			cfg, err := LoadMetrics(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Metrics) != 1 {
				t.Fatalf("metrics = %v, want one definition", cfg.Metrics)
			}
			m := cfg.Metrics[0]
			if m.Name != "Wait.Activité" || m.Type != MetricTypeDynamic || m.ValueType != valueType ||
				m.KeyColumn != " Alias " || m.ValueColumn != "Alias" || m.Query != "SELECT 1" {
				t.Errorf("unexpected dynamic definition: %+v", m)
			}
			if m.EffectiveInterval(time.Minute) != 5*time.Second || m.EffectiveQueryTimeout(time.Minute) != 2*time.Second {
				t.Errorf("metric timings changed: %+v", m)
			}
		})
	}
}

func TestLoadDynamicMetricsRejectsInvalidDefinitions(t *testing.T) {
	tests := []struct {
		name, fields, wantField string
	}{
		{"missing value type", "key_column: category\n    value_column: reading", "value_type"},
		{"unknown value type", "value_type: multi\n    key_column: category\n    value_column: reading", "value_type"},
		{"null value type", "value_type: null\n    key_column: category\n    value_column: reading", "value_type"},
		{"missing key", "value_type: gauge\n    value_column: reading", "key_column"},
		{"blank key", "value_type: gauge\n    key_column: \" \\t \"\n    value_column: reading", "key_column"},
		{"missing value", "value_type: gauge\n    key_column: category", "value_column"},
		{"null value", "value_type: gauge\n    key_column: category\n    value_column: null", "value_column"},
		{"blank value", "value_type: gauge\n    key_column: category\n    value_column: ''", "value_column"},
		{"mapping instead of alias", "value_type: gauge\n    key_column: {bad: name}\n    value_column: reading", "key_column"},
		{"identical aliases", "value_type: gauge\n    key_column: exact\n    value_column: exact", "value_column"},
		{"multi columns", "value_type: gauge\n    key_column: category\n    value_column: reading\n    columns: {reading: gauge}", "columns"},
		{"empty columns", "value_type: gauge\n    key_column: category\n    value_column: reading\n    columns: {}", "columns"},
		{"null columns", "value_type: gauge\n    key_column: category\n    value_column: reading\n    columns: null", "columns"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: family\n    query: SELECT 1\n    type: dynamic\n    "+tc.fields+"\n")
			_, err := LoadMetrics(path)
			assertDynamicMetricFieldError(t, err, path, "family", tc.wantField)
		})
	}
}

func TestLoadDynamicMetricsRejectsReservedFieldsOnOtherTypes(t *testing.T) {
	for _, metricType := range []string{"gauge", "counter", "multi"} {
		fields := ""
		if metricType == "multi" {
			fields = "    columns: {reading: gauge}\n"
		}
		for _, field := range []string{"value_type", "key_column", "value_column"} {
			for _, value := range []string{"gauge", "''", "null", "{wrong: shape}"} {
				t.Run(metricType+"/"+field+"/"+value, func(t *testing.T) {
					path := writeTemp(t, fmt.Sprintf("metrics:\n  - name: ordinary\n    query: SELECT 1\n    type: %s\n%s    %s: %s\n", metricType, fields, field, value))
					_, err := LoadMetrics(path)
					assertDynamicMetricFieldError(t, err, path, "ordinary", field)
				})
			}
		}
	}

	t.Run("inherited null", func(t *testing.T) {
		path := writeTemp(t, `metrics:
  - &dynamic
    name: family
    type: dynamic
    query: SELECT 1
    value_type: gauge
    key_column: category
    value_column: reading
  - <<: *dynamic
    name: inherited
    type: gauge
    value_type: null
`)
		_, err := LoadMetrics(path)
		assertDynamicMetricFieldError(t, err, path, "inherited", "value_type")
	})
}

func assertDynamicMetricFieldError(t *testing.T, err error, path, name, field string) {
	t.Helper()
	if err == nil {
		t.Errorf("expected error about %q on metric %q in %q", field, name, path)
		return
	}
	_, message, ok := strings.Cut(err.Error(), fmt.Sprintf("%q:", path))
	if !ok || !strings.Contains(message, fmt.Sprintf("metric %q", name)) || !strings.Contains(message, field) {
		t.Errorf("expected file, metric and %q in error, got %v", field, err)
	}
}

func TestLoadDynamicMetricsRejectsMultiChildNameCollision(t *testing.T) {
	path := writeTemp(t, `metrics:
  - name: db_stats
    type: multi
    query: SELECT 1
    columns: {commits: counter}
  - name: db_stats.commits
    type: dynamic
    value_type: counter
    key_column: category
    value_column: reading
    query: SELECT 2
`)
	_, err := LoadMetrics(path)
	if err == nil || !strings.Contains(err.Error(), "collides") || !strings.Contains(err.Error(), "db_stats.commits") {
		t.Errorf("expected a collision on the dynamic family name, got %v", err)
	}
}
