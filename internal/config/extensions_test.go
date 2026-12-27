package config

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func extensionList(n int) string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("ext_%d", i)
	}
	return "[" + strings.Join(names, ", ") + "]"
}

func TestMetricExtensions(t *testing.T) {
	limit := strings.Repeat("é", 31) + "x"
	path := writeTemp(t, `metrics:
  - {name: ordinary, type: text, query: SELECT 1}
  - {name: scalar, type: gauge, query: SELECT 1, extensions: &required [MiX, mix, " a ' = ; ", "`+limit+`"]}
  - {name: disabled, type: counter, enabled: false, query: {file: missing.sql}, extensions: `+extensionList(32)+`}
  - name: grouped
    type: group
    role: replica
    extensions: *required
    pg_version:
      - {max: 15, query: SELECT 1}
      - {min: 16, query: {file: local.sql}}
    outputs: [{name: child, type: gauge}]
`)
	cfg, err := LoadMetrics(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Metrics[0].Extensions) != 0 || len(cfg.Metrics[2].Extensions) != 32 {
		t.Error("omitted or maximum list changed")
	}
	for _, i := range []int{1, 3} {
		for _, major := range []int{15, 16} {
			m, ok := cfg.Metrics[i].ForVersion(major)
			if !ok || !slices.Equal(m.Extensions, []string{"MiX", "mix", " a ' = ; ", limit}) {
				t.Errorf("job %d v%d: got extensions %q", i, major, m.Extensions)
			}
		}
	}
}

func TestInvalidMetricExtensions(t *testing.T) {
	for i, field := range []string{
		"", "null", "true", "2", "private", "{private: value}", "[]", "[null]", "[false]", "[2]",
		"['']", "['  ']", "[[private]]", "[{private: value}]", `["private\0"]`,
		"['" + strings.Repeat("é", 32) + "']", "[private, other, private]", extensionList(33),
		"[private], extensions: [other]",
	} {
		t.Run(fmt.Sprintf("case-%d", i), func(t *testing.T) {
			path := writeTemp(t, "metrics: [{name: worker, enabled: false, type: gauge, query: SELECT 1, extensions: "+field+"}]")
			_, err := LoadMetrics(path)
			requireStartupError(t, err, path, "worker", "extensions")
			if strings.Contains(err.Error(), "private") {
				t.Errorf("disclosed extension for %q: %v", field, err)
			}
		})
	}
	for _, defs := range []string{
		"type: gauge, pg_version: [{extensions: [private], query: SELECT 1}]",
		"type: group, query: SELECT 1, outputs: [{name: child, type: gauge, extensions: [private]}]",
		"type: text, query: {file: q.sql, extensions: [private]}",
	} {
		path := writeTemp(t, "metrics: [{name: worker, enabled: false, "+defs+"}]")
		_, err := LoadMetrics(path)
		requireStartupError(t, err, path, "worker", "extensions")
		if strings.Contains(err.Error(), "private") {
			t.Errorf("disclosed extension: %v", err)
		}
	}
}

func TestExtensionAliasesStayPrivate(t *testing.T) {
	for _, defs := range []string{
		"name: &sql private_sql, type: gauge, query: *sql, extensions: [ext]",
		"name: &ext private_ext, type: gauge, query: SELECT 1, extensions: [*ext]",
		"name: &ext private_ext, type: gauge, query: SELECT 1, extensions: [*ext], bad: true",
		"extensions: [&ext private_ext], type: group, name: group, query: SELECT 1, outputs: [{name: *ext, type: gauge}]",
		"pg_version: [{extensions: [&ext private_ext], query: SELECT 1}], name: *ext, type: gauge",
		"name: &ext private_ext, extensions: {bad: *ext}, type: text, query: SELECT 1",
	} {
		path := writeTemp(t, "metrics: [{"+defs+"}]")
		_, err := LoadMetrics(path)
		if err == nil || strings.Contains(err.Error(), "private_") || !strings.Contains(err.Error(), path) {
			t.Errorf("unsafe diagnostic for %s: %v", defs, err)
		}
	}
}
