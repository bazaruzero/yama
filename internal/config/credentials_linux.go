package config

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

// PasswordImport holds a private, sanitized replacement until the caller
// verifies the saved password. Always defer Close after preparation.
type PasswordImport struct {
	root                         *os.Root
	dir                          *os.File
	original, staged             os.FileInfo
	originalDigest, stagedDigest [sha256.Size]byte
}

var (
	errDirectory = errors.New("settings directory must be owned, writable, searchable and protected against other writers")
	errSettings  = errors.New("settings must be an unchanged, owner-writable regular file without links or other writers")
	errStage     = errors.New("cannot stage private settings for password import")
)

// PreparePasswordImport writes only the sanitized settings beside the original.
func (cfg *AgentConfig) PreparePasswordImport() (*PasswordImport, error) {
	if !cfg.Postgres.InlinePassword {
		return nil, errors.New("password import requires an inline password")
	}
	dir, name := filepath.Split(cfg.Postgres.ConfigFile)
	if dir == "" {
		dir = "."
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errDirectory
	}
	p := &PasswordImport{root: root, originalDigest: cfg.configDigest}
	ready := false
	defer func() {
		if !ready {
			p.Close()
		}
	}()
	p.dir, err = root.Open(".")
	if err != nil || !p.safeDirectory() {
		return nil, errDirectory
	}

	data, info, err := p.read(name, p.originalDigest)
	if err != nil {
		return nil, err
	}
	p.original = info
	doc, err := readPasswordDocument(data)
	if err != nil {
		return nil, err
	}
	clean, err := doc.sanitized(data)
	if err != nil {
		return nil, err
	}

	temp, err := root.OpenFile(".yama-config-"+rand.Text(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, errStage
	}
	p.staged, err = temp.Stat()
	if err != nil || temp.Chmod(0600) != nil {
		temp.Close()
		return nil, errStage
	}
	_, err = temp.Write(clean)
	if err != nil || temp.Sync() != nil {
		temp.Close()
		return nil, errStage
	}
	if temp.Close() != nil {
		return nil, errStage
	}
	p.stagedDigest = sha256.Sum256(clean)
	ready = true
	return p, nil
}

func (p *PasswordImport) safeDirectory() bool {
	path := p.root.Name()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != filepath.Clean(path) {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm()&0722 != 0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return false
	}
	opened, err := p.dir.Stat()
	return err == nil && os.SameFile(info, opened)
}

// Nonblocking open prevents a substituted FIFO from hanging startup.
func (p *PasswordImport) read(name string, digest [sha256.Size]byte) ([]byte, os.FileInfo, error) {
	info, err := p.root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0622 != 0600 {
		return nil, nil, errSettings
	}
	stat := info.Sys().(*syscall.Stat_t)
	if stat.Uid != uint32(os.Geteuid()) || stat.Nlink != 1 {
		return nil, nil, errSettings
	}
	f, err := p.root.OpenFile(name, os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, nil, errSettings
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, nil, errSettings
	}
	data, err := io.ReadAll(f)
	if err != nil || sha256.Sum256(data) != digest {
		return nil, nil, errSettings
	}
	return data, info, nil
}

// Commit rechecks both files and publishes the sanitized settings atomically.
func (p *PasswordImport) Commit() error {
	if p.root == nil || p.staged == nil || !p.safeDirectory() {
		return errDirectory
	}
	_, temp, err := p.read(p.staged.Name(), p.stagedDigest)
	if err != nil || temp.Mode() != 0600 || !os.SameFile(temp, p.staged) {
		return errors.New("staged settings changed before password import")
	}
	_, info, err := p.read(p.original.Name(), p.originalDigest)
	if err != nil || !os.SameFile(info, p.original) || info.Mode() != p.original.Mode() {
		return errSettings
	}
	if p.root.Rename(temp.Name(), info.Name()) != nil {
		return errors.New("cannot publish settings for password import")
	}
	p.staged = nil
	if p.dir.Sync() != nil {
		return errors.New("cannot synchronize settings directory after password import")
	}
	return nil
}

// Close discards this import's unpublished file and releases directory handles.
func (p *PasswordImport) Close() {
	if p.root == nil {
		return
	}
	if p.staged != nil {
		if current, err := p.root.Lstat(p.staged.Name()); err == nil && os.SameFile(p.staged, current) {
			p.root.Remove(p.staged.Name())
		}
	}
	if p.dir != nil {
		p.dir.Close()
	}
	p.root.Close()
	p.root = nil
}
