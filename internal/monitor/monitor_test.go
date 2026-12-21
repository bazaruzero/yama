package monitor

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/store"
)

type offline struct{}

func (offline) Sample(time.Time) map[string]float64 {
	return map[string]float64{"connected": 0, "suspended": 2}
}
func (offline) Status() selfmon.Collection {
	return selfmon.Collection{Connection: "Reconnecting", Enabled: 2, Attempts: 2}
}

type observedStore struct {
	*store.BadgerStore
	enabled, fail bool
	pending       int
	cancel        context.CancelFunc
}

func (s *observedStore) EnableHousekeepingMonitoring() { s.enabled = true }
func (s *observedStore) HousekeepingStatus() selfmon.HousekeepingStatus {
	return selfmon.HousekeepingStatus{Enabled: true, RemovedSegments: 2}
}
func (s *observedStore) HousekeepingSample(context.Context, time.Time) (map[string]float64, func()) {
	n := s.pending
	s.pending = 0
	if s.cancel != nil {
		s.cancel()
	}
	return map[string]float64{"hk_freed_age": float64(n)}, func() { s.pending += n }
}
func (s *observedStore) WriteSelfSample(at time.Time, values map[string]float64) error {
	if s.fail {
		s.pending++
		return errors.New("sample failed")
	}
	return s.BadgerStore.WriteSelfSample(at, values)
}

func TestHousekeepingSampleRetry(t *testing.T) {
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &observedStore{BadgerStore: db, fail: true, pending: 3}
	now := time.Now().UTC().Add(-5 * time.Second)
	cfg := config.SelfMonitoringConfig{Interval: time.Second, CgroupIO: "disabled"}
	newMonitor := func() *Monitor {
		return New(cfg, t.TempDir(), "test", s, offline{}, selfmon.Launch{Started: now}, slog.Default())
	}
	if newMonitor().Status().Housekeeping != nil || s.enabled {
		t.Error("disabled self-monitoring should skip observation")
	}
	cfg.Enabled = true
	m := newMonitor()
	if hk := m.Status().Housekeeping; !s.enabled || hk == nil || hk.RemovedSegments != 2 {
		t.Fatalf("missing live housekeeping status: %+v", hk)
	}
	m.sample(t.Context(), now)
	s.fail = false
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s.cancel = cancel
	m.sample(ctx, now.Add(time.Second))
	s.cancel = nil
	m.sample(t.Context(), now.Add(2*time.Second))
	m.sample(t.Context(), now.Add(3*time.Second))
	h, err := m.History(t.Context(), now, time.Now(), []string{"hk_freed_age", "connected"})
	if err != nil || len(h.Times) != 2 {
		t.Fatalf("history: %+v, %v", h, err)
	}
	for i, want := range []float64{4, 0} {
		if v := h.Series["hk_freed_age"][i]; v == nil || *v != want || h.Series["connected"][i] == nil {
			t.Errorf("sample %d: %+v", i, h.Series)
		}
	}
}

func TestHousekeepingSegmentHistory(t *testing.T) {
	dir := t.TempDir()
	db, err := store.OpenSegments(dir, config.HousekeepingConfig{
		Enabled: true, Retention: 30 * 24 * time.Hour, RetentionMaxSize: 1000 << 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	start := now.Add(-24 * time.Hour)
	cfg := config.SelfMonitoringConfig{Enabled: true, Interval: time.Second, CgroupIO: "disabled"}
	m := New(cfg, dir, "test", db, offline{}, selfmon.Launch{Started: start}, slog.Default())
	if err := db.WriteSelfSample(start, map[string]float64{"size": 1}); err != nil {
		t.Fatal(err)
	}
	m.sample(t.Context(), now)
	keys := []string{"hk_limit", "hk_target", "hk_active", "hk_retention_days", "hk_history_days"}
	h, err := m.History(t.Context(), start, now, keys)
	if err != nil || len(h.Times) != 2 || m.Status().Housekeeping == nil {
		t.Fatalf("segment history: %+v, %v", h, err)
	}
	for i, want := range []float64{1000, 950, 1, 30, 1} {
		if v := h.Series[keys[i]]; len(v) != 2 || v[0] != nil || v[1] == nil || *v[1] != want {
			t.Errorf("%s: %v, want missing then %v", keys[i], v, want)
		}
	}
}

func TestMonitoring(t *testing.T) {
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now()
	launch := selfmon.Launch{Started: now.UTC(), Version: "0.14.0", Commit: "1234567"}
	cfg := config.SelfMonitoringConfig{Enabled: true, Interval: time.Second, CgroupIO: "disabled"}
	m := New(cfg, t.TempDir(), "test", db, offline{}, launch, slog.Default())
	if err := db.WriteSelfSample(now.Add(-2*time.Hour), map[string]float64{"connected": 1}); err != nil {
		t.Fatal(err)
	}
	m.sample(t.Context(), now)
	h, err := m.History(t.Context(), now.Add(-24*time.Hour), now, []string{"connected", "rss", "iops_read"})
	if err != nil || len(h.Times) != 2 || *h.Series["connected"][0] != 1 || *h.Series["connected"][1] != 0 || h.Series["iops_read"][1] != nil || h.Unavailable["iops_read"] == "" {
		t.Fatalf("history: %+v %v", h, err)
	}
	st := m.Status()
	if st.Agent != "test" || st.Attempts != 2 || st.PID <= 0 || st.Commit != "1234567" || st.Interval != 1 {
		t.Fatalf("%+v", st)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan struct{})
	go func() { m.Run(ctx); close(done) }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		h, err = db.SelfHistory(ctx, now.Add(-24*time.Hour), time.Now(), time.Time{}, []string{"connected"})
		if err != nil {
			t.Fatal(err)
		}
		if len(h.Launches) == 1 && len(h.Times) == 2 && h.Times[0].Equal(now.Add(-2*time.Hour)) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("startup history: %+v", h)
		}
		time.Sleep(time.Millisecond)
	}
	stop()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Error("monitor did not stop")
	}
}

