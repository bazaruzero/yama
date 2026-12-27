//go:build !linux

package osmetrics

import (
	"github.com/bazaruzero/yama/internal/config"
	"testing"
	"time"
)

func TestHostUnsupported(t *testing.T) {
	s := NewSampler(config.OSMetricsConfig{CPU: true, HostInfo: true})
	b := s.Sample(t.Context(), time.Now(), true, true)
	if Supported() || b.Host.ID != "" || len(b.Frames)+len(b.Info)+len(b.Failed) != 0 {
		t.Fatalf("unsupported sample: %+v", b)
	}
}
