//go:build unix

package config

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestSQLDirParentComponents(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	for _, name := range []string{"sql", "actual/sub", "actual/sql"} {
		if err := os.MkdirAll(name, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("actual/sub", "link"); err != nil {
		t.Fatal(err)
	}
	for path, query := range map[string]string{"sql/a.sql": "SELECT 1", "actual/sql/a.sql": "SELECT 2"} {
		if err := os.WriteFile(path, []byte(query), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(base+"/sql/a.sql", "actual/sql/out.sql"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(base+"/link/../sql/a.sql", "actual/sql/alias.sql"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"link/../sql", base + "/link/../sql"} {
		d := testSQLDir(t, path)
		for _, name := range []string{"a.sql", "alias.sql"} {
			if got, err := d.read(name); err != nil || got.text != "SELECT 2" {
				t.Errorf("%q, %q: got %q, %v, want SELECT 2", path, name, got.text, err)
			}
		}
		if _, err := d.read("out.sql"); err == nil {
			t.Errorf("accepted the lexically cleaned path as an alias for %q", path)
		}
	}
	if d, err := openSQLDir("missing/../sql"); err == nil {
		d.Close()
		t.Error("skipped missing directory")
	}
	if os.Geteuid() != 0 {
		if err := os.Mkdir("private", 0400); err != nil {
			t.Fatal(err)
		}
		if d, err := openSQLDir("private/../sql"); err == nil {
			d.Close()
			t.Error("skipped unsearchable directory")
		} else if !errors.Is(err, os.ErrPermission) {
			t.Errorf("unsearchable directory: %v", err)
		}
	}
}

func TestSQLFileFIFO(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "pipe.sql")
	if err := syscall.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := testSQLDir(t, base).read("pipe.sql"); err == nil {
		t.Error("accepted FIFO as query")
	}
	if dir, err := openSQLDir(path); err == nil {
		dir.Close()
		t.Error("accepted FIFO as directory")
	}
}

func TestSQLFileUnsearchableParent(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires an unprivileged account")
	}
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "private"), 0400); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "query"), []byte("SELECT 1"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("private/../query", filepath.Join(base, "test.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := testSQLDir(t, base).read("test.sql"); !errors.Is(err, os.ErrPermission) {
		t.Errorf("traversal through unsearchable directory: %v", err)
	}
}

func TestSQLDirPermissions(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires an unprivileged account")
	}
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "private.sql"), []byte("SELECT 1"), 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(base, 0700) })
	if err := os.Chmod(base, 0500); err != nil {
		t.Fatal(err)
	}
	if _, err := testSQLDir(t, base).read("private.sql"); !errors.Is(err, os.ErrPermission) {
		t.Errorf("unreadable file: %v", err)
	}
	if err := os.Chmod(base, 0400); err != nil {
		t.Fatal(err)
	}
	if dir, err := openSQLDir(base); err == nil {
		dir.Close()
		t.Error("accepted unsearchable directory")
	} else if !errors.Is(err, os.ErrPermission) {
		t.Errorf("unsearchable directory: %v", err)
	}
}
