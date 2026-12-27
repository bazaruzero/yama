package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/source"
)

func TestOSDuringLoginRetry(t *testing.T) {
	peer := servicePeer{login: func(int) string { return "57P03" }}
	peer.configure(t, "info", "text", "1s", "1h")
	cfg, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, "config.yaml", string(cfg)+`self_monitoring: {enabled: false}
os_metrics: {memory: true, interval: 1s}
`)
	ctx, stop := context.WithTimeout(t.Context(), 6*time.Second)
	address := make(chan string, 1)
	sink := &eventSink{trigger: "listening"}
	sink.onEvent = func() {
		_, addr, _ := strings.Cut(sink.String(), "address=")
		address <- strings.TrimSpace(addr)
	}
	done := make(chan int, 1)
	go func() { done <- runAgent(ctx, sink) }()
	defer func() {
		stop()
		if status := <-done; status != 0 || peer.queries.Load() != 0 || strings.Contains(sink.String(), "storage_close_failed") {
			t.Errorf("shutdown status %d, SQL queries %d", status, peer.queries.Load())
		}
	}()
	var base string
	select {
	case addr := <-address:
		base = "http://" + addr + "/api/v1/"
	case status := <-done:
		done <- status
		t.Fatalf("early exit %d", status)
	case <-ctx.Done():
		t.Fatal("no listener")
	}
	client := http.Client{Timeout: time.Second}
	for ctx.Err() == nil {
		r, err := client.Get(base + "source")
		if err != nil {
			t.Fatal(err)
		}
		var desc source.Descriptor
		err = json.NewDecoder(r.Body).Decode(&desc)
		r.Body.Close()
		state := r.Header.Get("Yama-OS-Metrics")
		if err != nil || r.Header.Get("Yama-Self-Monitoring") != "disabled" {
			t.Fatalf("discovery %v %v", r.Header, err)
		}
		if runtime.GOOS != "linux" {
			if state != "unsupported" {
				t.Errorf("state %q", state)
			}
			return
		}
		if state == "unavailable" {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		host := r.Header.Get("Yama-OS-Host-ID")
		if state != "enabled" || !source.ValidID(host) {
			t.Fatalf("missing OS capability %q", state)
		}
		r, err = client.Get(base + "os/history?series=memory.total&from=2020-01-01T00:00:00Z&to=2090-01-01T00:00:00Z&source=" + desc.ID + "&host_id=" + host)
		if err != nil {
			t.Fatal(err)
		}
		var samples []osmetrics.Sample
		err = json.NewDecoder(r.Body).Decode(&samples)
		r.Body.Close()
		if err != nil || r.StatusCode != 200 {
			t.Fatalf("OS read %d %v", r.StatusCode, err)
		}
		if len(samples) >= 2 && samples[1].Values["memory.total"] > 0 && peer.logins.Load() >= 2 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("no OS progress alongside repeated login attempts")
}

func runAgent(ctx context.Context, stderr io.Writer) int {
	return run(ctx, "config.yaml", "metrics.yaml", stderr)
}

func agentLog() string {
	return "yama-test-agent-" + time.Now().UTC().Format(time.DateOnly) + "-1.log"
}

func TestRunUsesGeneratedLogName(t *testing.T) {
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("YAMA_LOG_LEVEL", "error")
	for _, tc := range []struct{ name, config, file, instance string }{
		{"default", "postgres: {host: localhost, user: test}\nlog: {output: file, dir: logs}", "yama-" + host + "-5432-%s-1.log", host + ":5432"},
		{"custom", testAgent + "log: {output: file, dir: logs, file_mask: '{date}_{agent.name}_{seq}.txt'}", "%s_test-agent_1.txt", "test-agent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFile(t, "config.yaml", tc.config)
			writeFile(t, "metrics.yaml", testMetrics)
			var stderr bytes.Buffer
			if status := runAgent(t.Context(), &stderr); status != 78 || stderr.Len() != 0 {
				t.Fatalf("status=%d stderr=%s", status, &stderr)
			}
			file := fmt.Sprintf(tc.file, time.Now().UTC().Format(time.DateOnly))
			data, err := os.ReadFile(filepath.Join("logs", file))
			if err != nil || !bytes.Contains(data, []byte("instance="+tc.instance)) || !bytes.Contains(data, []byte("event=startup_failed")) {
				t.Fatalf("missing startup failure in %q: %s %v", file, data, err)
			}
		})
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

const testAgent = "agent: {name: test-agent}\npostgres: {host: /nonexistent-test-socket, user: secret, password: secret}\nsql_dir: .\n"
const testMetrics = `metrics:
  - name: required
    type: gauge
    query: {file: sample.sql}
  - name: inline
    type: gauge
    query: |
      SELECT
        inline_literal
  - name: hidden
    type: gauge
    enabled: false
    query: SELECT secret
`

func TestRunProtectsStorageBeforeFileLogging(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "config.yaml", testAgent+"log: {output: file, dir: logs}\n")
	const metrics = "data/yama-test-agent/metrics.yaml"
	if err := os.MkdirAll(filepath.Dir(metrics), 0700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, metrics, testMetrics)
	var stderr bytes.Buffer
	if status := run(t.Context(), "config.yaml", metrics, &stderr); status != 78 || !strings.Contains(stderr.String(), "storage.data_dir") || !strings.Contains(stderr.String(), metrics) || strings.Contains(stderr.String(), "secret") {
		t.Fatalf("status=%d stderr=%s", status, &stderr)
	}
	if _, err := os.Stat("logs"); !os.IsNotExist(err) {
		t.Fatalf("log directory created: %v", err)
	}
}

func TestRunRequiresSQLDirectoryBeforeFileLogging(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "error")
	for _, scenario := range []string{"missing", "regular file"} {
		t.Run(scenario, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if scenario == "regular file" {
				writeFile(t, "queries", "secret")
			}
			cfg := strings.Replace(testAgent, "sql_dir: .", "sql_dir: queries", 1)
			writeFile(t, "config.yaml", cfg+"log: {output: file, dir: queries, format: json}\n")
			writeFile(t, "metrics.yaml", "metrics: [{name: sample, type: gauge, query: SELECT 1}]\n")
			var stderr bytes.Buffer
			if status := runAgent(t.Context(), &stderr); status != 78 {
				t.Fatalf("status=%d", status)
			}
			if _, err := os.Stat("queries"); scenario == "missing" && !os.IsNotExist(err) {
				t.Errorf("SQL directory created: %v", err)
			}
			if _, err := os.Stat("data"); !os.IsNotExist(err) {
				t.Errorf("storage opened: %v", err)
			}
			var rec map[string]any
			if err := json.Unmarshal(stderr.Bytes(), &rec); err != nil || rec["event"] != "startup_failed" ||
				rec["component"] != "config" || rec["instance"] != "test-agent" || rec["level"] != "ERROR" ||
				rec["program"] != "yama" || rec["api"] != "v1" || rec["config_file"] != "config.yaml" ||
				rec["sql_dir"] != "queries" || rec["cause"] == nil || strings.Contains(stderr.String(), "secret") {
				t.Errorf("invalid startup diagnostic: %v %s", err, &stderr)
			}
		})
	}
}

