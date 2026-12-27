// Package cmdtest provides shared tests for the YAMA executables.
package cmdtest

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// CheckVersionCommand checks offline version output and normal startup failure.
func CheckVersionCommand(t *testing.T, program, secondaryFlag, configType string) {
	t.Helper()
	binary := filepath.Join(t.TempDir(), program+".exe")
	if output, err := exec.Command("go", "build", "-buildvcs=false", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", program, err, output)
	}
	run := func(t *testing.T, args ...string) (string, string, error) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "PATH=")
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		entries, readErr := os.ReadDir(cmd.Dir)
		if readErr != nil || len(entries) != 0 {
			t.Errorf("process working directory: entries=%v, err=%v", entries, readErr)
		}
		return stdout.String(), stderr.String(), err
	}
	version := func(t *testing.T) string {
		t.Helper()
		data, err := os.ReadFile("../../VERSION")
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(data))
	}

	t.Run("offline version", func(t *testing.T) {
		stdout, stderr, err := run(t, "--config", "missing.yaml", secondaryFlag, "missing-secondary.yaml", "--version")
		if err != nil || stderr != "" {
			t.Fatalf("--version: exit=%v, stdout=%q, stderr=%q", err, stdout, stderr)
		}
		want := fmt.Sprintf("%s %s (commit: unknown, api: v1)\n", program, version(t))
		if stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("startup identity on config error", func(t *testing.T) {
		stdout, stderr, err := run(t, "--config", "missing.yaml")
		exit, failed := err.(*exec.ExitError)
		wantStatus := 1
		if program == "yama" {
			wantStatus = 78
		}
		if !failed || exit.ExitCode() != wantStatus || stdout != "" {
			t.Fatalf("startup: exit=%v, stdout=%q, stderr=%q", err, stdout, stderr)
		}
		lines := strings.Split(strings.TrimSuffix(stderr, "\n"), "\n")
		if len(lines) != 1 || strings.Count(stderr, "event=startup_failed") != 1 ||
			!strings.Contains(stderr, "read "+configType+" config") || !strings.Contains(stderr, "missing.yaml") {
			t.Fatalf("want one structured missing config error with identity, got %q", stderr)
		}
		for _, field := range []string{"level=ERROR", "component=config", "program=" + program, "version=" + version(t), "commit=unknown", "dirty=false", "api=v1"} {
			if !strings.Contains(" "+lines[0]+" ", " "+field+" ") {
				t.Errorf("startup identity %q missing %q", lines[0], field)
			}
		}
	})
}
