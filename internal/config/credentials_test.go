package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestPasswordInput(t *testing.T) {
	t.Setenv("PG_PASSWORD", " env ")
	for _, tc := range []struct {
		name, fields, want string
		inline             bool
	}{
		{"absent", "", " env ", false},
		{"empty password", "password: ''", " env ", false},
		{"inline", "password: ' '", " ", true},
		{"rotation", "password: ' new '", " new ", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := "postgres:\n  host: db\n  user: yama\n  " + tc.fields + "\n"
			path := writeTemp(t, input)
			if err := os.Chmod(path, 0400); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			p := cfg.Postgres
			if p.Password != tc.want || p.InlinePassword != tc.inline {
				t.Error("wrong PostgreSQL password selected")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != input {
				t.Error("parsing modified the input")
			}
		})
	}
}

func TestPasswordSourceIsUnknown(t *testing.T) {
	path := writeTemp(t, "postgres:\n  host: db\n  user: yama\n  password_source: local\n")
	if _, err := LoadAgent(path); err == nil || !strings.Contains(err.Error(), "password_source") ||
		!strings.Contains(err.Error(), strconv.Quote(path)) {
		t.Fatalf("expected an unknown field error, got %v", err)
	}
}

func TestPasswordAliasDiagnostics(t *testing.T) {
	for name, fields := range map[string]string{
		"session parameter":   "session_params: {&s sentinel: []}, password: *s",
		"unknown field":       "&s sentinel: true, password: *s",
		"invalid source":      "database: &s sentinel, password: *s, password_source: invalid",
		"tagged password key": "&s sentinel: true, !!binary cGFzc3dvcmQ=: *s",
		"merged":              "session_params: {&s sentinel: []}, <<: {password: *s}",
		"duplicate":           "&s sentinel: true, password: other, password: *s",
		"merge sequence":      "&s sentinel: true, <<: [{password: *s}]",
		"merge cycle":         "&s sentinel: true, <<: &m {<<: *m, password: *s}",
	} {
		t.Run(name, func(t *testing.T) {
			path := writeTemp(t, "postgres: {host: db, user: yama, "+fields+"}")
			_, err := LoadAgent(path)
			if err == nil || strings.Contains(err.Error(), "sentinel") {
				t.Fatal("expected a failure without disclosing an aliased password")
			}
			if !strings.Contains(err.Error(), "postgres.password") || !strings.Contains(err.Error(), strconv.Quote(path)) {
				t.Errorf("missing config path or password field: %v", err)
			}
		})
	}
}

func TestPasswordAliasLegacy(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("legacy inline passwords only outside Linux")
	}
	path := writeTemp(t, "postgres: {&s host: db, user: yama, password: *s}")
	cfg, err := LoadAgent(path)
	if err != nil || cfg.Postgres.Password != "host" || !cfg.Postgres.InlinePassword {
		t.Fatalf("legacy password alias rejected: %v", err)
	}
}

func TestPasswordAliasInSessionParams(t *testing.T) {
	const input = "postgres: {&s host: db, user: yama, session_params: {password: *s}}"
	cfg, err := LoadAgent(writeTemp(t, input))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.InlinePassword || len(cfg.Postgres.SessionParams) != 1 ||
		cfg.Postgres.SessionParams[0] != (SessionParam{Name: "password", Value: "host"}) {
		t.Fatal("session parameter interpreted as a credential")
	}
	_, err = LoadAgent(writeTemp(t, input+"\ncollector: {interval: []}"))
	if err == nil || !strings.Contains(err.Error(), "interval") {
		t.Fatalf("missing unrelated field diagnostic: %v", err)
	}
}

func TestPasswordImportUnsafeYAML(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("automatic import is Linux-only")
	}
	for name, input := range map[string]string{
		"alias":           "postgres: {host: &db sentinel, user: yama, password: *db}",
		"shared path":     "postgres: {host: db, user: yama, password: &secret " + strings.Repeat("sentinel", 40) + "}\nstorage: {data_dir: *secret}",
		"shared":          "postgres: {host: db, user: yama, password: &secret sentinel}\nagent: {name: *secret}",
		"merge":           "postgres: {host: db, user: yama, <<: {password: sentinel}}",
		"hidden password": "postgres: {host: db, user: yama, password: secret, <<: {password: sentinel}}",
		"extra document":  "postgres: {host: db, user: yama, password: sentinel}\n---\napi: {listen: ':1234'}",
	} {
		t.Run(name, func(t *testing.T) {
			path := writeTemp(t, input)
			if _, err := LoadAgent(path); err == nil || strings.Contains(err.Error(), "sentinel") {
				t.Errorf("wanted safe error before startup, got %v", err)
			}
			checkPasswordFile(t, path, input)
		})
	}
}

func checkPasswordFile(t *testing.T, path, want string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatal("settings changed unexpectedly")
	}
	if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 1 {
		t.Fatal("unexpected file left behind")
	}
}
