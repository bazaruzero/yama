package selfmon

import (
	"testing"
	"time"
)

func TestRuntimeReadings(t *testing.T) {
	p := NewProcess(t.TempDir(), "disabled")
	now := time.Now()
	p.Sample(now)
	v, why := p.Sample(now.Add(time.Second))
	for _, k := range []string{"goroutines", "heap_alloc", "heap_live", "heap_goal", "heap_released", "alloc_rate", "gc_auto", "gc_forced", "gc_pause"} {
		if n, ok := v[k]; !ok || n < 0 || why[k] != "" {
			t.Errorf("%s %v %v", k, v, why)
		}
	}
}
