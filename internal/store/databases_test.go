package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
)

func databaseBinding(name, database string) config.Metric {
	return config.Metric{Name: name, Database: database, Type: config.MetricTypeGauge}
}

func requireDatabaseConflict(t *testing.T, src *SegmentSource, jobs ...config.Metric) {
	t.Helper()
	err := src.RegisterDatabases(t.Context(), jobs)
	if !errors.Is(err, ErrDatabaseConflict) || strings.Contains(err.Error(), "private") {
		t.Fatalf("missing or unsafe conflict: %v", err)
	}
}

func TestDatabaseBindingProtectsDefaultHistory(t *testing.T) {
	dir := t.TempDir()
	ctx := t.Context()
	db := openTemporary(t, dir)
	src, err := db.ForSource(newTestSource(t, "a"))
	mustSegment(t, err)
	instant := time.Unix(10, 0)
	mustSegment(t, src.Write(Point{Name: "multi.x", Type: "counter", Value: 10, Timestamp: instant}))
	mustSegment(t, src.Write(Point{Name: "status", Type: "text", Text: "private state", Timestamp: instant}))
	mustSegment(t, src.WriteSnapshot(ctx, "empty", dynamic.Snapshot{ValueType: dynamic.Gauge, Timestamp: instant}))
	for _, stage := range []string{"active", "sealed", "retained"} {
		t.Log(stage)
		if stage == "sealed" {
			mustSegment(t, db.rotate(ctx))
		}
		if stage == "retained" {
			_, err := db.housekeeper(nil).retire(ctx, db.cat.Closed[0], nil)
			mustSegment(t, err)
		}
		mustSegment(t, db.Close())
		db = openTemporary(t, dir)
		src, err = db.ForSource(src.Source())
		mustSegment(t, err)
		for _, name := range []string{"multi.x", "status", "empty"} {
			mustSegment(t, src.RegisterDatabases(ctx, []config.Metric{databaseBinding(name, "postgres")}))
			requireDatabaseConflict(t, src, databaseBinding("new", "private"), databaseBinding(name, "private"))
		}
		if db.cat.Version != 1 {
			t.Fatal("failed batch changed the default catalog")
		}
	}
	other, err := db.ForSource(newTestSource(t, "b"))
	mustSegment(t, err)
	mustSegment(t, other.RegisterDatabases(ctx, []config.Metric{databaseBinding("empty", "private")}))
	mustSegment(t, src.RegisterDatabases(ctx, []config.Metric{databaseBinding("new", "different")}))
}

func TestDatabaseBindingsSurviveRotationAndRetention(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db := openTemporary(t, dir)
	a, err := db.ForSource(newTestSource(t, "a"))
	mustSegment(t, err)
	b, err := db.ForSource(newTestSource(t, "b"))
	mustSegment(t, err)
	disabled := false
	mustSegment(t, a.RegisterDatabases(ctx, []config.Metric{
		databaseBinding("default", "postgres"), databaseBinding("old", ""),
		{Name: "optional", Type: "text", Database: "private", Enabled: &disabled},
	}))
	if db.cat.Version != 1 {
		t.Fatal("default-only directory became incompatible")
	}
	alt := databaseBinding("same", "private")
	mustSegment(t, a.RegisterDatabases(ctx, []config.Metric{alt}))
	mustSegment(t, b.RegisterDatabases(ctx, []config.Metric{databaseBinding("same", "different")}))
	if db.cat.Version != 2 {
		t.Fatal("alternate directory would allow an old writer")
	}
	mustSegment(t, a.Write(Point{Name: "same", Type: "gauge", Value: 1, Timestamp: time.Unix(1, 0)}))
	mustSegment(t, db.rotate(ctx))
	_, err = db.housekeeper(nil).retire(ctx, db.cat.Closed[0], nil)
	mustSegment(t, err)
	mustSegment(t, db.Close())
	db = openTemporary(t, dir)
	a, err = db.ForSource(a.Source())
	mustSegment(t, err)
	b, err = db.ForSource(b.Source())
	mustSegment(t, err)
	mustSegment(t, a.RegisterDatabases(ctx, nil))
	mustSegment(t, a.RegisterDatabases(ctx, []config.Metric{alt}))
	requireDatabaseConflict(t, a, databaseBinding("same", ""))
	requireDatabaseConflict(t, a, databaseBinding("same", "postgres"))
	requireDatabaseConflict(t, a, databaseBinding("same", "different"))
	requireDatabaseConflict(t, b, alt)
	mustSegment(t, b.RegisterDatabases(ctx, []config.Metric{databaseBinding("same", "different")}))
	count, err := a.WritePointCount(Point{Name: "same", Type: "gauge", Value: 1, Timestamp: time.Unix(2, 0)}, true)
	mustSegment(t, err)
	if count != 0 {
		t.Fatal("lost retained comparison state")
	}
}

func TestDatabaseBindingAtomicity(t *testing.T) {
	dir := t.TempDir()
	db := openTemporary(t, dir)
	src, err := db.ForSource(newTestSource(t, "a"))
	mustSegment(t, err)
	mustSegment(t, src.RegisterDatabases(t.Context(), []config.Metric{databaseBinding("existing", "private")}))
	newName := databaseBinding("first", "private")
	requireDatabaseConflict(t, src, newName, databaseBinding("existing", "different"))
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	if err := src.RegisterDatabases(stopped, []config.Metric{newName}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled batch: %v", err)
	}
	mustSegment(t, os.WriteFile(db.stagePath(), []byte("occupied"), 0600))
	if err := src.RegisterDatabases(t.Context(), []config.Metric{newName}); err == nil {
		t.Fatal("expected failed catalog publication")
	}
	mustSegment(t, os.Remove(db.stagePath()))
	mustSegment(t, src.RegisterDatabases(t.Context(), []config.Metric{databaseBinding("first", "different")}))
	mustSegment(t, db.Close())
	data, err := os.ReadFile(filepath.Join(dir, "catalog"))
	mustSegment(t, err)
	// A valid seal must not let a downgraded header bypass ownership.
	v1 := strings.Replace(string(data[4:]), `"Version":2`, `"Version":1`, 1)
	mustSegment(t, os.WriteFile(filepath.Join(dir, "catalog"), sealed([]byte("yama-catalog-v1"), []byte(v1)), 0600))
	if reopened, err := OpenSegments(dir, config.HousekeepingConfig{}); err == nil {
		reopened.Close()
		t.Fatal("accepted v1 catalog with alternate bindings")
	}
}
