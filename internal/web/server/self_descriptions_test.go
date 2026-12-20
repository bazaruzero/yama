package server

import (
	"strings"
	"testing"
)

func TestSelfDescriptionsExplainDisplayUnits(t *testing.T) {
	want := map[string]string{
		"Resident Memory and Swap":      "B to EiB",
		"Go Heap":                       "B to EiB",
		"Go Allocation Rate":            "B/s to EiB/s",
		"Disk Throughput":               "B/s to EiB/s",
		"Logical I/O Throughput":        "B/s to EiB/s",
		"Badger Disk Usage":             "B to EiB",
		"Badger Logical Size by Source": "B to EiB",
		"Badger Storage Growth":         "B/h to EiB/h",
		"Filesystem Space":              "B to EiB",
		"Query Duration":                "ns, µs, ms or s",
		"Collection Duration":           "ns, µs, ms or s",
		"Collection Queue Wait Time":    "ns, µs, ms or s",
		"Garbage Collection Pauses":     "ns/s, µs/s or ms/s",
	}
	for _, graph := range selfGraphs() {
		units, ok := want[graph.Name]
		if !ok {
			continue
		}
		for _, phrase := range []string{units, "one unit", "visible", "absolute", "selected period", "zero", graph.Unit} {
			if !strings.Contains(graph.Description, phrase) {
				t.Errorf("%s description missing %q", graph.Name, phrase)
				break
			}
		}
		delete(want, graph.Name)
	}
	for name := range want {
		t.Errorf("missing graph %q", name)
	}
}