func TestRunProtectsConfigInputs(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "debug")
	for _, tc := range []struct{ path, output string }{
		{"config.yaml", "file"},
		{"./metrics.yaml", "both"},
		{"symlink", "both"},
		{"hardlink", "file, rotation: {enabled: false}"},
		{"new/../config.yaml", "both"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			t.Chdir(t.TempDir())
			dir := "."
			configPath, metricsPath := "config.yaml", "metrics.yaml"
			switch tc.path {
			case "config.yaml":
				configPath = agentLog()
			case "./metrics.yaml":
				metricsPath = "./" + agentLog()
			case "new/../config.yaml":
				configPath, dir = agentLog(), "new/.."
			}
			cfg := testAgent + "log: {output: " + tc.output + ", dir: " + dir + "}\n"
			writeFile(t, configPath, cfg)
			writeFile(t, metricsPath, testMetrics)
			switch tc.path {
			case "symlink":
				if err := os.Symlink(configPath, agentLog()); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			case "hardlink":
				if err := os.Link(metricsPath, agentLog()); err != nil {
					t.Fatal(err)
				}
			}
			var stderr bytes.Buffer
			if status := run(t.Context(), configPath, metricsPath, &stderr); status != 1 {
				t.Fatalf("status=%d", status)
			}
			for input, want := range map[string]string{configPath: cfg, metricsPath: testMetrics} {
				if got, err := os.ReadFile(input); err != nil || string(got) != want {
					t.Errorf("input %s changed: %v", input, err)
				}
			}
			if _, err := os.Stat("data"); !os.IsNotExist(err) {
				t.Errorf("storage opened: %v", err)
			}
			got := stderr.String()
			if strings.Count(got, "\n") != 1 || !strings.Contains(got, "level=ERROR") ||
				!strings.Contains(got, "event=logging_failed") || !strings.Contains(got, "log.dir") ||
				!strings.Contains(got, "program=yama") || !strings.Contains(got, "instance=test-agent") || strings.Contains(got, "secret") {
				t.Errorf("unexpected diagnostic: %s", got)
			}
		})
	}
}

