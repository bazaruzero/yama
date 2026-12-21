package osmetrics

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

func frame(t *testing.T, b Batch, group string) Frame {
	t.Helper()
	for _, fr := range b.Frames {
		if fr.Group == group {
			if fr.Timestamp != b.Timestamp || fr.Timestamp.Location() != time.UTC {
				t.Fatal("wrong frame timestamp")
			}
			return fr
		}
	}
	t.Fatalf("missing %s frame in %+v", group, b)
	return Frame{}
}

func checkValue(t *testing.T, values map[string]float64, key string, want float64) {
	t.Helper()
	if got, ok := values[key]; !ok || got != want {
		t.Fatalf("want %s=%v, got %v", key, want, values)
	}
}
func checkGap(t *testing.T, values map[string]float64, key string) {
	t.Helper()
	if got, ok := values[key]; ok {
		t.Fatalf("unexpected %s=%v", key, got)
	}
}

const processors = "cpu0 1 2 3 4\ncpu1 1 2 3 4\ncpu3 1 2 3 4\ncpu4 1 2 3 4\nbtime 1\n"
const memory = "MemTotal: 16777216 kB\nMemAvailable: 6291456 kB\nMemFree: 1048576 kB\nCached: 3 kB\nBuffers: 4 kB\nDirty: 5 kB\nWriteback: 6 kB\nSwapTotal: 12 kB\nSwapFree: 11 kB\n"

func TestCPUAndMemorySharedReads(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{CPU: true, Memory: true, HostInfo: true})
	f.put("proc/stat", "cpu  2 0 0 0 0 0 0 0 0 0\n"+processors)
	f.put("proc/loadavg", "1.10 0.5 0.04 1/123 12345\n")
	f.put("proc/meminfo", memory)
	f.put("proc/vmstat", "pswpin 42\npswpout 5\n")
	b := s.Sample(t.Context(), start, true, true)
	if f.opens["proc/stat"] != 1 || f.opens["proc/meminfo"] != 1 || b.Info["host.cpu"].Value != 4 || b.Info["host.memory"].Value != 16<<30 {
		t.Fatal(f.opens, b.Info)
	}
	if b.Failed["cpu"] != "" || b.Failed["memory"] != "" {
		t.Fatal(b.Failed)
	}
	if got := frame(t, b, "cpu").Values; !reflect.DeepEqual(got, map[string]float64{"load.cpu_count": 4, "load.avg1": 1.1, "load.avg5": 0.5, "load.avg15": 0.04}) {
		t.Fatal(got)
	}
	want := map[string]float64{"memory.total": 16 << 30, "memory.available": 6 << 30, "memory.used": 10 << 30, "memory.free": 1 << 30, "memory.utilization": 62.5, "memory.cached": 3072, "memory.buffers": 4096, "memory.dirty": 5120, "memory.writeback": 6144, "swap.total": 12288, "swap.free": 11264, "swap.used": 1024}
	if got := frame(t, b, "memory").Values; !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	f.put("proc/stat", "cpu 27 5 10 40 6 7 4 3 21 2\n"+processors)
	b = s.Sample(t.Context(), start.Add(time.Second), true, false)
	cpu := frame(t, b, "cpu")
	for k, v := range map[string]float64{"user": 25, "nice": 5, "system": 10, "iowait": 6, "irq": 7, "softirq": 4, "steal": 3} {
		checkValue(t, cpu.Values, "cpu."+k, v)
	}
	if len(cpu.Values) != 11 || len(b.Info) > 0 {
		t.Fatal(b)
	}
}

