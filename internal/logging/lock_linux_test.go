package logging

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestLockRejectsPipeDestination(t *testing.T) {
	cfg := rotationConfig(t)
	checkErr(t, unix.Mkfifo(filepath.Join(cfg.Dir, firstName), 0600))
	if o, err := openFixture(cfg, io.Discard); err == nil {
		o.Close()
		t.Fatal("opened FIFO")
	}
}

func TestLockLinuxConflicts(t *testing.T) {
	const key = "YAMA_TEST_CONFLICT_PATH"
	if path := os.Getenv(key); path != "" {
		cfg := rotationConfig(t)
		cfg.Dir = path
		cfg.Rotation.Enabled = false
		requireBusy(t, cfg)
		return
	}
	for _, kind := range []string{"guard", "active", "record", "writer"} {
		t.Run(kind, func(t *testing.T) {
			cfg := rotationConfig(t)
			cfg.Rotation.Enabled = false
			path := filepath.Join(cfg.Dir, firstName)
			if kind == "guard" {
				path = filepath.Join(cfg.Dir, guardName)
			}
			checkErr(t, os.WriteFile(path, nil, 0600))
			f, err := os.Open(path)
			checkErr(t, err)
			defer f.Close()
			switch kind {
			case "guard", "active":
				checkErr(t, unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB))
			case "record":
				lock := unix.Flock_t{Type: unix.F_RDLCK}
				checkErr(t, unix.FcntlFlock(f.Fd(), unix.F_SETLK, &lock))
			case "writer":
				enabled, err := os.ReadFile("/proc/sys/fs/leases-enable")
				if err != nil || strings.TrimSpace(string(enabled)) != "1" {
					t.Skip("leases disabled")
				}
				if _, err := unix.FcntlInt(f.Fd(), unix.F_SETLEASE, unix.F_RDLCK); err != nil {
					t.Skipf("leases unavailable: %v", err)
				}
				checkErr(t, f.Close())
				writer, err := os.OpenFile(path, os.O_WRONLY, 0600)
				checkErr(t, err)
				defer writer.Close()
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestLockLinuxConflicts$")
			cmd.Env = append(os.Environ(), key+"="+cfg.Dir)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("contender: %v %s", err, out)
			}
		})
	}
}

func TestLockRejectsFIFO(t *testing.T) {
	cfg := rotationConfig(t)
	checkErr(t, unix.Mkfifo(filepath.Join(cfg.Dir, guardName), 0600))
	if o, err := openFixture(cfg, io.Discard); err == nil {
		o.Close()
		t.Fatal("accepted FIFO guard")
	}
}
