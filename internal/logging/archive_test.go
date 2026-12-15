package logging

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logname"
)

func rotationConfig(t *testing.T) config.LogConfig {
	t.Helper()
	cfg := config.LogConfig{Output: "file", Dir: t.TempDir(), Rotation: config.LogRotationConfig{
		Enabled: true, MaxSize: 4, Interval: time.Hour, Retention: 24 * time.Hour, MaxTotalSize: 1024,
	}}
	return namedConfig(t, cfg, "prod", logname.DefaultMask)
}

func namedConfig(t *testing.T, cfg config.LogConfig, agent, mask string) config.LogConfig {
	t.Helper()
	pattern, err := logname.Compile(mask, agent)
	checkErr(t, err)
	cfg.FileAgent, cfg.FileMask = agent, pattern
	return cfg
}

const (
	firstName  = "yama-prod-2025-01-02-1.log"
	secondName = "yama-prod-2025-01-02-2.log"
	markerName = ".yama-prod.yama-start"
	guardName  = ".yama-prod.yama-lock"
)

func initialTime() time.Time {
	return time.Date(2025, 1, 2, 0, 4, 5, 0, time.UTC)
}

func openFixture(cfg config.LogConfig, stderr io.Writer, inputs ...string) (*Output, error) {
	return openOutput(cfg, stderr, initialTime, inputs...)
}

func writeLog(t *testing.T, o *Output, record string) {
	t.Helper()
	_, err := io.WriteString(o, record)
	checkErr(t, err)
}

func TestRotation(t *testing.T) {
	for _, scenario := range []string{"size", "age", "disabled", "replaced"} {
		t.Run(scenario, func(t *testing.T) {
			cfg := rotationConfig(t)
			cfg.Dir = filepath.Join(cfg.Dir, "logs")
			cfg.Rotation.Enabled = scenario != "disabled"
			now := initialTime()
			open := func() *Output {
				o, err := openOutput(cfg, io.Discard, func() time.Time { return now })
				checkErr(t, err)
				return o
			}
			o := open()
			writeLog(t, o, "ab")
			now = now.Add(59 * time.Minute)
			writeLog(t, o, "c")
			if scenario != "age" {
				writeLog(t, o, "d")
			}
			checkErr(t, o.Close())
			first := filepath.Join(cfg.Dir, firstName)
			second := filepath.Join(cfg.Dir, secondName)
			marker := filepath.Join(cfg.Dir, markerName)
			oldMarker := filepath.Join(cfg.Dir, "yama-prod.yama-start")
			oldGuard := filepath.Join(cfg.Dir, "yama-prod.yama-lock")
			if scenario == "age" {
				if data := contents(t, marker); !strings.Contains(data, firstName) || !strings.Contains(data, "2025-01-02T00:04:05Z") {
					t.Errorf("first age marker: %q", data)
				}
				checkErr(t, os.WriteFile(oldMarker, []byte("neighbor marker"), 0600))
				checkErr(t, os.WriteFile(oldGuard, []byte("neighbor lock"), 0600))
			}
			if scenario == "disabled" {
				now = now.Add(48 * time.Hour)
			}
			o = open()
			defer o.Close()
			switch scenario {
			case "replaced":
				checkErr(t, os.Rename(first, first+".moved"))
				if _, err := io.WriteString(o, "x"); err == nil || o.Err() == nil {
					t.Fatal("missing fatal rotation error")
				}
			case "age":
				now = now.Add(time.Minute)
				writeLog(t, o, "d")
				if contents(t, first) != "abc" || contents(t, second) != "d" {
					t.Fatal("age lost across restart")
				}
				if data := contents(t, marker); !strings.Contains(data, secondName) || !strings.Contains(data, "2025-01-02T01:04:05Z") {
					t.Fatal("rotation did not publish the new age marker", data)
				}
				if contents(t, oldMarker) != "neighbor marker" || contents(t, oldGuard) != "neighbor lock" {
					t.Fatal("rotation changed an unprefixed file")
				}
			case "disabled":
				now = now.Add(24 * time.Hour)
				o.StartMaintenance("prod")
				writeLog(t, o, "oversize")
				if contents(t, first) != "abcdoversize" {
					t.Fatal("rotated disabled log")
				}
				if _, err := os.Stat(marker); !os.IsNotExist(err) {
					t.Errorf("unexpected marker: %v", err)
				}
			case "size":
				checkErr(t, os.WriteFile(second+".gz", []byte("existing"), 0600))
				writeLog(t, o, "oversize")
				writeLog(t, o, "z")
				if contents(t, second+".gz") != "existing" || contents(t, first) != "abcd" || contents(t, filepath.Join(cfg.Dir, "yama-prod-2025-01-02-3.log")) != "oversize" || contents(t, filepath.Join(cfg.Dir, "yama-prod-2025-01-02-4.log")) != "z" {
					t.Fatal("record overwritten or split")
				}
			}
		})
	}
}

