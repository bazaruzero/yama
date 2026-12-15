package logging

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logname"
)

func requireBusy(t *testing.T, cfg config.LogConfig) {
	t.Helper()
	other, err := openFixture(cfg, io.Discard)
	if err == nil {
		other.Close()
		t.Fatalf("second writer opened %s", cfg.Dir)
	}
	if !strings.Contains(err.Error(), "busy") || !strings.Contains(err.Error(), fmt.Sprintf("log.dir %q", cfg.Dir)) {
		t.Fatalf("expected busy log path: %v", err)
	}
}

func TestLogOwnership(t *testing.T) {
	for _, tc := range []struct {
		mode   string
		rotate bool
	}{{"file", true}, {"both", false}} {
		t.Run(tc.mode, func(t *testing.T) {
			cfg := rotationConfig(t)
			cfg.Output, cfg.Rotation.Enabled = tc.mode, tc.rotate
			checkErr(t, os.WriteFile(filepath.Join(cfg.Dir, firstName), []byte("old"), 0600))
			reader, err := os.Open(filepath.Join(cfg.Dir, firstName))
			checkErr(t, err)
			defer reader.Close()
			o, err := openFixture(cfg, io.Discard)
			checkErr(t, err)
			defer o.Close()
			requireBusy(t, cfg)
			changed := namedConfig(t, cfg, "prod", "{date}_{agent.name}_{seq}.txt")
			requireBusy(t, changed)
			if _, err := os.Stat(filepath.Join(cfg.Dir, "2025-01-02_prod_1.txt")); !os.IsNotExist(err) {
				t.Fatal("created a log before acquiring ownership")
			}
			for _, independent := range []config.LogConfig{{Output: "stderr", Dir: cfg.Dir}, namedConfig(t, cfg, "prod.other", logname.DefaultMask)} {
				other, err := openFixture(independent, io.Discard)
				checkErr(t, err)
				checkErr(t, other.Close())
			}
			if contents(t, filepath.Join(cfg.Dir, firstName)) != "old" {
				t.Fatal("existing record changed")
			}
			checkErr(t, reader.Close())
			_, err = io.WriteString(o, "more")
			checkErr(t, err)
			requireBusy(t, cfg)
			want := "oldmore"
			if tc.rotate {
				want = "more"
			}
			if contents(t, o.file.Name()) != want {
				t.Fatal("owner could not continue")
			}
			checkErr(t, o.Close())
			dir := cfg.Dir
			_, err = os.Stat(filepath.Join(dir, guardName))
			checkErr(t, err)
			restarted, err := openFixture(cfg, io.Discard)
			checkErr(t, err)
			checkErr(t, restarted.Close())
			if _, err := os.Stat(filepath.Join(dir, "yama-prod.yama-lock")); !os.IsNotExist(err) {
				t.Errorf("created an unprefixed guard: %v", err)
			}
			if !tc.rotate {
				if _, err := os.Stat(filepath.Join(dir, markerName)); !os.IsNotExist(err) {
					t.Errorf("append-only log created an age marker: %v", err)
				}
			}
		})
	}
}

func TestAgentsHaveDistinctSupportFiles(t *testing.T) {
	cfg := rotationConfig(t)
	dir := cfg.Dir
	dot := namedConfig(t, cfg, "prod.01", logname.DefaultMask)
	first, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	defer first.Close()
	second, err := openFixture(dot, io.Discard)
	checkErr(t, err)
	defer second.Close()
	_, err = io.WriteString(first, "open")
	checkErr(t, err)
	_, err = io.WriteString(second, "dot")
	checkErr(t, err)
	requireBusy(t, cfg)
	requireBusy(t, dot)
	for _, path := range []string{guardName, markerName, ".yama-prod.01.yama-lock", ".yama-prod.01.yama-start"} {
		if _, err := os.Stat(filepath.Join(dir, path)); err != nil {
			t.Errorf("missing support file %s: %v", path, err)
		}
	}
	if contents(t, filepath.Join(cfg.Dir, firstName)) != "open" || contents(t, filepath.Join(dir, "yama-prod.01-2025-01-02-1.log")) != "dot" {
		t.Fatal("independent active logs changed")
	}
}

