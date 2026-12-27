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

func TestSegmentDiskUsage(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "yama-main")
	a := filepath.Join(root, "segments", "00000000000000000001")
	b := filepath.Join(root, "segments", "00000000000000000002")
	other := filepath.Join(parent, "yama-other")
	write := func(dir, name string, n int) int64 {
		t.Helper()
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, make([]byte, n), 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return info.Sys().(*syscall.Stat_t).Blocks * 512
	}
	meta := write(root, "catalog", 4096)
	for _, name := range []string{".pg.k", ".pg.e", ".pg.k.tmp", ".pg.e.tmp"} {
		write(root, name, 4096)
	}
	sst := write(a, "000001.sst", 8192)
	mem := write(b, "000002.mem", 16384)
	vlog := write(b, "000002.vlog", 4096)
	if err := os.Truncate(filepath.Join(b, "000002.vlog"), 1<<30); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(a, "000001.sst"), filepath.Join(b, "000001.sst")); err != nil {
		t.Fatal(err)
	}
	write(other, "000003.sst", 32768)
	write(filepath.Join(root, "segments"), "extra", 32768)
	write(filepath.Join(root, "segments", "notes"), "extra", 65536)
	if err := os.Symlink(other, filepath.Join(root, "segments", "00000000000000000003")); err != nil {
		t.Fatal(err)
	}
	total := meta + sst + mem + vlog
	want := map[string]float64{"size": float64(total) / mib, "lsm": float64(sst) / mib, "memtable_wal": float64(mem) / mib, "vlog": float64(vlog) / mib, "badger_other": float64(meta) / mib}
	if got, err := DiskUsage(t.Context(), root); err != nil || !maps.Equal(got, want) {
		t.Fatalf("allocated segment sizes = %v (%v), want %v", got, err, want)
	}
	if n, err := AllocatedBytes(t.Context(), root); err != nil || n != total {
		t.Fatalf("housekeeping saw %d (%v), want %d", n, err, total)
	}
	link := filepath.Join(parent, "yama-link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	if n, err := AllocatedBytes(t.Context(), link); err == nil || n != 0 {
		t.Fatalf("managed storage followed a symlink, %d (%v)", n, err)
	}
}