func TestUTCMidnightAndClockRollback(t *testing.T) {
	cfg := rotationConfig(t)
	now := time.Date(2025, 1, 3, 2, 59, 59, 0, time.FixedZone("east", 3*3600))
	o, err := openOutput(cfg, io.Discard, func() time.Time { return now })
	checkErr(t, err)
	defer o.Close()
	writeLog(t, o, "a")
	now = now.Add(time.Second)
	writeLog(t, o, "b")
	now = now.Add(-2 * time.Second)
	writeLog(t, o, "c")
	if contents(t, filepath.Join(cfg.Dir, firstName)) != "a" || contents(t, filepath.Join(cfg.Dir, "yama-prod-2025-01-03-1.log")) != "b" || contents(t, filepath.Join(cfg.Dir, secondName)) != "c" {
		t.Fatal("wrong date or reused an earlier file")
	}
}

func TestRestartSequence(t *testing.T) {
	for _, tc := range []struct{ highest, want, existing string }{
		{"10.log", "10.log", "x"},
		{"10.log.gz", "11.log", ""},
		{"18446744073709551614.log.gz", "18446744073709551615.log", ""},
	} {
		t.Run(tc.highest, func(t *testing.T) {
			cfg := rotationConfig(t)
			prefix := filepath.Join(cfg.Dir, "yama-prod-2025-01-02-")
			checkErr(t, os.WriteFile(prefix+"2.log", []byte("old"), 0600))
			checkErr(t, os.WriteFile(prefix+tc.highest, []byte("x"), 0600))
			o, err := openFixture(cfg, io.Discard)
			checkErr(t, err)
			writeLog(t, o, "y")
			checkErr(t, o.Close())
			if contents(t, prefix+"2.log") != "old" || contents(t, prefix+tc.want) != tc.existing+"y" {
				t.Fatal("wrong resume file")
			}
		})
	}
}

func TestRestartWithStaleMarker(t *testing.T) {
	for _, scenario := range []string{"mask", "empty replacement", "unmarked file"} {
		t.Run(scenario, func(t *testing.T) {
			cfg := rotationConfig(t)
			o, err := openFixture(cfg, io.Discard)
			checkErr(t, err)
			writeLog(t, o, "a")
			checkErr(t, o.Close())
			// Simulate a crash after allocating the next file but before publishing its start time.
			now := initialTime().Add(2 * time.Hour)
			target := filepath.Join(cfg.Dir, secondName)
			want := "b"
			switch scenario {
			case "mask":
				cfg = namedConfig(t, cfg, "prod", "{date}_{agent.name}_{seq}.txt")
				target = filepath.Join(cfg.Dir, "2025-01-02_prod_1.txt")
				checkErr(t, os.WriteFile(target, []byte("x"), 0600))
				checkErr(t, os.Chtimes(target, now, now))
				want = "xb"
			case "empty replacement":
				checkErr(t, os.WriteFile(target, nil, 0600))
			case "unmarked file":
				checkErr(t, os.Remove(filepath.Join(cfg.Dir, markerName)))
				checkErr(t, os.Chtimes(filepath.Join(cfg.Dir, firstName), initialTime(), initialTime()))
			}
			o, err = openOutput(cfg, io.Discard, func() time.Time { return now })
			checkErr(t, err)
			writeLog(t, o, "b")
			checkErr(t, o.Close())
			if contents(t, target) != want || contents(t, filepath.Join(cfg.Dir, firstName)) != "a" || !strings.Contains(contents(t, filepath.Join(cfg.Dir, markerName)), filepath.Base(target)) {
				t.Fatal("lost original or transferred stale age")
			}
		})
	}
}

