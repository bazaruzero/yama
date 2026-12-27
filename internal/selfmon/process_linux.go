package selfmon

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func (r *readings) readOS(p *Process) {
	var usage unix.Rusage
	if unix.Getrusage(unix.RUSAGE_SELF, &usage) == nil {
		r.counters["cpu_user"] = uint64(usage.Utime.Nano() / 1000)
		r.counters["cpu_system"] = uint64(usage.Stime.Nano() / 1000)
		r.counters["voluntary"] = uint64(usage.Nvcsw)
		r.counters["involuntary"] = uint64(usage.Nivcsw)
		r.counters["minor_faults"] = uint64(usage.Minflt)
		r.counters["major_faults"] = uint64(usage.Majflt)
	}
	if data, err := os.ReadFile("/proc/self/status"); err == nil {
		r.parseStatus(string(data))
	}
	if data, err := os.ReadFile("/proc/self/io"); err == nil {
		r.parseIO(string(data))
	}
	if stat, err := os.Open("/proc/stat"); err == nil {
		scanner := bufio.NewScanner(stat)
		for scanner.Scan() {
			name, _, _ := strings.Cut(scanner.Text(), " ")
			if name == "cpu" {
				continue
			}
			if !strings.HasPrefix(name, "cpu") {
				break
			}
			if _, err := strconv.ParseUint(name[3:], 10, 32); err == nil {
				r.hostCPUs++
			}
		}
		if scanner.Err() != nil {
			r.hostCPUs = 0
		}
		stat.Close()
	}
	if fd, err := os.Open("/proc/self/fd"); err == nil {
		count := -1 // Exclude the directory descriptor opened for this measurement.
		for {
			names, err := fd.Readdirnames(128)
			count += len(names)
			if err != nil {
				if err == io.EOF && count >= 0 {
					r.values["fd_open"] = float64(count)
				}
				break
			}
		}
		fd.Close()
	}
	var limit unix.Rlimit
	if unix.Getrlimit(unix.RLIMIT_NOFILE, &limit) == nil && limit.Cur != unix.RLIM_INFINITY {
		r.values["fd_limit"] = float64(limit.Cur)
	}
	var stat unix.Statfs_t
	if unix.Statfs(p.dataDir, &stat) == nil && stat.Bsize > 0 && stat.Blocks >= stat.Bfree {
		scale := float64(stat.Bsize) / mib
		used := stat.Blocks - stat.Bfree
		r.values["fs_total"] = float64(stat.Blocks) * scale
		r.values["fs_used"] = float64(used) * scale
		r.values["fs_available"] = float64(stat.Bavail) * scale
		if stat.Blocks > 0 {
			r.values["fs_percent"] = 100 * float64(used) / float64(stat.Blocks)
		}
	}
	if p.cgroupMode == "disabled" {
		r.ioReason = "disabled"
	} else if data, err := os.ReadFile("/proc/self/cgroup"); err == nil {
		r.cgroupIO(os.DirFS("/sys/fs/cgroup"), string(data), p.cgroupMode, os.Getpid())
	}
}

var memoryFields = map[string]string{"VmRSS": "rss", "RssAnon": "anon", "RssFile": "file", "RssShmem": "shared", "VmSwap": "swap"}

func (r *readings) parseStatus(data string) {
	for line := range strings.SplitSeq(data, "\n") {
		field, value, _ := strings.Cut(line, ":")
		key, ok := memoryFields[field]
		if !ok && field != "Threads" {
			continue
		}
		parts := strings.Fields(value)
		if len(parts) == 0 {
			continue
		}
		n, err := strconv.ParseUint(parts[0], 10, 64)
		if err != nil {
			continue
		}
		if field == "Threads" && len(parts) == 1 {
			r.values["threads"] = float64(n)
		} else if ok && len(parts) == 2 && parts[1] == "kB" {
			r.values[key] = float64(n) / 1024
		}
	}
}

var ioFields = map[string]string{"read_bytes": "disk_read", "write_bytes": "disk_write", "cancelled_write_bytes": "disk_cancel", "rchar": "logical_read", "wchar": "logical_write", "syscr": "sys_read", "syscw": "sys_write"}

func (r *readings) parseIO(data string) {
	for line := range strings.SplitSeq(data, "\n") {
		field, value, _ := strings.Cut(line, ":")
		if key, ok := ioFields[field]; ok {
			if n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64); err == nil {
				r.counters[key] = n
			}
		}
	}
}
