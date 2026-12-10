package chart

import (
	"math"
	"testing"
	"time"
)

func TestPlotResolutionLimits(t *testing.T) {
	from := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		times     int
		width     int
		lastWidth int
		wantTimes int
		wantCount int
		averaged  bool
	}{
		{"at both limits", 3000, 16, 16, 3000, 48000, false},
		{"one value below the limit", 3000, 16, 15, 3000, 47999, false},
		{"one time below the limit", 2999, 16, 31, 2999, 47999, false},
		{"one extra value at an existing time", 3000, 16, 17, 1500, 24001, true},
		{"one series at one time over the limit", 3001, 1, 1, 1501, 1501, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newPlotAccumulator[int](from, from.Add(time.Duration(tc.times)*time.Second))
			readings := make([]plotReading[int], max(tc.width, tc.lastWidth))
			for i := range readings {
				readings[i] = plotReading[int]{key: i, value: float64(i)}
			}
			for i := range tc.times {
				width := tc.width
				if i == tc.times-1 {
					width = tc.lastWidth
				}
				p.addFrame(from.Add(time.Duration(i)*time.Second), readings[:width])
			}
			frames, averaged, fits := p.result()
			if !fits || averaged != tc.averaged || len(frames) != tc.wantTimes {
				t.Fatalf("result = (%d times, averaged %t, fits %t), want (%d, %t, true)", len(frames), averaged, fits, tc.wantTimes, tc.averaged)
			}
			count := 0
			for _, frame := range frames {
				count += len(frame.readings)
			}
			if count != tc.wantCount {
				t.Fatalf("result has %d values, want %d", count, tc.wantCount)
			}
		})
	}
	t.Run("disjoint times share the position budget", func(t *testing.T) {
		p := newPlotAccumulator[int](from, from.Add(3200*time.Second))
		for i := range 3200 {
			p.addFrame(from.Add(time.Duration(i)*time.Second), []plotReading[int]{{key: i / 1600, value: 2}})
		}
		frames, averaged, fits := p.result()
		if !fits || !averaged || len(frames) != 1600 {
			t.Fatalf("result = (%d times, averaged %t, fits %t), want (1600, true, true)", len(frames), averaged, fits)
		}
		checkPlotFrame(t, frames[799], from.Add(1598*time.Second), from.Add(1600*time.Second), map[int]float64{0: 2})
		checkPlotFrame(t, frames[800], from.Add(1600*time.Second), from.Add(1602*time.Second), map[int]float64{1: 2})
	})
	t.Run("hidden values consume no slots", func(t *testing.T) {
		p := newPlotAccumulator[int](from, from.Add(3000*time.Second))
		selected := make([]plotReading[int], 0, 16)
		for key := range 17 {
			if key != 8 {
				selected = append(selected, plotReading[int]{key: key, value: 0})
			}
		}
		for i := range 3000 {
			p.addFrame(from.Add(time.Duration(i)*time.Second), selected)
		}
		frames, averaged, fits := p.result()
		if !fits || averaged || len(frames) != 3000 {
			t.Fatalf("result = (%d times, averaged %t, fits %t), want (3000, false, true)", len(frames), averaged, fits)
		}
		for _, frame := range frames {
			for _, reading := range frame.readings {
				if reading.key == 8 {
					t.Fatal("hidden identity appeared in the raw frames")
				}
			}
		}
	})
	t.Run("three hour alternating stack keeps ten second originals", func(t *testing.T) {
		p := newPlotAccumulator[int](from, from.Add(3*time.Hour))
		for i := range 1080 {
			p.addFrame(from.Add(time.Duration(i)*10*time.Second), []plotReading[int]{
				{key: 0, value: float64(i % 2)}, {key: 1, value: float64(1 - i%2)},
			})
		}
		frames, averaged, fits := p.result()
		if !fits || averaged || len(frames) != 1080 {
			t.Fatalf("result = (%d times, averaged %t, fits %t), want (1080, false, true)", len(frames), averaged, fits)
		}
		for i, frame := range frames {
			if !frame.at.Equal(from.Add(time.Duration(i)*10*time.Second)) || len(frame.readings) != 2 || frame.readings[0].value != float64(i%2) || frame.readings[1].value != float64(1-i%2) {
				t.Fatalf("frame %d = %+v", i, frame)
			}
		}
	})
	t.Run("six hour five second stack averages to ten second intervals", func(t *testing.T) {
		p := newPlotAccumulator[int](from, from.Add(6*time.Hour))
		for i := range 4320 {
			p.addFrame(from.Add(time.Duration(i)*5*time.Second), []plotReading[int]{
				{key: 0, value: float64(i%2) * 2}, {key: 1, value: 4}, {key: 2, value: 0},
			})
		}
		frames, averaged, fits := p.result()
		if !fits || !averaged || len(frames) != 2160 {
			t.Fatalf("result = (%d times, averaged %t, fits %t), want (2160, true, true)", len(frames), averaged, fits)
		}
		want := map[int]float64{0: 1, 1: 4, 2: 0}
		for i, frame := range frames {
			start := from.Add(time.Duration(i) * 10 * time.Second)
			checkPlotFrame(t, frame, start, start.Add(10*time.Second), want)
		}
	})
}