func TestRotationUsesActualParent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix resolution of symlink/..")
	}
	cfg := rotationConfig(t)
	t.Chdir(cfg.Dir)
	checkErr(t, os.MkdirAll("other/inside", 0700))
	checkErr(t, os.Symlink("other/inside", "link"))
	cfg.Dir = "link/.."
	const expired = "yama-prod-2024-01-01-1.log"
	checkErr(t, os.WriteFile(expired, []byte("neighbor"), 0600))
	checkErr(t, os.WriteFile("other/"+expired, []byte("old"), 0600))
	checkErr(t, os.Chtimes("other/"+expired, initialTime().Add(-24*time.Hour), initialTime().Add(-24*time.Hour)))
	checkErr(t, os.WriteFile(markerName, []byte("neighbor marker"), 0600))

	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	o.StartMaintenance("test")
	for _, s := range []string{"abcd", "z"} {
		_, err = io.WriteString(o, s)
		checkErr(t, err)
	}
	checkErr(t, o.Close())
	if contents(t, "other/"+secondName) != "z" || contents(t, "other/"+firstName) != "abcd" {
		t.Fatal("rotation used a different directory")
	}
	if !strings.Contains(contents(t, "other/"+markerName), secondName) || contents(t, markerName) != "neighbor marker" {
		t.Fatal("incorrect marker directory")
	}
	if _, err := os.Stat("other/" + guardName); err != nil {
		t.Errorf("guard missing from resolved directory: %v", err)
	}
	if _, err := os.Stat("other/" + expired); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("owned archive not expired: %v", err)
	}
	if contents(t, expired) != "neighbor" {
		t.Fatal("neighboring archive changed")
	}
}

func TestOutputCreatesActualParent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix resolution of symlink/..")
	}
	cfg := rotationConfig(t)
	t.Chdir(cfg.Dir)
	checkErr(t, os.MkdirAll("other/inside", 0700))
	checkErr(t, os.Symlink("other/inside", "link"))
	cfg.Dir = "link/../logs"
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	checkErr(t, o.Close())
	if _, err := os.Stat("logs"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created unrelated directory: %v", err)
	}
	_, err = os.Stat("other/logs/" + firstName)
	checkErr(t, err)
}

func TestArchives(t *testing.T) {
	cfg := rotationConfig(t)
	cfg.Rotation.Compress = true
	path := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-1.log")
	checkErr(t, os.WriteFile(path, []byte("backlog"), 0600))
	mtime := initialTime().Add(-time.Hour)
	checkErr(t, os.Chtimes(path, mtime, mtime))
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	o.StartMaintenance("test")
	for _, s := range []string{"abcd", "z"} {
		_, err = io.WriteString(o, s)
		checkErr(t, err)
	}
	checkErr(t, o.Close())
	st, err := os.Stat(path + ".gz")
	checkErr(t, err)
	if !st.ModTime().Equal(mtime) || contents(t, filepath.Join(cfg.Dir, secondName)) != "z" {
		t.Fatal("changed mtime or active file")
	}
	for file, want := range map[string]string{path: "backlog", filepath.Join(cfg.Dir, firstName): "abcd"} {
		if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("source retained", file)
		}
		r, err := gzip.NewReader(strings.NewReader(contents(t, file+".gz")))
		checkErr(t, err)
		got, err := io.ReadAll(r)
		checkErr(t, err)
		checkErr(t, r.Close())
		if string(got) != want {
			t.Fatalf("bad gzip %q", got)
		}
	}
}

