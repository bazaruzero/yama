package osmetrics

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func selection(names []string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

func validDevice(name string) bool {
	return len(name) <= maxLabel && validText(name) && !strings.Contains(name, "/") && name != "." && name != ".."
}

// Only missing or malformed fields lose their baselines.
func (c *cycle) row(group string, f []string, indexes ...int) counters {
	v := counters{at: c.now}
	for i, index := range indexes {
		if index < len(f) {
			v.fields[i] = parseCounter(f[index])
		}
		if !v.fields[i].ok {
			c.fail(group, nil)
		}
	}
	return v
}

type families map[string]map[string]float64

func (f families) add(name, label string, value float64) {
	if f[name] == nil {
		f[name] = make(map[string]float64)
	}
	f[name][label] = value
}

type linkID struct{ name, index string }

var dockerBridge = regexp.MustCompile("^br-[0-9A-Fa-f]{12}$")

func (s *Sampler) includeInterface(name string) bool {
	if len(s.interfaces) > 0 {
		return s.interfaces[name]
	}
	for _, prefix := range []string{"docker", "veth", "cni", "flannel"} {
		if strings.HasPrefix(name, prefix) {
			return false
		}
	}
	return name != "lo" && !dockerBridge.MatchString(name)
}

func (c *cycle) network() {
	values := make(families)
	next := make(map[linkID]counters)
	body, err := c.read("proc/net/dev", maxFile)
	if err != nil || body == "" {
		c.fail("network", err)
	}
	for line := range strings.Lines(body) {
		if c.ctx.Err() != nil {
			return
		}
		if len(line) > maxLine {
			c.fail("network", errLimit)
			continue
		}
		colon := strings.LastIndexByte(line, ':')
		if colon < 0 {
			if !strings.Contains(line, "|") && strings.TrimSpace(line) != "" {
				c.fail("network", nil)
			}
			continue
		}
		name := strings.TrimSpace(line[:colon])
		if !validDevice(name) || len(name+" RX Errors") > dynamic.MaxCategoryBytes {
			c.fail("network", nil)
			continue
		}
		if !c.includeInterface(name) {
			continue
		}
		// Each interface has four error/drop keys. Avoid partial snapshots.
		if len(next) >= dynamic.MaxCategories/4 {
			c.fail("network", errLimit)
			next = nil
			values = nil
			break
		}
		index, _ := c.read("sys/class/net/"+name+"/ifindex", 32)
		id := linkID{name, strings.TrimSpace(index)}
		current := c.row("network", strings.Fields(line[colon+1:]), 0, 1, 2, 3, 8, 9, 10, 11)
		next[id] = current
		old := c.previous.links[id]
		seconds := c.now.Sub(old.at).Seconds()
		for i, key := range []struct{ family, suffix string }{
			{"network.traffic", " IN"}, {"network.packets", " IN"}, {"network.errors_drops", " RX Errors"}, {"network.errors_drops", " RX Drops"},
			{"network.traffic", " OUT"}, {"network.packets", " OUT"}, {"network.errors_drops", " TX Errors"}, {"network.errors_drops", " TX Drops"},
		} {
			if d, ok := current.delta(old, i); ok {
				values.add(key.family, name+key.suffix, d/seconds)
			}
		}
	}
	c.previous.links = next
	c.Frames = append(c.Frames, Frame{Group: "network", Timestamp: c.Timestamp, Families: values})
}

type block struct {
	name, number string
}

type metadata struct {
	alias, uuid, sequence string
	whole                 bool
}

type diskID struct {
	block
	metadata
}

func (d diskID) label() string {
	if d.alias != "" {
		return d.alias + " (" + d.name + ")"
	}
	return d.name
}

func (c *cycle) diskRows() map[block][]string {
	body, err := c.read("proc/diskstats", maxFile)
	if err != nil {
		c.fail("io", err)
		return nil
	}
	rows := make(map[block][]string)
	for line := range strings.Lines(body) {
		if c.ctx.Err() != nil {
			return nil
		}
		if len(line) > maxLine {
			c.fail("io", errLimit)
			continue
		}
		f := strings.Fields(line)
		if len(f) < 3 || !validDevice(f[2]) {
			c.fail("io", nil)
			continue
		}
		major, e1 := strconv.ParseUint(f[0], 10, 32)
		minor, e2 := strconv.ParseUint(f[1], 10, 32)
		if e1 != nil || e2 != nil {
			c.fail("io", nil)
			continue
		}
		if len(rows) >= 4096 {
			c.fail("io", errLimit)
			return nil
		}
		id := block{name: f[2], number: strconv.FormatUint(major, 10) + ":" + strconv.FormatUint(minor, 10)}
		rows[id] = f[3:]
	}
	return rows
}

func (c *cycle) describe(id block) metadata {
	// The path uses only parsed kernel numbers, never configured names.
	base := "sys/dev/block/" + id.number + "/"
	body, _ := c.read(base+"uevent", 4096)
	var m metadata
	for line := range strings.Lines(body) {
		key, v, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch key {
		case "DEVTYPE":
			m.whole = v == "disk"
		case "DISKSEQ":
			m.sequence = v
		}
	}
	if strings.HasPrefix(id.name, "dm-") {
		alias, _ := c.read(base+"dm/name", 256)
		if name := strings.TrimSuffix(alias, "\n"); validDevice(name) {
			m.alias = name
		}
		m.uuid, _ = c.read(base+"dm/uuid", 256)
	}
	if m.whole {
		for _, prefix := range []string{"loop", "ram", "zram", "sr", "scd"} {
			if strings.HasPrefix(id.name, prefix) {
				m.whole = false
				return m
			}
		}
		if kind, _ := c.read(base+"device/type", 32); strings.TrimSpace(kind) == "5" {
			m.whole = false
		}
	}
	return m
}

func (c *cycle) refreshTopology(rows map[block][]string, refresh bool) {
	old := c.previous.topology
	if !refresh && len(rows) == len(old) && c.now.Sub(c.previous.refreshed) < time.Minute {
		changed := false
		for id := range rows {
			if _, ok := old[id]; !ok {
				changed = true
				break
			}
		}
		if !changed {
			return
		}
	}
	next := make(map[block]metadata, len(rows))
	for id := range rows {
		if c.ctx.Err() != nil {
			return
		}
		next[id] = c.describe(id)
	}
	c.previous.topology = next
	c.previous.refreshed = c.now
}

func (c *cycle) disks(performance, refresh bool) {
	rows := c.diskRows()
	c.refreshTopology(rows, refresh)
	values := make(families)
	next := make(map[diskID]counters)
	for id, f := range rows {
		if c.ctx.Err() != nil {
			return
		}
		device := diskID{id, c.previous.topology[id]}
		if len(c.devices) > 0 {
			if !c.devices[id.name] && !c.devices[device.alias] {
				continue
			}
		} else if !device.whole {
			continue
		}
		if len(next) >= dynamic.MaxCategories/2 {
			c.fail("io", errLimit)
			next = nil
			values = nil
			break
		}
		label := device.label()
		if len(label+" Write") > dynamic.MaxCategoryBytes {
			c.fail("io", errLimit)
			continue
		}
		current := c.row("io", f, 0, 2, 3, 4, 6, 7, 9)
		old, known := c.previous.disks[device]
		if performance {
			current.diskRates(old, label, values)
			next[device] = current
		} else if known {
			// Only retain unchanged mappings and counters continuous since the last sample.
			next[device] = old.checkedBy(current)
		}
	}
	c.previous.disks = next
	if performance {
		c.Frames = append(c.Frames, Frame{Group: "io", Timestamp: c.Timestamp, Families: values})
	}
}

func (v counters) diskRates(old counters, name string, out families) {
	seconds := v.at.Sub(old.at).Seconds()
	for i, direction := range []string{" Read", " Write"} {
		key := name + direction
		if count, ok := v.delta(old, i*3); ok {
			out.add("io.iops", key, count/seconds)
			if ms, ok := v.delta(old, i*3+2); ok && count > 0 {
				out.add("io.latency", key, ms/count)
			}
		}
		if sectors, ok := v.delta(old, i*3+1); ok {
			out.add("io.traffic", key, sectors*512/seconds)
		}
	}
	if busy, ok := v.delta(old, 6); ok {
		out.add("io.utilization", name, busy*100/(1000*seconds))
	}
}
