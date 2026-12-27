package logging

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func openLogFile(path string, mode fileMode) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	share := uint32(windows.FILE_SHARE_READ)
	flags := uint32(windows.FILE_ATTRIBUTE_NORMAL | windows.FILE_FLAG_OPEN_REPARSE_POINT)
	disposition := uint32(windows.OPEN_EXISTING)
	if mode == guardFile {
		disposition = windows.OPEN_ALWAYS
	} else {
		share |= windows.FILE_SHARE_DELETE
		if mode == newLog {
			disposition = windows.CREATE_NEW
		}
	}
	// LockFileEx needs read access on an append-only handle.
	access := uint32(windows.GENERIC_READ | (windows.FILE_GENERIC_WRITE &^ windows.FILE_WRITE_DATA))
	h, err := windows.CreateFile(name, access,
		share, nil, disposition, flags, 0)
	if err == windows.ERROR_SHARING_VIOLATION {
		return nil, fmt.Errorf("%w: %w", errBusy, err)
	}
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func lockFile(f *os.File) error {
	// A mandatory lock on log data would also block ordinary readers.
	offset := windows.Overlapped{OffsetHigh: 0x7fffffff}
	err := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &offset)
	if err == windows.ERROR_LOCK_VIOLATION {
		return fmt.Errorf("%w: %w", errBusy, err)
	}
	return err
}

func checkLinks(f *os.File, _ os.FileInfo) error {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info); err != nil {
		return err
	}
	if info.NumberOfLinks != 1 {
		return errLinked
	}
	return nil
}
