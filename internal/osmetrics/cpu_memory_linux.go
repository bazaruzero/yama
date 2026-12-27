package osmetrics

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Invalid counters break only their own interval. CPU modes are the
// exception because the denominator depends on all eight readings.
type counter struct {
	value uint64
	// last tracks minute checks without moving the performance baseline.
	last uint64
	ok   bool
}

func parseCounter(v string) counter {
	n, err := strconv.ParseUint(v, 10, 64)
	return counter{value: n, last: n, ok: err == nil}
}

type counters struct {
	at     time.Time
	fields [8]counter
}

func (v counters) delta(old counters, i int) (float64, bool) {
	a, b := old.fields[i], v.fields[i]
	if !v.at.After(old.at) || !a.ok || !b.ok || b.value < a.last {
		return 0, false
	}
	return float64(b.value - a.value), true
}

// A refresh observes discontinuities without starting a new rate interval.
func (old counters) checkedBy(v counters) counters {
	for i, current := range v.fields {
		prior := &old.fields[i]
		if !current.ok || current.value < prior.last {
			prior.ok = false
		}
		prior.last = current.value
	}
	return old
}

type baselines struct {
	cpu, swap counters
	links     map[linkID]counters
	disks     map[diskID]counters
	topology  map[block]metadata
	refreshed time.Time
}

func (c *cycle) cpu(performance bool) {
	stat, err := c.read("proc/stat", maxFile)
	current := counters{at: c.now}
	var count int
	invalidCount := false
	var boot string
	for line := range strings.Lines(stat) {
		if c.ctx.Err() != nil {
			return
		}
		if !strings.HasPrefix(line, "cpu") && !strings.HasPrefix(line, "btime") {
			continue
		}
		if len(line) > maxLine {
			aggregate := strings.HasPrefix(line, "cpu ") || strings.HasPrefix(line, "cpu\t")
			bootRow := strings.HasPrefix(line, "btime")
			if !aggregate && !bootRow {
				invalidCount = true
			}
			if c.Info != nil && !aggregate {
				c.fail("host_info", errLimit)
			}
			if c.cfg.CPU && !bootRow {
				c.fail("cpu", errLimit)
			}
			continue
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			if strings.HasPrefix(f[0], "cpu") && f[0] != "cpu" {
				invalidCount = true
			}
			continue
		}
		switch f[0] {
		case "cpu":
			if len(f) >= 9 {
				for i := range current.fields {
					current.fields[i] = parseCounter(f[i+1])
				}
			}
		case "btime":
			if n, err := strconv.ParseInt(f[1], 10, 64); len(f) == 2 && err == nil && n > 0 && n <= 253402300799 {
				boot = time.Unix(n, 0).UTC().Format(time.RFC3339)
			}
		default:
			if _, err := strconv.ParseUint(f[0][3:], 10, 32); err == nil {
				count++
				if len(f) < 5 {
					invalidCount = true
					continue
				}
				for _, raw := range f[1:5] {
					if !parseCounter(raw).ok {
						invalidCount = true
						break
					}
				}
			}
		}
	}
	if invalidCount {
		count = 0
	}
	if c.Info != nil {
		if count > 0 {
			c.Info["host.cpu"] = Field{Value: float64(count)}
		}
		if boot != "" {
			c.Info["host.boot_time"] = Field{Text: boot}
		}
		if count == 0 || boot == "" {
			c.fail("host_info", err)
		}
	}
	if !performance {
		if c.cfg.CPU {
			c.previous.cpu = c.previous.cpu.checkedBy(current)
		}
		return
	}
	values := make(map[string]float64)
	if count > 0 {
		values["load.cpu_count"] = float64(count)
	} else {
		c.fail("cpu", err)
	}
	for _, field := range current.fields {
		if !field.ok {
			c.fail("cpu", err)
			break
		}
	}
	current.cpuShares(c.previous.cpu, values)
	c.previous.cpu = current
	load, err := c.read("proc/loadavg", 4096)
	fields := strings.Fields(load)
	for i, key := range []string{"load.avg1", "load.avg5", "load.avg15"} {
		if i < len(fields) {
			if v, err := strconv.ParseFloat(fields[i], 64); err == nil && v >= 0 && !math.IsInf(v, 0) {
				values[key] = v
				continue
			}
		}
		c.fail("cpu", err)
	}
	c.Frames = append(c.Frames, Frame{Group: "cpu", Timestamp: c.Timestamp, Values: values})
}

