package config

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestLoadStackGroups(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: Events
    family: we
    stack_groups: &groups {inherit_from: Types, metric_prefix: wet.}
    stack_order: [IO, Other]
    smoothing_missing: zero
  - name: Types
    chart: stacked_area
    metric: [other, {name: wet.CPU, color_hex: '#3eA31C'}, WET.Lock, wet.IO]
  - name: Overridden
    family: we
    chart: stacked_bar
    column_chart: false
    stack_groups: *groups
  - {name: Single, metric: wet.IO, color_hex: '#264CC7'}
  - name: Custom
    family: we
    stack_groups: {inherit_from: Single, metric_prefix: wet., separator: '::', shades: contrast}
    smoothing_missing: break
  - {name: Ungrouped, family: we}
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Graphs) != 6 || !slices.Equal(cfg.Graphs[0].StackOrder, []string{"IO", "Other"}) {
		t.Fatalf("expected all graphs and exact priorities, got %+v", cfg.Graphs)
	}
	want := []StackGroup{
		{Name: "CPU", MetricIndex: 1, ColorHex: "#3eA31C"},
		{Name: "IO", MetricIndex: 3},
	}
	for _, i := range []int{0, 2} {
		got := cfg.Graphs[i].StackGroups
		if got == nil || got.Separator != ":" || !slices.Equal(got.Categories, want) {
			t.Errorf("%s groups = %+v, want colon and %+v", cfg.Graphs[i].Name, got, want)
		}
	}
	single := []StackGroup{{Name: "IO", MetricIndex: 0, ColorHex: "#264CC7"}}
	if got := cfg.Graphs[4].StackGroups; got == nil || got.Separator != "::" || !slices.Equal(got.Categories, single) {
		t.Errorf("custom groups = %+v, want double colon and %+v", got, single)
	}
	if cfg.Graphs[5].StackGroups != nil {
		t.Error("unexpected groups on an unconfigured family")
	}
	for i, want := range []string{"zero", "", "break", "", "break", "break"} {
		if got := cfg.Graphs[i].SmoothingMissing; got != want {
			t.Errorf("%s smoothing_missing = %q, want %q", cfg.Graphs[i].Name, got, want)
		}
	}
}

func TestLoadFamilyAreaOptionModes(t *testing.T) {
	for _, tc := range []struct{ name, fields string }{
		{"table", "format: table, metric: state"},
		{"named line", "metric: sessions"},
		{"named area", "metric: sessions, chart: stacked_area"},
		{"named columns", "metric: sessions, column_chart: true"},
		{"family line", "family: we, chart: line"},
		{"family columns", "family: we, chart: stacked_bar"},
		{"overridden area", "family: we, chart: stacked_area, column_chart: true"},
	} {
		for _, opt := range []struct{ name, value string }{
			{"stack_groups", "{inherit_from: Types, metric_prefix: wet.}"},
			{"smoothing_missing", "break"},
		} {
			t.Run(tc.name+"/"+opt.name, func(t *testing.T) {
				checkGroupError(t, "Events", tc.fields+", "+opt.name+": "+opt.value, "metric: wet.CPU", opt.name)
			})
		}
	}
}

func TestLoadStackGroupsLiteralNames(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: ' Types '
    metric: ['wet. CPU ', wet.cpu, 'wet.IO:A', wet.__proto__]
  - name: Events
    family: we
    stack_groups: {inherit_from: ' Types ', metric_prefix: wet., separator: '::'}
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []StackGroup{
		{Name: " CPU ", MetricIndex: 0}, {Name: "cpu", MetricIndex: 1},
		{Name: "IO:A", MetricIndex: 2}, {Name: "__proto__", MetricIndex: 3},
	}
	if got := cfg.Graphs[1].StackGroups; got == nil || !slices.Equal(got.Categories, want) {
		t.Errorf("literal groups = %+v, want %+v", got, want)
	}
}

func TestLoadStackGroupRejections(t *testing.T) {
	for _, tc := range []struct{ name, source, groups, field string }{
		{"missing source", "metric: wet.IO", "{inherit_from: PRIVATE, metric_prefix: wet.}", "inherit_from"},
		{"self", "metric: wet.IO", "{inherit_from: Events, metric_prefix: wet.}", "inherit_from"},
		{"family", "family: waits", "{inherit_from: Types, metric_prefix: wet.}", "inherit_from"},
		{"table", "metric: wet.IO, format: table", "{inherit_from: Types, metric_prefix: wet.}", "inherit_from"},
		{"no match", "metric: [wetXIO, WET.IO]", "{inherit_from: Types, metric_prefix: wet.}", "metric_prefix"},
		{"empty category", "metric: [wet.CPU, wet.]", "{inherit_from: Types, metric_prefix: wet.}", "metric_prefix"},
		{"blank category", "metric: 'wet.  '", "{inherit_from: Types, metric_prefix: wet.}", "metric_prefix"},
		{"default separator in category", "metric: 'wet.IO:PRIVATE'", "{inherit_from: Types, metric_prefix: wet.}", "separator"},
		{"custom separator in category", "metric: 'wet.IO/PRIVATE'", "{inherit_from: Types, metric_prefix: wet., separator: /}", "separator"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkGroupError(t, "Events", "family: we, stack_groups: "+tc.groups, tc.source, "stack_groups", tc.field)
		})
	}
}