func TestLockActiveIdentity(t *testing.T) {
	for _, rotated := range []bool{false, true} {
		t.Run(fmt.Sprint(rotated), func(t *testing.T) {
			cfg := rotationConfig(t)
			cfg.Rotation.Enabled = rotated
			o, err := openFixture(cfg, io.Discard)
			checkErr(t, err)
			defer o.Close()
			for _, s := range []string{"abcd", "x"} {
				_, err = io.WriteString(o, s)
				checkErr(t, err)
			}
			alias := namedConfig(t, cfg, "alias", logname.DefaultMask)
			checkErr(t, os.Link(o.file.Name(), filepath.Join(cfg.Dir, "yama-alias-2025-01-02-1.log")))
			requireBusy(t, alias)
			if _, err := os.Stat(filepath.Join(cfg.Dir, ".yama-alias.yama-start")); !os.IsNotExist(err) {
				t.Fatalf("alias marker created: %v", err)
			}
		})
	}
}

func TestLockSurvivesFailedRotation(t *testing.T) {
	cfg := rotationConfig(t)
	target := filepath.Join(cfg.Dir, secondName)
	o, err := openFixture(cfg, io.Discard, target)
	checkErr(t, err)
	defer o.Close()
	writeLog(t, o, "abcd")
	if _, err = io.WriteString(o, "x"); err == nil {
		t.Fatal("created missing input on rotation")
	}
	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Fatal("changed missing input")
	}
	if contents(t, filepath.Join(cfg.Dir, firstName)) != "abcd" {
		t.Fatal("changed original")
	}
	requireBusy(t, cfg)
	alias := namedConfig(t, cfg, "alias", logname.DefaultMask)
	link := filepath.Join(cfg.Dir, "yama-alias-2025-01-02-1.log")
	checkErr(t, os.Link(o.file.Name(), link))
	requireBusy(t, alias)
	if o.Close() != err {
		t.Fatal("lost failure on close")
	}
	checkErr(t, os.Remove(link))
	restarted, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	checkErr(t, restarted.Close())
}

func TestLockAcrossRotationGap(t *testing.T) {
	cfg := rotationConfig(t)
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	defer o.Close()
	// Simulate the interval between closing an active file and opening its replacement.
	checkErr(t, os.Rename(filepath.Join(cfg.Dir, firstName), filepath.Join(cfg.Dir, firstName)+".old"))
	checkErr(t, o.file.Close())
	o.file = nil
	requireBusy(t, cfg)
	if _, err := os.Stat(filepath.Join(cfg.Dir, firstName)); !os.IsNotExist(err) {
		t.Fatalf("contender recreated log: %v", err)
	}
}

func TestLockRejectsUnsuitableLog(t *testing.T) {
	for _, kind := range []string{"dangling", "symlink", "directory", "hardlink"} {
		t.Run(kind, func(t *testing.T) {
			cfg := rotationConfig(t)
			target := filepath.Join(cfg.Dir, "unrelated")
			log := filepath.Join(cfg.Dir, firstName)
			if kind != "dangling" {
				checkErr(t, os.WriteFile(target, []byte("value"), 0600))
			}
			switch kind {
			case "directory":
				checkErr(t, os.Mkdir(log, 0700))
			case "hardlink":
				checkErr(t, os.Link(target, log))
			default:
				if err := os.Symlink(target, log); err != nil {
					t.Skip(err)
				}
			}
			if o, err := openFixture(cfg, io.Discard); err == nil {
				o.Close()
				t.Fatal("accepted non-regular log or alias")
			}
			if kind == "dangling" {
				if _, err := os.Stat(target); !os.IsNotExist(err) {
					t.Fatal("created dangling target")
				}
			} else if contents(t, target) != "value" {
				t.Fatal("changed target")
			}
		})
	}
}

