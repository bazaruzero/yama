//go:build !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !solaris && !windows

package logging

import (
	"errors"
	"os"
)

func openLogFile(string, fileMode) (*os.File, error) { return nil, errors.ErrUnsupported }
func lockFile(*os.File) error                        { return errors.ErrUnsupported }
func checkLinks(*os.File, os.FileInfo) error         { return errors.ErrUnsupported }