// Fail storage opening after configuration and logging have succeeded.
func blockStorageOpen(t *testing.T) {
	t.Helper()
	dir := filepath.Join("data", "yama-test-agent")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "secret"), "foreign file")
}

func TestRunProtectsSQLInputs(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "debug")
	const sql = "SELECT secret"
	for _, kind := range []string{"missing", "missing different case", "existing", "hardlink", "log symlink", "query symlink", "dangling query symlink"} {
		t.Run(kind, func(t *testing.T) {
			t.Chdir(t.TempDir())
			blockStorageOpen(t)
			query, log := "sample.sql", strings.TrimSuffix(agentLog(), ".log")+".sql"
			if kind == "missing" || kind == "existing" {
				query = log
			} else if kind == "missing different case" {
				query = strings.Replace(log, "yama-", "YAMA-", 1)
			}
			writeFile(t, "metrics.yaml", strings.Replace(testMetrics, "sample.sql", query, 1))
			switch kind {
			case "query symlink", "dangling query symlink":
				if kind == "query symlink" {
					writeFile(t, log, sql)
				}
				if err := os.Symlink(log, query); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			case "existing", "hardlink", "log symlink":
				writeFile(t, query, sql)
				if kind == "hardlink" {
					if err := os.Link(query, log); err != nil {
						t.Fatal(err)
					}
				} else if kind == "log symlink" {
					if err := os.Symlink(query, log); err != nil {
						t.Skipf("symlinks unavailable: %v", err)
					}
				}
			}
			writeFile(t, "config.yaml", testAgent+"log: {output: file, format: json, dir: ., file_mask: 'yama-{agent.name}-{date}-{seq}.sql'}\n")
			var stderr bytes.Buffer
			if status := runAgent(t.Context(), &stderr); status != 1 {
				t.Fatalf("status=%d", status)
			}
			if kind == "missing" || kind == "missing different case" || kind == "dangling query symlink" {
				if _, err := os.Lstat(log); !os.IsNotExist(err) {
					t.Errorf("created missing SQL input: %v", err)
				}
			} else if got, err := os.ReadFile(query); err != nil || string(got) != sql {
				t.Errorf("changed SQL input: %v", err)
			}
			if _, err := os.Stat(".yama-test-agent.yama-start"); !os.IsNotExist(err) {
				t.Errorf("created marker: %v", err)
			}
			var rec map[string]any
			if err := json.Unmarshal(stderr.Bytes(), &rec); err != nil || rec["event"] != "logging_failed" ||
				rec["level"] != "ERROR" || rec["component"] != "logger" || rec["program"] != "yama" ||
				!strings.Contains(stderr.String(), "log.dir") || !strings.Contains(stderr.String(), query) || strings.Contains(stderr.String(), "secret") {
				t.Errorf("unexpected diagnostic: %v %s", err, &stderr)
			}
		})
	}
}

func TestVersionVariantLogConflict(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "config.yaml", testAgent+"log: {output: file, dir: future.sql/logs}\n")
	writeFile(t, "metrics.yaml", "metrics: [{name: job, type: gauge, pg_version: [{max: 16, query: simple}, {min: 17, query: {file: future.sql}}]}]")
	var stderr bytes.Buffer
	if status := runAgent(t.Context(), &stderr); status != 1 || !strings.Contains(stderr.String(), "event=logging_failed") {
		t.Errorf("status=%d stderr=%s", status, &stderr)
	}
	if _, err := os.Lstat("future.sql"); !os.IsNotExist(err) {
		t.Errorf("created missing query path: %v", err)
	}
}

