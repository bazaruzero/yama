package store

import (
	"context"
	"math/rand/v2"
	"os"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

type pressureStore struct {
	write  func(context.Context, Group) error
	read   func() int
	close  func() error
	settle func()
}

type pressureOpen func(*testing.B, string, source.Descriptor, func(context.Context, string) (int64, error), bool) pressureStore

func BenchmarkStoragePressureFlat(b *testing.B) {
	benchmarkStoragePressure(b, "flat", func(b *testing.B, dir string, d source.Descriptor, _ func(context.Context, string) (int64, error), _ bool) pressureStore {
		flat, err := OpenBadger(dir)
		if err != nil {
			b.Fatal(err)
		}
		if err := flat.RestoreLogicalUsage(); err != nil {
			b.Fatal(err)
		}
		if err := flat.StartLogicalUsage(b.Context()); err != nil {
			b.Fatal(err)
		}
		original, err := flat.ForSource(d)
		if err != nil {
			b.Fatal(err)
		}
		return pressureStore{
			write: original.WriteGroup,
			read: func() int {
				p, err := original.Query("n", minPointTime, maxPointTime)
				if err != nil {
					b.Fatal(err)
				}
				return len(p)
			},
			close: func() error {
				if err := flat.SaveLogicalUsage(); err != nil {
					b.Fatal(err)
				}
				return flat.Close()
			},
		}
	})
}

// Opt in explicitly. Each invocation writes over 1 GB to b.TempDir().
// Run flat and segments in separate processes with -benchtime=1x.
// The high-entropy text forces physical allocation even with compression.
func benchmarkStoragePressure(b *testing.B, mode string, open pressureOpen) {
	if os.Getenv("YAMA_STORE_LOAD") != mode {
		b.Skip("set YAMA_STORE_LOAD to flat or segments")
	}
	if b.N != 1 {
		b.Fatal("use -benchtime=1x")
	}
	dir := b.TempDir()
	ctx := b.Context()
	must := func(err error) {
		b.Helper()
		if err != nil {
			b.Fatal(err)
		}
	}
	d, err := source.New("load", 5432, "postgres")
	must(err)
	data := make([]string, 64)
	rng := rand.New(rand.NewPCG(7, 9))
	for i := range data {
		buf := make([]byte, 64<<10)
		for j := range buf {
			buf[j] = byte(' ' + rng.IntN(95))
		}
		data[i] = string(buf)
	}
	const cycles = 17_600
	group := Group{Points: []GroupPoint{{Point: Point{Name: "payload", Type: "text"}}, {Point: Point{Name: "n", Type: "gauge"}}}}
	var peak atomic.Int64
	measure := func(ctx context.Context, dir string) (int64, error) {
		sizes, err := selfmon.DiskUsage(ctx, dir)
		n := int64(sizes["size"] * (1 << 20))
		if err == nil {
			for p := peak.Load(); p < n && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
		}
		return n, err
	}
	db := open(b, dir, d, measure, true)
	delays := make([]time.Duration, cycles)
	start := time.Now()
	b.ResetTimer()
	for i := range cycles {
		for j := range group.Points {
			group.Points[j].Point.Timestamp = time.Unix(int64(i), 0).UTC()
		}
		group.Points[0].Point.Text = data[i%len(data)]
		group.Points[1].Point.Value = float64(i)
		before := time.Now()
		must(db.write(ctx, group))
		delays[i] = time.Since(before)
		if i%128 == 0 {
			_, _ = measure(ctx, dir)
		}
	}
	b.StopTimer()
	elapsed := time.Since(start)
	if db.settle != nil {
		db.settle()
	}
	current, err := measure(ctx, dir)
	must(err)
	slices.Sort(delays)
	b.Logf("%s writes=%d wall=%v median=%v p99=%v max=%v peak_bytes=%d final_bytes=%d", mode, cycles, elapsed, delays[cycles/2], delays[cycles*99/100], delays[cycles-1], peak.Load(), current)
	must(db.close())
	start = time.Now()
	db = open(b, dir, d, measure, false)
	reopen := time.Since(start)
	start = time.Now()
	n := db.read()
	cold := time.Since(start)
	start = time.Now()
	for range 3 {
		if db.read() != n {
			b.Fatal("unstable history")
		}
	}
	warm := time.Since(start) / 3
	must(db.close())
	var u syscall.Rusage
	must(syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	cpu := time.Duration(u.Utime.Nano() + u.Stime.Nano())
	b.Logf("reopen=%v retained=%d first_read=%v repeated_mean=%v cpu=%v max_rss_KiB=%d input_blocks=%d output_blocks=%d", reopen, n, cold, warm, cpu, u.Maxrss, u.Inblock, u.Oublock)
	if n == 0 || mode == "flat" && n != cycles || mode == "segments" && (n >= cycles || current > 1_000_000_000) {
		b.Fatalf("retained %d readings at %d bytes", n, current)
	}
}