func TestIntervalMeans(t *testing.T) {
	from := time.Date(2026, 12, 9, 12, 0, 0, 123456789, time.UTC)
	p := newPlotAccumulator[string](from, from.Add(9001*time.Nanosecond))
	p.addFrame(from.Add(-1), []plotReading[string]{{"CPU", 100}})
	for i := range 3001 {
		var readings []plotReading[string]
		switch i {
		case 0:
			readings = []plotReading[string]{{"CPU", 0}, {"line", -1}, {"counter", 100}}
		case 1:
			readings = []plotReading[string]{{"CPU", 2}, {"IO", 0}, {"counter", 110}}
		case 4:
			readings = []plotReading[string]{{"CPU", 4}, {"IO", 8}, {"line", -5}, {"counter", 120}}
		case 5:
			readings = []plotReading[string]{{"zero", 0}}
		}
		p.addFrame(from.Add(time.Duration(i)), readings)
	}
	p.addFrame(from.Add(8995), []plotReading[string]{{"CPU", 1}})
	p.addFrame(from.Add(9000), []plotReading[string]{{"CPU", 5}})
	p.addFrame(from.Add(9001), []plotReading[string]{{"CPU", 9}})
	p.addFrame(from.Add(9002), []plotReading[string]{{"CPU", 100}})
	frames, averaged, fits := p.result()
	if !fits || !averaged || len(frames) != 1801 {
		t.Fatalf("result = (%d times, averaged %t, fits %t), want (1801, true, true)", len(frames), averaged, fits)
	}
	checkPlotFrame(t, frames[0], from, from.Add(5), map[string]float64{"CPU": 2, "IO": 4, "line": -3, "counter": 110})
	checkPlotFrame(t, frames[1], from.Add(5), from.Add(10), map[string]float64{"zero": 0})
	checkPlotFrame(t, frames[2], from.Add(10), from.Add(15), nil)
	checkPlotFrame(t, frames[1799], from.Add(8995), from.Add(9000), map[string]float64{"CPU": 1})
	checkPlotFrame(t, frames[1800], from.Add(9000), from.Add(9001), map[string]float64{"CPU": 7})
}

func TestIntervalMeanMergeUsesReadingCounts(t *testing.T) {
	from := time.Time{}
	p := newPlotAccumulator[int](from, from.Add(3))
	first := make([]plotReading[int], 24002)
	for i := range 24000 {
		first[i] = plotReading[int]{key: i, value: 2}
	}
	first[24000] = plotReading[int]{key: 0, value: 2}
	first[24001] = plotReading[int]{key: 0, value: 2}
	p.addFrame(from, first)
	first[0].value = 2000 // The accumulator owns its buffered readings.
	second := make([]plotReading[int], 24001)
	for i := range second {
		second[i] = plotReading[int]{key: i, value: 10}
	}
	p.addFrame(from.Add(1), second)
	frames, averaged, fits := p.result()
	if !fits || !averaged || len(frames) != 2 || len(frames[0].readings) != 24001 {
		t.Fatalf("result = (%d times, averaged %t, fits %t), want two intervals with 24001 distinct keys", len(frames), averaged, fits)
	}
	want := make(map[int]float64, 24001)
	want[0] = 4
	for i := 1; i < 24000; i++ {
		want[i] = 6
	}
	want[24000] = 10
	checkPlotFrame(t, frames[0], from, from.Add(2), want)
	checkPlotFrame(t, frames[1], from.Add(2), from.Add(3), nil)
}

func TestIntervalMeanHandlesWideCalendarSelections(t *testing.T) {
	from := time.Unix(0, 123).UTC()
	to := time.Unix(20_000_000_000, 124).UTC()
	p := newPlotAccumulator[int](from, to)
	readings := make([]plotReading[int], 48000)
	for key := range readings {
		readings[key] = plotReading[int]{key: key, value: 2}
	}
	p.addFrame(from, readings)
	for i := range readings {
		readings[i].value = 4
	}
	p.addFrame(to, readings)
	frames, averaged, fits := p.result()
	if !fits || !averaged || len(frames) != 1 || len(frames[0].readings) != 48000 {
		t.Fatalf("result = (%d times, averaged %t, fits %t), want one interval with 48000 keys", len(frames), averaged, fits)
	}
	frame := frames[0]
	if !frame.interval.from.Equal(from) || !frame.interval.to.Equal(to) || !frame.at.Equal(time.Unix(10_000_000_000, 123)) {
		t.Fatalf("calendar interval = %+v at %v", frame.interval, frame.at)
	}
	for _, reading := range frame.readings {
		if reading.value != 3 {
			t.Fatalf("key %d mean = %v, want 3", reading.key, reading.value)
		}
	}
}