func TestArchivesRetention(t *testing.T) {
	cfg := rotationConfig(t)
	cfg.Rotation.MaxTotalSize = 5
	prefix := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-")
	old := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-11.log")
	surplus := prefix + "2.log.gz"
	keep := prefix + "10.log"
	active := filepath.Join(cfg.Dir, firstName)
	other := []string{old + ".tmp", old + ".gz.extra", old + "1", prefix + "01.log", filepath.Join(cfg.Dir, "yama-prod-uat-2025-01-01-1.log")}
	for _, p := range append(other, old, surplus, keep, active) {
		checkErr(t, os.WriteFile(p, []byte("12345"), 0600))
	}
	expired := initialTime().Add(-24 * time.Hour)
	checkErr(t, os.Chtimes(old, expired, expired))
	link := prefix + "3.log"
	if err := os.Symlink(other[0], link); err != nil {
		t.Logf("symlinks unavailable: %v", err)
	} else {
		other = append(other, link)
	}
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	o.StartMaintenance("test")
	checkErr(t, o.Close())
	for _, p := range []string{old, surplus} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("not evicted", p)
		}
	}
	for _, p := range append(other, keep, active) {
		if contents(t, p) != "12345" {
			t.Fatal("modified", p)
		}
	}
}

func TestArchivesRetentionAfterCompressionFailure(t *testing.T) {
	cfg := rotationConfig(t)
	cfg.Rotation.Compress = true
	old := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-1.log")
	newer := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-2.log.gz")
	checkErr(t, os.WriteFile(old, []byte("original"), 0600))
	checkErr(t, os.Mkdir(old+".gz", 0700))
	checkErr(t, os.WriteFile(newer, []byte("new"), 0600))
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	defer o.Close()

	o.cfg.Rotation.MaxTotalSize = 11
	if err := o.maintain(t.Context()); !errors.Is(err, os.ErrExist) || contents(t, old) != "original" || contents(t, newer) != "new" {
		t.Fatalf("failed to preserve both archives at the limit: %v", err)
	}
	o.cfg.Rotation.MaxTotalSize = 3
	if err := o.maintain(t.Context()); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected another compression failure: %v", err)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("oldest archive still over budget: %v", err)
	}
	if contents(t, newer) != "new" {
		t.Fatal("newer archive changed")
	}
}

func compressFixture(ctx context.Context, path string) error {
	f, info, err := openLocked(path, closedLog)
	if err != nil {
		return err
	}
	return compressArchive(ctx, f, info)
}

func TestArchivesInterrupted(t *testing.T) {
	cfg := rotationConfig(t)
	path := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-1.log")
	checkErr(t, os.WriteFile(path, []byte("data"), 0600))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := compressFixture(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatalf("interruption: %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	checkErr(t, err)
	if len(entries) != 1 || contents(t, path) != "data" {
		t.Fatal("partial gzip or lost source")
	}
}

// Interrupt removal only after the complete archive is visible. This
// exercises the same failure boundary as a Windows reader denying deletion.
type cancelOnPublication struct {
	context.Context
	path   string
	cancel context.CancelFunc
}

func (c cancelOnPublication) Err() error {
	if _, err := os.Lstat(c.path); err == nil {
		c.cancel()
	}
	return c.Context.Err()
}

func TestArchivesRetryAfterSourceRemovalFailure(t *testing.T) {
	for _, cause := range []string{"interrupted", "Windows reader"} {
		t.Run(cause, func(t *testing.T) {
			cfg := rotationConfig(t)
			cfg.Rotation.Compress = true
			path := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-1.log")
			checkErr(t, os.WriteFile(path, []byte("original"), 0600))
			o, err := openFixture(cfg, io.Discard)
			checkErr(t, err)
			defer o.Close()

			if cause == "Windows reader" {
				if runtime.GOOS != "windows" {
					t.Skip("requires Windows file sharing")
				}
				reader, err := os.Open(path)
				checkErr(t, err)
				err = o.maintain(t.Context())
				checkErr(t, reader.Close())
				if err == nil {
					t.Fatal("expected source removal to fail")
				}
			} else {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				err = o.maintain(cancelOnPublication{ctx, path + ".gz", cancel})
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("expected interruption after publication: %v", err)
				}
			}
			if contents(t, path) != "original" {
				t.Fatal("lost original after failed removal")
			}
			if _, err := os.Lstat(path + ".gz"); !os.IsNotExist(err) {
				t.Errorf("duplicate gzip after failed removal: %v", err)
			}

			checkErr(t, o.maintain(t.Context()))
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Errorf("source retained after retry: %v", err)
			}
			r, err := gzip.NewReader(strings.NewReader(contents(t, path+".gz")))
			checkErr(t, err)
			got, err := io.ReadAll(r)
			checkErr(t, err)
			checkErr(t, r.Close())
			if string(got) != "original" {
				t.Fatalf("lost original records after retry: %q", got)
			}
		})
	}
}

