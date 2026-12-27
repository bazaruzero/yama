// Package osmetrics defines local host observations and the OS graph catalog.
package osmetrics

import "time"

type Identity struct{ ID, Name, Kind string }
type Field struct {
	Text  string
	Value float64
}
type Frame struct {
	Timestamp time.Time
	Group     string
	Values    map[string]float64
	Families  map[string]map[string]float64
}
type Batch struct {
	Host      Identity
	Timestamp time.Time
	Frames    []Frame
	Info      map[string]Field
	// Failed contains only safe operation and cause names.
	Failed map[string]string
}
type Sample struct {
	Timestamp time.Time          `json:"timestamp"`
	Values    map[string]float64 `json:"values"`
}

// InfoNames follows the Host Information table order.
var InfoNames = []string{"host.fqdn", "host.ip_addresses", "host.os", "host.kernel", "host.boot_time", "host.cpu", "host.memory"}

type reference struct{ group, unit string }

var catalog = map[string]reference{
	"host.fqdn":         {"host_info", ""},
	"host.ip_addresses": {"host_info", ""},
	"host.os":           {"host_info", ""},
	"host.kernel":       {"host_info", ""},
	"host.boot_time":    {"host_info", ""},
	"host.cpu":          {"host_info", "count"},
	"host.memory":       {"host_info", "B"},

	"cpu.total":      {"cpu", "%"},
	"cpu.user":       {"cpu", "%"},
	"cpu.nice":       {"cpu", "%"},
	"cpu.system":     {"cpu", "%"},
	"cpu.iowait":     {"cpu", "%"},
	"cpu.irq":        {"cpu", "%"},
	"cpu.softirq":    {"cpu", "%"},
	"cpu.steal":      {"cpu", "%"},
	"load.avg1":      {"cpu", "count"},
	"load.avg5":      {"cpu", "count"},
	"load.avg15":     {"cpu", "count"},
	"load.cpu_count": {"cpu", "count"},

	"memory.utilization": {"memory", "%"},
	"memory.total":       {"memory", "B"},
	"memory.used":        {"memory", "B"},
	"memory.available":   {"memory", "B"},
	"memory.free":        {"memory", "B"},
	"memory.cached":      {"memory", "B"},
	"memory.buffers":     {"memory", "B"},
	"memory.dirty":       {"memory", "B"},
	"memory.writeback":   {"memory", "B"},
	"swap.total":         {"memory", "B"},
	"swap.used":          {"memory", "B"},
	"swap.free":          {"memory", "B"},
	"swap.in":            {"memory", "B/s"},
	"swap.out":           {"memory", "B/s"},

	"network.traffic":      {"network", "B/s"},
	"network.packets":      {"network", "packets/s"},
	"network.errors_drops": {"network", "events/s"},

	"io.latency":     {"io", "ms"},
	"io.iops":        {"io", "IOPS"},
	"io.traffic":     {"io", "B/s"},
	"io.utilization": {"io", "%"},
}

// Group returns the corresponding agent switch, or "" for an unknown name.
func Group(name string) string  { return catalog[name].group }
func Unit(name string) string   { return catalog[name].unit }
func IsFamily(name string) bool { return Group(name) == "network" || Group(name) == "io" }
func IsText(name string) bool   { return Group(name) == "host_info" && Unit(name) == "" }
