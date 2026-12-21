//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package store

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func lockStore(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}

func singleLink(_ string, info os.FileInfo) bool {
	return info.Sys().(*syscall.Stat_t).Nlink == 1
}

func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}