type pausedCompression struct {
	context.Context
	started chan struct{}
}

// Pause the first read after gzip has created its temporary file.
func (c pausedCompression) Err() error {
	close(c.started)
	<-c.Done()
	time.Sleep(10 * time.Millisecond) // Simulate cleanup latency on the virtual clock.
	return c.Context.Err()
}

func TestArchivesShutdownWaitsForCleanup(t *testing.T) {
	cfg := rotationConfig(t)
	path := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-1.log")
	neighbor := filepath.Join(filepath.Dir(path), ".yama-gzip-other")
	checkErr(t, os.WriteFile(path, []byte("original"), 0600))
	checkErr(t, os.WriteFile(neighbor, []byte("another agent"), 0600))
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		paused := pausedCompression{ctx, make(chan struct{})}
		w := &maintenance{wake: make(chan struct{}), done: make(chan struct{}), cancel: cancel}
		go func() {
			defer close(w.done)
			if err := compressFixture(paused, path); !errors.Is(err, context.Canceled) {
				t.Errorf("interrupted compression: %v", err)
			}
		}()
		<-paused.started
		start := time.Now()
		out := &Output{worker: w}
		checkErr(t, out.Close())
		if time.Since(start) > 2*time.Second {
			t.Error("shutdown exceeded maintenance deadline")
		}
		select {
		case <-w.done:
		default:
			t.Error("shutdown returned before worker cleanup")
			<-w.done
		}
	})
	entries, err := os.ReadDir(filepath.Dir(path))
	checkErr(t, err)
	if len(entries) != 2 || contents(t, path) != "original" || contents(t, neighbor) != "another agent" {
		t.Fatal("partial result, missing original or neighbor changed")
	}
}

func TestArchivesErrors(t *testing.T) {
	cfg := rotationConfig(t)
	cfg.Output = "both"
	cfg.Rotation.Compress = true
	path := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-1.log")
	checkErr(t, os.WriteFile(path, []byte("original"), 0600))
	checkErr(t, os.Mkdir(path+".gz", 0700))
	var stderr bytes.Buffer
	o, err := openFixture(cfg, &stderr)
	checkErr(t, err)
	_, err = io.WriteString(o, "ok\n")
	checkErr(t, err)
	o.StartMaintenance("test")
	checkErr(t, o.Close())
	if strings.Count(stderr.String(), "level=ERROR") != 1 || !strings.Contains(stderr.String(), "instance=test") || contents(t, path) != "original" {
		t.Fatalf("maintenance error %q", stderr.String())
	}
}

func TestRotationMarker(t *testing.T) {
	for _, scenario := range []string{"replaced", "empty"} {
		t.Run(scenario, func(t *testing.T) {
			cfg := rotationConfig(t)
			marker := filepath.Join(cfg.Dir, markerName)
			o, err := openFixture(cfg, io.Discard)
			checkErr(t, err)
			_, err = io.WriteString(o, "abcd")
			checkErr(t, err)
			if scenario == "replaced" {
				checkErr(t, os.WriteFile(marker, []byte("unrelated"), 0600))
				_, err = io.WriteString(o, "x")
				o.Close()
				if err == nil || contents(t, marker) != "unrelated" {
					t.Fatal("replaced marker overwritten")
				}
				return
			}
			checkErr(t, o.Close())
			checkErr(t, os.Truncate(filepath.Join(cfg.Dir, firstName), 0))
			o, err = openFixture(cfg, io.Discard)
			checkErr(t, err)
			defer o.Close()
			if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("empty log retained its age marker: %v", err)
			}
			_, err = io.WriteString(o, "x")
			checkErr(t, err)
		})
	}
}

