package config

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadGraphsDeclaredCategories(t *testing.T) {
	for _, tc := range []struct {
		declaration string
		want        []string
	}{
		{"", nil},
		{"categories: []", nil},
		{`categories: [" WAL ", I/O, wal]`, []string{"WAL", "I/O", "wal"}},
		{`categories: ["  Work  queues  "]`, []string{"Work  queues"}},
	} {
		path := writeConfig(t, "graphs.yaml", tc.declaration+"\ngraphs: []")
		cfg, err := LoadGraphs(path)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cfg.Categories, tc.want) {
			t.Errorf("categories = %q, want %q", cfg.Categories, tc.want)
		}
		if len(cfg.Graphs) != 0 {
			t.Fatalf("unexpected graphs: %v", cfg.Graphs)
		}
	}
}

func TestLoadGraphsRejectsInvalidCategories(t *testing.T) {
	for _, tc := range []struct{ value, field string }{
		{"null", "categories must be a sequence"},
		{"private", "categories must be a sequence"},
		{"{private: 1}", "categories must be a sequence"},
		{"[valid, '  ']", "categories entry 2"},
		{"[valid, 76319]", "categories entry 2"},
		{"[valid, {private: 1}]", "categories entry 2"},
		{"[private, ' private ']", "categories entry 2"},
	} {
		path := writeConfig(t, "graphs.yaml", "categories: "+tc.value+"\ngraphs: []")
		_, err := LoadGraphs(path)
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) ||
			!strings.Contains(err.Error(), tc.field) || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), "76319") {
			t.Errorf("expected safe error naming file and %q, got %v", tc.field, err)
		}
	}
}

func TestLoadSystemDefaults(t *testing.T) {
	path := writeConfig(t, "webui.yaml", "agent:\n  host: \"pgbox\"\n")
	cfg, err := LoadSystem(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Agent.Host != "pgbox" {
		t.Errorf("host = %q, want pgbox", cfg.Agent.Host)
	}
	if cfg.Agent.Port != 19260 {
		t.Errorf("port = %d, want 19260", cfg.Agent.Port)
	}
	if got := cfg.Agent.EffectiveTimeout(); got != 5*time.Second {
		t.Errorf("timeout = %s, want 5s", got)
	}
	if cfg.UI.Listen != ":19269" {
		t.Errorf("listen = %q, want :19269", cfg.UI.Listen)
	}
	if got := cfg.Refresh.EffectiveInterval(); got != 5*time.Second {
		t.Errorf("interval = %s, want 5s", got)
	}
}

func TestLoadSystemFullySpecified(t *testing.T) {
	path := writeConfig(t, "webui.yaml", `
agent:
  host: "192.168.1.20"
  port: 9000
  timeout: 2s
ui:
  listen: "127.0.0.1:9999"
refresh:
  interval: 30s
`)
	cfg, err := LoadSystem(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Agent.Host != "192.168.1.20" || cfg.Agent.Port != 9000 {
		t.Errorf("agent = %s:%d", cfg.Agent.Host, cfg.Agent.Port)
	}
	if got := cfg.Agent.EffectiveTimeout(); got != 2*time.Second {
		t.Errorf("timeout = %s, want 2s", got)
	}
	if cfg.UI.Listen != "127.0.0.1:9999" {
		t.Errorf("listen = %q", cfg.UI.Listen)
	}
	if got := cfg.Refresh.EffectiveInterval(); got != 30*time.Second {
		t.Errorf("interval = %s, want 30s", got)
	}
}

func TestLoadSystemRejections(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "zero interval",
			content: "refresh:\n  interval: 0s\n",
			wantErr: "refresh.interval",
		},
		{
			name:    "negative interval",
			content: "refresh:\n  interval: -3s\n",
			wantErr: "refresh.interval",
		},
		{
			name:    "zero timeout",
			content: "agent:\n  timeout: 0s\n",
			wantErr: "agent.timeout",
		},
		{
			name:    "negative timeout",
			content: "agent:\n  timeout: -1s\n",
			wantErr: "agent.timeout",
		},
		{
			name:    "unknown field",
			content: "agentx:\n  host: \"a\"\n",
			wantErr: "agentx",
		},
		{
			name:    "malformed yaml",
			content: "agent: [unclosed\n",
			wantErr: "parse system config",
		},
		{
			name:    "unparseable duration",
			content: "refresh:\n  interval: fast\n",
			wantErr: "invalid duration",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, "webui.yaml", tt.content)
			_, err := LoadSystem(path)
			if err == nil {
				t.Fatalf("LoadSystem succeeded, want error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
			}
			if !strings.Contains(err.Error(), strconv.Quote(path)) {
				t.Errorf("error = %q, want it to name the file %q", err, path)
			}
		})
	}
}

func TestLoadSystemMissingFile(t *testing.T) {
	_, err := LoadSystem(filepath.Join(t.TempDir(), "nope.yaml"))
	if err == nil {
		t.Fatal("want error for missing file")
	}
}

func TestLoadGraphsExample(t *testing.T) {
	cfg, err := LoadGraphs("../../../configs/graphs.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Graphs) == 0 || cfg.Graphs[0].StackedArea || cfg.Graphs[0].ColumnChart {
		t.Fatalf("expected the default line chart in the example, got %+v", cfg.Graphs)
	}
}

