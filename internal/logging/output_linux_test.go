package logging

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestOutputRestartAfterFailedMarkerWrite(t *testing.T) {
	const fixture = "YAMA_TEST_FAILED_MARKER_FILE"
	cfg := rotationConfig(t)
	if path := os.Getenv(fixture); path != "" {
		cfg.Dir = path
		o, err := openFixture(cfg, io.Discard)
		checkErr(t, err)
		if _, err = io.WriteString(o, "x"); err == nil || !strings.Contains(err.Error(), ".yama-start") {
			t.Fatalf("expected failed marker write: %v", err)
		}
		o.Close()
		return
	}
	// Even a transient publication would block restart if the process
	// died before removing the incomplete marker.
	fd, err := unix.InotifyInit1(unix.IN_NONBLOCK | unix.IN_CLOEXEC)
	checkErr(t, err)
	defer unix.Close(fd)
	_, err = unix.InotifyAddWatch(fd, cfg.Dir, unix.IN_CREATE|unix.IN_MOVED_TO)
	checkErr(t, err)
	// Limit only the subprocess so unrelated package tests can still write.
	cmd := exec.Command("sh", "-c", `trap '' XFSZ; ulimit -f 0 && exec "$1" -test.run '^TestOutputRestartAfterFailedMarkerWrite$'`, "sh", os.Args[0])
	cmd.Env = append(os.Environ(), fixture+"="+cfg.Dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed marker fixture: %v %s", err, out)
	}
	var events [4096]byte
	n, err := unix.Read(fd, events[:])
	checkErr(t, err)
	if bytes.Contains(events[:n], []byte(markerName+"\x00")) {
		t.Error("incomplete marker was visible before cleanup")
	}
	entries, err := os.ReadDir(cfg.Dir)
	checkErr(t, err)
	if len(entries) != 2 {
		t.Fatalf("expected only log and lock after cleanup: %v", entries)
	}
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	_, err = io.WriteString(o, "ok")
	checkErr(t, err)
	checkErr(t, o.Close())
	if contents(t, filepath.Join(cfg.Dir, firstName)) != "ok" {
		t.Fatal("missing record after restart")
	}
}