func TestLockFailedSetup(t *testing.T) {
	cfg := rotationConfig(t)
	dir := cfg.Dir
	marker := filepath.Join(dir, markerName)
	checkErr(t, os.WriteFile(marker, []byte("bad"), 0600))
	if o, err := openFixture(cfg, io.Discard); err == nil {
		o.Close()
		t.Fatal("ignored invalid marker")
	}
	if _, err := os.Stat(filepath.Join(cfg.Dir, firstName)); !os.IsNotExist(err) {
		t.Errorf("allocated a file with an invalid marker: %v", err)
	}
	checkErr(t, os.Remove(marker))
	o, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	checkErr(t, o.Close())
	_, err = os.Stat(filepath.Join(dir, guardName))
	checkErr(t, err)
}

func TestLockPreservesInvalidMarkerName(t *testing.T) {
	for _, name := range []string{"..", ".hidden", "a b", "NUL.log", "log.GZ", strings.Repeat("x", 253)} {
		t.Run(name, func(t *testing.T) {
			cfg := rotationConfig(t)
			marker := filepath.Join(cfg.Dir, markerName)
			data := "YAMA log start: 2025-01-02T00:04:05Z\n" + name
			checkErr(t, os.WriteFile(marker, []byte(data), 0600))
			if o, err := openFixture(cfg, io.Discard); err == nil {
				o.Close()
				t.Error("accepted malformed marker name")
			}
			if _, err := os.Stat(filepath.Join(cfg.Dir, firstName)); !os.IsNotExist(err) {
				t.Errorf("allocated a file with an invalid marker: %v", err)
			}
			if contents(t, marker) != data {
				t.Fatal("changed malformed marker")
			}
		})
	}
}

func TestLockInvalidGuard(t *testing.T) {
	for _, kind := range []string{"directory", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			cfg := rotationConfig(t)
			guard := filepath.Join(cfg.Dir, guardName)
			if kind == "directory" {
				checkErr(t, os.Mkdir(guard, 0700))
			} else if err := os.Symlink(filepath.Join(cfg.Dir, firstName)+".missing", guard); err != nil {
				t.Skip(err)
			}
			if o, err := openFixture(cfg, io.Discard); err == nil {
				o.Close()
				t.Fatal("accepted unsuitable guard")
			}
			for _, path := range []string{filepath.Join(cfg.Dir, firstName), filepath.Join(cfg.Dir, firstName) + ".missing"} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("unexpected %s: %v", path, err)
				}
			}
		})
	}
}

func TestLockProcessExit(t *testing.T) {
	const key = "YAMA_TEST_LOCK_PATH"
	if path := os.Getenv(key); path != "" {
		cfg := rotationConfig(t)
		cfg.Dir = path
		cfg.Rotation.Enabled = true
		o, err := openFixture(cfg, io.Discard)
		checkErr(t, err)
		defer o.Close()
		_, err = io.WriteString(o, "a")
		checkErr(t, err)
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
		return
	}
	cfg := rotationConfig(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestLockProcessExit$")
	cmd.Env = append(os.Environ(), key+"="+cfg.Dir)
	in, err := cmd.StdinPipe()
	checkErr(t, err)
	defer in.Close()
	out, err := cmd.StdoutPipe()
	checkErr(t, err)
	checkErr(t, cmd.Start())
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "ready\n" {
		t.Fatalf("child failed: %v %s", err, line)
	}
	requireBusy(t, cfg)
	checkErr(t, cmd.Process.Kill())
	if cmd.Wait() == nil {
		t.Fatal("expected abnormal exit")
	}
	restarted, err := openFixture(cfg, io.Discard)
	checkErr(t, err)
	_, err = io.WriteString(restarted, "b")
	checkErr(t, err)
	checkErr(t, restarted.Close())
	if contents(t, filepath.Join(cfg.Dir, firstName)) != "ab" {
		t.Fatal("failed to append on restart")
	}
}
