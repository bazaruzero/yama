package selfmon

import "time"

const mib = 1 << 20

// Process holds the previous sample for one sequential sampling loop.
type Process struct {
	dataDir, cgroupMode string
	last                time.Time
	previous            map[string]uint64
	devices             map[string]map[string]uint64
	group               string
}

func NewProcess(dataDir, cgroupMode string) *Process {
	return &Process{dataDir: dataDir, cgroupMode: cgroupMode}
}

type readings struct {
	values          map[string]float64
	counters        map[string]uint64
	hostCPUs        int
	devices         map[string]map[string]uint64
	group, ioReason string
}

func newReadings() *readings {
	return &readings{values: make(map[string]float64, 42), counters: make(map[string]uint64, 20)}
}

// Sample reports available series and a safe reason for each missing series.
func (p *Process) Sample(now time.Time) (map[string]float64, map[string]string) {
	r := newReadings()
	r.readRuntime()
	r.readOS(p)
	return p.finish(now, r)
}

// Divisors convert counter deltas per second to the displayed units.
// CPU is measured in microseconds and GC pause time in nanoseconds.
var divisors = map[string]float64{
	"cpu_user": 1e4, "cpu_system": 1e4,
	"disk_read": 1024, "disk_write": 1024, "disk_cancel": 1024,
	"logical_read": 1024, "logical_write": 1024, "sys_read": 1, "sys_write": 1,
	"iops_read": 1, "iops_write": 1, "gc_auto": 1, "gc_forced": 1, "gc_pause": 1e6,
	"alloc_rate": mib, "voluntary": 1, "involuntary": 1, "minor_faults": 1, "major_faults": 1,
}

func (p *Process) finish(now time.Time, r *readings) (map[string]float64, map[string]string) {
	elapsed := now.Sub(p.last).Seconds()
	v := r.values
	why := make(map[string]string)
	for key, scale := range divisors {
		n, ok := r.counters[key]
		prev, known := p.previous[key]
		isIOPS := key == "iops_read" || key == "iops_write"
		boundary := deviceBoundary(p.devices[key], r.devices[key])
		switch {
		case !ok && isIOPS && r.ioReason != "":
			why[key] = r.ioReason
		case !ok:
			why[key] = "unavailable"
		case !known || elapsed <= 0 || isIOPS && r.group != p.group:
			why[key] = "no_baseline"
		case boundary != "":
			why[key] = boundary
		case n < prev:
			why[key] = "counter_reset"
		default:
			v[key] = float64(n-prev) / elapsed / scale
		}
	}
	p.devices = r.devices
	p.previous, p.last, p.group = r.counters, now, r.group
	user, u := v["cpu_user"]
	system, s := v["cpu_system"]
	if u && s {
		v["cpu_total"] = user + system
	} else {
		why["cpu_total"] = why["cpu_user"]
		if u {
			why["cpu_total"] = why["cpu_system"]
		}
	}
	for _, part := range []string{"user", "system", "total"} {
		cpu, host := "cpu_"+part, "host_"+part
		if reason := why[cpu]; reason != "" {
			why[host] = reason
		} else if r.hostCPUs > 0 {
			v[host] = v[cpu] / float64(r.hostCPUs)
		} else {
			why[host] = "unavailable"
		}
	}
	for _, key := range []string{"rss", "anon", "file", "shared", "swap", "threads", "fd_open", "fd_limit", "fs_total", "fs_used", "fs_available", "fs_percent", "goroutines", "heap_alloc", "heap_live", "heap_goal", "heap_released"} {
		if _, ok := v[key]; !ok {
			why[key] = "unavailable"
		}
	}
	return v, why
}

// A rising device can mask a reset on another in the aggregate counter.
func deviceBoundary(prev, current map[string]uint64) string {
	if len(prev) != len(current) {
		return "no_baseline"
	}
	for dev, n := range current {
		before, ok := prev[dev]
		if !ok {
			return "no_baseline"
		}
		if n < before {
			return "counter_reset"
		}
	}
	return ""
}
