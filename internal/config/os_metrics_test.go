package config

import (
	"reflect"
	"testing"
	"time"
)

func TestOSMetricsConfig(t *testing.T) {
	const base = "postgres: {host: db, user: agent}\n"
	const fast = "collector: {interval: 500ms, query_timeout: 100ms}\n"
	for _, tc := range []struct {
		body                 string
		want                 OSMetricsConfig
		enabled, performance bool
	}{
		{"", OSMetricsConfig{Interval: 10 * time.Second}, false, false},
		{fast + "os_metrics: {}", OSMetricsConfig{Interval: 500 * time.Millisecond}, false, false},
		{fast + "os_metrics: {host_info: true, cpu: false}", OSMetricsConfig{HostInfo: true, Interval: 500 * time.Millisecond}, true, false},
		{"collector: {interval: 7s}\nos_metrics: {memory: true}", OSMetricsConfig{Memory: true, Interval: 7 * time.Second}, true, true},
		{"os_metrics: {network_interfaces: [lo, Lo], io_devices: [dm-0, absent]}", OSMetricsConfig{NetworkInterfaces: []string{"lo", "Lo"}, IODevices: []string{"dm-0", "absent"}, Interval: 10 * time.Second}, false, false},
		{"os_metrics: {cpu: true, interval: 2}", OSMetricsConfig{CPU: true, Interval: 2 * time.Second}, true, true},
		{fast + "os_metrics: {network: true, interval: 2s}", OSMetricsConfig{Network: true, Interval: 2 * time.Second}, true, true},
		{"os_metrics: {io: true, interval: 1500ms}", OSMetricsConfig{IO: true, Interval: 1500 * time.Millisecond}, true, true},
	} {
		cfg, err := LoadAgent(writeTemp(t, base+tc.body))
		if err != nil {
			t.Fatalf("%q: %v", tc.body, err)
		}
		got := cfg.OSMetrics
		if !reflect.DeepEqual(got, tc.want) || got.Enabled() != tc.enabled || got.Performance() != tc.performance {
			t.Errorf("%q: got %+v, want %+v", tc.body, got, tc.want)
		}
	}
	path := writeTemp(t, base+fast+"os_metrics: {memory: true}")
	_, err := LoadAgent(path)
	requireStartupError(t, err, path, "os_metrics.interval", "collector.interval", "1s")
	for body, field := range map[string]string{
		"null": "", "[]": "", "{}\nos_metrics: {}": "",
		"{host_info: yes}": ".host_info", "{cpu: 'true'}": ".cpu", "{memory: 1}": ".memory",
		"{io: null}": ".io", "{network: false, network: true}": ".network", "{typo: true}": ".typo",
		"{interval: null}": ".interval", "{interval: 999ms}": ".interval", "{interval: 9223372037}": ".interval",
		"{interval: 1.5}": ".interval", "{interval: '2'}": ".interval", "{interval: 0}": ".interval",
		"{network_interfaces: []}": ".network_interfaces", "{io_devices: null}": ".io_devices",
		"{network_interfaces: [eth0, eth0]}": ".network_interfaces[1]",
		"{io_devices: [sda, 7]}":             ".io_devices[1]",
		"{io_devices: [null]}":               ".io_devices[0]",
		"{network_interfaces: ['']}":         ".network_interfaces[0]",
		"{io_devices: [' dev']}":             ".io_devices[0]",
		"{io_devices: [a/b]}":                ".io_devices[0]",
		"{network_interfaces: ['a\\b']}":     ".network_interfaces[0]",
		"{io_devices: [..]}":                 ".io_devices[0]",
		"{network_interfaces: [.]}":          ".network_interfaces[0]",
		"{network_interfaces: [\"a\\tb\"]}":  ".network_interfaces[0]",
	} {
		path := writeTemp(t, base+"os_metrics: "+body)
		_, err := LoadAgent(path)
		requireStartupError(t, err, path, "os_metrics"+field)
	}
}