func TestRunDoesNotCreateMissingSQLAsDirectory(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	for _, dir := range []string{"sample.sql", "sample.sql/logs", "subdir/sample.sql/logs", "missing/query.sql/logs", "link/../sample.sql/logs", "missing/../queries/sample.sql/logs"} {
		t.Run(dir, func(t *testing.T) {
			t.Chdir(t.TempDir())
			cfg := testAgent
			query := "sample.sql"
			switch dir {
			case "missing/../queries/sample.sql/logs":
				cfg = strings.Replace(cfg, "sql_dir: .", "sql_dir: queries", 1)
				query = "queries/sample.sql"
				if err := os.Mkdir("queries", 0700); err != nil {
					t.Fatal(err)
				}
			case "missing/query.sql/logs":
				query = "missing/query.sql"
				if err := os.Symlink("alias/query.sql", "sample.sql"); err != nil {
					t.Skip(err)
				}
				if err := os.Symlink("missing", "alias"); err != nil {
					t.Skip(err)
				}
			case "subdir/sample.sql/logs":
				query = "subdir/sample.sql"
				if err := os.Symlink(query, "sample.sql"); err != nil {
					t.Skip(err)
				}
			case "link/../sample.sql/logs":
				if runtime.GOOS == "windows" {
					t.Skip("requires Unix resolution of symlink/..")
				}
				cfg = strings.Replace(cfg, "sql_dir: .", "sql_dir: subdir", 1)
				query = "subdir/sample.sql"
				if err := os.MkdirAll("subdir/deeper", 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("subdir/deeper", "link"); err != nil {
					t.Skip(err)
				}
			}
			writeFile(t, "metrics.yaml", testMetrics)
			writeFile(t, "config.yaml", cfg+"log: {output: file, dir: "+dir+"}\n")
			var stderr bytes.Buffer
			if status := runAgent(t.Context(), &stderr); status != 1 || !strings.Contains(stderr.String(), "event=logging_failed") {
				t.Errorf("status=%d stderr=%s", status, &stderr)
			}
			if _, err := os.Lstat(query); !os.IsNotExist(err) {
				t.Errorf("created missing query path: %v", err)
			}
		})
	}
}

func TestRunInvalidMetricsBeforeFileLogging(t *testing.T) {
	const duplicate = testMetrics + "  - {name: inline, type: gauge, query: SELECT secret}\n"
	const malformed = testMetrics + "  - {name: broken, query: [secret\n"
	const query = "SELECT secret"
	for _, tc := range []struct{ name, metrics, output, format, level, cause string }{
		{"existing", duplicate, "file", "json", "debug", "duplicate"},
		{"missing", duplicate, "both", "text", "info", "duplicate"},
		{"hardlink", duplicate, "both", "json", "error", "duplicate"},
		{"syntax", malformed, "file", "text", "debug", "invalid YAML"},
		{"unreadable", "", "file", "json", "info", "read metrics config"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("YAMA_LOG_LEVEL", tc.level)
			path := strings.TrimSuffix(agentLog(), ".log") + ".sql"
			if tc.name == "hardlink" {
				path = "sample.sql"
			}
			if tc.metrics != "" {
				writeFile(t, "metrics.yaml", strings.Replace(tc.metrics, "sample.sql", path, 1))
			}
			if tc.name != "missing" {
				writeFile(t, path, query)
			}
			if tc.name == "hardlink" {
				if err := os.Link(path, strings.TrimSuffix(agentLog(), ".log")+".sql"); err != nil {
					t.Fatal(err)
				}
			}
			writeFile(t, "config.yaml", testAgent+"log: {output: "+tc.output+", format: "+tc.format+", dir: ., file_mask: 'yama-{agent.name}-{date}-{seq}.sql'}\n")
			var stderr bytes.Buffer
			if status := runAgent(t.Context(), &stderr); status != 78 {
				t.Fatalf("status=%d", status)
			}
			for _, p := range []string{".yama-test-agent.yama-lock", ".yama-test-agent.yama-start", "data"} {
				if _, err := os.Stat(p); !os.IsNotExist(err) {
					t.Errorf("unexpected %s: %v", p, err)
				}
			}
			got, err := os.ReadFile(path)
			if tc.name == "missing" {
				if !os.IsNotExist(err) {
					t.Errorf("created missing query: %v", err)
				}
			} else if err != nil || string(got) != query {
				t.Errorf("changed query: %v", err)
			}
			line := stderr.String()
			if strings.Count(line, "\n") != 1 || strings.Contains(line, "secret") || !strings.Contains(line, "metrics.yaml") || !strings.Contains(line, tc.cause) {
				t.Fatalf("expected one safe metrics error: %s", line)
			}
			var rec map[string]any
			if tc.format == "json" {
				if err := json.Unmarshal(stderr.Bytes(), &rec); err != nil {
					t.Fatal(err)
				}
			}
			for key, value := range map[string]string{"event": "startup_failed", "level": "ERROR", "component": "config", "instance": "test-agent", "program": "yama", "api": "v1"} {
				if tc.format == "json" && rec[key] != value || tc.format == "text" && !strings.Contains(line, key+"="+value) {
					t.Errorf("missing %s=%s in %s", key, value, line)
				}
			}
		})
	}
}

func TestRunInvalidMetricsWithoutSQLDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("YAMA_LOG_LEVEL", "error")
	cfg := strings.TrimSuffix(testAgent, "sql_dir: .\n")
	writeFile(t, "config.yaml", cfg+"log: {output: file, dir: .}\n")
	writeFile(t, "metrics.yaml", "metrics: [\n")
	var stderr bytes.Buffer
	if status := runAgent(t.Context(), &stderr); status != 78 || stderr.Len() != 0 {
		t.Fatalf("status=%d stderr=%s", status, &stderr)
	}
	if data, err := os.ReadFile(agentLog()); err != nil || !bytes.Contains(data, []byte("event=startup_failed")) || !bytes.Contains(data, []byte("metrics.yaml")) {
		t.Fatalf("missing metrics diagnostic: %v %s", err, data)
	}
}

func TestRunBusyLog(t *testing.T) {
	for _, tc := range []struct{ output, format, level string }{
		{"file", "text", "error"},
		{"both", "json", "debug"},
		{"both", "text", "info"},
	} {
		t.Run(tc.level, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("YAMA_LOG_LEVEL", tc.level)
			writeFile(t, "config.yaml", testAgent+"log: {output: "+tc.output+", format: "+tc.format+", dir: .}\n")
			writeFile(t, "metrics.yaml", testMetrics)
			writeFile(t, "sample.sql", "SELECT secret")
			writeFile(t, agentLog(), "existing\n")
			cfg, err := config.LoadAgent("config.yaml")
			if err != nil {
				t.Fatal(err)
			}
			cfg.Log.Rotation.Enabled = false
			owner, err := logging.OpenOutput(cfg.Log, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()

			var stderr bytes.Buffer
			if status := runAgent(t.Context(), &stderr); status != 1 {
				t.Fatalf("status=%d", status)
			}
			for _, path := range []string{"data", ".yama-test-agent.yama-start"} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("unexpected %s: %v", path, err)
				}
			}
			if data, err := os.ReadFile(agentLog()); err != nil || string(data) != "existing\n" {
				t.Errorf("shared log changed: %v", err)
			}
			got := stderr.String()
			if strings.Count(got, "\n") != 1 || strings.Contains(got, "secret") ||
				!strings.Contains(got, "busy") || !strings.Contains(got, "log.dir") || !strings.Contains(got, ".yama-test-agent.yama-lock") {
				t.Fatalf("expected one safe busy diagnostic: %s", got)
			}
			var rec map[string]any
			if tc.format == "json" {
				if err := json.Unmarshal(stderr.Bytes(), &rec); err != nil {
					t.Fatal(err)
				}
			}
			for k, v := range map[string]string{"event": "logging_failed", "component": "logger", "level": "ERROR", "instance": "test-agent", "program": "yama"} {
				if tc.format == "json" && rec[k] != v || tc.format == "text" && !strings.Contains(got, k+"="+v) {
					t.Errorf("missing %s=%s in %s", k, v, got)
				}
			}
		})
	}
}

func TestRunRejectsMissingSQLFileBeforeStorage(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("YAMA_LOG_LEVEL", "")
	writeFile(t, "config.yaml", testAgent+"log: {format: json, output: file, dir: ., level: error}\n")
	writeFile(t, "metrics.yaml", testMetrics)
	var stderr bytes.Buffer
	if status := runAgent(t.Context(), &stderr); status != 78 || stderr.Len() != 0 {
		t.Fatalf("status=%d stderr=%s", status, &stderr)
	}
	if _, err := os.Stat("data"); !os.IsNotExist(err) {
		t.Fatalf("storage opened: %v", err)
	}
	data, err := os.ReadFile(agentLog())
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatalf("want one error, got %s", data)
	}
	for k, v := range map[string]string{"level": "ERROR", "instance": "test-agent", "component": "config", "event": "startup_failed", "program": "yama", "api": "v1"} {
		if rec[k] != v {
			t.Errorf("expected %s=%s: %s", k, v, data)
		}
	}
	for _, part := range []string{"metrics.yaml", "required", "query.file", fmt.Sprintf("%q", filepath.Join(mustWD(t), "sample.sql"))} {
		if !strings.Contains(fmt.Sprint(rec["cause"]), part) {
			t.Errorf("missing %q in %s", part, data)
		}
	}
}

