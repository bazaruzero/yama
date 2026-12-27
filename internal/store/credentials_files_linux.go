package store

import (
	"errors"
	"io"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

var errCredentialPath = errors.New("local password requires a private 0700 agent directory and owned, single-link regular files (key 0400, ciphertext 0600)")

// Pin the directory across validation, staging, rename and verification.
type credentialFiles struct{ *os.Root }

func (files credentialFiles) privateRoot() bool {
	info, err := files.Stat(".")
	if err != nil || info.Mode() != os.ModeDir|0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return false
	}
	current, err := os.Lstat(files.Name())
	return err == nil && os.SameFile(info, current)
}

func credentialMode(name string) os.FileMode {
	if name == passwordKey || name == passwordKey+".tmp" {
		return 0400
	}
	return 0600
}

func safeCredential(info os.FileInfo, name string) bool {
	st := info.Sys().(*syscall.Stat_t)
	return info.Mode() == credentialMode(name) && st.Nlink == 1 && st.Uid == uint32(os.Geteuid())
}

// A nil result without an error means the name is absent, never unreadable.
func (files credentialFiles) inspectFile(name string) (os.FileInfo, error) {
	info, err := files.Lstat(name)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !safeCredential(info, name) {
		return nil, errCredentialPath
	}
	return info, nil
}

func (files credentialFiles) inspect() (bool, error) {
	present := false
	for _, name := range []string{passwordKey, passwordData, passwordKey + ".tmp", passwordData + ".tmp"} {
		info, err := files.inspectFile(name)
		if err != nil {
			return false, err
		}
		present = present || info != nil
	}
	return present, nil
}

func (files credentialFiles) read(name string, limit int) ([]byte, error) {
	info, err := files.inspectFile(name)
	if err != nil || info == nil || info.Size() > int64(limit) {
		return nil, errCredential
	}
	f, err := files.OpenFile(name, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, errCredential
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !safeCredential(opened, name) || !os.SameFile(info, opened) {
		return nil, errCredentialPath
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || len(data) > limit {
		return nil, errCredential
	}
	return data, nil
}

// Only startup under the store lock can create stages. A crash may leave
// one partially written. Never follow it or truncate an existing object.
func (files credentialFiles) clearStages() error {
	for _, name := range []string{passwordKey + ".tmp", passwordData + ".tmp"} {
		info, err := files.inspectFile(name)
		if err != nil {
			return err
		}
		if info != nil && files.Remove(name) != nil {
			return errSaveCredential
		}
	}
	return nil
}

func (files credentialFiles) publish(name string, data []byte) error {
	stage := name + ".tmp"
	f, err := files.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, credentialMode(name))
	if err != nil {
		return errSaveCredential
	}
	// An interrupted stage is deliberately left for a validated retry.
	info, err := f.Stat()
	if err == nil && safeCredential(info, name) {
		_, err = f.Write(data)
		if err == nil {
			err = f.Sync()
		}
	} else {
		err = errCredentialPath
	}
	if f.Close() != nil || err != nil {
		return errSaveCredential
	}
	current, err := files.inspectFile(stage)
	if err != nil || current == nil || !os.SameFile(info, current) || !files.privateRoot() {
		return errCredentialPath
	}
	if _, err := files.inspectFile(name); err != nil {
		return err
	}
	dir, err := files.Open(".")
	if err != nil {
		return errSaveCredential
	}
	defer dir.Close()
	if files.Rename(stage, name) != nil || dir.Sync() != nil {
		return errSaveCredential
	}
	return nil
}