func TestLoadGraphsAllFields(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: "Connectivity"
    metric: select_1
    description: "SELECT 1 check"
  - name: "Connections"
    metric: pg_connections
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Graphs) != 2 {
		t.Fatalf("graphs = %d, want 2", len(cfg.Graphs))
	}
	g := cfg.Graphs[0]
	if g.Name != "Connectivity" || len(g.Metric) != 1 || g.Metric[0] != "select_1" || g.Description != "SELECT 1 check" {
		t.Errorf("graph[0] = %+v", g)
	}
	if cfg.Graphs[1].Description != "" {
		t.Errorf("graph[1].description = %q, want empty default", cfg.Graphs[1].Description)
	}
}

func TestLoadGraphsUnit(t *testing.T) {
	for _, tc := range []struct {
		name, metricUnit, familyUnit, metricWant, familyWant string
	}{
		{"independent labels", `, unit: "%"`, `, unit: "  calls/second  "`, "%", "calls/second"},
		{"free text", `, unit: "  Bytes  & <items>  "`, `, unit: 'false'`, "Bytes  & <items>", "false"},
		{"omitted", "", "", "", ""},
		{"empty", `, unit: ""`, `, unit: ""`, "", ""},
		{"whitespace", `, unit: " \t "`, `, unit: "   "`, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n"+
				"  - {name: Metric, metric: utilization"+tc.metricUnit+"}\n"+
				"  - {name: Family, family: events"+tc.familyUnit+"}\n")
			cfg, err := LoadGraphs(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Graphs) != 2 {
				t.Fatalf("got %d graphs, want 2", len(cfg.Graphs))
			}
			if got := cfg.Graphs[0].Unit; got != tc.metricWant {
				t.Errorf("metric unit = %q, want %q", got, tc.metricWant)
			}
			if got := cfg.Graphs[1].Unit; got != tc.familyWant {
				t.Errorf("family unit = %q, want %q", got, tc.familyWant)
			}
		})
	}
}

func TestLoadGraphsUnitRejections(t *testing.T) {
	for _, tc := range []struct {
		name, value string
	}{
		{"integer", "8675309"},
		{"fraction", "88.125"},
		{"boolean", "true"},
		{"null", "null"},
		{"empty value", ""},
		{"sequence", "[PRIVATE_UNIT]"},
		{"mapping", "{key: PRIVATE_UNIT}"},
		{"tagged scalar", "!!int PRIVATE_UNIT"},
		{"tagged collection", "!!str [PRIVATE_UNIT]"},
	} {
		for _, graph := range []struct{ name, field string }{
			{"metric", "metric: utilization"}, {"family", "family: events"},
		} {
			t.Run(tc.name+"/"+graph.name, func(t *testing.T) {
				path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Activity\n    "+graph.field+"\n    unit: "+tc.value+"\n")
				_, err := LoadGraphs(path)
				if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) ||
					!strings.Contains(err.Error(), `graph "Activity"`) || !strings.Contains(err.Error(), "unit must be a string") {
					t.Errorf("want file, graph and string validation without private values, got %v", err)
					return
				}
				diagnostic := strings.ReplaceAll(err.Error(), strconv.Quote(path), "")
				if (tc.value != "" && strings.Contains(diagnostic, tc.value)) || strings.Contains(diagnostic, "PRIVATE_UNIT") {
					t.Errorf("error exposes supplied unit: %v", err)
				}
			})
		}
	}
}

func TestLoadGraphsMisplacedUnit(t *testing.T) {
	for _, tc := range []struct {
		name, fields, location string
	}{
		{"metric", "metric: [utilization, {name: sessions, unit: PRIVATE_UNIT}]", "metric entry 2"},
		{"threshold", "metric: utilization, thresholds: [{value: 80, unit: PRIVATE_UNIT}]", "thresholds entry 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: Activity, "+tc.fields+"}\n")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) ||
				!strings.Contains(err.Error(), `graph "Activity"`) || !strings.Contains(err.Error(), tc.location) ||
				!strings.Contains(err.Error(), `unknown field "unit"`) || strings.Contains(err.Error(), "PRIVATE_UNIT") {
				t.Errorf("want file, graph, entry and unit field without private values, got %v", err)
			}
		})
	}
}

