package selfmon

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestDiskUsageAllocatedMiB(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, kib int) float64 {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, make([]byte, kib*1024), 0600); err != nil {
			t.Fatal(err)
		}
		if name == "1.vlog" {
			if err := os.Truncate(path, 2<<30); err != nil {
				t.Fatal(err)
			}
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		allocated := info.Sys().(*syscall.Stat_t).Blocks * 512
		if name == "1.vlog" && (allocated <= 0 || allocated >= info.Size()) {
			t.Fatal("expected a sparse value log")
		}
		return float64(allocated) / (1 << 20)
	}
	sst := write("1.sst", 16)
	vlog := write("1.vlog", 4)
	wal := write("1.mem", 8)
	other := write("MANIFEST", 32) + write("LOCK", 4)
	if err := os.Link(filepath.Join(dir, "1.sst"), filepath.Join(dir, "2.sst")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	write("nested/3.sst", 64)
	if err := os.Symlink("nested/3.sst", filepath.Join(dir, "3.sst")); err != nil {
		t.Fatal(err)
	}
	got, err := DiskUsage(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{"lsm": sst, "vlog": vlog, "memtable_wal": wal, "badger_other": other, "size": sst + vlog + wal + other}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDiskUsageUnavailable(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, err := DiskUsage(ctx, dir); got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v, %v", got, err)
	}
	path := filepath.Join(dir, "link")
	if got, err := DiskUsage(t.Context(), path); got != nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing: %v, %v", got, err)
	}
}

func TestDiskUsageConfiguredSymlink(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(t.TempDir(), "data")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	got, err := DiskUsage(t.Context(), link)
	want := map[string]float64{"lsm": 0, "vlog": 0, "memtable_wal": 0, "badger_other": 0, "size": 0}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("empty data directory via configured symlink: %v, %v", got, err)
	}
}