func TestArchivesCleanupFailure(t *testing.T) {
	cfg := rotationConfig(t)
	dir := cfg.Dir
	t.Chdir(dir)
	cfg.Dir = "subdir"
	cfg.Rotation.MaxSize = 4096
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	defer o.Close()
	_, err = io.WriteString(o, "hello\n")
	checkErr(t, err)
	// Lose access by relative name while retaining the open append handle.
	// Windows can deny a directory rename while the guard is open.
	t.Chdir(t.TempDir())
	o.StartMaintenance("test")
	_, err = io.WriteString(o, "still logging\n")
	checkErr(t, err)
	checkErr(t, o.Close())
	got := contents(t, filepath.Join(dir, cfg.Dir, firstName))
	if !strings.Contains(got, "level=ERROR") || !strings.Contains(got, "still logging") {
		t.Fatal(got)
	}
}

func TestArchivesIgnoreInputsAndBusyFiles(t *testing.T) {
	cfg := rotationConfig(t)
	cfg.Rotation.Compress = true
	prefix := filepath.Join(cfg.Dir, "yama-prod-2025-01-01-")
	input, busy, alias, missing := prefix+"1.log", prefix+"2.log", prefix+"3.log", prefix+"4.log"
	for _, path := range []string{input, busy, alias, missing} {
		checkErr(t, os.WriteFile(path, []byte("important"), 0600))
	}
	checkErr(t, os.Link(alias, filepath.Join(cfg.Dir, "unrelated")))
	f, _, err := openLocked(busy, resumeLog)
	checkErr(t, err)
	defer f.Close()
	o, err := openFixture(cfg, io.Discard, input, missing+".gz")
	checkErr(t, err)
	defer o.Close()
	checkErr(t, o.maintain(t.Context()))
	for _, path := range []string{input, busy, alias, missing} {
		if contents(t, path) != "important" {
			t.Fatal("maintenance changed", path)
		}
		if _, err := os.Stat(path + ".gz"); !os.IsNotExist(err) {
			t.Fatal("published", path)
		}
	}
	o.cfg.Rotation.MaxTotalSize = 1
	checkErr(t, o.maintain(t.Context()))
	for _, path := range []string{input, busy, alias} {
		if contents(t, path) != "important" {
			t.Fatal("retention changed", path)
		}
	}
}

func TestArchivesCoalescedRotations(t *testing.T) {
	cfg := rotationConfig(t)
	cfg.Rotation.MaxSize = 1
	cfg.Rotation.Compress = true
	cfg.Rotation.MaxTotalSize = 500000
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	defer o.Close()
	o.StartMaintenance("prod")
	var wg sync.WaitGroup
	for i := range 60 {
		wg.Go(func() {
			if _, err := fmt.Fprintf(o, "line %d\n", i); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	checkErr(t, o.Close())
	var got strings.Builder
	for seq := 1; seq < 60; seq++ {
		path := filepath.Join(cfg.Dir, fmt.Sprintf("yama-prod-2025-01-02-%d.log.gz", seq))
		r, err := gzip.NewReader(strings.NewReader(contents(t, path)))
		checkErr(t, err)
		_, err = io.Copy(&got, r)
		checkErr(t, err)
		checkErr(t, r.Close())
	}
	got.WriteString(contents(t, filepath.Join(cfg.Dir, "yama-prod-2025-01-02-60.log")))
	for i := range 60 {
		if strings.Count(got.String(), fmt.Sprintf("line %d\n", i)) != 1 {
			t.Fatalf("lost or duplicated record %d", i)
		}
	}
}
