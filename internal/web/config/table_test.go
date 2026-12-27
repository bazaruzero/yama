package config

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestLoadTablePanels(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - {name: Implicit, metric: db.commits, rate: true}
  - {name: Explicit, format: chart, family: waits, chart: line}
  - name: Details
    format: table
    category: " Server "
    description: Database state
    metric:
      - db.commits
      - {name: server_role, display_name: "  Role  "}
      - {name: db.rollbacks}
      - {name: " version ", display_name: Role}
  - {name: Another, format: table, metric: server_role}
  - {name: Single, format: table, metric: [{name: server_role, display_name: Primary}]}
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	graphs := cfg.Graphs
	if len(graphs) != 5 || graphs[0].Table || graphs[1].Table || !graphs[0].Rate || !graphs[1].FamilyLines {
		t.Fatalf("chart defaults or modes changed: %+v", graphs)
	}
	g := graphs[2]
	if !g.Table || g.Name != "Details" || g.Category != "Server" || g.Description != "Database state" ||
		!maps.Equal(g.MetricLabels, map[string]string{"server_role": "Role", " version ": "Role"}) ||
		!slices.Equal(g.Metric, MetricList{"db.commits", "server_role", "db.rollbacks", " version "}) {
		t.Errorf("table lost graph settings or original names: %+v", g)
	}
	if !graphs[3].Table || !slices.Equal(graphs[3].Metric, MetricList{"server_role"}) || len(graphs[3].MetricLabels) != 0 ||
		!graphs[4].Table || graphs[4].MetricLabels["server_role"] != "Primary" {
		t.Errorf("incorrect per-table labels: %+v", graphs[3:])
	}
}

func TestRecordsPanels(t *testing.T) {
	for i, tc := range []struct{ fields, field string }{
		{"metric: work, category: Jobs, description: 'Last snapshot'", ""},
		{"metric: [work]", "metric"},
		{"metric: [work, work2]", "metric"},
		{"metric: {name: work}", "metric"},
		{"metric: null", "metric"},
		{"metric: '  '", "metric"},
		{"metric: work, source: os", "source"},
		{"metric: work, family: null", "family"},
		{"metric: work, unit: secret", "unit"},
		{"metric: work, rate: false", "rate"},
		{"metric: work, chart: null", "chart"},
		{"metric: work, rank: null", "rank"},
		{"metric: work, precision: 2", "precision"},
		{"metric: work, convert: null", "convert"},
		{"metric: work, ratio: null", "ratio"},
		{"metric: work, smoothing_missing: false", "smoothing_missing"},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Progress, format: records, "+tc.fields+"}]")
			cfg, err := LoadGraphs(path)
			if tc.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				g := cfg.Graphs[0]
				if !g.Table || !g.Records || g.OS || g.Category != "Jobs" || g.Description != "Last snapshot" || !slices.Equal(g.Metric, []string{"work"}) {
					t.Errorf("incorrect records settings: %+v", g)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "Progress") || !strings.Contains(err.Error(), tc.field) || strings.Contains(err.Error(), "secret") {
				t.Errorf("expected file, graph and %q without values, got %v", tc.field, err)
			}
		})
	}
}

func TestTableUnknownGraphField(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - {name: First, format: table, metric: server_version}
  - name: "user:SECRET"
    format: table
    metric: server_role
    display_nam: "Role SECRET"
`)
	_, err := LoadGraphs(path)
	if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "graph #2") ||
		!strings.Contains(err.Error(), "display_nam") || strings.Contains(err.Error(), "SECRET") {
		t.Errorf("want file, graph #2 and field without private values, got %v", err)
	}
}

func TestLoadGraphsTableUnit(t *testing.T) {
	for _, tc := range []struct {
		name, value string
	}{
		{"nonempty", "PRIVATE_UNIT"},
		{"empty", `""`},
		{"whitespace", `"   "`},
		{"null", "null"},
		{"wrong type", "[PRIVATE_UNIT]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: State, format: table, metric: role, unit: "+tc.value+"}\n")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) ||
				!strings.Contains(err.Error(), `graph "State"`) || !strings.Contains(err.Error(), "format table cannot use unit") ||
				strings.Contains(err.Error(), "PRIVATE_UNIT") {
				t.Errorf("want file, graph and incompatible unit field without private values, got %v", err)
			}
		})
	}
}

func TestLoadTableErrors(t *testing.T) {
	for i, tc := range []struct{ fields, field string }{
		{"format: null, metric: role", "format"},
		{"format: 1, metric: role", "format"},
		{"format: true, metric: role", "format"},
		{"format: [table], metric: role", "format"},
		{"format: ' table ', metric: role", "format"},
		{"format: other, metric: role, thresholds: null", "format"},
		{"format: table, format: chart, metric: role", "format"},
		{"format: table", "metric"},
		{"format: table, metric: []", "metric"},
		{"format: table, metric: null", "metric"},
		{"format: table, metric: '   '", "metric"},
		{"format: table, metric: {name: role, display_name: Role}", "metric"},
		{"format: table, metric: [role, {name: role, display_name: Other}]", "duplicate metric"},
		{"format: table, metric: [{name: false, display_name: Role}]", "name"},
		{"format: table, metric: [{name: role, display_name: 5}]", "display_name"},
		{"format: table, metric: [{name: role, display_name: null}]", "display_name"},
		{"format: table, metric: [{name: role, display_name: '  '}]", "display_name"},
		{"format: table, metric: [{name: role, display_name: [secret]}]", "display_name"},
		{"format: table, metric: [{name: role, display_name: secret, display_name: Second}]", "display_name"},
		{"format: table, metric: role, display_name: secret", "display_name"},
		{"metric: [{name: role, display_name: secret}]", "display_name"},
		{"format: chart, metric: [{name: role, display_name: secret}]", "display_name"},
		{"format: table, family: waits", "family"},
		{"format: table, metric: role, family: null", "family"},
		{"format: table, metric: role, chart: line", "chart"},
		{"format: table, metric: role, column_chart: false", "column_chart"},
		{"format: table, metric: role, rate: false", "rate"},
		{"format: table, metric: role, transparency: 0", "transparency"},
		{"format: table, metric: role, thresholds: []", "thresholds"},
		{"format: table, metric: role, color_hex: '#123456'", "color_hex"},
		{"format: table, metric: [{name: role, color_hex: '#123456'}]", "color_hex"},
		{"format: table, metric: [{name: role, rate: false}]", "rate"},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: State, "+tc.fields+"}\n")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), tc.field) ||
				(!strings.Contains(err.Error(), "State") && !strings.Contains(err.Error(), "graph #1")) || strings.Contains(err.Error(), "secret") {
				t.Errorf("want file, graph and %q without private data, got %v", tc.field, err)
			}
		})
	}
}
