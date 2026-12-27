package store

import (
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/selfmon"
)

func bufferSamples(t testing.TB, count int, mixed bool) *BadgerStore {
	t.Helper()
	db, err := OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for i := range count {
		values := map[string]float64{"jobs": float64(i)}
		if !mixed || i%2 == 0 {
			values["hk_target"] = 1 // Full 680-byte sample.
		}
		if err := db.WriteSelfSample(time.Unix(int64(i), 0), values); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestHistoryBufferReuse(t *testing.T) {
	db := bufferSamples(t, 256, false)
	view := segmentView{txn: db.db.NewTransaction(false)}
	defer view.close()
	p := pageStream{prefix: []byte(samplePrefix), edge: minPointTime, end: maxPointTime}
	var backing *byte
	for page := range 2 {
		mustSegment(t, p.load(t.Context(), &view, "", false, 128))
		if len(p.rows) != 128 || p.done != (page == 1) {
			t.Fatalf("page %d: %d rows, done=%v", page, len(p.rows), p.done)
		}
		for i, row := range p.rows {
			want := page*128 + i
			value := selfValue(row.data, selfmon.SeriesID("jobs"))
			if !row.at.Equal(time.Unix(int64(want), 0)) || value == nil || *value != float64(want) {
				t.Fatalf("incorrect sample %d on page %d", i, page)
			}
			// Earlier rows keep the old buffers alive whenever append grows.
			if (page > 0 || i >= 32) && &row.data[0] != &p.values[i*len(row.data)] {
				t.Fatalf("page %d still copied to a new buffer after sample %d", page, i)
			}
		}
		if backing != nil && backing != &p.values[0] {
			t.Fatal("allocated a new value buffer for an identical refill")
		}
		backing = &p.values[0]
		p.edge = p.rows[len(p.rows)-1].at.Add(1)
	}
}

func TestHistoryBufferShortRanges(t *testing.T) {
	db := bufferSamples(t, 32, false)
	view := segmentView{txn: db.db.NewTransaction(false)}
	defer view.close()
	for _, tc := range []struct{ rows, maxBytes int }{
		{0, 0}, {1, 1024}, {4, 4096},
		{5, 8192}, {6, 8192}, {7, 8192}, {8, 8192},
		{9, 24 << 10}, {32, 24 << 10},
	} {
		p := pageStream{prefix: []byte(samplePrefix), edge: minPointTime, end: time.Unix(int64(tc.rows-1), 0)}
		mustSegment(t, p.load(t.Context(), &view, "", false, 128))
		if len(p.rows) != tc.rows || cap(p.values) > tc.maxBytes {
			t.Errorf("range of %d samples: got %d rows, capacity %d bytes", tc.rows, len(p.rows), cap(p.values))
		}
	}
}

func bufferTextView(t *testing.T, values []string) (*segmentView, []byte) {
	t.Helper()
	db, err := OpenBadgerInMemory()
	mustSegment(t, err)
	t.Cleanup(func() { db.Close() })
	scoped := requireSource(t, db, newTestSource(t, "test"))
	for i, value := range values {
		mustSegment(t, scoped.Write(Point{Name: "text", Type: "text", Text: value, Timestamp: time.Unix(int64(i), 0)}))
	}
	view := &segmentView{txn: db.db.NewTransaction(false)}
	t.Cleanup(view.close)
	return view, append(scoped.metricPrefix("text"), textKind)
}

func TestHistoryBufferWideThenNarrow(t *testing.T) {
	values := make([]string, 33)
	for i := range values {
		width := 1
		if i < 8 {
			width = 3968
		}
		values[i] = strings.Repeat(string(rune('A'+i)), width)
	}
	view, prefix := bufferTextView(t, values)
	p := pageStream{prefix: prefix, edge: minPointTime, end: maxPointTime}
	mustSegment(t, p.load(t.Context(), view, "text", false, 256))
	if !p.done || len(p.rows) != len(values) {
		t.Fatalf("got %d rows, done=%v", len(p.rows), p.done)
	}
	for i, row := range p.rows {
		if string(row.data) != values[i] {
			t.Fatalf("incorrect value at index %d", i)
		}
	}
	// Row nine uses the first reservation, which still has room for row 33.
	if &p.rows[8].data[0] != &p.values[8*3968] {
		t.Fatal("retained two large buffers for the same page")
	}
}

func TestHistoryBufferUnevenText(t *testing.T) {
	values := []string{strings.Repeat("x", 16<<10), "a", "b", "c", "d", "e", "f", "g", "h", "i", strings.Repeat("y", 129<<10), "last"}
	for range 65 {
		values = append(values, strings.Repeat("z", 2048))
	}
	view, prefix := bufferTextView(t, values)
	for _, tc := range []struct {
		start, end, maxBytes int
		pages                []int
	}{
		{0, 8, 32 << 10, []int{9}}, // A single wide value followed by small ones.
		{1, 11, 0, []int{10, 1}},   // Refill after the oversized value in both directions.
		{11, 0, 0, []int{2, 10}},
		{12, 76, 128 << 10, []int{64, 1}}, // Refill after exactly 128 KiB in both directions.
		{76, 12, 128 << 10, []int{64, 1}},
	} {
		reverse := tc.start > tc.end
		step := 1
		if reverse {
			step = -1
		}
		p := pageStream{prefix: prefix, edge: time.Unix(int64(tc.start), 0), end: time.Unix(int64(tc.end), 0)}
		want := tc.start
		for page, count := range tc.pages {
			mustSegment(t, p.load(t.Context(), view, "text", reverse, 256))
			if len(p.rows) != count || p.done != (page == len(tc.pages)-1) {
				t.Fatalf("range %d to %d, page %d: %d rows, done=%v", tc.start, tc.end, page, len(p.rows), p.done)
			}
			if tc.maxBytes > 0 && cap(p.values) > tc.maxBytes {
				t.Fatalf("range %d to %d: capacity %d, want at most %d", tc.start, tc.end, cap(p.values), tc.maxBytes)
			}
			for _, row := range p.rows {
				if string(row.data) != values[want] || !row.at.Equal(time.Unix(int64(want), 0)) {
					t.Fatalf("incorrect text at index %d", want)
				}
				want += step
			}
			p.edge = p.rows[len(p.rows)-1].at.Add(time.Duration(step))
		}
	}
}

func BenchmarkHistoryBuffer(b *testing.B) {
	for _, tc := range []struct {
		name  string
		rows  int
		mixed bool
	}{
		{"Self", 900, false}, {"Short", 1, false}, {"Five", 5, false},
		{"Eight", 8, false}, {"Nine", 9, false}, {"ThirtyTwo", 32, false},
		{"ThirtyThree", 33, false}, {"Mixed", 128, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			db := bufferSamples(b, tc.rows, tc.mixed)
			b.ReportAllocs()
			for b.Loop() {
				h, err := db.SelfHistory(b.Context(), minPointTime, maxPointTime, minPointTime, []string{"jobs"})
				if err != nil || len(h.Times) != tc.rows {
					b.Fatalf("read %d samples: %v", len(h.Times), err)
				}
			}
		})
	}
}
