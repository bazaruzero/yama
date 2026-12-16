package logging

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	webconfig "github.com/bazaruzero/yama/internal/web/config"
)

func checkErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func contents(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	checkErr(t, err)
	return string(b)
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestOutputDestinations(t *testing.T) {
	for _, mode := range []string{"stderr", "file", "both"} {
		t.Run(mode, func(t *testing.T) {
			cfg := rotationConfig(t)
			cfg.Output = mode
			cfg.Rotation.Enabled = false
			cfg.Dir = filepath.Join(cfg.Dir, "missing")
			path := filepath.Join(cfg.Dir, firstName)
			var stderr bytes.Buffer
			out, err := openFixture(cfg, &stderr)
			checkErr(t, err)
			var wg sync.WaitGroup
			for i := range 100 {
				wg.Go(func() {
					if _, err := fmt.Fprintf(out, "line %03d\n", i); err != nil {
						t.Error(err)
					}
				})
			}
			wg.Wait()
			got := stderr.String()
			if mode == "stderr" {
				if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("created directory")
				}
			} else {
				got = contents(t, path)
				if mode == "both" && stderr.String() != got || mode == "file" && stderr.Len() != 0 {
					t.Fatal("unexpected stderr")
				}
			}
			for i := range 100 {
				if strings.Count(got, fmt.Sprintf("line %03d\n", i)) != 1 {
					t.Fatalf("missing or damaged record %d", i)
				}
			}
			checkErr(t, out.Close())
			if mode != "stderr" {
				again, err := openFixture(cfg, io.Discard)
				checkErr(t, err)
				_, err = io.WriteString(again, "last\n")
				checkErr(t, err)
				checkErr(t, again.Close())
				if contents(t, path) != got+"last\n" {
					t.Fatal("did not append")
				}
			}
		})
	}
}

func TestOutputFailures(t *testing.T) {
	if _, err := OpenOutput(config.LogConfig{Output: "file", Dir: t.TempDir()}, io.Discard); err == nil {
		t.Fatal("opened destination with missing mask")
	}
	for _, mode := range []string{"stderr", "both", "close"} {
		t.Run(mode, func(t *testing.T) {
			cfg := rotationConfig(t)
			cfg.Output = mode
			if mode == "close" {
				cfg.Output = "file"
			}
			out, err := openFixture(cfg, shortWriter{})
			checkErr(t, err)
			if mode != "stderr" {
				checkErr(t, out.file.Close())
			}
			if mode == "close" {
				err = out.Close()
			} else {
				_, err = io.WriteString(out, "bad")
			}
			if err == nil || err != out.Err() || mode == "stderr" && !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("unexpected failure %v", err)
			}
			select {
			case <-out.Failed():
			case <-time.After(time.Second):
				t.Fatal("missing failure")
			}
			if out.Close() != err {
				t.Fatal("lost first failure")
			}
		})
	}
}

func TestMarkerPublicationDoesNotReplace(t *testing.T) {
	cfg := rotationConfig(t)
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	defer o.Close()
	marker := filepath.Join(cfg.Dir, markerName)
	checkErr(t, os.WriteFile(marker, []byte("neighbor"), 0600))
	if _, err := io.WriteString(o, "x"); err == nil || contents(t, marker) != "neighbor" || contents(t, filepath.Join(cfg.Dir, firstName)) != "" {
		t.Fatal("failed to protect existing marker")
	}
}

func TestOutputWithConfigurationExample(t *testing.T) {
	t.Setenv("YAMA_LOG_LEVEL", "")
	cfg, err := config.LoadAgent("../../configs/config.yaml.example")
	checkErr(t, err)
	t.Chdir(t.TempDir())
	out, err := OpenOutput(cfg.Log, io.Discard)
	checkErr(t, err)
	_, err = io.WriteString(out, "message")
	checkErr(t, err)
	checkErr(t, out.Close())
	host, err := os.Hostname()
	checkErr(t, err)
	want := "yama-" + host + "-5432-" + time.Now().UTC().Format(time.DateOnly) + "-1.log"
	if contents(t, filepath.Join("logs", want)) != "message" {
		t.Fatal("record missing")
	}
}

func TestRestartAfterMarkerLinkPublication(t *testing.T) {
	cfg := rotationConfig(t)
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	writeLog(t, o, "abc")
	checkErr(t, o.Close())
	// Simulate interruption between a successful no-clobber link and
	// removal of the marker's temporary name on filesystems without renameat2.
	tmp := filepath.Join(cfg.Dir, ".yama-start-1234")
	checkErr(t, os.Link(filepath.Join(cfg.Dir, markerName), tmp))
	saved := contents(t, tmp)
	o, err = openOutput(cfg, io.Discard, func() time.Time { return initialTime().Add(time.Hour) })
	checkErr(t, err)
	writeLog(t, o, "x")
	checkErr(t, o.Close())
	if contents(t, tmp) != saved || contents(t, filepath.Join(cfg.Dir, firstName)) != "abc" || contents(t, filepath.Join(cfg.Dir, secondName)) != "x" {
		t.Fatal("lost an existing record, original age or temporary file")
	}
}

func TestSupportFilesCannotBeInputs(t *testing.T) {
	for _, name := range []string{guardName, markerName} {
		for _, exists := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", name, exists), func(t *testing.T) {
				cfg := rotationConfig(t)
				input := filepath.Join(cfg.Dir, name)
				if exists {
					checkErr(t, os.WriteFile(input, []byte("existing"), 0600))
				}
				if o, err := openFixture(cfg, io.Discard, input); err == nil {
					o.Close()
					t.Fatal("accepted support file overlapping input")
				}
				if exists {
					if contents(t, input) != "existing" {
						t.Fatal("input changed")
					}
				} else if _, err := os.Stat(input); !os.IsNotExist(err) {
					t.Fatal("input created")
				}
			})
		}
	}
}

func TestDashboardGraphProtection(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	const graphData = "graphs: []\n"
	for _, tc := range []struct {
		input   string
		archive bool
	}{
		{".yama-web-ops.yama-lock", false},
		{".yama-web-ops.yama-start", false},
		{"yama-web-ops-2025-01-02-1.log", false},
		{"yama-web-ops-2025-01-01-1.log", true},
		{"yama-web-ops-2025-01-01-1.log.gz", true},
	} {
		t.Run(tc.input, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "webui.yaml")
			settings := fmt.Sprintf("ui: {name: ops}\nlog: {output: file, dir: %q}\nagents: {db: {host: pg, graphs: %q}}", dir, tc.input)
			checkErr(t, os.WriteFile(path, []byte(settings), 0600))
			graph := filepath.Join(dir, tc.input)
			checkErr(t, os.WriteFile(graph, []byte(graphData), 0600))
			cfg, err := webconfig.LoadSystem(path)
			checkErr(t, err)
			inputs, err := cfg.LogInputs(path, "graphs.yaml")
			checkErr(t, err)
			if tc.archive {
				checkErr(t, os.Chtimes(graph, time.Unix(0, 0), time.Unix(0, 0)))
			}
			out, err := openFixture(cfg.Log, io.Discard, inputs...)
			if out != nil {
				defer out.Close()
			}
			if tc.archive {
				checkErr(t, err)
				writeLog(t, out, "record")
				checkErr(t, out.maintain(t.Context()))
			} else if !errors.Is(err, errInput) {
				t.Fatalf("expected graph conflict, got %v", err)
			}
			if contents(t, graph) != graphData {
				t.Fatal("modified per-agent graph file")
			}
		})
	}
}
