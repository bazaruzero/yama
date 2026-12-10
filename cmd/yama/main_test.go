package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRunRejectsMissingSQLFileBeforeStorage(t *testing.T) {
	metricsPath, sqlPath := prepareSQLFileRun(t, "missing.sql")

	err := run()
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("want missing SQL file error before Badger or PostgreSQL, got %v", err)
	}
	for _, part := range []string{strconv.Quote(metricsPath), "required", "query.file", strconv.Quote(sqlPath)} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("startup error %q does not contain %q", err, part)
		}
	}
}

func TestRunSQLFileDebugLogging(t *testing.T) {
	for _, tt := range []struct {
		name  string
		level string
	}{
		{name: "default"},
		{name: "debug", level: "debug"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, sqlPath := prepareSQLFileRun(t, "sample.sql")
			const query = "SELECT 1 AS private_query_marker\n"
			if err := os.WriteFile(sqlPath, []byte(query), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("YAMA_LOG_LEVEL", tt.level)

			var logs bytes.Buffer
			oldWriter := log.Writer()
			log.SetOutput(&logs)
			oldLevel := slog.SetLogLoggerLevel(slog.LevelInfo)
			t.Cleanup(func() {
				slog.SetLogLoggerLevel(oldLevel)
				log.SetOutput(oldWriter)
			})

			if err := run(); err == nil || !strings.Contains(err.Error(), "open storage") {
				t.Fatalf("want isolated storage error after loading SQL file, got %v", err)
			}
			got := logs.String()
			if !strings.Contains(got, "INFO") || !strings.Contains(got, "files=1 metrics=1") {
				t.Errorf("missing SQL file summary in %q", got)
			}
			if strings.Contains(got, "private_query_marker") {
				t.Errorf("SQL payload appeared in logs: %q", got)
			}
			var debugEntries []string
			for _, line := range strings.Split(got, "\n") {
				if strings.Contains(line, "DEBUG") {
					debugEntries = append(debugEntries, line)
				}
			}
			wantDebug := tt.level == "debug"
			if wantDebug {
				if len(debugEntries) != 1 {
					t.Fatalf("want one DEBUG record with YAMA_LOG_LEVEL=debug, got %q", got)
				}
				for _, field := range []string{"metric=required", "file=sample.sql", "size_bytes=" + strconv.Itoa(len(query))} {
					if !strings.Contains(debugEntries[0], field) {
						t.Errorf("DEBUG entry %q missing %q", debugEntries[0], field)
					}
				}
			} else if len(debugEntries) != 0 {
				t.Errorf("default startup emitted DEBUG records: %q", debugEntries)
			}

			slog.Debug("probe after startup returned")
			if strings.Contains(logs.String(), "probe after startup returned") {
				t.Error("run left the default log level at DEBUG")
			}
		})
	}
}

func prepareSQLFileRun(t *testing.T, filename string) (metricsPath, sqlPath string) {
	t.Helper()
	dir := t.TempDir()
	agentPath := filepath.Join(dir, "config.yaml")
	metricsPath = filepath.Join(dir, "metrics.yaml")
	sqlPath = filepath.Join(dir, filename)
	storagePath := filepath.Join(dir, "storage")
	// A real Badger open would fail on this regular file before it could reach PostgreSQL.
	for path, data := range map[string]string{
		storagePath: "block storage initialization",
		agentPath: fmt.Sprintf("postgres:\n  host: localhost\n  user: yama\n"+
			"storage:\n  data_dir: %q\nsql_dir: %q\n", storagePath, dir),
		metricsPath: fmt.Sprintf("metrics:\n  - name: required\n    type: gauge\n    query: {file: %s}\n", filename),
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}

	oldArgs, oldFlags := os.Args, flag.CommandLine
	t.Cleanup(func() {
		os.Args, flag.CommandLine = oldArgs, oldFlags
	})
	os.Args = []string{"yama", "--config", agentPath, "--metrics", metricsPath}
	flag.CommandLine = flag.NewFlagSet("yama", flag.ContinueOnError)
	return metricsPath, sqlPath
}