func (v counters) cpuShares(old counters, values map[string]float64) {
	var deltas [8]float64
	var total float64
	for i := range deltas {
		d, ok := v.delta(old, i)
		if !ok {
			return
		}
		deltas[i] = d
		total += d
	}
	if total == 0 {
		return
	}
	// Guest ticks are already in user and nice. Idle contributes only to total.
	for i, key := range []string{"cpu.user", "cpu.nice", "cpu.system", "", "cpu.iowait", "cpu.irq", "cpu.softirq", "cpu.steal"} {
		if key != "" {
			values[key] = 100 * deltas[i] / total
		}
	}
}

var memFields = map[string]string{
	"MemTotal:": "memory.total", "MemAvailable:": "memory.available", "MemFree:": "memory.free",
	"Cached:": "memory.cached", "Buffers:": "memory.buffers", "Dirty:": "memory.dirty", "Writeback:": "memory.writeback",
	"SwapTotal:": "swap.total", "SwapFree:": "swap.free",
}

func (c *cycle) memory(performance bool) {
	mem, err := c.read("proc/meminfo", maxFile)
	values := make(map[string]float64)
	for line := range strings.Lines(mem) {
		if c.ctx.Err() != nil {
			return
		}
		if len(line) > maxLine {
			name, _, _ := strings.Cut(line, ":")
			if performance && memFields[name+":"] != "" {
				c.fail("memory", errLimit)
			}
			if c.Info != nil && name == "MemTotal" {
				c.fail("host_info", errLimit)
			}
			continue
		}
		f := strings.Fields(line)
		if len(f) != 3 || f[2] != "kB" {
			continue
		}
		key := memFields[f[0]]
		if key == "" {
			continue
		}
		if kb, err := strconv.ParseUint(f[1], 10, 54); err == nil && (key != "memory.total" || kb > 0) {
			values[key] = float64(kb * 1024)
		}
	}
	total := values["memory.total"]
	if c.Info != nil {
		if total > 0 {
			c.Info["host.memory"] = Field{Value: total}
		} else {
			c.fail("host_info", err)
		}
	}
	if !performance {
		return
	}
	if len(values) != len(memFields) {
		c.fail("memory", err)
	}
	if available, ok := values["memory.available"]; ok && total > 0 && total >= available {
		values["memory.used"] = total - available
		values["memory.utilization"] = 100 * (total - available) / total
	} else {
		c.fail("memory", err)
	}
	swap, hasTotal := values["swap.total"]
	if free, ok := values["swap.free"]; ok && hasTotal && swap >= free {
		values["swap.used"] = swap - free
	} else {
		c.fail("memory", err)
	}
	c.swap(values)
	c.Frames = append(c.Frames, Frame{Group: "memory", Timestamp: c.Timestamp, Values: values})
}

func (c *cycle) swap(values map[string]float64) {
	vm, err := c.read("proc/vmstat", maxFile)
	current := counters{at: c.now}
	for line := range strings.Lines(vm) {
		if c.ctx.Err() != nil {
			return
		}
		if !strings.HasPrefix(line, "pswp") {
			continue
		}
		if len(line) > maxLine {
			c.fail("memory", errLimit)
			continue
		}
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		switch f[0] {
		case "pswpin":
			current.fields[0] = parseCounter(f[1])
		case "pswpout":
			current.fields[1] = parseCounter(f[1])
		}
	}
	old := c.previous.swap
	for i, key := range []string{"swap.in", "swap.out"} {
		if !current.fields[i].ok {
			c.fail("memory", err)
		}
		if d, ok := current.delta(old, i); ok {
			values[key] = d * float64(c.pageSize) / c.now.Sub(old.at).Seconds()
		}
	}
	c.previous.swap = current
}
