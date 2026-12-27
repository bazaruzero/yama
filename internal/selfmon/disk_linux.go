package selfmon

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/sys/unix"
)

// DiskUsage reports the agent's allocation in MiB, including its segments.
func DiskUsage(ctx context.Context, dir string) (map[string]float64, error) {
	sizes, err := measureDisk(ctx, dir, 0)
	if err != nil {
		return nil, err
	}
	usage := make(map[string]float64, len(sizes))
	for name, n := range sizes {
		usage[name] = float64(n) / mib
	}
	return usage, nil
}

// AllocatedBytes uses the same blocks as the disk chart. A managed root
// must still be a directory at the time of the housekeeping decision.
func AllocatedBytes(ctx context.Context, dir string) (int64, error) {
	sizes, err := measureDisk(ctx, dir, unix.O_NOFOLLOW)
	return sizes["size"], err
}

type inode struct{ dev, ino uint64 }

func measureDisk(ctx context.Context, dir string, flags int) (map[string]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d, err := os.OpenFile(dir, os.O_RDONLY|unix.O_DIRECTORY|flags, 0)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	usage := map[string]int64{"lsm": 0, "vlog": 0, "memtable_wal": 0, "badger_other": 0, "size": 0}
	if err := scanFiles(ctx, d, 0, usage, make(map[inode]bool)); err != nil {
		return nil, err
	}
	return usage, nil
}

// Descend only through segments/<20-digit generation>. Open each level
// relative to its parent descriptor so a concurrent symlink cannot redirect it.
func scanFiles(ctx context.Context, d *os.File, depth int, usage map[string]int64, seen map[inode]bool) error {
	fd := int(d.Fd())
	for {
		names, err := d.Readdirnames(128)
		if err != nil && err != io.EOF {
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err == io.EOF {
			return nil
		}
		for _, name := range names {
			if err := ctx.Err(); err != nil {
				return err
			}
			if depth == 0 && IsCredentialFile(name) {
				continue
			}
			var st unix.Stat_t
			if err := unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
				return err
			}
			if st.Mode&unix.S_IFMT == unix.S_IFDIR && isStoreDirectory(depth, name) {
				sub, err := unix.Openat(fd, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
				if err != nil {
					return err
				}
				child := os.NewFile(uintptr(sub), name)
				err = scanFiles(ctx, child, depth+1, usage, seen)
				child.Close()
				if err != nil {
					return err
				}
				continue
			}
			if depth == 1 || st.Mode&unix.S_IFMT != unix.S_IFREG {
				continue
			}
			if st.Nlink > 1 {
				key := inode{uint64(st.Dev), uint64(st.Ino)}
				if seen[key] {
					continue
				}
				seen[key] = true
			}
			category := "badger_other"
			switch filepath.Ext(name) {
			case ".sst":
				category = "lsm"
			case ".vlog":
				category = "vlog"
			case ".mem":
				category = "memtable_wal"
			}
			// Linux reports st_blocks in 512-byte units, including for sparse files.
			allocated := st.Blocks * 512
			usage[category] += allocated
			usage["size"] += allocated
		}
	}
}

// IsCredentialFile identifies the reserved agent-root files outside Badger.
func IsCredentialFile(name string) bool {
	switch name {
	case ".pg.k", ".pg.e", ".pg.k.tmp", ".pg.e.tmp":
		return true
	}
	return false
}

func isStoreDirectory(depth int, name string) bool {
	if depth == 0 {
		return name == "segments"
	}
	if depth != 1 || len(name) != 20 {
		return false
	}
	_, err := strconv.ParseUint(name, 10, 64)
	return err == nil
}
