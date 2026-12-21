package store

import (
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/source"
)

// Exercise many small series pages without allocating a result slice.
// Use with -bench BenchmarkSegmentRead -benchmem.
func BenchmarkSegmentRead(b *testing.B) {
	db, err := OpenSegments(b.TempDir(), config.HousekeepingConfig{})
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	desc, err := source.New("test", 5432, "postgres")
	if err != nil {
		b.Fatal(err)
	}
	scoped, err := db.ForSource(desc)
	if err != nil {
		b.Fatal(err)
	}
	const samples = 8192
	for i := 0; i < samples; i++ {
		if i > 0 && i%1024 == 0 {
			if err := db.rotate(b.Context()); err != nil {
				b.Fatal(err)
			}
		}
		if err := scoped.Write(Point{Name: "metric", Timestamp: time.Unix(int64(i), 0), Value: float64(i), Type: "gauge"}); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		n := 0
		if err := scoped.VisitPoints(b.Context(), "metric", minPointTime, maxPointTime, func(p Point) error {
			if p.Value != float64(n) {
				b.Fatal("out of order")
			}
			n++
			return nil
		}); err != nil || n != samples {
			b.Fatalf("read %d: %v", n, err)
		}
	}
}
