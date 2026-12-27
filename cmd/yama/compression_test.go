package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	badger "github.com/dgraph-io/badger/v4"
	"github.com/dgraph-io/badger/v4/options"
)

func configureCompression(t *testing.T, method string) {
	t.Helper()
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, "config.yaml", string(data)+"storage: {compression_method: "+method+"}\n")
}

func TestStorageCompressionEvent(t *testing.T) {
	for _, level := range []string{"debug", "info", "error"} {
		for _, format := range []string{"text", "json"} {
			for _, method := range []string{"", "zstd-3"} {
				t.Run(level+"/"+format+"/"+method, func(t *testing.T) {
					// Finish startup deterministically after the storage open.
					peer := servicePeer{login: func(int) string { return "28000" }}
					peer.configure(t, level, format, "20ms", "1h")
					want := "snappy"
					codec := options.Snappy
					if method != "" {
						configureCompression(t, method)
						want = method
						codec = options.ZSTD
					}
					var buf bytes.Buffer
					if status := runAgent(t.Context(), &buf); status != 77 {
						t.Fatalf("exit %d: %s", status, &buf)
					}
					checkCompressionManifest(t, codec)
					got := buf.String()
					field := logField(format)
					event := field("event", "storage_opened")
					if level == "error" {
						if strings.Contains(got, event) || strings.Contains(got, "compression_method") {
							t.Fatalf("filtered storage diagnostic: %s", got)
						}
						return
					}
					if strings.Count(got, event) != 1 {
						t.Fatalf("expected one storage open: %s", got)
					}
					dir, err := filepath.Abs(filepath.Join("data", "yama-monitor"))
					if err != nil {
						t.Fatal(err)
					}
					dir, err = filepath.EvalSymlinks(dir)
					if err != nil {
						t.Fatal(err)
					}
					dirField := field("data_dir", dir)
					if format == "text" && !strings.Contains(got, dirField) {
						dirField = field("data_dir", strconv.Quote(dir))
					}
					for line := range strings.SplitSeq(got, "\n") {
						if strings.Contains(line, event) {
							for _, want := range []string{field("level", "INFO"), field("component", "storage"), field("compression_method", want), dirField} {
								if !strings.Contains(line, want) {
									t.Errorf("missing %s in %s", want, line)
								}
							}
						}
					}
				})
			}
		}
	}
}

// Check the actual tables after shutdown so the log cannot mask an opener
// that ignores the configured method.
func checkCompressionManifest(t *testing.T, want options.CompressionType) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("data", "yama-monitor", "segments", "*", "MANIFEST"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("segment manifests %v: %v", paths, err)
	}
	f, err := os.Open(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	manifest, _, err := badger.ReplayManifestFile(f, 0, badger.DefaultOptions(filepath.Dir(paths[0])))
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Tables) == 0 {
		t.Fatal("no persisted tables")
	}
	for id, table := range manifest.Tables {
		if table.Compression != want {
			t.Errorf("table %d compression %v, want %v", id, table.Compression, want)
		}
	}
}

func TestInvalidStorageCompressionStartup(t *testing.T) {
	peer := servicePeer{login: func(int) string { return "28000" }}
	peer.configure(t, "debug", "text", "20ms", "1h")
	configureCompression(t, "private-sentinel")
	var buf bytes.Buffer
	status := runAgent(t.Context(), &buf)
	got := buf.String()
	if status != 78 || peer.logins.Load() != 0 || strings.Contains(got, "private-sentinel") || strings.Contains(got, "storage_opened") {
		t.Fatalf("status=%d logins=%d: %s", status, peer.logins.Load(), got)
	}
	for _, want := range []string{"event=startup_failed", "level=ERROR", "component=config", "config.yaml", "storage.compression_method"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if _, err := os.Stat("data"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("storage directory created: %v", err)
	}
}
