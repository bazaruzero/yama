package logging

import (
	"errors"
	"fmt"
	"os"
)

type fileMode int

const (
	guardFile fileMode = iota
	newLog
	resumeLog
	closedLog
)

var (
	errBusy   = errors.New("busy (already in use)")
	errLinked = errors.New("multiple hard links")
)

// The persistent guard spans all active files. Lock each data file as
// well, so an alias or a competing maintenance pass cannot claim it.
func openLocked(path string, mode fileMode) (*os.File, os.FileInfo, error) {
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return nil, nil, fmt.Errorf("not a regular file: %q", path)
		}
	} else if !os.IsNotExist(err) {
		return nil, nil, err
	}
	f, err := openLogFile(path, mode)
	if err != nil {
		return nil, nil, err
	}
	if err := lockFile(f); err != nil {
		f.Close()
		return nil, nil, err
	}
	info, err := checkIdentity(f)
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, info, nil
}

func checkIdentity(f *os.File) (os.FileInfo, error) {
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	current, err := os.Lstat(f.Name())
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(opened, current) {
		return nil, fmt.Errorf("log file changed: %q", f.Name())
	}
	if err := checkLinks(f, opened); err != nil {
		return nil, err
	}
	return opened, nil
}
