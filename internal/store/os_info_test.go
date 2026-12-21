package store

import (
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/osmetrics"
)

func osInfoBatch(id string, at time.Time, memory float64) osmetrics.Batch {
	b := osBatch(id, at)
	b.Info = map[string]osmetrics.Field{"host.kernel": {Text: "Linux"}, "host.memory": {Value: memory}}
	return b
}

func TestOSInfoRetentionAndPagination(t *testing.T) {
	db, sql, w := hkFixture(t, config.HousekeepingConfig{Enabled: true, Retention: 90 * time.Second})
	ctx := t.Context()
	first := hkTime(5)
	b := osInfoBatch(osHostA, first, 10)
	b.Frames = osBatch(osHostA, first, osmetrics.Frame{Group: "cpu"}).Frames
	mustSegment(t, db.WriteOS(ctx, b))
	mustSegment(t, db.WriteOS(ctx, osInfoBatch(osHostB, first, 20)))
	mustSegment(t, db.rotate(ctx))
	mustSegment(t, w.check(ctx, db.now()))
	if len(db.cat.State) != 4 || len(db.cat.Closed) != 0 {
		t.Fatalf("expected only sparse predecessors, got %d", len(db.cat.State))
	}
	mustSegment(t, db.Close())
	db = openTemporary(t, db.dir)
	mustSegment(t, db.StartLogicalUsage(ctx))
	before := db.LogicalUsage()
	mustSegment(t, db.WriteOS(ctx, osInfoBatch(osHostA, hkTime(12), 10)))
	if !maps.Equal(before, db.LogicalUsage()) {
		t.Error("unchanged fields after restart increased usage")
	}
	info, err := db.OSInfo(ctx, osHostB, hkTime(12))
	mustSegment(t, err)
	if info["host.memory"].Value != 20 || info["host.kernel"].Text != "Linux" {
		t.Fatalf("second host lost: %+v", info)
	}
	for i := range 26 {
		mustSegment(t, db.WriteOS(ctx, osInfoBatch(osHostA, hkTime(13+i), float64(i))))
	}
	from, to := hkTime(10), hkTime(50)
	page, err := db.OSInfoHistory(ctx, osHostA, "host.memory", from, to, nil)
	mustSegment(t, err)
	if page.AtStart == nil || !page.AtStart.Timestamp.Equal(first) || page.AtStart.Value != 10 || page.AtEnd == nil || page.AtEnd.Value != 25 || len(page.Records) != 25 || page.Records[0].Value != 25 || page.Next == nil {
		t.Fatalf("page lost boundary or raw updates: %+v", page)
	}
	next, err := db.OSInfoHistory(ctx, osHostA, "host.memory", from, to, page.Next)
	mustSegment(t, err)
	if len(next.Records) != 1 || next.Records[0].Value != 0 || next.Next != nil {
		t.Fatalf("next page %+v", next)
	}
	if _, err := db.OSInfoHistory(ctx, osHostA, "host.memory", hkTime(1), to, &HistoryCursor{Timestamp: first}); !errors.Is(err, ErrHistoryCursor) {
		t.Fatalf("retired cursor: %v", err)
	}
	info, err = db.OSInfo(ctx, osHostA, hkTime(15))
	mustSegment(t, err)
	if info["host.memory"].Type != "gauge" || info["host.memory"].Value != 2 || info["host.kernel"].Timestamp != first || info["host.kernel"].Type != "text" {
		t.Fatalf("as-of %+v", info)
	}
	current, err := db.ForSource(sql.Source())
	mustSegment(t, err)
	if _, found, err := current.Latest("host.memory"); err != nil || found {
		t.Fatalf("SQL name leak: %v %v", found, err)
	}
}

func TestOSInfoFailedBatchRetry(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	ctx := t.Context()
	b := osInfoBatch(osHostA, hkTime(1), 5)
	b.Frames = []osmetrics.Frame{{Group: "io", Timestamp: b.Timestamp}, {Group: "bad", Timestamp: b.Timestamp}}
	if err := db.WriteOS(ctx, b); err == nil {
		t.Fatal("expected failed batch")
	}
	info, err := db.OSInfo(ctx, osHostA, hkTime(2))
	mustSegment(t, err)
	if len(info) > 0 {
		t.Fatalf("uncommitted fields: %+v", info)
	}
	mustSegment(t, db.WriteOS(ctx, osInfoBatch(osHostA, hkTime(2), 5)))
	info, err = db.OSInfo(ctx, osHostA, hkTime(2))
	mustSegment(t, err)
	if len(info) != 2 || info["host.memory"].Timestamp != hkTime(2) {
		t.Fatalf("retry suppressed: %+v", info)
	}
	mustSegment(t, db.Close())
	db = openTemporary(t, db.dir)
	before := db.LogicalUsage()
	mustSegment(t, db.WriteOS(ctx, osInfoBatch(osHostA, hkTime(3), 5)))
	if !maps.Equal(before, db.LogicalUsage()) {
		t.Error("unchanged observations rewritten")
	}
}

func TestOSInfoInvalidFieldTypes(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	for name, field := range map[string]osmetrics.Field{"host.memory": {Text: "missing"}, "host.os": {Value: 42, Text: "Linux"}, "host.kernel": {}} {
		b := osBatch(osHostA, hkTime(1))
		b.Info = map[string]osmetrics.Field{name: field}
		if db.WriteOS(t.Context(), b) == nil {
			t.Errorf("stored a missing %s field as zero or empty text", name)
		}
	}
}
