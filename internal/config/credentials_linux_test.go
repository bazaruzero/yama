package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const importConfig = "postgres: {host: db, user: yama, password: sentinel}\n"

func TestPasswordImportExample(t *testing.T) {
	name, err := filepath.Abs("../../configs/config.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	template, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	input := strings.Replace(string(template), "postgres:", "postgres:\n  password: sentinel", 1)
	path := writeTemp(t, input)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatal(err)
	}
	imp, err := cfg.PreparePasswordImport()
	if err != nil {
		t.Fatal(err)
	}
	defer imp.Close()
	if err := imp.Commit(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(template) {
		t.Fatal("import changed more than the inserted line")
	}
	reload, err := LoadAgent(path)
	if err != nil || reload.Postgres.InlinePassword {
		t.Fatalf("failed to reload example after import: %v", err)
	}
}

func TestPasswordImportPreservesBlockBytes(t *testing.T) {
	const before = "# first\r\npostgres:\r\n    host: 'db'  # keep\r\n    user: yama\r\n\r\n    # above\r\n"
	for _, after := range []string{"", "\r\n\r\n    # below\r\n    database: \"app\"  \r\n", "\r\napi: { # keep endpoint\r\n  listen: ':4321'}\r\n"} {
		path := writeTemp(t, before+"    'password': \"sentinel: # , \\\"\" # also private"+after)
		cfg, err := LoadAgent(path)
		if err != nil {
			t.Fatal(err)
		}
		imp, err := cfg.PreparePasswordImport()
		if err != nil {
			t.Fatal(err)
		}
		defer imp.Close()
		if err := imp.Commit(); err != nil {
			t.Fatal(err)
		}
		checkPasswordFile(t, path, before+strings.TrimPrefix(after, "\r\n"))
	}
}

func TestPasswordImport(t *testing.T) {
	t.Setenv("PG_PASSWORD", "environment")
	for name, input := range map[string]string{
		"flow":                   "{postgres: {host: db, password: 'sentinel, #:', user: yama}} # keep",
		"flow with comment":      "postgres: {host: db, # keep\npassword: sentinel, user: yama}",
		"flow first":             "postgres: {# keep\npassword: sentinel, host: db, user: yama}",
		"flow opener":            "postgres: { # keep\nhost: db, user: yama, password: sentinel # also private\n}",
		"flow last":              "postgres: {host: db, user: yama, password: sentinel} # keep",
		"unrelated opener":       "postgres: {host: db, user: yama, password: sentinel}",
		"unusual breaks":         "postgres: { # keep\rhost: db, user: yama, password: sentinel}",
		"block":                  "postgres:\n  host: db\n  user: yama\n  # keep\n  password: |- # also private\n    sentinel\n    # also private\n  # below\n",
		"quoted multiline":       "postgres:\n  host: db\n  # keep\n  password: 'sentinel\n    # also private'\n  user: yama\n",
		"plain multiline":        "postgres:\n  host: db\n  password: sentinel\n    also private\n  # keep\n  user: yama\n",
		"alias outside password": "postgres: {host: &host db, user: yama, database: *host, password: sentinel} # keep",
	} {
		t.Run(name, func(t *testing.T) {
			input += "\n"
			if !strings.HasPrefix(input, "{") {
				input += "api: { # keep endpoint\n  listen: ':4321'} # endpoint\n"
			}
			path := writeTemp(t, input)
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			imp, err := cfg.PreparePasswordImport()
			if err != nil {
				t.Fatal(err)
			}
			defer imp.Close()
			if data, err := os.ReadFile(path); err != nil || string(data) != input {
				t.Fatal("preparation changed the original")
			}
			staged := stagedConfig(t, path)
			checkCleanConfig(t, staged)
			if err := imp.Commit(); err != nil {
				t.Fatal(err)
			}
			imp.Close()
			clean := checkCleanConfig(t, path)
			checkPasswordFile(t, path, clean)
			for _, comment := range []string{"# keep", "# below", "# endpoint", "# keep endpoint"} {
				if strings.Count(clean, comment) != strings.Count(input, comment) {
					t.Errorf("lost comment %q", comment)
				}
			}
			next, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			p := next.Postgres
			if p.InlinePassword || p.Password != "environment" || p.Host != "db" ||
				p.User != "yama" || p.Database != cfg.Postgres.Database || next.API != cfg.API {
				t.Fatal("unexpected settings after restart")
			}
		})
	}
}

func checkCleanConfig(t *testing.T, path string) string {
	t.Helper()
	if info, err := os.Lstat(path); err != nil || info.Mode() != 0600 {
		t.Fatal("expected private settings")
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "sentinel") || strings.Contains(string(data), "also private") ||
		strings.Contains(string(data), "password") || strings.Contains(string(data), ".pg.") || strings.Contains(string(data), "local") {
		t.Fatal("credential information left in settings")
	}
	return string(data)
}

func stagedConfig(t *testing.T, path string) string {
	t.Helper()
	dir := filepath.Dir(path)
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Fatal("expected one staged file")
	}
	for _, file := range files {
		if file.Name() != filepath.Base(path) {
			return filepath.Join(dir, file.Name())
		}
	}
	t.Fatal("no staged file")
	return ""
}

