package logging

import (
	"os"

	"golang.org/x/sys/unix"
)

func publishMarker(tmp, marker string) error {
	err := unix.Renameat2(unix.AT_FDCWD, tmp, unix.AT_FDCWD, marker, unix.RENAME_NOREPLACE)
	switch err {
	case nil:
		return nil
	case unix.EINVAL, unix.ENOSYS, unix.EOPNOTSUPP:
		return os.Link(tmp, marker)
	default:
		return &os.PathError{Op: "publish", Path: marker, Err: err}
	}
}
