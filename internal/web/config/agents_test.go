package config

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestExportConfig(t *testing.T) {
	for _, tt := range []struct {
		yaml    string
		size    int64
		timeout time.Duration
	}{
		{"", 1_000_000_000, 30 * time.Minute},
		{"export: {}", 1_000_000_000, 30 * time.Minute},
		{"export: {max_size: 750MB, timeout: 900}", 750_000_000, 15 * time.Minute},
		{"export: {max_size: 50KB, timeout: 1h30m}", 50_000, 90 * time.Minute},
		{"export: {max_size: 2GB}", 2_000_000_000, 30 * time.Minute},
		{"export: {max_size: 123B}", 123, 30 * time.Minute},
	} {
		path := writeConfig(t, "webui.yaml", "agents: {a: {host: example}, b: {host: test}}\n"+tt.yaml)
		cfg, err := LoadSystem(path)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Export.EffectiveMaxSize() != tt.size || cfg.Export.EffectiveTimeout() != tt.timeout ||
			cfg.Agents["a"].EffectiveTimeout() != 5*time.Second {
			t.Fatalf("%s: unexpected limits %+v", tt.yaml, cfg.Export)
		}
	}
	for _, invalid := range []string{
		"null", "false", "[]", "{unknown: true}", "{max_size: 1GB, max_size: 1B}",
		"{max_size: null}", "{max_size: 1}", "{max_size: 0B}", "{max_size: 1.2MB}",
		"{max_size: 10MiB}", "{max_size: 9223372037GB}", "{max_size: -1B}",
		"{timeout: 0}", "{timeout: null}", "{timeout: false}", "{timeout: -2s}",
		"{timeout: 9223372037}", "{timeout: 1.5}", "{timeout: 5, timeout: 6}",
	} {
		path := writeConfig(t, "webui.yaml", "agent: {}\nexport: "+invalid)
		field := "export"
		if key, _, ok := strings.Cut(invalid, ":"); ok {
			field += "." + strings.TrimPrefix(key, "{")
		}
		if _, err := LoadSystem(path); err == nil || !strings.Contains(err.Error(), field) || !strings.Contains(err.Error(), "webui.yaml") {
			t.Errorf("export: %s: expected path and %s, got %v", invalid, field, err)
		}
	}
}

