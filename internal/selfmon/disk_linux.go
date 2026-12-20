package selfmon

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// DiskUsage returns allocated MiB for direct regular files in the Badger directory.
func DiskUsage(ctx context.Context, dir string) (map[string]float64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	d, err := os.OpenFile(dir, os.O_RDONLY|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	fd := int(d.Fd())
	usage := map[string]float64{"lsm": 0, "vlog": 0, "memtable_wal": 0, "badger_other": 0, "size": 0}
	type inode struct{ dev, ino uint64 }
	seen := make(map[inode]bool)
	for {
		names, err := d.Readdirnames(128)
		if err != nil && err != io.EOF {
			return nil, err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err == io.EOF {
			return usage, nil
		}
		for _, name := range names {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			var st unix.Stat_t
			if err := unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
				return nil, err
			}
			if st.Mode&unix.S_IFMT != unix.S_IFREG {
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
			allocated := float64(st.Blocks) * 512 / mib
			usage[category] += allocated
			usage["size"] += allocated
		}
	}
}
