package config

import (
	"strings"
	"testing"
	"time"
)

func TestSelfConfig(t *testing.T) {
	const base = "postgres: {host: db, user: agent}\n"
	for _, tc := range []struct {
		body string
		want SelfMonitoringConfig
	}{
		{"", SelfMonitoringConfig{true, 5 * time.Second, "auto", true, time.Minute}},
		{"self_monitoring: {enabled: false, interval: 1, cgroup_io: disabled}", SelfMonitoringConfig{false, time.Second, "disabled", true, time.Minute}},
		{"self_monitoring: {interval: 1500ms, cgroup_io: enabled}", SelfMonitoringConfig{true, 1500 * time.Millisecond, "enabled", true, time.Minute}},
		{"self_monitoring: {storage_by_source: {}}", SelfMonitoringConfig{true, 5 * time.Second, "auto", true, time.Minute}},
		{"self_monitoring: {storage_by_source: {enabled: false}}", SelfMonitoringConfig{true, 5 * time.Second, "auto", false, time.Minute}},
	} {
		cfg, err := LoadAgent(writeTemp(t, base+tc.body))
		if err != nil || cfg.SelfMonitoring != tc.want {
			t.Fatalf("body %q: expected %+v, error %v", tc.body, tc.want, err)
		}
	}
	for _, body := range []string{"enabled: 'true'", "interval: 999ms", "retention: 0d", "retention: 999999999999999d", "retention_check_interval: -1", "cgroup_io: yes", "mode: on", "interval: null", "enabled: false, enabled: true"} {
		p := writeTemp(t, base+"self_monitoring: {"+body+"}")
		if _, err := LoadAgent(p); err == nil || !strings.Contains(err.Error(), p) || !strings.Contains(err.Error(), "self_monitoring."+strings.Split(body, ":")[0]) {
			t.Errorf("%s: %v", body, err)
		}
	}
}

func TestRemovedSelfRetention(t *testing.T) {
	for old, replacement := range map[string]string{"retention": "retention", "retention_check_interval": "check_interval"} {
		path := writeTemp(t, startupAgentYAML+"self_monitoring: {enabled: false, "+old+": 1h}")
		_, err := LoadAgent(path)
		requireStartupError(t, err, path, "self_monitoring."+old, "housekeeping."+replacement)
	}
}

func TestSelfStorageSetting(t *testing.T) {
	for _, body := range []string{"null", "false", "[]", "{enabled: 0}", "{enabled: 'true'}", "{enabled: null}", "{enabled: true, enabled: false}", "{other: 1}"} {
		p := writeTemp(t, "postgres: {host: db, user: agent}\nself_monitoring: {storage_by_source: "+body+"}")
		if _, err := LoadAgent(p); err == nil || !strings.Contains(err.Error(), "self_monitoring.storage_by_source") {
			t.Errorf("%s: %v", body, err)
		}
	}
	for _, file := range []string{"../../configs/config.yaml.example", "../../sandbox/configs/config.yaml"} {
		cfg, err := LoadAgent(file)
		if err != nil || !cfg.SelfMonitoring.Enabled || !cfg.SelfMonitoring.StorageBySource {
			t.Errorf("%s: expected source accounting enabled", file)
		}
	}
}

func TestCheckpointInterval(t *testing.T) {
	const base = "postgres: {host: db, user: agent}\nself_monitoring: {enabled: false, storage_by_source: {enabled: false, checkpoint_interval: "
	for value, want := range map[string]time.Duration{"10": 10 * time.Second, "10.5s": 10500 * time.Millisecond, "2m": 2 * time.Minute} {
		if cfg, err := LoadAgent(writeTemp(t, base+value+"}}")); err != nil || cfg.SelfMonitoring.CheckpointInterval != want {
			t.Errorf("%s: expected interval %v, error %v", value, want, err)
		}
	}
	for _, value := range []string{"9", "9999ms", "0", "-1", "1d", "null", "false", "'10'", "10.5", "9223372037", "9223372037s", "10, checkpoint_interval: 20"} {
		p := writeTemp(t, base+value+"}}")
		if _, err := LoadAgent(p); err == nil || !strings.Contains(err.Error(), p) || !strings.Contains(err.Error(), "self_monitoring.storage_by_source.checkpoint_interval") {
			t.Errorf("%s: %v", value, err)
		}
	}
}