func mustWD(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return wd
}

func TestRunSQLLogging(t *testing.T) {
	for _, override := range []string{"", "debug", "error"} {
		t.Run("level_"+override, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("YAMA_LOG_LEVEL", override)
			writeFile(t, "config.yaml", testAgent+"log: {include_sql: true, format: json, output: both, dir: .}\n")
			writeFile(t, "metrics.yaml", testMetrics)
			writeFile(t, "sample.sql", "SELECT secret")
			blockStorageOpen(t)
			var stderr bytes.Buffer
			if status := runAgent(t.Context(), &stderr); status != 1 {
				t.Fatalf("status=%d", status)
			}
			file, err := os.ReadFile(agentLog())
			if err != nil || !bytes.Equal(file, stderr.Bytes()) || strings.Contains(stderr.String(), "secret") {
				t.Fatalf("both output: %v %s", err, &stderr)
			}
			events := map[string]int{}
			for _, line := range bytes.Split(bytes.TrimSpace(file), []byte("\n")) {
				var r map[string]any
				if err := json.Unmarshal(line, &r); err != nil || r["instance"] != "test-agent" || r["component"] == nil {
					t.Fatalf("invalid record: %s", line)
				}
				event := r["event"].(string)
				events[event]++
				switch event {
				case "sql_files_loaded":
					if r["files"] != float64(1) || r["metrics"] != float64(1) {
						t.Errorf("summary %s", line)
					}
				case "sql_file_loaded":
					if r["file"] != "sample.sql" || r["metric"] != "required" || r["size_bytes"] != float64(13) {
						t.Errorf("reference %s", line)
					}
				case "inline_sql":
					if r["metric"] != "inline" || r["sql"] != "SELECT\n  inline_literal\n" {
						t.Errorf("inline %s", line)
					}
				case "config_loaded":
					if r["metrics_enabled"] != float64(2) || r["metrics_disabled"] != float64(1) {
						t.Errorf("config %s", line)
					}
				case "startup_failed":
					dir, err := filepath.Abs(filepath.Join("data", "yama-test-agent"))
					if err != nil || r["program"] != "yama" || r["component"] != "storage" || r["data_dir"] != dir || r["cause"] != "cannot open storage" {
						t.Errorf("error %s", line)
					}
				}
			}
			if events["startup_failed"] != 1 || (override == "error" && len(events) != 1) {
				t.Errorf("errors: %s", file)
			}
			for _, name := range []string{"startup", "config_loaded", "sql_files_loaded"} {
				if (events[name] == 1) != (override != "error") {
					t.Errorf("unexpected %s: %s", name, file)
				}
			}
			for _, name := range []string{"sql_file_loaded", "inline_sql"} {
				if (events[name] == 1) != (override == "debug") {
					t.Errorf("unexpected %s: %s", name, file)
				}
			}
		})
	}
}

func TestStartupFailures(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	for _, tc := range []struct {
		cfg, field string
		status     int
	}{
		{"postgres:\n  port: secret\n", "port", 78},
		{"postgres: {host: localhost, user: secret, connect_timeout: 0}\n", "postgres.connect_timeout", 78},
		{testAgent + "log: {output: file, dir: config.yaml}\n", "log.dir", 1},
		{testAgent + "log: {output: file, file: old.log}\n", "log.file", 78},
		{testAgent + "log: {output: file, dir: ., file_mask: secret}\n", "log.file_mask", 78},
		{"postgres: {host: localhost, user: secret, password: secret, sslmode: invalid_secret}\n", "PostgreSQL", 78},
	} {
		t.Chdir(t.TempDir())
		writeFile(t, "config.yaml", tc.cfg)
		writeFile(t, "metrics.yaml", "metrics: []\n")
		var stderr bytes.Buffer
		if status := runAgent(t.Context(), &stderr); status != tc.status {
			t.Errorf("status = %d, want %d for %s", status, tc.status, tc.field)
		}
		got := stderr.String()
		if strings.Contains(got, "secret") || strings.Count(got, "level=ERROR") != 1 || !strings.Contains(got, tc.field) ||
			!strings.Contains(got, "program=yama") || !strings.Contains(got, "cause=") {
			t.Errorf("startup failure: %s", got)
		}
	}
}
