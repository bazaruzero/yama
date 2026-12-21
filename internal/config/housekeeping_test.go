package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHousekeepingConfig(t *testing.T) {
	defaults := HousekeepingConfig{true, 720 * time.Hour, 1_000_000_000, 5 * time.Minute}
	for _, tc := range []struct {
		body string
		want HousekeepingConfig
		self bool
	}{
		{"", defaults, true},
		{"housekeeping: {}", defaults, true},
		{"self_monitoring: {enabled: false}", defaults, false},
		{"housekeeping: {enabled: false}", HousekeepingConfig{false, 720 * time.Hour, 1_000_000_000, 5 * time.Minute}, true},
		{"housekeeping: {retention: &off 0, retention_max_size: *off}", HousekeepingConfig{true, 0, 0, 5 * time.Minute}, true},
		{"housekeeping: {retention: 7d, retention_max_size: 0}", HousekeepingConfig{true, 168 * time.Hour, 0, 5 * time.Minute}, true},
		{"housekeeping: {retention: 0, retention_max_size: 2GB}", HousekeepingConfig{true, 0, 2_000_000_000, 5 * time.Minute}, true},
		{"housekeeping: {retention: &seconds 60, retention_max_size: 2MB, check_interval: *seconds}", HousekeepingConfig{true, time.Minute, 2_000_000, time.Minute}, true},
		{"housekeeping: {retention: 1.5s, retention_max_size: 2KB, check_interval: 3s}", HousekeepingConfig{true, 1500 * time.Millisecond, 2000, 3 * time.Second}, true},
		{"housekeeping: {retention: 106751d, retention_max_size: 9223372036854775807B, check_interval: 9223372036}", HousekeepingConfig{true, 106751 * 24 * time.Hour, 9223372036854775807, 9223372036 * time.Second}, true},
	} {
		cfg, err := LoadAgent(writeTemp(t, startupAgentYAML+tc.body))
		if err != nil {
			t.Errorf("%s: %v", tc.body, err)
			continue
		}
		if cfg.Housekeeping != tc.want || cfg.SelfMonitoring.Enabled != tc.self || cfg.Log.Rotation != expectedLogDefaults().Rotation {
			t.Errorf("%s: policy %+v, self %v, log rotation %+v", tc.body, cfg.Housekeeping, cfg.SelfMonitoring.Enabled, cfg.Log.Rotation)
		}
	}
	for field, values := range map[string][]string{
		"enabled":            {"'true'", "yes", "null", "1", "true, enabled: false"},
		"retention":          {"null", "-1", "0s", "0d", "'0'", "1.5d", "106752d", "9223372037", "false", "0, retention: 1"},
		"retention_max_size": {"null", "-1", "1", "0B", "'0'", "1.5GB", "1GiB", "9223372036854775808B", "9223372037GB", "0, retention_max_size: 1MB"},
		"check_interval":     {"null", "-1", "0", "1d", "9223372037", "9223372037s", "1, check_interval: 2"},
		"unknown":            {"0"},
	} {
		for _, value := range values {
			prefix := "enabled: false, "
			if field == "enabled" {
				prefix = ""
			}
			p := writeTemp(t, startupAgentYAML+"housekeeping: {"+prefix+field+": "+value+"}")
			_, err := LoadAgent(p)
			requireStartupError(t, err, strconv.Quote(p), "housekeeping."+field)
		}
	}
	for _, policy := range []string{"null", "false", "[]", "{}\nhousekeeping: {}"} {
		p := writeTemp(t, startupAgentYAML+"housekeeping: "+policy)
		_, err := LoadAgent(p)
		requireStartupError(t, err, strconv.Quote(p), "housekeeping")
	}
}

func TestStorageDir(t *testing.T) {
	t.Chdir(t.TempDir())
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ body, parent, child string }{
		{"", "data", "yama-" + host + "-5432"},
		{"  port: 6543\nagent: {name: '  '}", "data", "yama-" + host + "-6543"},
		{"agent: {name: sandbox}", "data", "yama-sandbox"},
		{"agent: {name: agent-uat}\nlog: {output: file, dir: logs}", "data", "yama-agent-uat"},
		{"agent: {name: sandbox}\nstorage: {data_dir: other}", "other", "yama-sandbox"},
		{"agent: {name: " + strings.Repeat("a", 250) + "}", "data", "yama-" + strings.Repeat("a", 250)},
	} {
		cfg, err := LoadAgent(writeTemp(t, startupAgentYAML+tc.body))
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(cwd, tc.parent, tc.child); cfg.StorageDir() != want {
			t.Errorf("got %q, want %q", cfg.StorageDir(), want)
		}
	}
	for _, name := range []string{".", "..", "a/b", "a\\b", "a:b", "CON", "LPT2.txt", ".hidden", "end.", "x y", strings.Repeat("a", 251)} {
		p := writeTemp(t, startupAgentYAML+"agent: {name: "+strconv.Quote(name)+"}")
		_, err := LoadAgent(p)
		requireStartupError(t, err, strconv.Quote(p), "agent.name")
	}
	for _, dataDir := range []string{"null", "false", "1", "''", "'  '", "\"bad\\0path\""} {
		p := writeTemp(t, startupAgentYAML+"storage: {data_dir: "+dataDir+"}")
		_, err := LoadAgent(p)
		requireStartupError(t, err, strconv.Quote(p), "storage.data_dir")
	}
}

