package osmetrics

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestHostCatalog(t *testing.T) {
	if !reflect.DeepEqual(InfoNames, strings.Fields("host.fqdn host.ip_addresses host.os host.kernel host.boot_time host.cpu host.memory")) {
		t.Fatal(InfoNames)
	}
	for _, tc := range []struct {
		group, unit, names string
		family, text       bool
	}{
		{"host_info", "", "host.fqdn host.ip_addresses host.os host.kernel host.boot_time", false, true},
		{"host_info", "count", "host.cpu", false, false},
		{"host_info", "B", "host.memory", false, false},
		{"cpu", "%", "cpu.total cpu.user cpu.nice cpu.system cpu.iowait cpu.irq cpu.softirq cpu.steal", false, false},
		{"cpu", "count", "load.avg1 load.avg5 load.avg15 load.cpu_count", false, false},
		{"memory", "%", "memory.utilization", false, false},
		{"memory", "B", "memory.total memory.used memory.available memory.free memory.cached memory.buffers memory.dirty memory.writeback swap.total swap.used swap.free", false, false},
		{"memory", "B/s", "swap.in swap.out", false, false},
		{"network", "B/s", "network.traffic", true, false},
		{"network", "packets/s", "network.packets", true, false},
		{"network", "events/s", "network.errors_drops", true, false},
		{"io", "ms", "io.latency", true, false},
		{"io", "IOPS", "io.iops", true, false},
		{"io", "B/s", "io.traffic", true, false},
		{"io", "%", "io.utilization", true, false},
		{"", "", "cpu.idle cpu.guest Host.os host.name network io.device swap memory.unknown", false, false},
	} {
		for _, name := range strings.Fields(tc.names) {
			if Group(name) != tc.group || Unit(name) != tc.unit || IsFamily(name) != tc.family || IsText(name) != tc.text {
				t.Errorf("bad catalog entry for %q", name)
			}
		}
	}
	raw, err := json.Marshal(Sample{Timestamp: time.Unix(0, 0).UTC(), Values: map[string]float64{}})
	if err != nil || string(raw) != `{"timestamp":"1970-01-01T00:00:00Z","values":{}}` {
		t.Fatal(string(raw), err)
	}
}
