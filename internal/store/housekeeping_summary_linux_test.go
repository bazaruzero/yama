package store

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/selfmon"
)

// Compare an age-only pass with the disk chart using real file allocations.
// A disabled size limit must not hide the space released by age cleanup.
func TestHousekeepingReportsAllocatedBytes(t *testing.T) {
	db, _, w := hkFixture(t, config.HousekeepingConfig{
		Enabled: true, Retention: 98 * time.Second,
	}, 1, 2, 3)
	ctx := t.Context()
	var out bytes.Buffer
	w.events.log, _ = logging.New(config.LogConfig{Level: "info", Format: "json"}, "test", &out)
	allocated := func() int64 {
		t.Helper()
		usage, err := selfmon.DiskUsage(ctx, db.dir)
		mustSegment(t, err)
		return int64(usage["size"] * (1 << 20))
	}

	before := allocated()
	mustSegment(t, w.check(ctx, db.now()))
	after := allocated()
	if after >= before || len(db.cat.Closed) != 2 {
		t.Fatalf("expected one segment to release space, bytes before=%d after=%d", before, after)
	}
	var result struct {
		Event, Component, Level, Reason string
		Removed                         int    `json:"removed_segments"`
		Before                          int64  `json:"before_bytes"`
		After                           int64  `json:"after_bytes"`
		Freed                           int64  `json:"freed_bytes"`
		Elapsed                         *int64 `json:"elapsed_ms"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("expected exactly one cleanup summary, got %q: %v", out.String(), err)
	}
	if result.Event != "housekeeping_cleaned" || result.Component != "housekeeping" || result.Level != "INFO" ||
		result.Reason != "age" || result.Removed != 1 || result.Elapsed == nil || *result.Elapsed < 0 ||
		result.Before != before || result.After != after || result.Freed != before-after {
		t.Fatalf("summary %s does not describe the change from %d to %d bytes", out.String(), before, after)
	}
	t.Log(out.String())
	out.Reset()
	mustSegment(t, w.check(ctx, db.now()))
	if out.Len() != 0 {
		t.Fatalf("second pass removed nothing, got %s", out.String())
	}
}
