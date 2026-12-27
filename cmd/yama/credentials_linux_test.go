package main

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	credentialKey  = "data/yama-monitor/.pg.k"
	credentialData = "data/yama-monitor/.pg.e"
)

func credentialSettings(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func runCredential(t *testing.T, peer *servicePeer, status int, logins int32) string {
	t.Helper()
	before := peer.logins.Load()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var buf bytes.Buffer
	got := runAgent(ctx, &buf)
	log := buf.String()
	if strings.Contains(log, "secret") || strings.Contains(log, "host=") || strings.Contains(log, "SELECT") {
		t.Fatal("credential, DSN, SQL or server details leaked")
	}
	if n := peer.logins.Load() - before; got != status || n != logins {
		t.Fatalf("status=%d logins=%d, want %d and %d: %s", got, n, status, logins, log)
	}
	return log
}

func TestCredentialDiagnostics(t *testing.T) {
	for _, level := range []string{"error", "info", "debug"} {
		for _, format := range []string{"text", "json"} {
			t.Run(level+"/"+format, func(t *testing.T) {
				peer := servicePeer{login: func(int) string { return "28P01" }}
				peer.configure(t, level, format, "5ms", "1h")
				t.Setenv("PG_PASSWORD", "secret_environment")
				field := logField(format)
				imported := field("event", "credential_imported")
				failed := field("event", "startup_failed")
				wantClean := strings.Replace(credentialSettings(t), "  password: secret_password\n", "", 1)
				first := runCredential(t, &peer, 77, 1)
				want := 1
				if level == "error" {
					want = 0
				}
				if strings.Count(first, imported) != want || strings.Count(first, failed) != 1 ||
					!strings.Contains(first, field("sqlstate", "28P01")) {
					t.Fatalf("unexpected import or login failure: %s", first)
				}
				for line := range strings.SplitSeq(first, "\n") {
					if strings.Contains(line, imported) && (!strings.Contains(line, field("level", "INFO")) ||
						!strings.Contains(line, field("component", "config"))) {
						t.Errorf("unexpected import fields: %s", line)
					}
				}
				clean := credentialSettings(t)
				if clean != wantClean {
					t.Fatal("rejected login did not leave only the unrelated settings")
				}
				restart := runCredential(t, &peer, 77, 1)
				if strings.Contains(restart, imported) || credentialSettings(t) != clean {
					t.Fatal("restart repeated the import")
				}
				writeFile(t, credentialData, "secret_corruption")
				bad := runCredential(t, &peer, 78, 0)
				if strings.Count(bad, failed) != 1 || strings.Count(bad, field("level", "ERROR")) != 1 ||
					strings.Contains(bad, imported) || strings.Contains(bad, field("event", "storage_opened")) {
					t.Fatalf("unexpected failure count or startup progress: %s", bad)
				}
				for line := range strings.SplitSeq(bad, "\n") {
					if strings.Contains(line, failed) {
						for _, want := range []string{field("component", "config"), field("config_file", "config.yaml"),
							field("field", "postgres.password"), "cause", "damaged"} {
							if !strings.Contains(line, want) {
								t.Errorf("missing %q in %s", want, line)
							}
						}
					}
				}
			})
		}
	}
}

func TestCredentialInvalidConnectionSettings(t *testing.T) {
	for _, stage := range []string{"initial", "rotation"} {
		t.Run(stage, func(t *testing.T) {
			peer := servicePeer{login: func(int) string { return "28P01" }}
			peer.configure(t, "info", "text", "5ms", "1h")
			before := make(map[string][]byte)
			paths := []string{credentialKey, credentialData}
			if stage == "rotation" {
				runCredential(t, &peer, 77, 1)
				for _, path := range paths {
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					before[path] = data
				}
			}
			input := credentialSettings(t)
			if stage == "rotation" {
				input = strings.Replace(input, "postgres:", "postgres:\n  password: secret_rotated", 1)
			}
			input = strings.Replace(input, "sslmode: disable", "sslmode: invalid_secret", 1)
			writeFile(t, "config.yaml", input)
			log := runCredential(t, &peer, 78, 0)
			if strings.Contains(log, "credential_imported") || strings.Count(log, "event=startup_failed") != 1 ||
				!strings.Contains(log, "invalid PostgreSQL connection settings") {
				t.Errorf("unexpected diagnostics: %s", log)
			}
			if credentialSettings(t) != input {
				t.Error("invalid connection settings triggered a config rewrite")
			}
			for _, path := range paths {
				data, err := os.ReadFile(path)
				if stage == "initial" {
					if !os.IsNotExist(err) {
						t.Errorf("unexpected credential state at %s: %v", path, err)
					}
				} else if err != nil || !bytes.Equal(data, before[path]) {
					t.Errorf("invalid connection settings changed %s", path)
				}
			}
		})
	}
}

func TestCredentialLifecycle(t *testing.T) {
	replies := make(chan string, 8)
	peer := servicePeer{
		password: func(value string) { replies <- value },
		login: func(n int) string {
			if n == 1 {
				data, err := os.ReadFile("config.yaml")
				if err != nil || bytes.Contains(data, []byte("password")) {
					t.Error("first login preceded removal of the password")
				}
			}
			if n == 1 || n == 3 {
				return "57P03" // force a replacement pool on both import and restart
			}
			return "28P01"
		},
	}
	peer.configure(t, "info", "text", "5ms", "1h")
	t.Setenv("PG_PASSWORD", "secret_environment")
	t.Setenv("PGPASSWORD", "secret_driver")
	check := func(want string, attempts int32) {
		t.Helper()
		runCredential(t, &peer, 77, attempts)
		for range attempts {
			select {
			case got := <-replies:
				if got != want {
					t.Fatal("wrong credential sent at login")
				}
			default:
				t.Fatal("missing password response")
			}
		}
	}
	check("secret_password", 2)
	clean := credentialSettings(t)
	writeFile(t, "config.yaml", strings.Replace(clean, "postgres:", "postgres:\n  database: other", 1))
	check("secret_password", 2)
	writeFile(t, "config.yaml", strings.Replace(clean, "secret_role", "new_role", 1))
	runCredential(t, &peer, 78, 0)
	writeFile(t, "config.yaml", strings.Replace(clean, "postgres:", "postgres:\n  password: secret_rotated", 1))
	check("secret_rotated", 1)
	if credentialSettings(t) != clean {
		t.Fatal("rotation changed unrelated settings")
	}
	writeFile(t, "config.yaml", strings.Replace(clean, "postgres:", "postgres:\n  password: ''", 1))
	check("secret_rotated", 1)
	if err := os.Remove(credentialKey); err != nil {
		t.Fatal(err)
	}
	runCredential(t, &peer, 78, 0)
	writeFile(t, "config.yaml", clean)
	if err := os.Remove(credentialData); err != nil {
		t.Fatal(err)
	}
	check("secret_environment", 1)
	t.Setenv("PG_PASSWORD", "")
	check("secret_driver", 1)
	t.Setenv("PGPASSWORD", "")
	t.Setenv("PGPASSFILE", "missing-passfile")
	check("", 1)
	if err := os.WriteFile(credentialData+".tmp", []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	runCredential(t, &peer, 78, 0)
}

func TestCredentialReadOnlyAndLegacy(t *testing.T) {
	replies := make(chan string, 2)
	peer := servicePeer{login: func(int) string { return "28P01" }, password: func(value string) { replies <- value }}
	peer.configure(t, "info", "text", "5ms", "1h")
	t.Setenv("PG_PASSWORD", "secret_environment")
	legacy := strings.Replace(credentialSettings(t), "password: secret_password", "password: ''", 1)
	writeFile(t, "config.yaml", legacy)
	runCredential(t, &peer, 77, 1)
	if len(replies) != 1 || <-replies != "secret_environment" || credentialSettings(t) != legacy {
		t.Fatal("environment credential ignored or settings changed")
	}
	inline := strings.Replace(legacy, "password: ''", "password: secret_private", 1)
	writeFile(t, "config.yaml", inline)
	if err := os.Chmod("config.yaml", 0400); err != nil {
		t.Fatal(err)
	}
	log := runCredential(t, &peer, 78, 0)
	if credentialSettings(t) != inline || !strings.Contains(log, "field=postgres.password ") || strings.Contains(log, "credential_imported") {
		t.Fatal("read-only settings were replaced or failure was not reported")
	}
	for _, path := range []string{credentialKey, credentialData} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected credential state at %s: %v", path, err)
		}
	}
}
