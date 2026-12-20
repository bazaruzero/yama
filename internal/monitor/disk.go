package monitor

import (
	"context"
	"maps"
	"sync"
	"time"
)

const diskInterval = time.Minute

// The scanner never holds the lock during filesystem access. Readers see a
// complete measurement or a gap, even if compaction removes a file mid-scan.
type diskCache struct {
	mu     sync.Mutex
	latest map[string]float64
}

func (d *diskCache) run(ctx context.Context, dir string, scan func(context.Context, string) (map[string]float64, error)) {
	var window sizeWindow
	now := time.Now()
	ticker := time.NewTicker(diskInterval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		values, err := scan(ctx, dir)
		if err == nil {
			window.observe(now, values)
		} else {
			values = nil
		}
		d.mu.Lock()
		d.latest = values
		d.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now = time.Now()
		}
	}
}

func (d *diskCache) sample(values map[string]float64, missing map[string]string) {
	d.mu.Lock()
	latest := d.latest
	d.mu.Unlock()
	if latest == nil {
		for _, key := range []string{"lsm", "vlog", "memtable_wal", "badger_other", "size", "growth"} {
			missing[key] = "unavailable"
		}
		return
	}
	maps.Copy(values, latest)
	if _, ok := latest["growth"]; !ok {
		missing["growth"] = "hour_baseline"
	}
}

type sizePoint struct {
	at   time.Time
	size float64
}
type sizeWindow []sizePoint

// Keep one pre-window anchor. Do not stretch the hour across a long scan outage.
func (w *sizeWindow) observe(now time.Time, values map[string]float64) {
	cutoff := now.Add(-time.Hour)
	for len(*w) > 1 && !(*w)[1].at.After(cutoff) {
		*w = (*w)[1:]
	}
	*w = append(*w, sizePoint{now, values["size"]})
	first := (*w)[0]
	// A late wake-up at the one-hour boundary can put the preceding
	// measurement slightly more than one interval behind the cutoff.
	if !first.at.After(cutoff) && cutoff.Sub(first.at) < 2*diskInterval {
		values["growth"] = (values["size"] - first.size) / now.Sub(first.at).Hours()
	}
}
