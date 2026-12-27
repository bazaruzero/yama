package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type sqlDirectory struct {
	path       string
	configured string
	resolved   string
	root       *os.Root
}

type loadedQuery struct {
	text string
	size int
}

func openSQLDir(path string) (*sqlDirectory, error) {
	// Stat the original path. Cleaning link/.. can select a different directory.
	// OpenRoot can block on a FIFO before it checks the file type.
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("not a directory")
	}
	configured := path
	if !filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		configured = cwd + string(filepath.Separator) + path
	}
	resolved, err := filepath.EvalSymlinks(configured)
	if err != nil {
		return nil, err
	}
	// Keep a path safe for filepath.Join in diagnostics, while accepting the
	// actual configured prefix (never a lexically collapsed parent step).
	display := resolved
	if !strings.Contains("/"+filepath.ToSlash(configured)+"/", "/../") {
		configured = filepath.Clean(configured)
		display = configured
	}
	root, err := os.OpenRoot(path + sqlDirSuffix)
	if err != nil {
		return nil, err
	}
	// Opening a directory alone does not establish search permission.
	opened, err := root.Stat(".")
	if err != nil {
		root.Close()
		return nil, err
	}
	if !os.SameFile(info, opened) {
		root.Close()
		return nil, errors.New("SQL directory changed while opening")
	}
	return &sqlDirectory{path: display, configured: configured, resolved: resolved, root: root}, nil
}

func (d *sqlDirectory) Close() error {
	return d.root.Close()
}

// Keep the raw suffix: cleaning a/../b before checking a could hide an escape.
func (d *sqlDirectory) relativeTarget(target string) (string, error) {
	target = filepath.ToSlash(target)
	for _, base := range []string{d.configured, d.resolved} {
		base = filepath.ToSlash(base)
		if target == base {
			return ".", nil
		}
		if rest, ok := strings.CutPrefix(target, strings.TrimSuffix(base, "/")+"/"); ok {
			return rest, nil
		}
	}
	return "", errors.New("absolute symlink target outside sql_dir")
}

// Resolve links explicitly because os.Root rejects even in-tree absolute links.
// All lookups and the final open still go through the pinned root.
func (d *sqlDirectory) resolve(name string) (string, error) {
	dir := "."
	pending := []string{name}
	links := 0
	for len(pending) > 0 {
		part := pending[0]
		pending = pending[1:]
		switch part {
		case "", ".":
			continue
		case "..":
			if dir == "." {
				return "", errors.New("symlink escapes sql_dir")
			}
			// A lexical parent step alone would bypass search permission on dir.
			if _, err := d.root.Stat(dir + "/."); err != nil {
				return "", err
			}
			dir = filepath.Dir(dir)
			continue
		}
		path := filepath.Join(dir, part)
		info, err := d.root.Lstat(path)
		if err != nil {
			return "", err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			links++
			if links > 40 {
				return "", errors.New("too many symbolic links")
			}
			target, err := d.root.Readlink(path)
			if err != nil {
				return "", err
			}
			if filepath.IsAbs(target) {
				target, err = d.relativeTarget(target)
				if err != nil {
					return "", err
				}
				dir = "."
			}
			pending = append(strings.Split(filepath.ToSlash(target), "/"), pending...)
		case info.IsDir():
			dir = path
		case len(pending) > 0:
			return "", fmt.Errorf("%q is not a directory", path)
		case info.Mode().IsRegular():
			return path, nil
		default:
			return "", errors.New("not a regular file")
		}
	}
	return "", errors.New("expected a regular file, got a directory")
}

func (d *sqlDirectory) read(name string) (loadedQuery, error) {
	path, err := d.resolve(name)
	if err != nil {
		return loadedQuery{}, err
	}
	f, err := d.root.OpenFile(path, sqlOpenFlags, 0)
	if err != nil {
		return loadedQuery{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return loadedQuery{}, err
	}
	if !info.Mode().IsRegular() {
		return loadedQuery{}, errors.New("not a regular file")
	}
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return loadedQuery{}, err
	}
	if len(data) > limit {
		return loadedQuery{}, fmt.Errorf("SQL file exceeds %d bytes", limit)
	}
	payload := bytes.TrimPrefix(data, []byte("\ufeff"))
	if !utf8.Valid(payload) {
		return loadedQuery{}, errors.New("SQL file is not valid UTF-8")
	}
	if len(bytes.TrimSpace(payload)) == 0 {
		return loadedQuery{}, errors.New("SQL file is empty or whitespace only")
	}
	return loadedQuery{text: string(payload), size: len(data)}, nil
}
