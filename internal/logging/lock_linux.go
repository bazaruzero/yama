package logging

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

// Linux flock is independent of POSIX record locks. Where available,
// an open-file-description lock also excludes those writers until close.
func lockRecords(f *os.File) error {
	lock := unix.Flock_t{Type: unix.F_WRLCK}
	err := unix.FcntlFlock(f.Fd(), unix.F_OFD_SETLK, &lock)
	switch err {
	case unix.EAGAIN, unix.EACCES:
		return fmt.Errorf("%w: %w", errBusy, err)
	case unix.EINVAL, unix.ENOSYS, unix.EOPNOTSUPP:
		return nil
	}
	return err
}

// A short read lease can detect an existing writer that ignores advisory
// locks. Close the probe before opening our own append handle.
func probeWriter(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	if _, err := unix.FcntlInt(f.Fd(), unix.F_SETLEASE, unix.F_RDLCK); err == unix.EAGAIN {
		// Disabled leases can also return EAGAIN.
		enabled, err := os.ReadFile("/proc/sys/fs/leases-enable")
		if err == nil && strings.TrimSpace(string(enabled)) == "1" {
			return errBusy
		}
	}
	return nil
}
