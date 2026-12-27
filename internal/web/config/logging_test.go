package config

import (
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/logname"
)

func TestDashboardLogging(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "debug")
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	key := logname.Key{Date: "2026-12-15", Seq: 1}
	for _, tc := range []struct{ name, settings, port string }{
		{"legacy", "agent: {host: pg}", "19269"},
		{"previous loopback address", "ui: {listen: '127.0.0.1:8081'}", "8081"},
		{"directory", "agents: {a: {host: a}, b: {host: b}}\nui: {listen: '[::1]:8089', name: '  '}\nlog: {}", "8089"},
		{"ephemeral", "ui: {listen: ':0'}", "0"},
		{"empty port", "ui: {listen: 'localhost:'}", "0"},
		{"service port", "ui: {listen: ':http'}", "http"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := LoadSystem(writeConfig(t, "webui.yaml", tc.settings))
			if err != nil {
				t.Fatal(err)
			}
			if cfg.InstanceName() != net.JoinHostPort(host, tc.port) {
				t.Fatalf("instance = %q, want local hostname with port %s", cfg.InstanceName(), tc.port)
			}
			if cfg.Log.Level != "info" || cfg.Log.Output != "stderr" || cfg.Log.Format != "text" ||
				cfg.Log.Stats != (config.LogStatsConfig{}) || cfg.Log.IncludeSQL || cfg.Log.SlowQueryThresholdPct != 0 {
				t.Errorf("unexpected dashboard defaults: %+v", cfg.Log)
			}
			want := config.LogRotationConfig{
				Enabled: true, Interval: 24 * time.Hour, MaxSize: 100_000_000,
				Retention: 7 * 24 * time.Hour, MaxTotalSize: 1_000_000_000, Compress: true,
			}
			if cfg.Log.Rotation != want {
				t.Errorf("default rotation = %+v, want %+v", cfg.Log.Rotation, want)
			}
		})
	}
	for _, tc := range []struct{ settings, port string }{
		{"", "19269"},
		{"ui: {listen: ':8089'}", "8089"},
	} {
		t.Run("automatic filename "+tc.port, func(t *testing.T) {
			cfg, err := LoadSystem(writeConfig(t, "webui.yaml", tc.settings+"\nlog: {level: error, output: file, dir: ./logs}"))
			if err != nil {
				t.Fatal(err)
			}
			identity := "web-" + host + "-" + tc.port
			if cfg.Log.Level != "error" || cfg.Log.FileAgent != identity || cfg.Log.FileMask == nil ||
				cfg.Log.FileMask.Render(key) != "yama-"+identity+"-2026-12-15-1.log" {
				t.Fatalf("unexpected file settings: %+v", cfg.Log)
			}
		})
	}
	t.Run("explicit identity and independent override", func(t *testing.T) {
		t.Setenv("YAMA_LOG_LEVEL", "error")
		t.Setenv("YAMA_WEB_LOG_LEVEL", "debug")
		path := writeConfig(t, "webui.yaml", `
agents: {db: {host: pg}}
ui: {name: ops}
log:
  level: error
  output: both
  dir: ./logs
  file_mask: "{date}_{ui.name}_{seq}.log"
  format: json
  rotation: {enabled: false, interval: 30, max_size: 45KB, retention: 2d, max_total_size: 5MB, compress: false}
`)
		cfg, err := LoadSystem(path)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.UI.Name != "ops" || cfg.InstanceName() != "ops" || cfg.Log.FileAgent != "web-ops" ||
			cfg.Log.FileMask == nil || cfg.Log.FileMask.Render(key) != "2026-12-15_ops_1.log" {
			t.Fatalf("unexpected dashboard identity: %+v", cfg)
		}
		want := config.LogRotationConfig{Interval: 30 * time.Second, MaxSize: 45_000, Retention: 48 * time.Hour, MaxTotalSize: 5_000_000}
		if cfg.Log.Level != "debug" || cfg.Log.Output != "both" || cfg.Log.Dir != "./logs" || cfg.Log.Format != "json" || cfg.Log.Rotation != want {
			t.Errorf("unexpected settings: %+v", cfg.Log)
		}
		agent, err := config.LoadAgent(writeConfig(t, "config.yaml", "postgres: {host: pg, user: monitor}"))
		if err != nil {
			t.Fatal(err)
		}
		if agent.Log.Level != "error" {
			t.Fatalf("agent level = %q, want error despite dashboard override", agent.Log.Level)
		}
	})

	for _, tc := range []struct{ name, settings, field, override string }{
		{"non-string name", "ui: {name: 42}", "ui.name", ""},
		{"null name", "ui: {name: null}", "ui.name", ""},
		{"duplicate name", "ui: {name: east, name: west}", "ui.name", ""},
		{"unparseable listen", "ui: {listen: 'secret'}", "ui.listen", ""},
		{"invalid port", "ui: {listen: ':65536'}", "ui.listen", ""},
		{"invalid service", "ui: {listen: ':secret@host'}", "ui.listen", ""},
		{"credentials in name", "ui: {name: 'user:secret@host'}", "ui.name", ""},
		{"unsafe name", "ui: {name: '../secret'}\nlog: {output: file, dir: .}", "ui.name", ""},
		{"reserved identity", "ui: {name: NUL}\nlog: {output: file, dir: .}", "ui.name", ""},
		{"duplicate log", "log: {}\nlog: {}", "config.log", ""},
		{"null log", "log: null", "log", ""},
		{"unknown", "log: {file: app.log}", "log.file", ""},
		{"statistics", "log: {stats: {enabled: false}}", "log.stats", ""},
		{"SQL", "log: {include_sql: false}", "log.include_sql", ""},
		{"slow query", "log: {slow_query_threshold_pct: 80}", "log.slow_query_threshold_pct", ""},
		{"duplicate", "log: {level: error, level: debug}", "log.level", ""},
		{"invalid override", "agent: {}", "YAMA_WEB_LOG_LEVEL", "secret"},
		{"override with invalid level", "log: {level: warn}", "log.level", "debug"},
		{"output", "log: {output: stdout}", "log.output", ""},
		{"format", "log: {format: null}", "log.format", ""},
		{"missing dir", "log: {output: file}", "log.dir", ""},
		{"blank dir", "log: {output: both, dir: ' '}", "log.dir", ""},
		{"mask type", "log: {file_mask: 4}", "log.file_mask", ""},
		{"missing separator", "log: {file_mask: '{ui.name}{seq}-{date}'}", "log.file_mask", ""},
		{"digits only", "log: {file_mask: '{seq}12{ui.name}-{date}'}", "log.file_mask", ""},
		{"two names", "log: {file_mask: '{date}_{ui.name}_{seq}_{ui.name}'}", "log.file_mask", ""},
		{"archive suffix", "log: {file_mask: '{date}_{ui.name}_{seq}.Gz'}", "log.file_mask", ""},
		{"unsafe mask", "log: {file_mask: '../secret{date}_{ui.name}_{seq}'}", "log.file_mask", ""},
		{"long mask", "log: {file_mask: '" + strings.Repeat("x", 224) + "{date}_{ui.name}_{seq}'}", "log.file_mask", ""},
		{"null rotation", "log: {rotation: null}", "log.rotation", ""},
		{"unknown rotation", "log: {rotation: {age: 5d}}", "log.rotation.age", ""},
		{"duplicate rotation", "log: {rotation: {enabled: true, enabled: false}}", "log.rotation.enabled", ""},
		{"boolean", "log: {rotation: {compress: 'true'}}", "log.rotation.compress", ""},
		{"zero interval", "log: {rotation: {enabled: false, interval: 0}}", "log.rotation.interval", ""},
		{"interval overflow", "log: {rotation: {interval: 9223372037}}", "log.rotation.interval", ""},
		{"days for interval", "log: {rotation: {interval: 1d}}", "log.rotation.interval", ""},
		{"retention overflow", "log: {rotation: {retention: 106752d}}", "log.rotation.retention", ""},
		{"fractional size", "log: {rotation: {max_size: 1.5MB}}", "log.rotation.max_size", ""},
		{"size overflow", "log: {rotation: {max_total_size: 9223372037GB}}", "log.rotation.max_total_size", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("YAMA_WEB_LOG_LEVEL", tc.override)
			path := writeConfig(t, "webui.yaml", tc.settings)
			_, err := LoadSystem(path)
			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), tc.field) || strings.Contains(err.Error(), "secret") {
				t.Fatalf("expected file and %s without values, got %v", tc.field, err)
			}
		})
	}
	t.Run("agent placeholder", func(t *testing.T) {
		path := writeConfig(t, "webui.yaml", "log: {file_mask: '{date}_{agent.name}_{seq}.log'}")
		_, err := LoadSystem(path)
		if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), "log.file_mask") || !strings.Contains(err.Error(), "{ui.name}") {
			t.Fatalf("missing dashboard placeholder diagnostic: %v", err)
		}
	})
}

