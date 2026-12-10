package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testSQLDir(t *testing.T, path string) *sqlDirectory {
	t.Helper()
	d, err := openSQLDir(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d
}

func TestSQLDir(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	if err := os.Mkdir("sql", 0700); err != nil {
		t.Fatal(err)
	}
	d := testSQLDir(t, "./sql")
	if d.path != filepath.Join(base, "sql") {
		t.Errorf("effective directory = %q", d.path)
	}
	if err := os.WriteFile("file", nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"file", "missing"} {
		if dir, err := openSQLDir(path); err == nil {
			dir.Close()
			t.Errorf("accepted %q as a SQL directory", path)
		}
	}
}

func TestSQLFileContents(t *testing.T) {
	base := t.TempDir()
	d := testSQLDir(t, base)
	const bom = "\ufeff"
	atLimit := strings.Repeat("a", 1048571) + "\r\n"
	for _, tt := range []struct {
		name, input, want string
	}{
		{"LF", "  SELECT 1\n\n", "  SELECT 1\n\n"},
		{"BOM and CRLF", bom + "-- café\r\nSELECT 2\r\n", "-- café\r\nSELECT 2\r\n"},
		{"one BOM stripped", bom + bom + "SELECT 3", bom + "SELECT 3"},
		{"exact limit", bom + atLimit, atLimit},
		{"BOM counts towards limit", bom + atLimit + "x", ""},
		{"invalid UTF-8", "SELECT \xff", ""},
		{"empty", "", ""},
		{"BOM only", bom, ""},
		{"whitespace", bom + " \t\r\n\u2003", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(base, "test.sql"), []byte(tt.input), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := d.read("test.sql")
			if tt.want == "" {
				if err == nil {
					t.Fatal("accepted invalid query")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.text != tt.want || got.size != len(tt.input) {
				t.Errorf("query or original size changed (got %d payload bytes, %d original)", len(got.text), got.size)
			}
		})
	}
}

func TestSQLFileLinks(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "sql")
	alias := filepath.Join(base, "alias")
	if err := os.MkdirAll(filepath.Join(root, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string]string{"sql/a": "SELECT 1", "sql/nested/b": "SELECT 2", "sql-other": "SELECT 3"} {
		if err := os.WriteFile(filepath.Join(base, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	link := func(t *testing.T, name, target string) {
		t.Helper()
		if err := os.Symlink(filepath.FromSlash(target), filepath.Join(base, name)); err != nil {
			t.Fatal(err)
		}
	}
	link(t, "alias", root)
	link(t, "back", "sql/a")
	link(t, "sql/out", "../back")
	link(t, "sql/sub", "nested")
	link(t, "sql/home", root)
	link(t, "sql/nested/up", "../a")
	link(t, "sql/cycle", "loop.sql")
	d := testSQLDir(t, alias)
	for _, tt := range []struct {
		name, target, want string
	}{
		{"local", "a", "SELECT 1"},
		{"nested", "sub/b", "SELECT 2"},
		{"absolute root directory", "home/a", "SELECT 1"},
		{"relative parent", "nested/up", "SELECT 1"},
		{"configured absolute", alias + "/a", "SELECT 1"},
		{"resolved absolute", root + "/nested/b", "SELECT 2"},
		{"broken", "missing", ""},
		{"loop", "cycle", ""},
		{"directory", "nested", ""},
		{"file with slash", "a/", ""},
		{"file then parent", "a/../a", ""},
		{"outside", "../sql-other", ""},
		{"prefix sibling", root + "-other", ""},
		{"outside then back", "out", ""},
		{"absolute then escape", root + "/../sql/a", ""},
		{"escape before parent", "out/../a", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			name := tt.name + ".sql"
			link(t, "sql/"+name, tt.target)
			got, err := d.read(name)
			if tt.want == "" {
				if err == nil {
					t.Errorf("accepted link to %q", tt.target)
				}
				return
			}
			if err != nil || got.text != tt.want {
				t.Errorf("read = %q, %v, want %q", got.text, err, tt.want)
			}
		})
	}
}
