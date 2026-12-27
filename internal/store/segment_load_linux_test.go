package store

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/source"
)

// Keep this adapter separate so the same workload file can run on the
// previous release in an isolated source export.
func BenchmarkStoragePressureSegments(b *testing.B) {
	benchmarkStoragePressure(b, "segments", func(b *testing.B, dir string, d source.Descriptor, measure func(context.Context, string) (int64, error), writing bool) pressureStore {
		policy := config.HousekeepingConfig{Enabled: true, RetentionMaxSize: 1_000_000_000, CheckInterval: 5 * time.Minute}
		db, err := OpenSegments(dir, policy)
		if err != nil {
			b.Fatal(err)
		}
		if err := db.StartLogicalUsage(b.Context()); err != nil {
			b.Fatal(err)
		}
		handle, err := db.ForSource(d)
		if err != nil {
			b.Fatal(err)
		}
		driver := pressureStore{
			write: handle.WriteGroup, close: db.Close,
			read: func() int {
				n := 0
				if err := handle.VisitPoints(b.Context(), "n", minPointTime, maxPointTime, func(Point) error { n++; return nil }); err != nil {
					b.Fatal(err)
				}
				return n
			},
		}
		if writing {
			ctx, cancel := context.WithCancel(b.Context())
			done := make(chan struct{})
			w := db.housekeeper(slog.New(slog.DiscardHandler))
			w.measure = measure
			go func() { defer close(done); w.run(ctx) }()
			driver.settle = func() {
				cancel()
				<-done
				if err := w.check(b.Context(), time.Now()); err != nil {
					b.Fatal(err)
				}
			}
			b.Cleanup(func() { cancel(); <-done })
		}
		return driver
	})
}