func TestCPUInvalidResetAndIdentity(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{CPU: true})
	f.put("proc/loadavg", "NaN -1 2.5\n")
	f.put(hostnameFile, "db")
	run := func(seconds int, values string, refresh bool) map[string]float64 {
		f.put("proc/stat", "cpu "+values+"\n"+processors)
		b := s.Sample(t.Context(), start.Add(time.Duration(seconds)*time.Second), true, refresh)
		if b.Failed["cpu"] != "invalid_data" {
			t.Fatal(b.Failed)
		}
		got := frame(t, b, "cpu").Values
		checkGap(t, got, "load.avg1")
		checkGap(t, got, "load.avg5")
		checkValue(t, got, "load.avg15", 2.5)
		return got
	}
	checkGap(t, run(0, "100 0 0 0 0 0 0 0", false), "cpu.user")
	checkGap(t, run(1, "99 0 0 1 0 0 0 0", false), "cpu.user")
	checkValue(t, run(2, "99 0 0 2 0 0 0 0", false), "cpu.user", 0)
	checkGap(t, run(2, "99 0 0 3 0 0 0 0", false), "cpu.user")
	checkGap(t, run(3, "99 0 0 3 0 0 0 0", false), "cpu.user")
	checkGap(t, run(4, "99 0 1 4 0 0 0", false), "cpu.user")
	checkGap(t, run(5, "99 0 1 4 0 0 0 0", false), "cpu.user")
	f.put("etc/hosts", "127.0.1.1 db.example db\n")
	checkGap(t, run(6, "100 0 1 5 0 0 0 0", true), "cpu.user")
	checkValue(t, run(7, "101 0 1 8 0 0 0 0", false), "cpu.user", 25)
	delete(f.MapFS, "etc/hosts")
	checkGap(t, run(8, "102 0 1 9 0 0 0 0", true), "cpu.user")
}

func TestCPUCountRejectsMalformedRows(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{CPU: true, HostInfo: true})
	f.put("proc/stat", "cpu 1 2 3 4 5 6 7 8\ncpu0 1 2 3 4\ncpu1 bogus\n")
	f.put("proc/loadavg", "1 2 3 0/1 1\n")
	b := s.Sample(t.Context(), start, true, true)
	checkGap(t, frame(t, b, "cpu").Values, "load.cpu_count")
	if _, ok := b.Info["host.cpu"]; ok || b.Failed["cpu"] != "invalid_data" {
		t.Fatal("unknown count must not replace the last observation")
	}
}

func TestCPURefreshChecksAggregate(t *testing.T) {
	for _, tc := range []struct {
		name, minute string
		gap          bool
	}{
		{"reset", "cpu 1 0 0 10 0 0 0 0\n", true},
		{"missing", "", true},
		{"after_refresh", "cpu 140 0 0 10 0 0 0 0\n", true},
		{"valid", "cpu 110 0 0 10 0 0 0 0\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := setup(config.OSMetricsConfig{CPU: true, HostInfo: true})
			f.put("proc/loadavg", "1 2 3 0/1 1\n")
			run := func(second int, performance bool, aggregate string) Batch {
				f.put("proc/stat", aggregate+processors)
				return s.Sample(t.Context(), start.Add(time.Duration(second)*time.Second), performance, true)
			}
			run(0, true, "cpu 100 0 0 0 0 0 0 0\n")
			if b := run(60, false, tc.minute); len(b.Frames) > 0 {
				t.Fatal("unexpected rate on refresh")
			}
			cpu := frame(t, run(120, true, "cpu 120 0 0 60 0 0 0 0\n"), "cpu").Values
			if tc.gap {
				checkGap(t, cpu, "cpu.user")
			} else {
				checkValue(t, cpu, "cpu.user", 25)
			}
			checkValue(t, cpu, "load.cpu_count", 4)
		})
	}
}

