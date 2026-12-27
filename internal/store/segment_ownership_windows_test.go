package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSegmentOwnershipWhileOpen(t *testing.T) {
	db := openTemporary(t, t.TempDir())
	mustSegment(t, db.WriteSelfSample(time.Now(), nil))
	mustSegment(t, db.verifyRoot())
	info, err := os.Lstat(filepath.Join(db.dir, "catalog"))
	mustSegment(t, err)
	if !os.SameFile(db.catalogFile, info) {
		t.Error("catalog identity lost across rename")
	}
	dir := db.segmentDir(db.cat.Active)
	entries, err := os.ReadDir(dir)
	mustSegment(t, err)
	for _, entry := range entries {
		if err := regular(filepath.Join(dir, entry.Name())); err != nil {
			t.Errorf("cannot verify open Badger file %s: %v", entry.Name(), err)
		}
	}
	_, err = db.files(db.cat.Active, false)
	mustSegment(t, err)
	mustSegment(t, db.rotate(t.Context()))
}
