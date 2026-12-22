package store

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
)

func compressionCheck(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func openCompressionFixture(t testing.TB, dir, method string) (*Segments, *SegmentSource) {
	t.Helper()
	db, err := OpenSegmentsWithCompression(dir, config.HousekeepingConfig{}, method)
	compressionCheck(t, err)
	t.Cleanup(func() { compressionCheck(t, db.Close()) })
	compressionCheck(t, db.StartLogicalUsage(t.Context()))
	desc, err := source.New("bench", 5432, "postgres")
	compressionCheck(t, err)
	scoped, err := db.ForSource(desc)
	compressionCheck(t, err)
	return db, scoped
}

func checkCompressionCounter(t testing.TB, scoped *SegmentSource, ticks int) {
	t.Helper()
	rows, err := scoped.Query("transactions", minPointTime, maxPointTime)
	compressionCheck(t, err)
	if len(rows) != ticks {
		t.Fatalf("retained transactions: got %d, want %d", len(rows), ticks)
	}
	for i, p := range rows {
		if !p.Timestamp.Equal(time.Unix(int64(i*10), 0)) || p.Value != float64(10*i+1) || p.Type != "counter" {
			t.Fatalf("incorrect transaction counter at tick %d", i)
		}
	}
}

const shortStatus = "replica streaming; checkpoint complete"

func compressionGroup(i int, at time.Time, large string) Group {
	points := []GroupPoint{
		{Point: Point{Name: "transactions", Timestamp: at, Type: "counter", Value: float64(10*i + 1)}},
		{Point: Point{Name: "sessions", Timestamp: at, Type: "gauge", Value: float64(2 + i%17)}},
		{Point: Point{Name: "status", Timestamp: at, Type: "text", Text: shortStatus}},
	}
	if i%100 == 0 {
		points = append(points, GroupPoint{Point: Point{Name: "plan", Timestamp: at, Type: "text", Text: large}})
	}
	snapshot := dynamic.Snapshot{Timestamp: at, ValueType: dynamic.Gauge}
	for j := range 8 {
		snapshot.Observations = append(snapshot.Observations, dynamic.Observation{Key: fmt.Sprintf("database-%02d", j), Value: float64((i + j) % 13)})
	}
	return Group{Points: points, Snapshots: []GroupSnapshot{{Family: "active_by_database", Snapshot: snapshot}}}
}

type compressionTimes struct {
	writes   []time.Duration
	rotation time.Duration
	elapsed  time.Duration
}

func writeCompressionFixture(t testing.TB, db *Segments, scoped *SegmentSource, ticks int, large string) compressionTimes {
	t.Helper()
	ctx := t.Context()
	costs := compressionTimes{writes: make([]time.Duration, 0, ticks)}
	start := time.Now()
	for i := range ticks {
		if i > 0 && i%(ticks/3) == 0 {
			before := time.Now()
			compressionCheck(t, db.rotate(ctx))
			costs.rotation += time.Since(before)
		}
		at := time.Unix(int64(i*10), 0).UTC()
		group := compressionGroup(i, at, large)
		frame := osBatch(osHostA, at, osmetrics.Frame{Group: "cpu", Values: map[string]float64{"cpu.user": float64(1 + i%31)}})
		sample := map[string]float64{"jobs": float64(i + 1)}
		before := time.Now()
		compressionCheck(t, scoped.WriteGroup(ctx, group))
		compressionCheck(t, db.WriteOS(ctx, frame))
		compressionCheck(t, db.WriteSelfSample(at, sample))
		costs.writes = append(costs.writes, time.Since(before))
	}
	compressionCheck(t, db.Close())
	costs.elapsed = time.Since(start)
	return costs
}

func checkCompressionHistory(t testing.TB, db *Segments, scoped *SegmentSource, ticks int, large string) {
	t.Helper()
	ctx := t.Context()
	checkCompressionCounter(t, scoped, ticks)
	count := func(name string, got, want int) {
		t.Helper()
		if got != want {
			t.Fatalf("retained %s: got %d, want %d", name, got, want)
		}
	}
	tick := func(at time.Time, i int) {
		t.Helper()
		if !at.Equal(time.Unix(int64(i*10), 0)) {
			t.Fatalf("tick %d: got %v", i, at)
		}
	}
	rows, err := scoped.Query("sessions", minPointTime, maxPointTime)
	compressionCheck(t, err)
	count("sessions", len(rows), ticks)
	for i, p := range rows {
		tick(p.Timestamp, i)
		if p.Type != "gauge" || p.Value != float64(2+i%17) {
			t.Fatalf("incorrect sessions at tick %d", i)
		}
	}
	for _, tc := range []struct {
		name, text string
		stride     int
	}{{"status", shortStatus, 1}, {"plan", large, 100}} {
		n := 0
		compressionCheck(t, scoped.VisitText(ctx, tc.name, minPointTime, maxPointTime, func(p Point) error {
			tick(p.Timestamp, n*tc.stride)
			if p.Text != tc.text {
				t.Fatalf("incorrect %s at row %d", tc.name, n)
			}
			n++
			return nil
		}))
		count(tc.name, n, (ticks-1)/tc.stride+1)
	}
	n := 0
	compressionCheck(t, scoped.VisitSnapshots(ctx, "active_by_database", minPointTime, maxPointTime, func(s dynamic.Snapshot) error {
		tick(s.Timestamp, n)
		count("database categories", len(s.Observations), 8)
		if s.ValueType != dynamic.Gauge || s.Observations[7].Key != "database-07" || s.Observations[7].Value != float64((n+7)%13) {
			t.Fatalf("incorrect database snapshot at tick %d", n)
		}
		n++
		return nil
	}))
	count("snapshots", n, ticks)
	n = 0
	compressionCheck(t, db.VisitOS(ctx, osHostA, "cpu", minPointTime, maxPointTime, func(f osmetrics.Frame) error {
		tick(f.Timestamp, n)
		if f.Values["cpu.user"] != float64(1+n%31) {
			t.Fatalf("incorrect CPU sample at tick %d", n)
		}
		n++
		return nil
	}))
	count("OS frames", n, ticks)
	h, err := db.SelfHistory(ctx, minPointTime, maxPointTime, minPointTime, []string{"jobs"})
	compressionCheck(t, err)
	count("self timestamps", len(h.Times), ticks)
	count("self values", len(h.Series["jobs"]), ticks)
	for i, v := range h.Series["jobs"] {
		tick(h.Times[i], i)
		if v == nil || *v != float64(i+1) {
			t.Fatalf("incorrect jobs at tick %d", i)
		}
	}
}

func TestCompressionFixtureReadback(t *testing.T) {
	dir := t.TempDir()
	db, scoped := openCompressionFixture(t, dir, "snappy")
	large := strings.Repeat("Index Scan on orders\n", 1600)
	writeCompressionFixture(t, db, scoped, 6, large)
	db, scoped = openCompressionFixture(t, dir, "snappy")
	checkCompressionHistory(t, db, scoped, 6, large)
}

func compressionUsage(t testing.TB) (time.Duration, int64) {
	t.Helper()
	var usage syscall.Rusage
	compressionCheck(t, syscall.Getrusage(syscall.RUSAGE_SELF, &usage))
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano()), int64(usage.Maxrss)
}

