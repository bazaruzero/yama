package monitor

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/osmetrics"
)

func TestOSWorker(t *testing.T) {
	if !osmetrics.Supported() {
		t.Skip("Linux collection")
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		start := time.Now()
		m := NewOS(config.OSMetricsConfig{CPU: true, Interval: 40 * time.Second}, nil, slog.New(slog.DiscardHandler))
		type tick struct {
			sec                  int
			performance, refresh bool
		}
		var calls []tick
		var writes int
		m.sample = func(ctx context.Context, now time.Time, performance, refresh bool) osmetrics.Batch {
			sec := int(now.Sub(start).Seconds())
			calls = append(calls, tick{sec, performance, refresh})
			if end, ok := ctx.Deadline(); !ok || end.Sub(now) != 30*time.Second {
				t.Errorf("deadline %v", end)
			}
			switch sec {
			case 0:
				return osmetrics.Batch{Failed: map[string]string{"identity": "unavailable"}}
			case 120:
				stop()
			}
			host := osmetrics.Identity{ID: "a", Kind: "short"}
			if sec >= 60 {
				host = osmetrics.Identity{ID: "b", Kind: "fqdn"}
			}
			b := osmetrics.Batch{Host: host, Timestamp: now.UTC()}
			if performance {
				b.Frames = []osmetrics.Frame{{Timestamp: b.Timestamp, Group: "cpu"}}
			}
			return b
		}
		m.write = func(ctx context.Context, b osmetrics.Batch) error { writes++; return nil }
		go m.Run(ctx)
		synctest.Wait()
		if state, id, _ := m.State(); state != "unavailable" || id != "" {
			t.Fatalf("priming %s %q", state, id)
		}
		time.Sleep(41 * time.Second)
		if state, id, _ := m.State(); state != "enabled" || id != "a" {
			t.Fatalf("retry %s %q", state, id)
		}
		time.Sleep(20 * time.Second)
		if _, id, _ := m.State(); id != "b" {
			t.Fatalf("identity %q", id)
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		want := []tick{{0, true, true}, {40, true, false}, {60, false, true}, {80, true, false}, {120, true, true}}
		if !reflect.DeepEqual(calls, want) || writes != 2 {
			t.Errorf("calls %v, writes %d", calls, writes)
		}
	})
}

func TestOSSkipMissedTicks(t *testing.T) {
	if !osmetrics.Supported() {
		t.Skip("Linux collection")
	}
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), 3500*time.Millisecond)
		defer cancel()
		m := NewOS(config.OSMetricsConfig{Memory: true, Interval: time.Second}, nil, slog.New(slog.DiscardHandler))
		var ticks []time.Duration
		m.sample = func(ctx context.Context, now time.Time, _, _ bool) osmetrics.Batch {
			ticks = append(ticks, now.Sub(start))
			if end, _ := ctx.Deadline(); end.Sub(now) != min(time.Second, 3500*time.Millisecond-now.Sub(start)) {
				t.Errorf("deadline %v", end)
			}
			if len(ticks) == 1 {
				time.Sleep(2500 * time.Millisecond)
			}
			return osmetrics.Batch{Host: osmetrics.Identity{ID: "a", Kind: "short"}, Frames: []osmetrics.Frame{{Group: "memory"}}}
		}
		writes := 0
		m.write = func(context.Context, osmetrics.Batch) error { writes++; return nil }
		m.Run(ctx)
		if !reflect.DeepEqual(ticks, []time.Duration{0, 3 * time.Second}) || writes != 1 {
			t.Errorf("ticks %v writes %d", ticks, writes)
		}
	})
}

func TestOSDisabled(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		if enabled && osmetrics.Supported() {
			continue
		}
		var buf bytes.Buffer
		log, _ := logging.New(config.LogConfig{}, "test", &buf)
		m := NewOS(config.OSMetricsConfig{HostInfo: enabled}, nil, log)
		m.Run(t.Context())
		want := "disabled"
		if enabled {
			want = "unsupported"
		}
		if state, id, _ := m.State(); state != want || id != "" || buf.Len() != 0 {
			t.Errorf("%s %s %s", state, id, buf.String())
		}
	}
}