func TestIntervalMeanRejectsUnrepresentableIdentities(t *testing.T) {
	from := time.Time{}
	p := newPlotAccumulator[int](from, from)
	readings := make([]plotReading[int], 48001)
	for key := range readings {
		readings[key] = plotReading[int]{key: key, value: 0}
	}
	p.addFrame(from, readings)
	frames, _, fits := p.result()
	if fits || len(frames) != 0 {
		t.Fatalf("result has %d frames, fits %t, want no drawable result", len(frames), fits)
	}
}

func TestIntervalMeanFiniteSamples(t *testing.T) {
	for _, tc := range []struct {
		name  string
		first []float64
		last  []float64
		want  float64
		tol   float64
	}{
		{"ordinary range statistics", []float64{2, 2, 2, 10}, nil, 4, 0},
		{"zeros are counted across merges", []float64{0, 0, 0}, []float64{20}, 5, 0},
		{"large finite readings", []float64{math.MaxFloat64, math.MaxFloat64}, []float64{math.MaxFloat64}, math.MaxFloat64, 0},
		{"negative large finite readings", []float64{-math.MaxFloat64, -math.MaxFloat64}, []float64{-math.MaxFloat64}, -math.MaxFloat64, 0},
		{"opposite finite levels", []float64{math.MaxFloat64, 3}, []float64{-math.MaxFloat64}, 1, 2e-16},
		{"smallest subnormal readings", []float64{math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64}, []float64{math.SmallestNonzeroFloat64}, math.SmallestNonzeroFloat64, 0},
		{"mixed subnormal levels", []float64{math.SmallestNonzeroFloat64, 3 * math.SmallestNonzeroFloat64}, []float64{2 * math.SmallestNonzeroFloat64}, 2 * math.SmallestNonzeroFloat64, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var a, b valueMean
			for _, reading := range tc.first {
				a.add(reading)
			}
			for _, reading := range tc.last {
				b.add(reading)
			}
			a.merge(b)
			got := a.average()
			if a.count != len(tc.first)+len(tc.last) || math.IsNaN(got) || math.Abs(got-tc.want) > tc.tol {
				t.Fatalf("mean = %v from %d observations, want %v from %d", got, a.count, tc.want, len(tc.first)+len(tc.last))
			}
		})
	}
}

func TestIntervalMeanPreservesHalfCents(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input []float64
		mean  float64
		text  string
	}{
		{"positive", []float64{0.0009765625, 0.134765625, 0.2392578125}, 0.125, "0.13"},
		{"negative", []float64{-0.0009765625, -0.134765625, -0.2392578125}, -0.125, "-0.13"},
	} {
		for _, partition := range []struct {
			name  string
			split int
		}{
			{"direct", 3},
			{"split after first reading", 1},
			{"split after second reading", 2},
		} {
			t.Run(tc.name+"/"+partition.name, func(t *testing.T) {
				var mean valueMean
				for _, reading := range tc.input[:partition.split] {
					mean.add(reading)
				}
				if partition.split < len(tc.input) {
					var tail valueMean
					for _, reading := range tc.input[partition.split:] {
						tail.add(reading)
					}
					mean.merge(tail)
				}
				got := mean.average()
				if got != tc.mean || formatTwoDecimals(got) != tc.text {
					t.Fatalf("mean %.17g formats as %q, want %v formatted as %q", got, formatTwoDecimals(got), tc.mean, tc.text)
				}
			})
		}
	}
}

func checkPlotFrame[K comparable](t *testing.T, got plotFrame[K], from, to time.Time, want map[K]float64) {
	t.Helper()
	if !got.interval.from.Equal(from) || !got.interval.to.Equal(to) || !got.at.Equal(from.Add(to.Sub(from)/2)) {
		t.Fatalf("frame at %v has bounds %+v, want midpoint of [%v, %v]", got.at, got.interval, from, to)
	}
	if len(got.readings) != len(want) {
		t.Fatalf("frame %v has %d readings, want %d", got.interval, len(got.readings), len(want))
	}
	seen := make(map[K]bool, len(want))
	for _, reading := range got.readings {
		value, present := want[reading.key]
		if !present || seen[reading.key] || reading.value != value {
			t.Fatalf("frame %v has unexpected or duplicate reading %+v (want %v)", got.interval, reading, value)
		}
		seen[reading.key] = true
	}
}