func TestLoadFamilyAreaOptionRejections(t *testing.T) {
	for _, tc := range []struct{ name, groups, field string }{
		{"null", "null", "stack_groups"},
		{"scalar", "PRIVATE", "stack_groups"},
		{"sequence", "[PRIVATE]", "stack_groups"},
		{"wrong tag", "!custom {inherit_from: Types, metric_prefix: wet.}", "stack_groups"},
		{"missing reference", "{metric_prefix: wet.}", "inherit_from"},
		{"missing prefix", "{inherit_from: Types}", "metric_prefix"},
		{"unknown", "{inherit_from: Types, metric_prefix: wet., other: PRIVATE}", "other"},
		{"tagged key", "{inherit_from: Types, metric_prefix: wet., !custom separator: /}", "stack_groups"},
		{"unsafe key", "{inherit_from: Types, metric_prefix: wet., 'https://PRIVATE': 1}", "stack_groups"},
		{"duplicate", "{inherit_from: Types, metric_prefix: wet., metric_prefix: PRIVATE}", "metric_prefix"},
		{"bad shades", "{inherit_from: Types, metric_prefix: wet., shades: PRIVATE}", "shades"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkGroupError(t, "Events", "family: we, stack_groups: "+tc.groups, "metric: wet.CPU", "stack_groups", tc.field)
		})
	}
	for _, value := range []string{"null", "'  '", "false", "42", "[PRIVATE]", "{other: PRIVATE}"} {
		for _, tc := range []struct{ field, rest string }{
			{"inherit_from", "metric_prefix: wet."},
			{"metric_prefix", "inherit_from: Types"},
			{"separator", "inherit_from: Types, metric_prefix: wet."},
			{"shades", "inherit_from: Types, metric_prefix: wet."},
		} {
			t.Run(tc.field+"/"+value, func(t *testing.T) {
				groups := "{" + tc.rest + ", " + tc.field + ": " + value + "}"
				checkGroupError(t, "Events", "family: we, stack_groups: "+groups, "metric: wet.CPU", "stack_groups", tc.field)
			})
		}
	}
	for _, value := range []string{"null", "' '", "false", "0", "PRIVATE", "Zero", "[zero]", "{other: PRIVATE}"} {
		t.Run("smoothing_missing/"+value, func(t *testing.T) {
			checkGroupError(t, "Events", "family: we, smoothing_missing: "+value, "metric: wet.CPU", "smoothing_missing")
		})
	}
	t.Run("unsafe graph name", func(t *testing.T) {
		checkGroupError(t, "https://PRIVATE", "family: we, stack_groups: {inherit_from: Types, metric_prefix: wet.}", "metric: unrelated", "stack_groups")
	})
	for _, field := range []string{"stack_groups", "smoothing_missing"} {
		t.Run("duplicate/"+field, func(t *testing.T) {
			path := writeConfig(t, "graphs.yaml", "graphs: [{name: Events, family: we, "+field+": PRIVATE, "+field+": null}]")
			_, err := LoadGraphs(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "graph #1") ||
				!strings.Contains(err.Error(), "duplicate") || !strings.Contains(err.Error(), field) || strings.Contains(err.Error(), "PRIVATE") {
				t.Errorf("expected safe duplicate %s diagnostic, got %v", field, err)
			}
		})
	}
}

func checkGroupError(t *testing.T, name, fields, source string, want ...string) {
	t.Helper()
	path := writeConfig(t, "graphs.yaml", "graphs:\n  - {name: '"+name+"', "+fields+"}\n  - {name: Types, "+source+"}\n")
	_, err := LoadGraphs(path)
	if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) {
		t.Fatalf("expected a configuration error naming the file, got %v", err)
	}
	msg := strings.ReplaceAll(err.Error(), strconv.Quote(path), "")
	if strings.Contains(msg, "PRIVATE") {
		t.Fatalf("expected a safe configuration error, got %v", err)
	}
	graph := `graph "Events"`
	if name != "Events" {
		graph = "graph #1"
	}
	for _, part := range append(want, graph) {
		if !strings.Contains(msg, part) {
			t.Fatalf("expected %q in %v", part, err)
		}
	}
}