func TestLoadGraphsUnsafeNameUnit(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - {name: First, metric: utilization}
  - {name: "user:PRIVATE_NAME", metric: utilization, unit: [PRIVATE_UNIT]}
`)
	_, err := LoadGraphs(path)
	if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) ||
		!strings.Contains(err.Error(), "graph #2") || !strings.Contains(err.Error(), "unit must be a string") ||
		strings.Contains(err.Error(), "PRIVATE_") {
		t.Errorf("want file, graph index and unit field without private values, got %v", err)
	}
}

func TestLoadGraphsCategory(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - {name: A, metric: count}
  - {name: B, family: waits, category: "   "}
  - {name: C, metric: count, category: " Sessions  & IO "}
  - {name: D, family: waits, category: "Sessions  & IO"}
  - {name: E, metric: count, category: "sessions  & IO"}
  - {name: F, family: waits, category: Default}
  - {name: G, metric: count, category: ""}
  - {name: H, metric: count, category: no}
  - {name: I, metric: count, format: table, category: " no "}
  - {name: J, family: waits, category: 'no'}
  - {name: K, family: waits, category: No}
  - {name: L, metric: count, category: NO}
  - {name: M, metric: count, category: " false "}
  - {name: N, metric: count, category: false}
  - {name: O, metric: count, format: table, category: &outside False}
  - {name: P, family: waits, category: *outside}
  - {name: Q, family: waits, category: FALSE}
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		category  string
		ungrouped bool
	}{
		{"", false}, {"", false}, {"Sessions  & IO", false}, {"Sessions  & IO", false}, {"sessions  & IO", false},
		{"Default", false}, {"", false}, {"no", false}, {"no", false}, {"no", false}, {"No", false}, {"NO", false},
		{"false", false}, {"", true}, {"", true}, {"", true}, {"", true},
	}
	if len(cfg.Graphs) != len(want) || cfg.Graphs[3].Family != "waits" || !slices.Equal(cfg.Graphs[2].Metric, MetricList{"count"}) {
		t.Fatalf("categories changed configured graphs: %+v", cfg.Graphs)
	}
	for i, g := range cfg.Graphs {
		if g.Category != want[i].category || g.Ungrouped != want[i].ungrouped {
			t.Errorf("graph %s category = %q, ungrouped = %t, want %+v", g.Name, g.Category, g.Ungrouped, want[i])
		}
	}
}

func TestLoadGraphsCategoryRejections(t *testing.T) {
	for _, value := range []string{"42", "true", "!!bool invalid", "null", "~", "[IO]", "{key: IO}"} {
		t.Run(value, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Sessions\n    family: waits\n    category: "+value+"\n")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), "graphs.yaml") ||
				!strings.Contains(err.Error(), "Sessions") || !strings.Contains(err.Error(), "category") {
				t.Fatalf("expected file, graph and category diagnostic, got %v", err)
			}
		})
	}
}

func TestLoadGraphsCategoryDoesNotScopeNames(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - {name: A, metric: count, category: Stats}
  - {name: A, family: waits, category: Sessions}
`)
	if _, err := LoadGraphs(path); err == nil || !strings.Contains(err.Error(), `duplicate graph name "A"`) {
		t.Fatalf("expected duplicate graph error across categories, got %v", err)
	}
}

