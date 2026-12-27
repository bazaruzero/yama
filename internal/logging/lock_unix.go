//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package logging

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func openLogFile(path string, mode fileMode) (*os.File, error) {
	flags := unix.O_NONBLOCK | unix.O_NOFOLLOW | os.O_APPEND
	switch mode {
	case guardFile:
		flags |= os.O_CREATE | os.O_WRONLY
	case newLog:
		flags |= os.O_CREATE | os.O_EXCL | os.O_WRONLY
	case resumeLog, closedLog:
		if err := probeWriter(path); err != nil {
			return nil, err
		}
		if mode == closedLog {
			flags |= os.O_RDWR
		} else {
			flags |= os.O_WRONLY
		}
	}
	f, err := os.OpenFile(path, flags, 0600)
	return f, lockError(err)
}

func checkLinks(_ *os.File, info os.FileInfo) error {
	if info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return errLinked
	}
	return nil
}

func lockFile(f *os.File) error {
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return lockError(err)
	}
	return lockRecords(f)
}

func lockError(err error) error {
	if errors.Is(err, unix.EWOULDBLOCK) {
		return fmt.Errorf("%w: %w", errBusy, err)
	}
	return err
}
