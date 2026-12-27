package logging

import (
	"os"

	"golang.org/x/sys/windows"
)

func publishMarker(tmp, marker string) error {
	src, err := windows.UTF16PtrFromString(tmp)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(marker)
	if err != nil {
		return err
	}
	if err := windows.MoveFileEx(src, dst, 0); err != nil {
		return &os.PathError{Op: "publish", Path: marker, Err: err}
	}
	return nil
}