func TestCPUMemoryMixedOversizedRows(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{CPU: true, HostInfo: true, Memory: true})
	f.put("proc/loadavg", "1 2 3 0/1 1\n")
	f.put("proc/stat", "cpu 100 0 0 0 0 0 0 0\n"+processors)
	f.put("proc/meminfo", memory)
	f.put("proc/vmstat", "pswpin 1\npswpout 10\n")
	s.Sample(t.Context(), start, true, true)
	huge := strings.Repeat("0 ", 50000) + "\n"
	f.put("proc/stat", "cpu 120 0 0 60 0 0 0 0\nintr "+huge+processors)
	f.put("proc/meminfo", strings.Replace(memory, "Dirty: 5 kB\n", "Dirty: "+huge, 1))
	f.put("proc/vmstat", "pswpin "+huge+"pswpout 10\n")
	b := s.Sample(t.Context(), start.Add(time.Second), true, true)
	if b.Failed["cpu"] != "" || b.Info["host.boot_time"].Text != "1970-01-01T00:00:01Z" || b.Info["host.cpu"].Value != 4 {
		t.Fatal(b)
	}
	checkValue(t, frame(t, b, "cpu").Values, "cpu.user", 25)
	mem := frame(t, b, "memory").Values
	checkValue(t, mem, "memory.utilization", 62.5)
	checkGap(t, mem, "memory.dirty")
	checkGap(t, mem, "swap.in")
	checkValue(t, mem, "swap.out", 0)
	if b.Failed["memory"] != "limit" {
		t.Fatal(b.Failed)
	}
	f.put("proc/stat", "cpu "+huge+processors)
	b = s.Sample(t.Context(), start.Add(2*time.Second), true, true)
	if b.Failed["cpu"] != "limit" || b.Info["host.cpu"].Value != 4 {
		t.Fatal(b)
	}
	checkGap(t, frame(t, b, "cpu").Values, "cpu.user")
}

func TestMemoryPartial(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{Memory: true})
	f.put("proc/meminfo", "MemTotal: 500 kB\nMemFree: 5 kB\nWriteback: -1 kB\nDirty: 18446744073709551615 kB\nSwapTotal: 0 kB\nSwapFree: 0 kB\n")
	b := s.Sample(t.Context(), start, true, true)
	if b.Failed["memory"] == "" || len(b.Failed) != 1 || f.opens["proc/stat"] != 0 {
		t.Fatal(b)
	}
	got := frame(t, b, "memory").Values
	if !reflect.DeepEqual(got, map[string]float64{"memory.free": 5120, "memory.total": 512000, "swap.total": 0, "swap.free": 0, "swap.used": 0}) {
		t.Fatal(got)
	}
	f.put("proc/meminfo", "MemTotal: 2 kB\nMemAvailable: 4 kB\nSwapTotal: 0 kB\nSwapFree: 3 kB\n")
	got = frame(t, s.Sample(t.Context(), start, true, false), "memory").Values
	for _, k := range []string{"memory.utilization", "memory.used", "swap.used"} {
		checkGap(t, got, k)
	}
}

func TestSwapIndependentBaselines(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{Memory: true})
	s.pageSize = 16384
	f.put("proc/meminfo", memory)
	run := func(seconds int, body string) map[string]float64 {
		if body == "" {
			delete(f.MapFS, "proc/vmstat")
		} else {
			f.put("proc/vmstat", body)
		}
		b := s.Sample(t.Context(), start.Add(time.Duration(seconds)*time.Second), true, false)
		got := frame(t, b, "memory").Values
		checkValue(t, got, "memory.utilization", 62.5)
		return got
	}
	checkGap(t, run(0, "pswpin 2\npswpout 42\n"), "swap.in")
	s.Sample(t.Context(), start.Add(3*time.Second), false, true)
	got := run(4, "pswpin 1\npswpout 44\n")
	checkGap(t, got, "swap.in")
	checkValue(t, got, "swap.out", 8192)
	got = run(5, "pswpin 1\npswpout -1\n")
	checkValue(t, got, "swap.in", 0)
	checkGap(t, got, "swap.out")
	got = run(6, "pswpin 2\npswpout 46\n")
	checkValue(t, got, "swap.in", 16384)
	checkGap(t, got, "swap.out")
	checkGap(t, run(7, ""), "swap.in")
	checkGap(t, run(8, "pswpin 3\npswpout 47\n"), "swap.in")
}
