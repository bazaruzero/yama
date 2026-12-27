package collect

import (
	"context"
	"slices"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
)

// Select before building role checks, due times or the worker queue.
// A later connection must start from the original, unfiltered definitions.
func (s *Scheduler) selectVersion(ctx context.Context, enabled []config.Metric, r *reporter) ([]config.Metric, func()) {
	if !slices.ContainsFunc(enabled, config.Metric.HasVariants) {
		return enabled, nil
	}
	major := 0
	if pool, ok := s.collector.q.(interface{ MajorVersion() int }); ok {
		major = pool.MajorVersion()
	}
	selected := make([]config.Metric, 0, len(enabled))
	var suspended []config.Metric
	ts := time.Now().UTC()
	for _, m := range enabled {
		if job, ok := m.ForVersion(major); ok {
			selected = append(selected, job)
		} else if hasStatus(m) {
			suspended = append(suspended, m)
		}
	}
	s.telemetry.selectVersion(selected)
	if major == 0 {
		r.postgres.Error("version_unavailable", "cause", "PostgreSQL major version unavailable")
	}
	r.postgres.Info("version_selected", "major", major, "eligible", len(selected), "excluded", len(enabled)-len(selected))
	if len(suspended) == 0 {
		return selected, nil
	}
	code := dynamic.StatusUnsupportedVersion
	if major == 0 {
		code = dynamic.StatusUnknownVersion
	}
	return selected, func() {
		for _, m := range suspended {
			s.collector.writeStatus(ctx, r, m, ts, code)
		}
	}
}

// Without any compatible SQL, an idle pool might otherwise never detect
// an upgrade. Use one bounded ping per global interval until supervision
// signals loss or shutdown cancels the period.
func (s *Scheduler) waitForRestart(ctx context.Context, failed <-chan struct{}) {
	pool, ok := s.collector.q.(interface{ CheckConnection(context.Context) })
	ticker := time.NewTicker(s.global)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-failed:
			return
		case <-ticker.C:
			if ok {
				probe, cancel := context.WithTimeout(ctx, s.collector.globalTimeout)
				pool.CheckConnection(probe)
				cancel()
			}
		}
	}
}
