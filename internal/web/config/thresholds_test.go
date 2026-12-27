package config

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestLoadGraphThresholds(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: Utilization
    metric: utilization
    thresholds: &limits
      - &warning {value: &limit 80, label: &label ' Warning ', color_hex: &amber '#F59E0B', line_style: &dashed dashed}
      - {value: 95, label: Critical, color_hex: '#ef4444', line_style: solid}
  - name: Family
    family: events
    thresholds:
      - {value: -2}
      - {value: 0, label: '   '}
      - {value: 0.8}
  - name: List aliases
    metric: utilization
    thresholds: *limits
  - name: Entry aliases
    metric: utilization
    thresholds:
      - *warning
      - {value: *limit, label: *label, color_hex: *amber, line_style: *dashed}
  - name: Omitted
    metric: utilization
  - name: Empty
    metric: utilization
    thresholds: []
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	warning := map[string]any{"value": 80.0, "label": "Warning", "color_hex": "#F59E0B", "line_style": "dashed"}
	critical := map[string]any{"value": 95.0, "label": "Critical", "color_hex": "#ef4444", "line_style": "solid"}
	want := [][]map[string]any{
		{warning, critical},
		{
			{"value": -2.0, "label": "", "color_hex": "#6B7280", "line_style": "dashed"},
			{"value": 0.0, "label": "", "color_hex": "#6B7280", "line_style": "dashed"},
			{"value": 0.8, "label": "", "color_hex": "#6B7280", "line_style": "dashed"},
		},
		{warning, critical},
		{warning, warning},
		nil,
		nil,
	}
	if len(cfg.Graphs) != len(want) {
		t.Fatalf("got %d graphs, want %d", len(cfg.Graphs), len(want))
	}
	for i, graph := range cfg.Graphs {
		// Check the serialized entries since the browser consumes the JSON names.
		data, err := json.Marshal(graph)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		var got []map[string]any
		if raw, ok := fields["thresholds"]; ok {
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
		}
		if len(got) != len(want[i]) {
			t.Errorf("%s: got %d thresholds, want %d", graph.Name, len(got), len(want[i]))
			continue
		}
		for j, entry := range got {
			if !reflect.DeepEqual(entry, want[i][j]) {
				t.Errorf("%s: threshold %d = %v, want %v", graph.Name, j+1, entry, want[i][j])
			}
		}
	}
}

func TestSampledThresholds(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", `
graphs:
  - name: Named
    metric: xid_age
    thresholds: &limits
      - {metric: settings.freeze, label: ' Freeze ', line_style: solid, color_hex: '#FFA000'}
      - {value: 0}
  - name: Family
    family: xid_age_by_database
    thresholds: *limits
`)
	cfg, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, graph := range cfg.Graphs {
		got := graph.Thresholds
		if len(got) != 2 || got[0].Metric != "settings.freeze" || got[0].Label != "Freeze" || got[0].LineStyle != "solid" || got[0].ColorHex != "#FFA000" {
			t.Errorf("%s thresholds = %+v", graph.Name, got)
		}
	}
}

func TestLoadGraphThresholdErrors(t *testing.T) {
	for _, tc := range []struct {
		name, fields, location, detail string
	}{
		{"null list", "thresholds: null", "thresholds", "must be a sequence"},
		{"sequence tagged as null", "thresholds: !!null []", "thresholds", "must be a sequence"},
		{"scalar list", "thresholds: 80", "thresholds", "must be a sequence"},
		{"mapping list", "thresholds: {value: 80}", "thresholds", "must be a sequence"},
		{"null entry", "thresholds: [{value: 80}, null]", "thresholds entry 2", "must be a mapping"},
		{"scalar entry", "thresholds: [{value: 80}, 95]", "thresholds entry 2", "must be a mapping"},
		{"sequence entry", "thresholds: [[95]]", "thresholds entry 1", "must be a mapping"},
		{"mapping tagged as string", "thresholds: [!!str {value: 80}]", "thresholds entry 1", "must be a mapping"},
		{"missing value", "thresholds: [{label: Warning}]", "thresholds entry 1", "missing value"},
		{"both sources", "thresholds: [{metric: freeze, value: 0}]", "thresholds entry 1", "both value and metric"},
		{"blank metric", "thresholds: [{metric: '  '}]", "thresholds entry 1", "metric must be a nonempty string"},
		{"numeric metric", "thresholds: [{metric: 1}]", "thresholds entry 1", "metric must be a nonempty string"},
		{"null metric", "thresholds: [{metric: null}]", "thresholds entry 1", "metric must be a nonempty string"},
		{"duplicate metric", "thresholds: [{metric: freeze, metric: freeze}]", "thresholds entry 1", `duplicate field "metric"`},
		{"OS metric", "source: os\n    metric: cpu.total\n    thresholds: [{value: 30}, {metric: freeze}]", "thresholds entry 2", "PostgreSQL"},
		{"table", "format: table\n    metric: role\n    thresholds: [{metric: freeze}]", "thresholds", "format table"},
		{"null value", "thresholds: [{value: null}]", "thresholds entry 1", "value must be a finite number"},
		{"quoted value", "thresholds: [{value: '80'}]", "thresholds entry 1", "value must be a finite number"},
		{"boolean value", "thresholds: [{value: true}]", "thresholds entry 1", "value must be a finite number"},
		{"NaN value", "thresholds: [{value: .nan}]", "thresholds entry 1", "value must be a finite number"},
		{"positive infinity", "thresholds: [{value: .inf}]", "thresholds entry 1", "value must be a finite number"},
		{"negative infinity", "thresholds: [{value: -.inf}]", "thresholds entry 1", "value must be a finite number"},
		{"null label", "thresholds: [{value: 80, label: null}]", "thresholds entry 1", "label must be a string"},
		{"number label", "thresholds: [{value: 80, label: 123}]", "thresholds entry 1", "label must be a string"},
		{"null color", "thresholds: [{value: 80, color_hex: null}]", "thresholds entry 1", "color_hex"},
		{"malformed color", "thresholds: [{value: 80, color_hex: '#12345G'}]", "thresholds entry 1", "color_hex"},
		{"null style", "thresholds: [{value: 80, line_style: null}]", "thresholds entry 1", "line_style"},
		{"malformed style", "thresholds: [{value: 80, line_style: dotted}]", "thresholds entry 1", "line_style"},
		{"unexpected field", "thresholds: [{value: 80, unit: pct}]", "thresholds entry 1", `unknown field "unit"`},
		{"invalid field name", "thresholds: [{value: 80, 123: pct}]", "thresholds entry 1", "field name"},
		{"duplicate value", "thresholds: [{value: 80, value: 95}]", "thresholds entry 1", `duplicate field "value"`},
		{"duplicate style", "thresholds: [{value: 80, line_style: solid, line_style: dashed}]", "thresholds entry 1", `duplicate field "line_style"`},
		{"thresholds inside metric entry", "metric: [utilization, {name: sessions, thresholds: [{value: 80}]}]", "metric entry 2", `unknown field "thresholds"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := tc.fields
			if strings.HasPrefix(fields, "thresholds:") {
				fields = "metric: utilization\n    " + fields
			}
			path := writeConfig(t, "graphs.yaml", "graphs:\n  - name: Activity\n    "+fields+"\n")
			_, err := LoadGraphs(path)
			if err == nil {
				t.Fatal("LoadGraphs succeeded, want a configuration error")
			}
			for _, want := range []string{strconv.Quote(path), `graph "Activity"`, tc.location, tc.detail} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to contain %q", err, want)
				}
			}
		})
	}
}