func TestMonitoringReasonsMatchLastSample(t *testing.T) {
	db, err := store.OpenBadgerInMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.SelfMonitoringConfig{Interval: time.Minute, CgroupIO: "disabled"}
	now := time.Now().UTC()
	m := New(cfg, t.TempDir(), "test", db, offline{}, selfmon.Launch{Started: now}, slog.Default())
	valid, missing := now.Add(-2*time.Second), now.Add(-time.Second)
	if err := db.WriteSelfSample(valid, map[string]float64{"iops_read": 1}); err != nil {
		t.Fatal(err)
	}
	if err := db.WriteSelfSample(missing, map[string]float64{"connected": 0}); err != nil {
		t.Fatal(err)
	}
	m.sample(t.Context(), now)
	for _, end := range []time.Time{valid, missing} {
		h, err := m.History(t.Context(), valid, end, []string{"iops_read"})
		if err != nil || len(h.Times) == 0 || !h.Times[len(h.Times)-1].Equal(end) || h.Unavailable["iops_read"] != "" {
			t.Errorf("historical range ending %v: %+v %v", end, h, err)
		}
	}
}

func TestLaunchRetry(t *testing.T) {
	var out bytes.Buffer
	start := time.Now()
	m := Monitor{info: selfmon.Status{Launch: selfmon.Launch{Started: start}}, log: slog.New(slog.NewTextHandler(&out, nil))}
	attempts := 0
	for i := range 4 {
		m.recordLaunch(start.Add(time.Duration(i)*time.Second), func(v selfmon.Launch) error {
			if v.Started != start {
				t.Error("launch time changed")
			}
			attempts++
			if attempts < 3 {
				return errors.New("transient")
			}
			return nil
		})
	}
	if attempts != 3 || strings.Count(out.String(), "self_monitoring_failed") != 1 || strings.Count(out.String(), "self_monitoring_recovered") != 1 {
		t.Fatalf("attempts %d, %s", attempts, out.String())
	}
}

func TestStorageGrowth(t *testing.T) {
	var w sizeWindow
	start := time.Now()
	for i, size := range []float64{10, 20, 30, 10} {
		v := map[string]float64{"size": size}
		w.observe(start.Add(time.Duration(i)*30*time.Minute), v)
		got, ok := v["growth"]
		if ok != (i >= 2) || i == 2 && got != 20 || i == 3 && got != -10 {
			t.Fatalf("sample %d: %+v", i, v)
		}
	}
}

func TestMonitoringDiagnostics(t *testing.T) {
	for _, level := range []slog.Level{slog.LevelError, slog.LevelInfo, slog.LevelDebug} {
		for _, format := range []string{"text", "json"} {
			var out bytes.Buffer
			opts := &slog.HandlerOptions{Level: level}
			var handler slog.Handler = slog.NewTextHandler(&out, opts)
			if format == "json" {
				handler = slog.NewJSONHandler(&out, opts)
			}
			m := Monitor{log: slog.New(handler)}
			now := time.Now()
			for _, op := range []string{"sample", "usage", "usage_checkpoint", "usage_replay"} {
				out.Reset()
				for _, d := range []time.Duration{0, time.Second, time.Minute} {
					m.report(op, now.Add(d), errors.New("secret SQL"))
				}
				m.report(op, now.Add(61*time.Second), nil)
				m.report(op, now.Add(62*time.Second), nil)
				got := out.String()
				if strings.Contains(got, "secret") || !strings.Contains(got, op) ||
					strings.Count(got, "self_monitoring_failed") != 2 ||
					strings.Count(got, "self_monitoring_recovered") != map[bool]int{true: 1}[level <= slog.LevelInfo] {
					t.Errorf("%s %s: %s", format, op, got)
				}
			}
			out.Reset()
			for _, op := range []string{"usage_restore", "usage_save"} {
				ReportCheckpoint(m.log, op, nil)
				ReportCheckpoint(m.log, op, errors.New("secret SQL"))
			}
			got := out.String()
			if strings.Contains(got, "secret") || strings.Count(got, "self_monitoring_failed") != 2 ||
				strings.Count(got, "usage_restore") != 1 || strings.Count(got, "usage_save") != 1 {
				t.Errorf("checkpoint %s: %s", format, got)
			}
		}
	}
}