func TestPasswordImportAbort(t *testing.T) {
	for _, step := range []string{"close", "edit", "staged edit", "read only", "directory read only", "same content replacement"} {
		t.Run(step, func(t *testing.T) {
			path := writeTemp(t, importConfig)
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			imp, err := cfg.PreparePasswordImport()
			if err != nil {
				t.Fatal(err)
			}
			defer imp.Close()
			want := importConfig
			switch step {
			case "edit":
				want += "# new settings\n"
				err = os.WriteFile(path, []byte(want), 0600)
			case "staged edit":
				err = os.WriteFile(stagedConfig(t, path), []byte("changed"), 0600)
			case "read only":
				err = os.Chmod(path, 0400)
			case "directory read only":
				err = os.Chmod(filepath.Dir(path), 0500)
			case "same content replacement":
				err = os.Rename(writeTemp(t, want), path)
			}
			if err != nil {
				t.Fatal(err)
			}
			if step != "close" && imp.Commit() == nil {
				t.Error("published after a concurrent change")
			}
			if step == "directory read only" {
				if err := os.Chmod(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
			}
			imp.Close()
			checkPasswordFile(t, path, want)
		})
	}
}

func TestPasswordImportRefusesUnsafePath(t *testing.T) {
	for _, step := range []string{"read only", "untrusted file", "untrusted directory", "directory read only", "edit", "symlink", "hardlink", "linked directory"} {
		t.Run(step, func(t *testing.T) {
			path := writeTemp(t, importConfig)
			original := path
			other := filepath.Join(t.TempDir(), "link")
			dir := filepath.Dir(path)
			if step == "symlink" {
				if err := os.Symlink(path, other); err != nil {
					t.Fatal(err)
				}
				path = other
			}
			if step == "linked directory" {
				if err := os.Symlink(dir, other); err != nil {
					t.Fatal(err)
				}
				path = filepath.Join(other, "config.yaml")
			}
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			want := importConfig
			switch step {
			case "read only":
				err = os.Chmod(path, 0400)
			case "untrusted file":
				err = os.Chmod(path, 0620)
			case "untrusted directory":
				err = os.Chmod(dir, 0720)
			case "directory read only":
				err = os.Chmod(dir, 0500)
				defer os.Chmod(dir, 0700)
			case "edit":
				want += "# edit\n"
				err = os.WriteFile(path, []byte(want), 0600)
			case "hardlink":
				err = os.Link(path, other)
			}
			if err != nil {
				t.Fatal(err)
			}
			if imp, err := cfg.PreparePasswordImport(); err == nil {
				imp.Close()
				t.Error("prepared unsafe import")
			}
			checkPasswordFile(t, original, want)
		})
	}
}