func TestLoadAgentGraphsResolvesAndSharesFiles(t *testing.T) {
	configPath := writeConfig(t, "webui.yaml", `
agents:
  a: {host: a}
  b: {host: b}
  c: {host: c, graphs: custom.yaml}
  d: {host: d, graphs: ./custom.yaml}
`)
	cfg, err := LoadSystem(configPath)
	if err != nil {
		t.Fatal(err)
	}
	shared := writeConfig(t, "graphs.yaml", "categories: [Shared]\ngraphs: [{name: Overview, metric: shared}]")
	custom := filepath.Join(filepath.Dir(configPath), "custom.yaml")
	if err := os.WriteFile(custom, []byte("categories: [Custom]\ngraphs: [{name: Overview, metric: custom}]"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.Agents["e"] = AgentConfig{Host: "e", Graphs: custom}
	sets, err := LoadAgentGraphs(cfg, configPath, shared)
	if err != nil {
		t.Fatal(err)
	}
	for id, metric := range map[string]string{"a": "shared", "b": "shared", "c": "custom", "d": "custom", "e": "custom"} {
		set := sets[id]
		wantCategory := "Shared"
		if metric == "custom" {
			wantCategory = "Custom"
		}
		if !slices.Equal(set.Categories, []string{wantCategory}) {
			t.Fatalf("agent %q categories = %q, want %q", id, set.Categories, wantCategory)
		}
		graphs := set.Graphs
		if len(graphs) != 1 || graphs[0].Name != "Overview" || !slices.Equal(graphs[0].Metric, MetricList{metric}) {
			t.Fatalf("agent %q graphs = %+v, want Overview with %q", id, graphs, metric)
		}
	}
	for _, pair := range [][2]string{{"a", "b"}, {"c", "d"}, {"c", "e"}} {
		first, second := sets[pair[0]], sets[pair[1]]
		if &first.Graphs[0] != &second.Graphs[0] || &first.Categories[0] != &second.Categories[0] {
			t.Errorf("agents %q and %q should share immutable graph configuration", pair[0], pair[1])
		}
	}
}

func TestLoadAgentGraphsSkipsUnusedCommonFile(t *testing.T) {
	override := writeConfig(t, "custom.yaml", "graphs: []")
	cfg := &SystemConfig{Agents: map[string]AgentConfig{"db": {Graphs: override}}}
	sets, err := LoadAgentGraphs(cfg, "webui.yaml", filepath.Join(t.TempDir(), "unused.yaml"))
	if set, ok := sets["db"]; err != nil || !ok || len(set.Graphs) != 0 || len(set.Categories) != 0 {
		t.Fatalf("expected valid empty dashboard, got %v, %v", sets, err)
	}
}

func TestLoadAgentGraphsReportsBrokenReference(t *testing.T) {
	shared := writeConfig(t, "shared.yaml", "graphs: []")
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	invalid := writeConfig(t, "invalid.yaml", "graphs: [{name: A, metric: x}, {name: A, metric: y}]")
	for _, tt := range []struct{ common, override, want string }{
		{missing, "", missing},
		{shared, missing, missing},
		{shared, invalid, invalid},
	} {
		cfg := &SystemConfig{Agents: map[string]AgentConfig{"east": {Graphs: tt.override}}}
		_, err := LoadAgentGraphs(cfg, "webui.yaml", tt.common)
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(tt.want)) || !strings.Contains(err.Error(), "east") {
			t.Errorf("expected error naming east and %q, got %v", tt.want, err)
		}
	}
}

func TestLoadSystemAcceptsNamedAgents(t *testing.T) {
	path := writeConfig(t, "webui.yaml", `
agents:
  DB_1.eu-west: {host: "2001:db8::1"}
  db_1.eu-west:
    host: pg-2.example
    port: 65535
    timeout: 2
    description: Standby
    environment: staging
    group: Berlin
    graphs: custom.yaml
  3: {host: "[::1]", port: 1, group: "   "}
  previous: {host: pg-3.example, port: 8080}
refresh: {interval: 15s, agent_healthcheck_interval: 1.5s}
`)
	cfg, err := LoadSystem(path)
	if err != nil {
		t.Fatal(err)
	}
	a, b, c := cfg.Agents["DB_1.eu-west"], cfg.Agents["db_1.eu-west"], cfg.Agents["3"]
	if len(cfg.Agents) != 4 || a.Host != "2001:db8::1" || a.Port != 19260 || a.EffectiveTimeout() != 5*time.Second ||
		a.Group != "Default" || a.Environment != "" || c.Host != "[::1]" || c.Port != 1 || c.Group != "Default" {
		t.Fatalf("unexpected agents or defaults: %+v", cfg.Agents)
	}
	if b.Host != "pg-2.example" || b.Port != 65535 || b.EffectiveTimeout() != 2*time.Second ||
		b.Description != "Standby" || b.Environment != "staging" || b.Group != "Berlin" || b.Graphs != "custom.yaml" {
		t.Fatalf("unexpected overrides: %+v", b)
	}
	if previous := cfg.Agents["previous"]; previous.Host != "pg-3.example" || previous.Port != 8080 {
		t.Fatalf("unexpected previous endpoint: %+v", previous)
	}
	if cfg.Refresh.EffectiveInterval() != 15*time.Second || cfg.Refresh.EffectiveAgentHealthcheckInterval() != 1500*time.Millisecond {
		t.Fatalf("unexpected refresh: %+v", cfg.Refresh)
	}
}

func TestLoadSystemLegacyRegistry(t *testing.T) {
	for _, tt := range []struct {
		data, host   string
		port         int
		listen       string
		poll, health time.Duration
	}{
		{"{}", "localhost", 19260, ":19269", 5 * time.Second, 30 * time.Second},
		{"agent: {host: main}\nrefresh: {interval: 15}", "main", 19260, ":19269", 15 * time.Second, 30 * time.Second},
		{
			"ui: {listen: ''}\nrefresh: {agent_healthcheck_interval: 10}",
			"localhost", 19260, ":19269", 5 * time.Second, 10 * time.Second,
		},
		{
			"agent: {host: 127.0.0.1, port: 8080}\nui: {listen: '127.0.0.1:8081'}",
			"127.0.0.1", 8080, "127.0.0.1:8081", 5 * time.Second, 30 * time.Second,
		},
	} {
		cfg, err := LoadSystem(writeConfig(t, "webui.yaml", tt.data))
		if err != nil {
			t.Fatal(err)
		}
		a := cfg.Agents["default"]
		if len(cfg.Agents) != 1 || a != cfg.Agent || a.Group != "Default" ||
			cfg.Refresh.EffectiveInterval() != tt.poll || cfg.Refresh.EffectiveAgentHealthcheckInterval() != tt.health {
			t.Errorf("unexpected legacy defaults for %q: %+v", tt.data, cfg)
		}
		if a.Host != tt.host || a.Port != tt.port {
			t.Errorf("default agent for %q = %s:%d, want %s:%d", tt.data, a.Host, a.Port, tt.host, tt.port)
		}
		if cfg.UI.Listen != tt.listen {
			t.Errorf("ui.listen for %q = %q, want %q", tt.data, cfg.UI.Listen, tt.listen)
		}
	}
}

func TestLoadSystemRejectsInvalidSettings(t *testing.T) {
	for _, tt := range []struct {
		name, data, field string
	}{
		{"mixed", "agent: {}\nagents: {east: {host: db}}", "agent and agents"},
		{"mixed null", "agents: {east: {host: db}}\nagent: null", "agent and agents"},
		{"empty", "agents: {}", "agents"},
		{"null", "agents: null", "agents"},
		{"list", "agents: [db]", "agents"},
		{"duplicate", "agents: {east: {host: a}, east: {host: b}}", "east"},
		{"dot", "agents: {'.': {host: a}}", "agent ID"},
		{"parent", "agents: {'..': {host: a}}", "agent ID"},
		{"path", "agents: {a/b: {host: a}}", "agent ID"},
		{"escape", "agents: {'%2F': {host: a}}", "agent ID"},
		{"empty ID", "agents: {'': {host: a}}", "agent ID"},
		{"space", "agents: {'a b': {host: a}}", "agent ID"},
		{"non ASCII", "agents: {'caf\u00e9': {host: a}}", "agent ID"},
		{"null entry", "agents: {east: null}", "agents.east"},
		{"scalar", "agents: {east: a}", "agents.east"},
		{"missing", "agents: {east: {port: 80}}", "agents.east.host"},
		{"blank", "agents: {east: {host: '  '}}", "agents.east.host"},
		{"numeric", "agents: {east: {host: 42}}", "agents.east.host"},
		{"URL", "agents: {east: {host: 'http://db'}}", "agents.east.host"},
		{"embedded port", "agents: {east: {host: db:80}}", "agents.east.host"},
		{"invalid HTTP host", "agents: {east: {host: 'db|east'}}", "agents.east.host"},
		{"legacy HTTP host", "agent: {host: 'db^east'}", "agent.host"},
		{"control character", "agents: {east: {host: \"db\\0\"}}", "agents.east.host"},
		{"unknown", "agents: {east: {hots: db}}", "agents.east.hots"},
		{"duplicate field", "agents: {east: {host: a, host: b}}", "agents.east.host"},
		{"port zero", "agents: {east: {host: a, port: 0}}", "agents.east.port"},
		{"port high", "agents: {east: {host: a, port: 65536}}", "agents.east.port"},
		{"port float", "agents: {east: {host: a, port: 1.5}}", "agents.east.port"},
		{"port null", "agents: {east: {host: a, port: null}}", "agents.east.port"},
		{"negative", "agents: {east: {host: a, timeout: -5}}", "agents.east.timeout"},
		{"zero", "agents: {east: {host: a, timeout: 0s}}", "agents.east.timeout"},
		{"timeout", "agents: {east: {host: a, timeout: fast}}", "agents.east.timeout"},
		{"null timeout", "agents: {east: {host: a, timeout: null}}", "agents.east.timeout"},
		{"description", "agents: {east: {host: a, description: 4}}", "agents.east.description"},
		{"environment", "agents: {east: {host: a, environment: false}}", "agents.east.environment"},
		{"group", "agents: {east: {host: a, group: [one]}}", "agents.east.group"},
		{"graphs", "agents: {east: {host: a, graphs: null}}", "agents.east.graphs"},
		{"legacy extra", "agent: {group: West}", "agent.group"},
		{"legacy negative port", "agent: {port: -1}", "agent.port"},
		{"legacy overflow", "agent: {timeout: 20000000000}", "agent.timeout"},
		{"unknown UI", "ui: {port: 8443}", "ui.port"},
		{"invalid interval", "refresh: {interval: false}", "refresh.interval"},
		{"zero health", "refresh: {agent_healthcheck_interval: 0}", "refresh.agent_healthcheck_interval"},
		{"negative health", "refresh: {agent_healthcheck_interval: -1s}", "refresh.agent_healthcheck_interval"},
		{"invalid health", "refresh: {agent_healthcheck_interval: soon}", "refresh.agent_healthcheck_interval"},
		{"float health", "refresh: {agent_healthcheck_interval: !!float 2}", "refresh.agent_healthcheck_interval"},
		{"second document", "agent: {}\n---\nagents: {}", "document"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, "webui.yaml", tt.data)
			_, err := LoadSystem(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("want error naming file and %q, got %v", tt.field, err)
			}
		})
	}
}