func TestStorageConflicts(t *testing.T) {
	t.Chdir(t.TempDir())
	const base = startupAgentYAML + "agent: {name: test}\n"
	for _, dir := range []string{"data/yama-test", "data/yama-test/nested", "data/yama-test/../logs"} {
		p := writeTemp(t, base+"log: {output: file, dir: "+dir+"}")
		_, err := LoadAgent(p)
		requireStartupError(t, err, strconv.Quote(p), "storage.data_dir", "log.dir")
	}
	if _, err := os.Stat("data"); !os.IsNotExist(err) {
		t.Fatalf("created storage during validation: %v", err)
	}
	const root = "data/yama-test"
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(root, "agent.yaml")
	writeStartupFile(t, cfg, base)
	_, err := LoadAgent(cfg)
	requireStartupError(t, err, "storage.data_dir", cfg)
	writeStartupFile(t, "agent.yaml", base+"sql_dir: data/yama-test\n")
	metrics := filepath.Join(root, "metrics.yaml")
	writeStartupFile(t, metrics, disabledFileYAML)
	_, _, err = Load("agent.yaml", metrics, nil)
	requireStartupError(t, err, "storage.data_dir", metrics)
	writeStartupFile(t, "metrics.yaml", disabledFileYAML)
	if _, _, err := Load("agent.yaml", "metrics.yaml", nil); err != nil {
		t.Fatal(err)
	}
	writeStartupFile(t, "metrics.yaml", strings.Replace(disabledFileYAML, "enabled: false", "enabled: true", 1))
	_, _, err = Load("agent.yaml", "metrics.yaml", nil)
	requireStartupError(t, err, "storage.data_dir", "metrics.yaml", "query.file")
}

func TestStorageAliases(t *testing.T) {
	t.Chdir(t.TempDir())
	const base = startupAgentYAML + "agent: {name: test}\n"
	for _, parent := range []string{"logs/yama-test-2026-12-01-1.log", "logs/.yama-test.yama-lock/next"} {
		p := writeTemp(t, base+"log: {output: both, dir: logs}\nstorage: {data_dir: "+parent+"}")
		_, err := LoadAgent(p)
		requireStartupError(t, err, p, "storage.data_dir", "log.dir")
	}
	if err := os.MkdirAll("data/yama-test/sub", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("data/yama-test/sub", "link"); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	p := writeTemp(t, base+"log: {output: both, dir: link/../logs}")
	_, err := LoadAgent(p)
	requireStartupError(t, err, p, "storage.data_dir", "log.dir")
	writeStartupFile(t, "data/yama-test/sub/sample.sql", "SELECT 1")
	if err := os.Symlink("link/sample.sql", "query.sql"); err != nil {
		t.Fatal(err)
	}
	p, metrics := startupConfigPaths(t, "agent: {name: test}\nsql_dir: .\n", "metrics: [{name: test, type: gauge, query: {file: query.sql}}]")
	_, _, err = Load(p, metrics, nil)
	requireStartupError(t, err, p, metrics, "storage.data_dir", "query.file")
}

func TestStorageAtWorkingDirectory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "yama-test")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	p := writeTemp(t, startupAgentYAML+"agent: {name: test}\nstorage: {data_dir: ..}\nlog: {output: file, dir: .}")
	_, err := LoadAgent(p)
	requireStartupError(t, err, p, "storage.data_dir", "log.dir")
}

func TestStorageParentMustBeDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	writeStartupFile(t, "regular", "keep")
	for _, parent := range []string{"regular", "regular/../data", "regular/data"} {
		t.Run(parent, func(t *testing.T) {
			p := writeTemp(t, startupAgentYAML+"storage: {data_dir: "+parent+"}")
			_, err := LoadAgent(p)
			requireStartupError(t, err, p, "storage.data_dir", "not a directory")
		})
	}
	p := writeTemp(t, startupAgentYAML+"storage: {data_dir: missing/nested}\nlog: {output: file, dir: regular/child}")
	if _, err := LoadAgent(p); err != nil {
		t.Fatalf("missing directories or invalid log setup prevented storage preflight: %v", err)
	}
}
