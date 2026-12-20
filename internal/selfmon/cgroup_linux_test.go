package selfmon

import (
	"testing"
	"testing/fstest"
	"time"
)

func TestCgroupIO(t *testing.T) {
	fs := fstest.MapFS{
		"worker/cgroup.procs": {Data: []byte("12\n")},
		"worker/cgroup.stat":  {Data: []byte("nr_descendants 0\n")},
		"worker/io.stat":      {Data: []byte("8:0 rios=3 wios=0\n8:1 wios=4 rios=1 rbytes=100\n")},
	}
	check := func(mode string, want bool) {
		t.Helper()
		r := newReadings()
		r.cgroupIO(fs, "0::/worker\n", mode, 12)
		read, ok := r.counters["iops_read"]
		if ok != want || ok && (read != 4 || r.counters["iops_write"] != 4) {
			t.Fatalf("%s %v want %v", mode, r, want)
		}
	}
	check("auto", true)
	check("disabled", false)
	fs["worker/cgroup.stat"].Data = []byte("nr_descendants 1\n")
	check("auto", false)
	fs["worker/cgroup.stat"].Data = []byte("nr_descendants 0\n")
	fs["worker/cgroup.procs"].Data = []byte("12\n23\n")
	check("auto", false)
	check("enabled", true)
	fs["worker/io.stat"].Data = []byte("8:0 rios=3 wios=0\n8:1 wios=3\n")
	check("enabled", false)
	delete(fs, "worker/io.stat")
	check("enabled", false)
}

func TestLinuxProcess(t *testing.T) {
	p := NewProcess(t.TempDir(), "disabled")
	now := time.Now()
	p.Sample(now)
	v, why := p.Sample(now.Add(time.Second))
	for _, key := range []string{"rss", "threads", "fd_open", "fd_limit", "cpu_total", "host_total", "disk_read", "logical_read", "sys_write", "fs_total", "fs_used", "fs_available", "fs_percent", "minor_faults", "voluntary"} {
		if _, ok := v[key]; !ok || why[key] != "" {
			t.Errorf("%s %v %v", key, v, why)
		}
	}
	if why["iops_read"] == "" {
		t.Fatal(why)
	}
}

func TestMalformedDevice(t *testing.T) {
	if n, ok := ioTotal("invalid rios=7 wios=3\n", "rios", make(map[string]uint64)); ok {
		t.Fatalf("invalid device returned %d", n)
	}
}

func TestCgroupMigration(t *testing.T) {
	p := NewProcess(t.TempDir(), "enabled")
	now := time.Now()
	sample := func(group string, n uint64) map[string]float64 {
		now = now.Add(2 * time.Second)
		r := newReadings()
		r.group = group
		r.counters["iops_read"] = n
		values, _ := p.finish(now, r)
		return values
	}
	sample("a", 1)
	if v := sample("a", 9); v["iops_read"] != 4 {
		t.Fatal(v)
	}
	v := sample("b", 50)
	if _, ok := v["iops_read"]; ok {
		t.Fatal(v)
	}
}

func TestCgroupDeviceReset(t *testing.T) {
	p := NewProcess(t.TempDir(), "enabled")
	now := time.Now()
	sample := func(data string) map[string]float64 {
		now = now.Add(time.Second)
		r := newReadings()
		r.cgroupIO(fstest.MapFS{"worker/io.stat": {Data: []byte(data)}}, "0::/worker", "enabled", 12)
		v, _ := p.finish(now, r)
		return v
	}
	sample("8:0 rios=100 wios=1\n8:1 rios=10 wios=2")
	reset := sample("8:0 rios=0 wios=3\n8:1 rios=110 wios=4")
	if _, ok := reset["iops_read"]; ok || reset["iops_write"] != 4 {
		t.Errorf("masked reset %v", reset)
	}
	replaced := sample("8:2 rios=100 wios=100\n8:1 rios=111 wios=5")
	for _, key := range []string{"iops_read", "iops_write"} {
		if _, ok := replaced[key]; ok {
			t.Errorf("replacement %v", replaced)
		}
	}
	stable := sample("8:1 rios=113 wios=5\n8:2 rios=101 wios=102")
	if stable["iops_read"] != 3 || stable["iops_write"] != 2 {
		t.Fatal(stable)
	}
}