// Select one preset in a fresh process with -run '^$' -benchtime=1x.
func BenchmarkStorageCompression(b *testing.B) {
	method := os.Getenv("YAMA_COMPRESSION")
	if method == "" {
		b.Skip("set YAMA_COMPRESSION to one storage compression method")
	}
	if b.N != 1 {
		b.Fatal("use -benchtime=1x")
	}
	const ticks = 8640
	large := strings.Repeat("Index Scan on orders\n", 1600)
	dir := b.TempDir()
	db, scoped := openCompressionFixture(b, dir, method)
	cpuStart, _ := compressionUsage(b)
	costs := writeCompressionFixture(b, db, scoped, ticks, large)
	usage, err := selfmon.DiskUsage(b.Context(), dir)
	compressionCheck(b, err)
	before := time.Now()
	db, scoped = openCompressionFixture(b, dir, method)
	restart := time.Since(before)
	before = time.Now()
	checkCompressionHistory(b, db, scoped, ticks, large)
	first := time.Since(before)
	before = time.Now()
	checkCompressionHistory(b, db, scoped, ticks, large)
	repeat := time.Since(before)
	cpuEnd, rss := compressionUsage(b)
	for name, mib := range usage {
		b.ReportMetric(mib*(1<<20), name+"-B")
	}
	slices.Sort(costs.writes)
	for _, p := range []int{50, 95, 99} {
		b.ReportMetric(float64(costs.writes[(ticks*p+99)/100-1].Nanoseconds())/1e3, fmt.Sprintf("write-p%d-us", p))
	}
	for name, d := range map[string]time.Duration{"write": costs.elapsed, "rotate-total": costs.rotation, "restart": restart, "first-read": first, "repeat-read": repeat, "cpu": cpuEnd - cpuStart} {
		b.ReportMetric(float64(d.Nanoseconds())/1e6, name+"-ms")
	}
	b.ReportMetric(float64(rss), "peak-RSS-KiB")
}
