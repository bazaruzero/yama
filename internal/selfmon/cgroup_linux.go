package selfmon

import (
	"io"
	"io/fs"
	"path"
	"strconv"
	"strings"
)

func (r *readings) cgroupIO(root fs.FS, membership, mode string, pid int) {
	if mode == "disabled" {
		r.ioReason = "disabled"
		return
	}
	for line := range strings.SplitSeq(membership, "\n") {
		dir, ok := strings.CutPrefix(line, "0::/")
		if !ok {
			continue
		}
		if dir == "" {
			dir = "."
		}
		if !fs.ValidPath(dir) {
			return
		}
		if mode != "enabled" && !exclusive(root, dir, pid) {
			r.ioReason = "isolation_unknown"
			return
		}
		data, err := fs.ReadFile(root, path.Join(dir, "io.stat"))
		if err != nil {
			return
		}
		r.group = dir
		r.devices = make(map[string]map[string]uint64, 2)
		for field, key := range map[string]string{"rios": "iops_read", "wios": "iops_write"} {
			devices := make(map[string]uint64)
			if n, ok := ioTotal(string(data), field, devices); ok {
				r.devices[key] = devices
				r.counters[key] = n
			}
		}
		return
	}
}

// io.stat includes descendant groups. Require a non-root leaf and exactly
// our own PID, reading only enough bytes to reject a shared group.
func exclusive(root fs.FS, dir string, pid int) bool {
	if dir == "." {
		return false
	}
	stat, err := fs.ReadFile(root, path.Join(dir, "cgroup.stat"))
	if err != nil || !strings.Contains("\n"+string(stat)+"\n", "\nnr_descendants 0\n") {
		return false
	}
	file, err := root.Open(path.Join(dir, "cgroup.procs"))
	if err != nil {
		return false
	}
	defer file.Close()
	want := strconv.Itoa(pid) + "\n"
	b, err := io.ReadAll(io.LimitReader(file, int64(len(want)+1)))
	return err == nil && string(b) == want
}

// A missing field on even one device makes that direction incomplete.
func ioTotal(data, field string, devices map[string]uint64) (uint64, bool) {
	var total uint64
	seen := false
	for line := range strings.SplitSeq(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		major, minor, _ := strings.Cut(fields[0], ":")
		if _, err := strconv.ParseUint(major, 10, 32); err != nil {
			return 0, false
		}
		if _, err := strconv.ParseUint(minor, 10, 32); err != nil {
			return 0, false
		}
		found := false
		for _, part := range fields[1:] {
			if s, ok := strings.CutPrefix(part, field+"="); ok {
				n, err := strconv.ParseUint(s, 10, 64)
				if err != nil || found || total+n < total {
					return 0, false
				}
				if _, duplicate := devices[fields[0]]; duplicate {
					return 0, false
				}
				devices[fields[0]] = n
				total += n
				found = true
			}
		}
		if !found {
			return 0, false
		}
		seen = true
	}
	return total, seen
}