func TestLoadGraphsMetricList(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name: "list of two preserves order",
			content: `
graphs:
  - name: "DB"
    metric: [db_stats.commits, db_stats.reads]
`,
			want: []string{"db_stats.commits", "db_stats.reads"},
		},
		{
			name: "single-entry list behaves like scalar",
			content: `
graphs:
  - name: "DB"
    metric: [select_1]
`,
			want: []string{"select_1"},
		},
		{
			name: "mixed series freely",
			content: `
graphs:
  - name: "Mixed"
    metric:
      - db_stats.commits
      - uptime_seconds
`,
			want: []string{"db_stats.commits", "uptime_seconds"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", tt.content)
			cfg, err := LoadGraphs(path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(cfg.Graphs) != 1 {
				t.Fatalf("graphs = %d, want 1", len(cfg.Graphs))
			}
			got := cfg.Graphs[0].Metric
			if len(got) != len(tt.want) {
				t.Fatalf("metric = %v, want %v", got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("metric[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestLoadGraphsMetricColors(t *testing.T) {
	tests := []struct {
		name    string
		fields  string
		metrics []string
		colors  map[string]string
	}{
		{
			name:    "scalar override",
			fields:  "metric: active_sessions\n    color_hex: \"#3EA31C\"",
			metrics: []string{"active_sessions"},
			colors:  map[string]string{"active_sessions": "#3EA31C"},
		},
		{
			name:    "mixed list preserves order",
			fields:  "metric: [{name: db_stats.commits, color_hex: '#3ea31c'}, db_stats.rollbacks]",
			metrics: []string{"db_stats.commits", "db_stats.rollbacks"},
			colors:  map[string]string{"db_stats.commits": "#3ea31c"},
		},
		{
			name:    "one object with override",
			fields:  "metric: [{name: db_stats.commits, color_hex: '#aBcDeF'}]",
			metrics: []string{"db_stats.commits"},
			colors:  map[string]string{"db_stats.commits": "#aBcDeF"},
		},
		{
			name:    "object with only name",
			fields:  "metric: [{name: active_sessions}]",
			metrics: []string{"active_sessions"},
		},
		{
			name:    "scalar metric alias",
			fields:  "description: &series active_sessions\n    metric: *series\n    color_hex: '#3EA31C'",
			metrics: []string{"active_sessions"},
			colors:  map[string]string{"active_sessions": "#3EA31C"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Activity\n    "+tt.fields+"\n")
			cfg, err := LoadGraphs(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Graphs) != 1 {
				t.Fatalf("graphs = %d, want 1", len(cfg.Graphs))
			}
			if got := cfg.Graphs[0].Metric; !slices.Equal(got, tt.metrics) {
				t.Errorf("metric = %v, want %v", got, tt.metrics)
			}
			if got := cfg.Graphs[0].MetricColors; !maps.Equal(got, tt.colors) {
				t.Errorf("metric colors = %v, want %v", got, tt.colors)
			}
		})
	}
}

func TestLoadGraphsMetricListAlias(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: Transactions
    metric: &transactions
      - {name: db_stats.commits, color_hex: '#3ea31c'}
      - {name: db_stats.rollbacks, color_hex: '#304090'}
  - name: Alias
    metric: *transactions
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Graphs) != 2 {
		t.Fatalf("graphs = %d, want 2", len(cfg.Graphs))
	}
	graph := cfg.Graphs[1]
	wantMetrics := []string{"db_stats.commits", "db_stats.rollbacks"}
	if !slices.Equal(graph.Metric, wantMetrics) {
		t.Errorf("metric = %v, want %v", graph.Metric, wantMetrics)
	}
	wantColors := map[string]string{"db_stats.commits": "#3ea31c", "db_stats.rollbacks": "#304090"}
	if !maps.Equal(graph.MetricColors, wantColors) {
		t.Errorf("metric colors = %v, want %v", graph.MetricColors, wantColors)
	}
}

func TestLoadGraphsMetricColorRejections(t *testing.T) {
	tests := []struct {
		name   string
		fields string
		want   string
		detail string
	}{
		{"null scalar color", "metric: m1\n    color_hex: null", "color_hex", "six hexadecimal digits"},
		{"implicit null scalar color", "metric: m1\n    color_hex: #123456", "color_hex", "six hexadecimal digits"},
		{"numeric scalar color", "metric: m1\n    color_hex: 123456", "color_hex", "six hexadecimal digits"},
		{"short scalar color", "metric: m1\n    color_hex: '#123'", "color_hex", "six hexadecimal digits"},
		{"scalar color with alpha", "metric: m1\n    color_hex: '#12345678'", "color_hex", "six hexadecimal digits"},
		{"malformed scalar color", "metric: m1\n    color_hex: '#12345G'", "color_hex", "six hexadecimal digits"},
		{"scalar color without hash", "metric: m1\n    color_hex: '123456'", "color_hex", "six hexadecimal digits"},
		{"scalar color with whitespace", "metric: m1\n    color_hex: '#123456 '", "color_hex", "six hexadecimal digits"},
		{"family color", "family: counters\n    color_hex: '#123456'", "color_hex", "scalar metric"},
		{"single-entry list color", "metric: [m1]\n    color_hex: '#123456'", "color_hex", "scalar metric"},
		{"multi-entry list color", "metric: [m1, m2]\n    color_hex: '#123456'", "color_hex", "scalar metric"},
		{"color without metric", "color_hex: '#123456'", "color_hex", "scalar metric"},
		{"null object color", "metric: [{name: m1, color_hex: null}]", "metric entry 1", "color_hex"},
		{"non-string object color", "metric: [{name: m1, color_hex: ['#123456']}]", "metric entry 1", "color_hex"},
		{"malformed object color", "metric: [{name: m1, color_hex: '#12345G'}]", "metric entry 1", "color_hex"},
		{"missing object name", "metric: [{color_hex: '#123456'}]", "metric entry 1", "name"},
		{"empty object name", "metric: [{name: ''}]", "metric entry 1", "name"},
		{"blank object name", "metric: [{name: '  '}]", "metric entry 1", "name"},
		{"null object name", "metric: [{name: null}]", "metric entry 1", "name"},
		{"numeric object name", "metric: [{name: 123}]", "metric entry 1", "name"},
		{"non-string object field", "metric: [{name: m1, 123: x}]", "metric entry 1", "field name"},
		{"unknown object field", "metric: [m1, {name: m2, unit: s}]", "metric entry 2", "unknown field \"unit\""},
		{"duplicate name field", "metric: [{name: m1, name: m2}]", "metric entry 1", "duplicate field \"name\""},
		{"duplicate color field", "metric: [{name: m1, color_hex: '#123456', color_hex: '#abcdef'}]", "metric entry 1", "duplicate field \"color_hex\""},
		{"duplicate series across forms", "metric: [db_stats.commits, {name: db_stats.commits}]", "duplicate metric name", `"db_stats.commits"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Activity\n    "+tt.fields+"\n")
			_, err := LoadGraphs(path)
			if err == nil {
				t.Fatal("LoadGraphs succeeded, want a configuration error")
			}
			for _, want := range []string{strconv.Quote(path), `graph "Activity"`, tt.want, tt.detail} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestLoadGraphsTransparency(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: Default
    metric: sessions
  - name: Opaque
    metric: sessions
    transparency: 0
  - name: Transactions
    metric: [commits, rollbacks]
    transparency: &half 50
  - name: Waits
    family: waits
    transparency: 100
  - name: Alias
    metric: sessions
    transparency: *half
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Graphs) != 5 {
		t.Fatalf("graphs = %d, want 5", len(cfg.Graphs))
	}
	if cfg.Graphs[0].Transparency != nil {
		t.Errorf("%s: transparency = %d, want omission", cfg.Graphs[0].Name, *cfg.Graphs[0].Transparency)
	}
	for i, want := range []int{0, 50, 100, 50} {
		graph := cfg.Graphs[i+1]
		if graph.Transparency == nil {
			t.Errorf("%s: transparency is nil, want %d", graph.Name, want)
		} else if *graph.Transparency != want {
			t.Errorf("%s: transparency = %d, want %d", graph.Name, *graph.Transparency, want)
		}
	}
	if cfg.Graphs[2].Transparency == cfg.Graphs[4].Transparency {
		t.Error("Transactions and Alias share transparency storage")
	}
}

func TestLoadGraphsTransparencyRejections(t *testing.T) {
	tests := []struct {
		name   string
		fields string
	}{
		{"negative", "metric: m1\n    transparency: -1"},
		{"above maximum", "metric: m1\n    transparency: 101"},
		{"large integer", "metric: m1\n    transparency: 184467440737095516160"},
		{"fractional", "metric: m1\n    transparency: 50.5"},
		{"quoted integer", "metric: m1\n    transparency: '50'"},
		{"boolean", "metric: m1\n    transparency: true"},
		{"null", "metric: m1\n    transparency: null"},
		{"collection", "metric: m1\n    transparency: [50]"},
		{"metric entry", "metric: [{name: m1, transparency: 50}]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Activity\n    "+tt.fields+"\n")
			_, err := LoadGraphs(path)
			if err == nil {
				t.Fatal("LoadGraphs succeeded, want a configuration error")
			}
			for _, want := range []string{strconv.Quote(path), `graph "Activity"`, "transparency"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestLoadGraphsRejections(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "duplicate names",
			content: "graphs:\n  - name: A\n    metric: m1\n  - name: A\n    metric: m2\n",
			wantErr: `duplicate graph name "A"`,
		},
		{
			name:    "missing metric",
			content: "graphs:\n  - name: A\n",
			wantErr: `graph "A" is missing a metric`,
		},
		{
			name:    "missing name",
			content: "graphs:\n  - metric: m1\n",
			wantErr: "missing a name",
		},
		{
			name:    "unknown field",
			content: "graphs:\n  - name: A\n    metric: m1\n    units: q\n",
			wantErr: "units",
		},
		{
			name:    "unsupported compact axis field",
			content: "graphs:\n  - name: A\n    metric: m1\n    compact_y_axis: true\n",
			wantErr: "compact_y_axis",
		},
		{
			name:    "empty metric list",
			content: "graphs:\n  - name: A\n    metric: []\n",
			wantErr: `graph "A" is missing a metric`,
		},
		{
			name:    "duplicate metric entries",
			content: "graphs:\n  - name: A\n    metric: [m1, m1]\n",
			wantErr: `graph "A" has duplicate metric name "m1"`,
		},
		{
			name:    "metric mapping rejected",
			content: "graphs:\n  - name: A\n    metric: {a: b}\n",
			wantErr: "must be a string or a list of strings",
		},
		{
			name:    "non-string list entry rejected",
			content: "graphs:\n  - name: A\n    metric: [1]\n",
			wantErr: "must be a string",
		},
		{
			name:    "empty scalar metric",
			content: "graphs:\n  - name: A\n    metric: \"\"\n",
			wantErr: `graph "A" has an empty metric name`,
		},
		{
			name:    "empty entry in list",
			content: "graphs:\n  - name: A\n    metric: [m1, \"\"]\n",
			wantErr: `graph "A" has an empty metric name`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", tt.content)
			_, err := LoadGraphs(path)
			if err == nil {
				t.Fatalf("LoadGraphs succeeded, want error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
			}
			if !strings.Contains(err.Error(), strconv.Quote(path)) {
				t.Errorf("error = %q, want it to name the file %q", err, path)
			}
		})
	}
}

func TestLoadGraphsEmptyList(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", "graphs: []\n")
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Graphs) != 0 {
		t.Errorf("graphs = %d, want 0", len(cfg.Graphs))
	}
}

func TestLoadGraphsMissingFile(t *testing.T) {
	_, err := LoadGraphs(filepath.Join(t.TempDir(), "nope.yaml"))
	if err == nil {
		t.Fatal("want error for missing file")
	}
}

func TestLoadDynamicGraphs(t *testing.T) {
	const familyRef = "    family: 'pg/wait?実行'\n"
	const dynamicGraph = familyRef + "    chart: stacked_area\n"
	for _, tc := range []struct {
		name, fields, wantField, wantDetail string
		wantColumns, wantLines              bool
	}{
		{name: "default area", fields: familyRef},
		{name: "explicit area", fields: familyRef + "    column_chart: false\n"},
		{name: "explicit columns", fields: familyRef + "    column_chart: true\n", wantColumns: true},
		{name: "preview area", fields: dynamicGraph},
		{name: "preview columns", fields: familyRef + "    chart: stacked_bar\n", wantColumns: true},
		{name: "explicit false supersedes preview columns", fields: familyRef + "    chart: stacked_bar\n    column_chart: false\n"},
		{name: "explicit true supersedes preview area", fields: dynamicGraph + "    column_chart: true\n", wantColumns: true},
		{name: "mixed references", fields: dynamicGraph + "    metric: legacy\n", wantField: "metric"},
		{name: "mixed empty metric", fields: dynamicGraph + "    metric: []\n", wantField: "metric"},
		{name: "mixed null metric", fields: dynamicGraph + "    metric: null\n", wantField: "metric"},
		{name: "stacked bar without family", fields: "    metric: legacy\n    chart: stacked_bar\n", wantField: "chart"},
		{name: "named area with explicit false", fields: "    metric: legacy\n    chart: stacked_area\n    column_chart: false\n", wantField: "chart: stacked_area", wantDetail: "column_chart"},
		{name: "named area with explicit true", fields: "    metric: legacy\n    chart: stacked_area\n    column_chart: true\n", wantField: "chart: stacked_area", wantDetail: "column_chart"},
		{name: "empty chart on regular graph", fields: "    metric: legacy\n    chart: ''\n", wantField: "chart"},
		{name: "independent lines", fields: familyRef + "    chart: line\n", wantLines: true},
		{name: "lines with explicit false", fields: familyRef + "    chart: line\n    column_chart: false\n", wantField: "chart: line", wantDetail: "column_chart"},
		{name: "lines with explicit true", fields: familyRef + "    chart: line\n    column_chart: true\n", wantField: "chart: line", wantDetail: "column_chart"},
		{name: "lines with malformed columns", fields: familyRef + "    chart: line\n    column_chart: null\n", wantField: "column_chart", wantDetail: "must be a boolean"},
		{name: "lines without family", fields: "    metric: legacy\n    chart: line\n", wantField: "chart"},
		{name: "unsupported chart", fields: familyRef + "    chart: pie\n", wantField: "chart"},
		{name: "null chart", fields: familyRef + "    chart: null\n", wantField: "chart"},
		{name: "empty family", fields: "    family: '   '\n    chart: stacked_area\n", wantField: "family"},
		{name: "null family", fields: "    family: null\n    chart: stacked_area\n", wantField: "family"},
		{name: "numeric family", fields: "    family: 4\n    chart: stacked_area\n", wantField: "family"},
		{name: "list family", fields: "    family: [waits]\n    chart: stacked_area\n", wantField: "family"},
		{name: "malformed chart", fields: "    family: waits\n    chart: [stacked_area]\n", wantField: "chart"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Waits\n"+tc.fields+"  - name: Legacy\n    metric: [one, two]\n")
			cfg, err := LoadGraphs(path)
			if tc.wantField != "" {
				if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) ||
					!strings.Contains(err.Error(), "graph \"Waits\"") || !strings.Contains(err.Error(), tc.wantField) ||
					!strings.Contains(err.Error(), tc.wantDetail) {
					t.Fatalf("expected a named error for %q with detail %q in %s, got %v", tc.wantField, tc.wantDetail, path, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Graphs) != 2 || cfg.Graphs[0].Family != "pg/wait?実行" || cfg.Graphs[0].ColumnChart != tc.wantColumns ||
				len(cfg.Graphs[0].Metric) != 0 || len(cfg.Graphs[1].Metric) != 2 || cfg.Graphs[1].Family != "" || cfg.Graphs[1].ColumnChart {
				t.Fatalf("got malformed graph references: %+v", cfg.Graphs)
			}
			if cfg.Graphs[0].FamilyLines != tc.wantLines {
				t.Errorf("family graph FamilyLines = %t, want %t", cfg.Graphs[0].FamilyLines, tc.wantLines)
			}
			if cfg.Graphs[1].FamilyLines {
				t.Error("metric graph has FamilyLines set")
			}
		})
	}
}

func TestLoadNamedAreas(t *testing.T) {
	for _, tc := range []struct {
		name, fields string
		metrics      []string
		rate         bool
	}{
		{"scalar", "metric: sessions", []string{"sessions"}, false},
		{"scalar rate", "metric: commits, rate: true", []string{"commits"}, true},
		{"mixed rates", "metric: [{name: db.commits, color_hex: '#3EA31C'}, rollbacks, io.reads], rate: true", []string{"db.commits", "rollbacks", "io.reads"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: Activity, chart: stacked_area, "+tc.fields+"}\n")
			cfg, err := LoadGraphs(path)
			if err != nil {
				t.Fatal(err)
			}
			g := cfg.Graphs[0]
			if !g.StackedArea || g.ColumnChart || g.Rate != tc.rate || !slices.Equal(g.Metric, tc.metrics) {
				t.Errorf("unexpected named area: %+v", g)
			}
		})
	}
}

func TestLoadFamilyStackOrder(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: Default
    family: waits
    stack_order: &order [CPU, cpu, ' CPU ', "IO:WALSync", "42", __proto__]
  - name: Overridden
    family: waits
    chart: stacked_bar
    column_chart: false
    stack_order: *order
  - {name: Empty, family: waits, chart: stacked_area, stack_order: []}
  - {name: Omitted, family: waits}
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Graphs) != 4 {
		t.Fatalf("graphs = %d, want 4", len(cfg.Graphs))
	}
	for i, g := range cfg.Graphs {
		if g.Family != "waits" || g.ColumnChart || g.FamilyLines {
			t.Errorf("unexpected family area: %+v", g)
		}
		var want []string
		if i < 2 {
			want = []string{"CPU", "cpu", " CPU ", "IO:WALSync", "42", "__proto__"}
		}
		if !slices.Equal(g.StackOrder, want) {
			t.Errorf("%s stack order = %q, want %q", g.Name, g.StackOrder, want)
		}
	}
}

func TestLoadStackOrderRejections(t *testing.T) {
	for _, tc := range []struct{ name, fields string }{
		{"table", "format: table, metric: state, stack_order: []"},
		{"named line", "metric: sessions, stack_order: []"},
		{"named area", "metric: sessions, chart: stacked_area, stack_order: []"},
		{"family line", "family: waits, chart: line, stack_order: []"},
		{"family bar", "family: waits, chart: stacked_bar, stack_order: []"},
		{"overridden area", "family: waits, chart: stacked_area, column_chart: true, stack_order: [CPU]"},
		{"null", "family: waits, stack_order: null"},
		{"scalar", "family: waits, stack_order: CPU"},
		{"mapping", "family: waits, stack_order: {CPU: 1}"},
		{"wrong sequence tag", "family: waits, stack_order: !custom [CPU]"},
		{"null entry", "family: waits, stack_order: [CPU, null]"},
		{"number", "family: waits, stack_order: [42]"},
		{"boolean", "family: waits, stack_order: [true]"},
		{"nested list", "family: waits, stack_order: [[CPU]]"},
		{"object", "family: waits, stack_order: [{name: CPU}]"},
		{"empty", "family: waits, stack_order: ['']"},
		{"blank", "family: waits, stack_order: ['   ']"},
		{"duplicate", "family: waits, stack_order: [PRIVATE, CPU, PRIVATE]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: Activity, "+tc.fields+"}\n")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), `graph "Activity"`) ||
				!strings.Contains(err.Error(), "stack_order") || strings.Contains(err.Error(), "PRIVATE") {
				t.Errorf("expected file, graph and stack_order without private values, got %v", err)
			}
		})
	}
}

func TestLoadAreaSmoothing(t *testing.T) {
	for _, mode := range []struct{ name, fields string }{
		{"scalar", "metric: sessions, chart: stacked_area"},
		{"list", "metric: [db.commits, db.rollbacks], chart: stacked_area, rate: true"},
		{"default family", "family: waits"},
		{"overridden bar", "family: waits, chart: stacked_bar, column_chart: false, stack_order: [CPU]"},
	} {
		for _, width := range []struct {
			name, setting string
			want          int
		}{
			{"omitted", "", 11},
			{"zero", ", smoothing_px: 0", 0},
			{"custom", ", smoothing_px: 7", 7},
			{"explicit default", ", smoothing_px: 11", 11},
			{"alias", ", transparency: &width 17, smoothing_px: *width", 17},
			{"wide", ", smoothing_px: 200", 200},
		} {
			t.Run(mode.name+"/"+width.name, func(t *testing.T) {
				path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: Activity, "+mode.fields+width.setting+"}\n")
				cfg, err := LoadGraphs(path)
				if err != nil {
					t.Fatal(err)
				}
				if got := cfg.Graphs[0].SmoothingPx; got == nil {
					t.Errorf("missing smoothing_px, want %d", width.want)
				} else if *got != width.want {
					t.Errorf("smoothing_px = %d, want %d", *got, width.want)
				}
			})
		}
	}
}

func TestLoadAreaSmoothingRejections(t *testing.T) {
	for _, tc := range []struct{ name, fields string }{
		{"table", "format: table, metric: state, smoothing_px: 0"},
		{"named line", "metric: sessions, smoothing_px: 0"},
		{"named columns", "metric: [db.commits, db.rollbacks], column_chart: true, smoothing_px: 0"},
		{"family line", "family: waits, chart: line, smoothing_px: 0"},
		{"family bar", "family: waits, chart: stacked_bar, smoothing_px: 0"},
		{"overridden area", "family: waits, chart: stacked_area, column_chart: true, smoothing_px: 0"},
		{"metric entry", "metric: [{name: sessions, smoothing_px: 0}], chart: stacked_area"},
		{"null", "family: waits, smoothing_px: null"},
		{"quoted integer", "metric: sessions, chart: stacked_area, smoothing_px: '7'"},
		{"string", "family: waits, smoothing_px: PRIVATE"},
		{"negative", "family: waits, smoothing_px: -1"},
		{"boolean", "family: waits, smoothing_px: false"},
		{"decimal", "family: waits, smoothing_px: 7.0"},
		{"fraction", "family: waits, smoothing_px: 0.5"},
		{"list", "family: waits, smoothing_px: [7]"},
		{"mapping", "family: waits, smoothing_px: {PRIVATE: 7}"},
		{"tagged string", "family: waits, smoothing_px: !custom 7"},
		{"overflow", "family: waits, smoothing_px: 184467440737095516160"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: Activity, "+tc.fields+"}\n")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), `graph "Activity"`) ||
				!strings.Contains(err.Error(), "smoothing_px") || strings.Contains(err.Error(), "PRIVATE") {
				t.Errorf("expected file, graph and smoothing_px without private values, got %v", err)
			}
		})
	}
}

func TestGraphRateValidation(t *testing.T) {
	tests := []struct {
		name    string
		fields  string
		rate    bool
		invalid bool
	}{
		{name: "omitted", fields: "metric: counter"},
		{name: "scalar", fields: "metric: counter\n    rate: true", rate: true},
		{name: "list and alias", fields: "metric: [db.commits, {name: db.rollbacks, color_hex: '#3EA31C'}]\n    column_chart: &on true\n    rate: *on", rate: true},
		{name: "explicit false", fields: "metric: counter\n    rate: false"},
		{name: "family explicit false", fields: "family: waits\n    rate: false"},
		{name: "quoted", fields: "metric: counter\n    rate: 'true'", invalid: true},
		{name: "numeric", fields: "metric: counter\n    rate: 1", invalid: true},
		{name: "null", fields: "metric: counter\n    rate: null", invalid: true},
		{name: "entry", fields: "metric: [{name: counter, rate: true}]", invalid: true},
		{name: "family omitted", fields: "family: waits"},
		{name: "family true", fields: "family: waits\n    rate: true", rate: true},
		{name: "family quoted", fields: "family: waits\n    rate: 'true'", invalid: true},
		{name: "family numeric", fields: "family: waits\n    rate: 1", invalid: true},
		{name: "family null", fields: "family: waits\n    rate: null", invalid: true},
		{name: "OS family", fields: "source: os\n    family: io.iops\n    rate: true", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Activity\n    "+tc.fields+"\n")
			cfg, err := LoadGraphs(path)
			if !tc.invalid {
				if err != nil {
					t.Fatal(err)
				}
				if cfg.Graphs[0].Rate != tc.rate {
					t.Errorf("rate = %t, want %t", cfg.Graphs[0].Rate, tc.rate)
				}
				return
			}
			if err == nil {
				t.Fatal("expected a configuration error")
			}
			for _, want := range []string{strconv.Quote(path), `graph "Activity"`, "rate"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestGraphRateResetFamily(t *testing.T) {
	for _, mode := range []string{"line", "stacked_area", "stacked_bar"} {
		t.Run(mode, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Activity, family: tx, chart: "+mode+", rate: true, reset_family: 'pg/reset?実行'}]")
			cfg, err := LoadGraphs(path)
			if err != nil {
				t.Fatal(err)
			}
			g := cfg.Graphs[0]
			if !g.Rate || g.ResetFamily != "pg/reset?実行" || g.FamilyLines != (mode == "line") || g.ColumnChart != (mode == "stacked_bar") {
				t.Fatalf("unexpected family rate graph: %+v", g)
			}
		})
	}
	const family = "family: tx, rate: true, reset_family: "
	for _, tc := range []struct{ name, fields string }{
		{"omitted rate", "family: tx, reset_family: resets"},
		{"false rate", "family: tx, rate: false, reset_family: resets"},
		{"table", "format: table, metric: tx, reset_family: resets"},
		{"OS", "source: os, family: io.iops, rate: true, reset_family: resets"},
		{"named", "metric: tx, rate: true, reset_family: resets"},
		{"self", family + "tx"},
		{"blank", family + "'   '"},
		{"null", family + "null"},
		{"number", family + "5"},
		{"boolean", family + "false"},
		{"sequence", family + "[PRIVATE]"},
		{"mapping", family + "{name: PRIVATE}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Activity, "+tc.fields+"}]")
			_, err := LoadGraphs(path)
			if err == nil || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatalf("want a safe configuration error, got %v", err)
			}
			for _, want := range []string{strconv.Quote(path), `graph "Activity"`, "reset_family"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}

func TestColumnChartAcceptsOnlyYAMLBooleans(t *testing.T) {
	for _, value := range []string{"true", "false", "'true'", "1", "null", "[true]"} {
		t.Run(value, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Waits\n    family: waits\n    column_chart: "+value+"\n"+
				"  - name: Sessions\n    metric: sessions\n    column_chart: "+value+"\n")
			cfg, err := LoadGraphs(path)
			if value == "true" || value == "false" {
				if err != nil {
					t.Fatal(err)
				}
				for _, graph := range cfg.Graphs {
					if graph.ColumnChart != (value == "true") {
						t.Errorf("%s: column_chart %t does not match %s", graph.Name, graph.ColumnChart, value)
					}
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), `graph "Waits" column_chart must be a boolean`) {
				t.Fatalf("expected an error identifying the malformed columns option, got %v", err)
			}
		})
	}
}

func TestGraphIdentityKeysSumMembersAggregateOnly(t *testing.T) {
	for _, tc := range []struct{ fields, invalid string }{
		{"family: tx, identity_keys: true", ""},
		{"family: tx, rate: true, sum_members: true", ""},
		{"family: tx, delta: true, reset_family: resets, identity_keys: true, sum_members: true", ""},
		{"metric: [tx.total, tx.commit], rate: true, aggregate_only: true", ""},
		{"metric: deadlocks, delta: true, aggregate_only: true", ""},
		{"family: tx, rate: true", ""},
		{"family: tx, identity_keys: 'true'", "identity_keys"},
		{"family: tx, identity_keys: null", "identity_keys"},
		{"metric: tx, rate: true, identity_keys: true", "identity_keys"},
		{"source: os, family: tx, identity_keys: true", "identity_keys"},
		{"family: tx, sum_members: true", "sum_members"},
		{"family: tx, rate: true, sum_members: 1", "sum_members"},
		{"metric: tx, delta: true, sum_members: true", "sum_members"},
		{"source: os, family: tx, rate: true, sum_members: true", "sum_members"},
		{"metric: tx, aggregate_only: true", "aggregate_only"},
		{"metric: tx, rate: true, aggregate_only: [true]", "aggregate_only"},
		{"source: os, metric: tx, rate: true, aggregate_only: true", "aggregate_only"},
		{"family: tx, delta: true, aggregate_only: true", "aggregate_only"},
		{"format: table, metric: tx, aggregate_only: false", "aggregate_only"},
		{"format: table, metric: tx, sum_members: false", "sum_members"},
		{"format: table, metric: tx, identity_keys: false", "identity_keys"},
	} {
		t.Run(tc.fields, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Activity, "+tc.fields+"}]")
			cfg, err := LoadGraphs(path)
			if tc.invalid == "" {
				if err != nil {
					t.Fatal(err)
				}
				g := cfg.Graphs[0]
				if g.IdentityKeys != strings.Contains(tc.fields, "identity_keys: true") ||
					g.SumMembers != strings.Contains(tc.fields, "sum_members: true") ||
					g.AggregateOnly != strings.Contains(tc.fields, "aggregate_only: true") {
					t.Fatalf("wrong member options: %+v", g)
				}
				return
			}
			for _, want := range []string{strconv.Quote(path), `graph "Activity"`, tc.invalid} {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("want %q in %v", want, err)
				}
			}
		})
	}
}

func TestGraphDeltaValidation(t *testing.T) {
	for _, tc := range []struct{ fields, invalid string }{
		{"metric: [deadlocks, db.events], rate: false, delta: true", ""},
		{"family: db.events, chart: line, delta: true, reset_family: resets", ""},
		{"metric: events, rate: true, delta: false", ""},
		{"family: tx, delta: true, rate: true", "delta"},
		{"metric: events, delta: 'true'", "delta"},
		{"family: tx, delta: 1", "delta"},
		{"metric: events, delta: null", "delta"},
		{"metric: [{name: events, delta: true}]", "delta"},
		{"format: table, metric: role, delta: false", "delta"},
		{"source: os, metric: swap.in, delta: true", "delta"},
		{"source: os, family: io.iops, delta: true", "delta"},
		{"metric: events, delta: true, reset_family: resets", "reset_family"},
		{"family: tx, delta: true, reset_family: tx", "reset_family"},
		{"family: tx, delta: false, reset_family: resets", "reset_family"},
	} {
		t.Run(tc.fields, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Events, "+tc.fields+"}]")
			cfg, err := LoadGraphs(path)
			if tc.invalid == "" {
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(tc.fields, "resets") && cfg.Graphs[0].ResetFamily != "resets" {
					t.Fatalf("lost reset family: %+v", cfg.Graphs[0])
				}
				return
			}
			for _, want := range []string{strconv.Quote(path), `graph "Events"`, tc.invalid} {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("want %q in %v", want, err)
				}
			}
		})
	}
}
