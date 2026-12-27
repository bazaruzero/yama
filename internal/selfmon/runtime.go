package selfmon

import (
	"runtime/debug"
	"runtime/metrics"
)

func (r *readings) readRuntime() {
	samples := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/heap/live:bytes"},
		{Name: "/gc/heap/goal:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
		{Name: "/sched/goroutines:goroutines"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/gc/cycles/automatic:gc-cycles"},
		{Name: "/gc/cycles/forced:gc-cycles"},
	}
	metrics.Read(samples)
	for i, key := range []string{"heap_alloc", "heap_live", "heap_goal", "heap_released", "goroutines", "alloc_rate", "gc_auto", "gc_forced"} {
		value := samples[i].Value
		if value.Kind() != metrics.KindUint64 {
			continue
		}
		n := value.Uint64()
		if _, rate := divisors[key]; rate {
			r.counters[key] = n
		} else if key == "goroutines" {
			r.values[key] = float64(n)
		} else {
			r.values[key] = float64(n) / mib
		}
	}
	// runtime/metrics exposes a histogram, whereas GCStats gives the exact cumulative duration.
	var gc debug.GCStats
	debug.ReadGCStats(&gc)
	r.counters["gc_pause"] = uint64(gc.PauseTotal)
}