func TestDashboardLogNames(t *testing.T) {
	path := writeConfig(t, "graphs.yaml", "graphs: [{name: 'https://user:secret@host/', metric: 'token=secret'}]")
	graphs, err := LoadGraphs(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := graphs.Graphs[0]; got.Name != "https://user:secret@host/" || got.Metric[0] != "token=secret" {
		t.Fatalf("logging changed the configured graph: %+v", got)
	}
	for _, name := range []string{"Active Sessions (total)", "Connection Utilization %", "db_stats.commits"} {
		path := writeConfig(t, "graphs.yaml", "graphs: [{name: '"+name+"', metric: ['"+name+"', '"+name+"']}]")
		if _, err := LoadGraphs(path); err == nil || strings.Count(err.Error(), strconv.Quote(name)) != 2 {
			t.Errorf("expected graph and duplicate metric names in %v", err)
		}
	}
}

func TestDashboardLogOwnership(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	t.Setenv("YAMA_LOG_LEVEL", "")
	t.Chdir(t.TempDir())
	const settings = "ui: {name: ops}\nlog: {output: file, dir: .}"
	web := func(settings string) config.LogConfig {
		t.Helper()
		cfg, err := LoadSystem(writeConfig(t, "webui.yaml", settings))
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Log
	}
	agent := func(name string) config.LogConfig {
		t.Helper()
		cfg, err := config.LoadAgent(writeConfig(t, "config.yaml", "postgres: {host: pg, user: monitor}\nagent: {name: "+name+"}\nlog: {output: file, dir: .}"))
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Log
	}
	path := writeConfig(t, "webui.yaml", settings)
	cfg, err := LoadSystem(path)
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := cfg.LogInputs(path, "graphs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	out, err := logging.OpenOutput(cfg.Log, io.Discard, inputs...)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err := io.WriteString(out, "first\n"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		cfg  config.LogConfig
		busy bool
	}{
		{"same dashboard", cfg.Log, true},
		{"changed mask", web("ui: {name: ops}\nlog: {output: file, dir: ., file_mask: '{date}_{ui.name}_{seq}.log'}"), true},
		{"reserved agent", agent("web-ops"), true},
		{"independent dashboard", web("ui: {name: other}\nlog: {output: file, dir: .}"), false},
		{"independent agent", agent("ops"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			second, err := logging.OpenOutput(tc.cfg, io.Discard)
			if second != nil {
				defer second.Close()
			}
			if tc.busy {
				if err == nil || !strings.Contains(err.Error(), "busy") || !strings.Contains(err.Error(), ".yama-web-ops.yama-lock") {
					t.Fatalf("expected busy dashboard lock, got %v", err)
				}
			} else if err != nil {
				t.Fatalf("independent writer: %v", err)
			}
		})
	}
	if _, err := os.Stat(".yama-web-ops.yama-start"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(out, "second\n"); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardInputPathDiagnostics(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"#!sandbox.{local}/my graphs.yaml", `C:\settings\my graphs.yaml`} {
		_, systemErr := LoadSystem(path)
		_, graphsErr := LoadGraphs(path)
		for _, err := range []error{systemErr, graphsErr} {
			if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), strconv.Quote(path)) ||
				strings.Count(err.Error(), "my graphs.yaml") != 1 {
				t.Errorf("expected one local path and the original missing-file cause: %v", err)
			}
		}
	}
}

func TestDashboardLogInputs(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	t.Chdir(t.TempDir())
	shared, err := filepath.Abs("shared.yaml")
	if err != nil {
		t.Fatal(err)
	}
	override := writeConfig(t, "absolute.yaml", "graphs: []")
	path := writeConfig(t, "webui.yaml", `
agents:
  one: {host: pg, graphs: local.yaml}
  two: {host: pg, graphs: ./local.yaml}
  three: {host: pg, graphs: '`+override+`'}
`)
	cfg, err := LoadSystem(path)
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := cfg.LogInputs(path, "shared.yaml")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{path, shared, filepath.Join(filepath.Dir(path), "local.yaml"), override}
	slices.Sort(inputs)
	slices.Sort(want)
	if !slices.Equal(inputs, want) {
		t.Fatalf("protected inputs = %v, want %v", inputs, want)
	}
}
