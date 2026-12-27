package config

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestChangesOnly(t *testing.T) {
	for _, metric := range []struct{ kind, fields string }{
		{kind: "counter"},
		{kind: "gauge"},
		{kind: "text"},
		{kind: "multi", fields: "    columns: {reading: gauge}\n"},
		{kind: "dynamic", fields: "    value_type: counter\n    key_column: category\n    value_column: reading\n"},
	} {
		for _, option := range []struct {
			name, line string
			want       bool
		}{
			{name: "omitted"},
			{name: "false", line: "    changes_only: false\n"},
			{name: "true", line: "    changes_only: true\n", want: true},
		} {
			t.Run(metric.kind+"/"+option.name, func(t *testing.T) {
				path := writeTemp(t, fmt.Sprintf("metrics:\n  - name: reading\n    type: %s\n    query: SELECT 1\n%s%s", metric.kind, metric.fields, option.line))
				cfg, err := LoadMetrics(path)
				if err != nil {
					t.Fatal(err)
				}
				m := cfg.Metrics[0]
				if m.ChangesOnly != option.want {
					t.Errorf("changes_only = %t, want %t", m.ChangesOnly, option.want)
				}
				if !m.IsEnabled() || m.EffectiveInterval(time.Minute) != time.Minute || m.EffectiveQueryTimeout(time.Second) != time.Second {
					t.Errorf("unexpected metric defaults: %+v", m)
				}
			})
		}
	}
}

func TestChangesOnlyRejectsInvalidValuesOnDisabledMetrics(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"empty", ""}, {"null", "null"}, {"string", `"true"`}, {"legacy boolean", "yes"},
		{"integer", "1"}, {"float", "0.0"}, {"sequence", "[true]"}, {"mapping", "{value: false}"},
		{"alias to SQL", "*sql"}, {"malformed boolean tag", "!!bool yes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: disabled\n    type: gauge\n    enabled: false\n    query: &sql SELECT private_sql_value\n    changes_only: "+tc.value+"\n")
			_, err := LoadMetrics(path)
			assertDynamicMetricFieldError(t, err, path, "disabled", "changes_only")
			if err != nil && strings.Contains(err.Error(), "private_sql_value") {
				t.Errorf("error exposes SQL: %v", err)
			}
		})
	}
}

func TestTextMetricQueryForms(t *testing.T) {
	for _, tc := range []struct{ name, declaration, inline, filename string }{
		{"inline", `"SELECT ' Replica '"`, "SELECT ' Replica '", ""},
		{"file", "{file: state.sql}", "", "state.sql"},
		{"inline ending in sql", "state.sql", "state.sql", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: state\n    type: text\n    changes_only: true\n    query: "+tc.declaration+"\n")
			cfg, err := LoadMetrics(path)
			if err != nil {
				t.Fatal(err)
			}
			m := cfg.Metrics[0]
			if m.Type != MetricTypeText || m.Query != tc.inline || m.QueryFile() != tc.filename {
				t.Errorf("type = %q, inline query = %q, file = %q", m.Type, m.Query, m.QueryFile())
			}
		})
	}
}

func TestTextMetricRejectsTypeSpecificFields(t *testing.T) {
	for _, tc := range []struct{ field, value string }{
		{"columns", "{reading: gauge}"}, {"columns", "{}"}, {"columns", "null"},
		{"value_type", "gauge"}, {"key_column", "null"}, {"value_column", "reading"},
	} {
		t.Run(tc.field+"/"+tc.value, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: state\n    type: text\n    query: SELECT 1\n    "+tc.field+": "+tc.value+"\n")
			_, err := LoadMetrics(path)
			assertDynamicMetricFieldError(t, err, path, "state", tc.field)
		})
	}
}

func TestTextMetricRejectedAsNumericSubtype(t *testing.T) {
	for _, tc := range []struct{ kind, fields, wantField string }{
		{"multi", "    columns: {reading: text}\n", `column "reading"`},
		{"dynamic", "    value_type: text\n    key_column: category\n    value_column: reading\n", "value_type"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			path := writeTemp(t, "metrics:\n  - name: invalid\n    type: "+tc.kind+"\n    query: SELECT 1\n"+tc.fields)
			_, err := LoadMetrics(path)
			assertDynamicMetricFieldError(t, err, path, "invalid", tc.wantField)
		})
	}
}
