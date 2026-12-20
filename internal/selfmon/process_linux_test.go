package selfmon

import (
	"testing"
	"time"
)

func TestProcessRates(t *testing.T) {
	p := NewProcess(t.TempDir(), "disabled")
	now := time.Now()
	sample := func(seconds int, user, system uint64, io string) map[string]float64 {
		r := newReadings()
		r.hostCPUs = 16
		r.counters["cpu_user"] = user
		r.counters["cpu_system"] = system
		r.parseIO(io)
		r.parseStatus("VmRSS: 2048 kB\nRssAnon: invalid kB\nVmSwap: 0 kB\nThreads: 4\n")
		values, reasons := p.finish(now.Add(time.Duration(seconds)*time.Second), r)
		if values["rss"] != 2 || values["threads"] != 4 || reasons["anon"] == "" {
			t.Fatalf("status %v %v", values, reasons)
		}
		if _, ok := values["swap"]; !ok || values["swap"] != 0 {
			t.Fatal("zero swap missing")
		}
		return values
	}
	first := sample(0, 0, 0, "write_bytes: 100\ncancelled_write_bytes: 40\nsyscr: 3")
	if _, ok := first["cpu_total"]; ok {
		t.Fatal(first)
	}
	got := sample(1, 1000000, 500000, "write_bytes: 1124\ncancelled_write_bytes: 2088\nsyscr: 3")
	for key, want := range map[string]float64{"cpu_user": 100, "cpu_system": 50, "cpu_total": 150, "host_total": 9.375, "disk_write": 1, "disk_cancel": 2, "sys_read": 0} {
		if v, ok := got[key]; !ok || v != want {
			t.Errorf("%s got %v want %v", key, got, want)
		}
	}
	reset := sample(3, 0, 3000000, "write_bytes: 5\nsyscr: bad")
	for _, key := range []string{"cpu_total", "host_total", "disk_write", "disk_cancel", "sys_read"} {
		if _, ok := reset[key]; ok {
			t.Errorf("fabricated %s %v", key, reset)
		}
	}
	if reset["cpu_system"] != 125 {
		t.Fatal(reset)
	}
	next := sample(4, 0, 3000000, "syscr: 5")
	if _, ok := next["sys_read"]; ok {
		t.Fatal(next)
	}
	same := sample(4, 1, 3000000, "syscr: 5")
	if _, ok := same["cpu_total"]; ok {
		t.Fatal(same)
	}
}