func TestOSDiagnostics(t *testing.T) {
	if !osmetrics.Supported() {
		t.Skip("Linux collection")
	}
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"-"+level, func(t *testing.T) {
				var buf bytes.Buffer
				log, _ := logging.New(config.LogConfig{Format: format, Level: level}, "agent", &buf)
				m := NewOS(config.OSMetricsConfig{Network: true, Interval: 5 * time.Second}, nil, log)
				b := osmetrics.Batch{Host: osmetrics.Identity{ID: "secret-id", Name: "secret-name", Kind: "short"},
					Frames: []osmetrics.Frame{{Group: "network"}},
					Failed: map[string]string{"network": "unavailable", "secret": "secret"}}
				m.sample = func(context.Context, time.Time, bool, bool) osmetrics.Batch { return b }
				var fail bool
				m.write = func(context.Context, osmetrics.Batch) error {
					if fail {
						return errors.New("secret")
					}
					return nil
				}
				for i := range 4 {
					if i == 2 {
						delete(b.Failed, "network")
					}
					m.cycle(t.Context(), time.Now(), true, false)
				}
				got := buf.String()
				info := 1
				if level == "error" {
					info = 0
				}
				if strings.Count(got, "os_metrics_failed") != 1 || strings.Count(got, "os_metrics_recovered") != info ||
					strings.Count(got, "os_metrics_identity") != info || !strings.Contains(got, "network") ||
					!strings.Contains(got, "ERROR") || !strings.Contains(got, "unavailable") ||
					info == 1 && (!strings.Contains(got, "short") || !strings.Contains(got, "INFO")) {
					t.Fatalf("diagnostics %s", got)
				}
				b.Host = osmetrics.Identity{ID: "secret2", Kind: "fqdn"}
				b.Failed["network"] = "limit"
				fail = true
				m.cycle(t.Context(), time.Now(), true, false)
				b.Failed["network"] = "invalid_data"
				fail = false
				m.cycle(t.Context(), time.Now(), true, false)
				got = buf.String()
				if strings.Contains(got, "secret") || !strings.Contains(got, "persist") ||
					!strings.Contains(got, "invalid_data") || strings.Count(got, "os_metrics_failed") != 4 ||
					strings.Count(got, "os_metrics_recovered") != info*2 || strings.Count(got, "os_metrics_identity") != info*2 ||
					strings.Contains(got, "stats") {
					t.Errorf("unsafe or missing events %s", got)
				}
			})
		}
	}
}

func TestOSHistoryRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		log, _ := logging.New(config.LogConfig{}, "test", &buf)
		m := NewOS(config.OSMetricsConfig{}, nil, log)
		stale := time.Now()
		for range 3 {
			time.Sleep(time.Second * 30)
			m.HistoryResult(time.Now(), errors.New("secret"))
		}
		m.HistoryResult(stale, nil)
		if strings.Contains(buf.String(), "recovered") {
			t.Fatal("overlapping request cleared failure")
		}
		time.Sleep(time.Second)
		m.HistoryResult(time.Now(), nil)
		m.HistoryResult(time.Now(), nil)
		if got := buf.String(); strings.Count(got, "os_metrics_failed") != 2 ||
			strings.Count(got, "os_metrics_recovered") != 1 || !strings.Contains(got, "operation=history") ||
			strings.Contains(got, "secret") {
			t.Fatal(got)
		}
	})
}

func TestOSGroupTimeoutKeepsIdentity(t *testing.T) {
	if !osmetrics.Supported() {
		t.Skip("Linux collection")
	}
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		log, _ := logging.New(config.LogConfig{}, "test", &buf)
		m := NewOS(config.OSMetricsConfig{IO: true, Interval: time.Second}, nil, log)
		host := osmetrics.Identity{ID: "a", Kind: "short"}
		m.publish(host)
		m.sample = func(ctx context.Context, _ time.Time, _, _ bool) osmetrics.Batch {
			<-ctx.Done()
			return osmetrics.Batch{Host: host, Failed: map[string]string{"io": "timeout"}}
		}
		m.write = func(context.Context, osmetrics.Batch) error { t.Fatal("persisted an incomplete sample"); return nil }
		m.cycle(t.Context(), time.Now(), true, false)
		if state, id, _ := m.State(); state != "enabled" || id != "a" {
			t.Errorf("lost identity %s %s", state, id)
		}
		m.publish(host)
		got := buf.String()
		if strings.Count(got, "os_metrics_identity") != 1 || strings.Contains(got, "operation=identity") || !strings.Contains(got, "operation=io cause=timeout") {
			t.Error(got)
		}
	})
}

func TestOSIdentityGeneration(t *testing.T) {
	if !osmetrics.Supported() {
		t.Skip("Linux collection")
	}
	m := NewOS(config.OSMetricsConfig{HostInfo: true}, nil, slog.New(slog.DiscardHandler))
	for _, tc := range []struct {
		id         string
		generation uint64
	}{{"a", 1}, {"a", 1}, {"b", 2}, {"a", 3}, {"", 4}, {"a", 5}} {
		m.publish(osmetrics.Identity{ID: tc.id})
		if _, id, generation := m.State(); id != tc.id || generation != tc.generation {
			t.Errorf("want %v, got %s %d", tc, id, generation)
		}
	}
}
