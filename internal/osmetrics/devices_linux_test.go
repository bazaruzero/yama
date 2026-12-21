package osmetrics

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

const netHeader = "Inter-|   Receive                                                |  Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n"

func netRows(body string, names ...string) string {
	var rows strings.Builder
	rows.WriteString(netHeader)
	for _, name := range names {
		fmt.Fprintf(&rows, "%6s: %s\n", name, body)
	}
	return rows.String()
}

const netZero = "0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0"
const netBusy = "2000 400 6 8 0 0 0 0 4096 1000 10 4 0 0 0 0"

func TestNetworkDefaultAndExplicit(t *testing.T) {
	names := strings.Fields("lo docker0 veth123 cni0 flannel.1 br-AbcDef012345 bond0 bond0.1 br-xyz tun0 local")
	for _, tc := range []struct{ explicit, expected []string }{
		{nil, []string{"bond0", "bond0.1", "br-xyz", "tun0", "local"}},
		{[]string{"lo", "docker0", "Tun0", "absent"}, []string{"lo", "docker0"}},
	} {
		s, f := setup(config.OSMetricsConfig{Network: true, NetworkInterfaces: tc.explicit})
		f.put("proc/net/dev", netRows(netZero, names...))
		b := s.Sample(t.Context(), start, true, true)
		if len(frame(t, b, "network").Families["network.traffic"]) != 0 || len(b.Failed) != 0 {
			t.Fatal(b)
		}
		f.put("proc/net/dev", netRows(netBusy, names...))
		b = s.Sample(t.Context(), start.Add(2*time.Second), true, false)
		fam := frame(t, b, "network").Families
		if len(fam["network.traffic"]) != 2*len(tc.expected) || len(fam["network.packets"]) != 2*len(tc.expected) || len(fam["network.errors_drops"]) != 4*len(tc.expected) || len(b.Failed) != 0 {
			t.Fatal(b)
		}
		for _, name := range tc.expected {
			checkValue(t, fam["network.traffic"], name+" IN", 1000)
			checkValue(t, fam["network.traffic"], name+" OUT", 2048)
			checkValue(t, fam["network.packets"], name+" IN", 200)
			checkValue(t, fam["network.packets"], name+" OUT", 500)
			for suffix, want := range map[string]float64{" RX Errors": 3, " RX Drops": 4, " TX Errors": 5, " TX Drops": 2} {
				checkValue(t, fam["network.errors_drops"], name+suffix, want)
			}
		}
	}
}

func TestNetworkHotplugPartialAndReset(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{Network: true})
	run := func(second int, body string) map[string]float64 {
		f.put("proc/net/dev", body)
		b := s.Sample(t.Context(), start.Add(time.Duration(second)*time.Second), true, false)
		if (len(b.Failed) > 0) != (second == 1) {
			t.Fatal(b)
		}
		return frame(t, b, "network").Families["network.traffic"]
	}
	run(0, netRows(netBusy, "eth0", "eth1"))
	v := run(1, netRows("0 1 2 3 0 0 0 0 bad 0 0 0", "eth0"))
	checkGap(t, v, "eth0 IN")
	checkGap(t, v, "eth0 OUT")
	v = run(2, netRows(netBusy, "eth0", "eth1"))
	checkValue(t, v, "eth0 IN", 2000)
	checkGap(t, v, "eth0 OUT")
	checkGap(t, v, "eth1 IN")
	v = run(3, netRows(netBusy, "eth0", "eth1"))
	checkValue(t, v, "eth0 OUT", 0)
	checkValue(t, v, "eth1 IN", 0)
	f.put("sys/class/net/eth0/ifindex", "23\n")
	v = run(4, netRows(netBusy, "eth0", "eth1"))
	checkGap(t, v, "eth0 IN")
	checkValue(t, v, "eth1 IN", 0)
}

const diskZero = "0 0 0 0 0 0 0 0 0 0 0"
const diskBusy = "20 0 80 30 0 0 0 0 0 500 0 0 0 0 0"

func diskRow(major, minor int, name, stats string) string {
	return fmt.Sprintf(" %d %d %s %s\n", major, minor, name, stats)
}

func TestDeviceTopologyAndDiskRates(t *testing.T) {
	names := strings.Fields("nvme0n1 nvme0n1p1 md0 vda dm-0 sr0 loop0 ram0 zram0 unclassified")
	for _, tc := range []struct{ explicit, expected []string }{
		{nil, []string{"nvme0n1", "md0", "vda", "vg_pg-data (dm-0)"}},
		{[]string{"nvme0n1p1", "dm-0", "vg_pg-data", "unclassified", "loop0", "VDA"}, []string{"nvme0n1p1", "vg_pg-data (dm-0)", "unclassified", "loop0"}},
		{[]string{"vg_pg-data"}, []string{"vg_pg-data (dm-0)"}},
	} {
		s, f := setup(config.OSMetricsConfig{IO: true, IODevices: tc.explicit})
		var first, next string
		for n, name := range names {
			kind := "disk"
			if name == "nvme0n1p1" {
				kind = "partition"
			}
			if name != "unclassified" {
				f.put(fmt.Sprintf("sys/dev/block/259:%d/uevent", n), "DEVNAME="+name+"\nDEVTYPE="+kind+"\n")
			}
			first += diskRow(259, n, name, diskZero)
			next += diskRow(259, n, name, diskBusy)
		}
		f.put("sys/dev/block/259:4/dm/name", "vg_pg-data\n")
		f.put("proc/diskstats", first)
		b := s.Sample(t.Context(), start, true, true)
		if len(frame(t, b, "io").Families["io.iops"]) != 0 {
			t.Fatal(b)
		}
		f.put("proc/diskstats", next)
		b = s.Sample(t.Context(), start.Add(2*time.Second), true, false)
		fam := frame(t, b, "io").Families
		if len(fam["io.utilization"]) != len(tc.expected) || len(fam["io.iops"]) != len(tc.expected)*2 || len(fam["io.latency"]) != len(tc.expected) {
			t.Fatal(b)
		}
		for _, name := range tc.expected {
			checkValue(t, fam["io.iops"], name+" Read", 10)
			checkValue(t, fam["io.iops"], name+" Write", 0)
			checkValue(t, fam["io.latency"], name+" Read", 1.5)
			checkGap(t, fam["io.latency"], name+" Write")
			checkValue(t, fam["io.traffic"], name+" Read", 20480)
			checkValue(t, fam["io.traffic"], name+" Write", 0)
			checkValue(t, fam["io.utilization"], name, 25)
		}
		if f.opens["sys/dev/block/259:4/dm/name"] != 1 {
			t.Fatal("mapper metadata not cached")
		}
	}
}

func TestDiskReplacementAndPartialCounters(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{IO: true, IODevices: []string{"dm-0", "vda"}})
	f.put("sys/dev/block/253:0/dm/name", "data\n")
	run := func(second, minor int, stats string) map[string]map[string]float64 {
		f.put("proc/diskstats", diskRow(253, 0, "dm-0", stats)+diskRow(254, minor, "vda", diskBusy))
		b := s.Sample(t.Context(), start.Add(time.Duration(second)*time.Second), true, false)
		if (len(b.Failed) > 0) != (second == 1) {
			t.Fatal(b)
		}
		return frame(t, b, "io").Families
	}
	run(0, 0, diskBusy)
	v := run(1, 0, "1 0 bad 32 4 0 8 5 0 502 0")
	checkGap(t, v["io.iops"], "data (dm-0) Read")
	checkGap(t, v["io.latency"], "data (dm-0) Read")
	checkValue(t, v["io.iops"], "data (dm-0) Write", 4)
	checkValue(t, v["io.latency"], "data (dm-0) Write", 1.25)
	checkValue(t, v["io.traffic"], "data (dm-0) Write", 4096)
	v = run(2, 1, diskBusy)
	checkGap(t, v["io.iops"], "vda Read")
	checkValue(t, v["io.iops"], "data (dm-0) Read", 19)
	checkGap(t, v["io.traffic"], "data (dm-0) Read")
	f.put("sys/dev/block/253:0/dm/name", "other\n")
	v = run(62, 1, diskBusy)
	checkGap(t, v["io.iops"], "other (dm-0) Read")
	checkGap(t, v["io.iops"], "data (dm-0) Read")
	checkValue(t, v["io.iops"], "vda Read", 0)
	v = run(63, 1, diskBusy)
	checkValue(t, v["io.iops"], "other (dm-0) Read", 0)
	f.put("sys/dev/block/253:0/dm/uuid", "replacement")
	v = run(123, 1, diskBusy)
	checkGap(t, v["io.iops"], "other (dm-0) Read")
	checkValue(t, v["io.iops"], "vda Read", 0)
}

func TestDiskTopologyRefreshWithoutPerformanceTick(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{IO: true})
	f.put("sys/dev/block/253:0/dm/name", "old\n")
	f.put("sys/dev/block/253:0/uevent", "DEVTYPE=disk\n")
	f.put("proc/diskstats", diskRow(253, 0, "dm-0", diskZero))
	s.Sample(t.Context(), start, true, true)
	f.put("sys/dev/block/253:0/dm/name", "replacement\n")
	b := s.Sample(t.Context(), start.Add(time.Minute), false, true)
	if len(b.Frames) != 0 || f.opens["sys/dev/block/253:0/dm/name"] != 2 {
		t.Fatal("minute refresh should update metadata only")
	}
	f.put("sys/dev/block/253:0/dm/name", "old\n")
	s.Sample(t.Context(), start.Add(2*time.Minute), false, true)
	f.put("proc/diskstats", diskRow(253, 0, "dm-0", diskBusy))
	b = s.Sample(t.Context(), start.Add(121*time.Second), true, false)
	checkGap(t, frame(t, b, "io").Families["io.iops"], "old (dm-0) Read")
}

func TestDiskRefreshInvalidatesOnlyResetOrMissing(t *testing.T) {
	for _, tc := range []struct{ name, minute, final string }{
		{"reset", "1 0 200 120 100 0 100 100 0 100 0", "120 0 220 150 120 0 120 120 0 120 0"},
		{"missing", "bad 0 200 120 100 0 100 100 0 100 0", "120 0 220 150 120 0 120 120 0 120 0"},
		{"after_refresh", "140 0 200 120 100 0 100 100 0 100 0", "120 0 220 150 120 0 120 120 0 120 0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := setup(config.OSMetricsConfig{IO: true, IODevices: []string{"vda", "vdb"}})
			run := func(seconds int, performance bool, a, b string) Batch {
				f.put("proc/diskstats", diskRow(8, 0, "vda", a)+diskRow(8, 1, "vdb", b))
				return s.Sample(t.Context(), start.Add(time.Duration(seconds)*time.Second), performance, true)
			}
			run(0, true, "100 0 100 100 0 0 0 0 0 0 0", diskZero)
			b := run(60, false, tc.minute, "20 0 40 30 0 0 0 0 0 500 0")
			if len(b.Frames) > 0 {
				t.Fatal("unexpected rate on refresh")
			}
			if (b.Failed["io"] != "") != (tc.name == "missing") {
				t.Fatal(b.Failed)
			}
			v := frame(t, run(120, true, tc.final, "120 0 240 240 0 0 0 0 0 600 0"), "io").Families
			checkGap(t, v["io.iops"], "vda Read")
			checkGap(t, v["io.latency"], "vda Read")
			checkValue(t, v["io.traffic"], "vda Read", 512)
			checkValue(t, v["io.iops"], "vda Write", 1)
			checkValue(t, v["io.iops"], "vdb Read", 1)
			checkValue(t, v["io.latency"], "vdb Read", 2)
		})
	}
}

func TestDeviceMixedOversizedRows(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{IO: true, IODevices: []string{"vda", "vdb"}, Network: true})
	run := func(second int, netA, netB, diskA, diskB string) Batch {
		f.put("proc/net/dev", netRows(netA, "eth0")+netRows(netB, "eth1"))
		f.put("proc/diskstats", diskRow(8, 0, "vda", diskA)+diskRow(8, 1, "vdb", diskB))
		return s.Sample(t.Context(), start.Add(time.Duration(second)*time.Second), true, false)
	}
	huge := strings.Repeat("0 ", 50000)
	run(0, netZero, netZero, diskZero, diskZero)
	b := run(1, huge, netBusy, huge, diskBusy)
	if b.Failed["network"] != "limit" || b.Failed["io"] != "limit" {
		t.Fatal(b.Failed)
	}
	checkValue(t, frame(t, b, "network").Families["network.traffic"], "eth1 IN", 2000)
	checkValue(t, frame(t, b, "io").Families["io.iops"], "vdb Read", 20)
	b = run(2, netBusy, netBusy, diskBusy, diskBusy)
	checkGap(t, frame(t, b, "network").Families["network.traffic"], "eth0 IN")
	checkGap(t, frame(t, b, "io").Families["io.iops"], "vda Read")
	checkValue(t, frame(t, b, "network").Families["network.traffic"], "eth1 IN", 0)
	checkValue(t, frame(t, b, "io").Families["io.iops"], "vdb Read", 0)
}

func TestDeviceSingleRowBound(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{Network: true})
	f.put("proc/net/dev", netRows(strings.Repeat("0 ", 50000), "eth0"))
	if b := s.Sample(t.Context(), start, true, true); b.Failed["network"] != "limit" {
		t.Fatal("unbounded token list")
	}
}

func TestDeviceLimitsAndIsolation(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{Network: true, IO: true, IODevices: []string{"sda"}})
	f.put("proc/diskstats", diskRow(8, 0, "sda", diskZero))
	var names []string
	for i := range 129 {
		names = append(names, fmt.Sprintf("eth%d", i))
	}
	for n, body := range []string{netRows(netZero, names...), strings.Repeat("\n", 70000), strings.Repeat("x", 5<<20), netRows(netZero, strings.Repeat("x", 300))} {
		f.put("proc/net/dev", body)
		b := s.Sample(t.Context(), start.Add(time.Duration(n)*time.Second), true, false)
		if b.Failed["network"] == "" || len(b.Failed) != 1 || len(frame(t, b, "network").Families["network.traffic"]) != 0 {
			t.Fatal(b.Failed)
		}
		if n > 0 {
			checkValue(t, frame(t, b, "io").Families["io.utilization"], "sda", 0)
		}
	}
	delete(f.MapFS, "proc/diskstats")
	b := s.Sample(t.Context(), start.Add(10*time.Second), true, false)
	if b.Failed["io"] != "unavailable" {
		t.Fatal(b.Failed)
	}
	f.put("proc/diskstats", diskRow(8, 0, "sda", diskBusy))
	b = s.Sample(t.Context(), start.Add(11*time.Second), true, false)
	checkGap(t, frame(t, b, "io").Families["io.iops"], "sda Read")
}

func TestDeviceCancellationDuringCycle(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{HostInfo: true, IO: true, Network: true})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s.fs = cancelFS{fixture: f, cancel: cancel}
	b := s.Sample(ctx, start, true, true)
	if len(b.Frames)+len(b.Info)+len(b.Failed) != 0 || f.opens["proc/diskstats"]+f.opens["proc/net/dev"] != 0 {
		t.Fatal(b, f.opens)
	}
}

type cancelFS struct {
	*fixture
	cancel context.CancelFunc
}

func (f cancelFS) Open(path string) (fs.File, error) {
	file, err := f.fixture.Open(path)
	if path == hostnameFile {
		f.cancel()
	}
	return file, err
}

type slowFS struct {
	*fixture
	slowPath string
}

func (f slowFS) Open(path string) (fs.File, error) {
	if path == f.slowPath {
		time.Sleep(2 * time.Second)
	}
	return f.fixture.Open(path)
}

func TestDiskTimeoutPreservesResolvedHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, f := setup(config.OSMetricsConfig{Network: true, IO: true, IODevices: []string{"vda"}})
		f.put("proc/net/dev", netRows(netZero, "eth0"))
		f.put("proc/diskstats", diskRow(8, 0, "vda", diskZero))
		first := s.Sample(t.Context(), time.Now(), true, true)
		s.fs = slowFS{f, "proc/diskstats"}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		b := s.Sample(ctx, time.Now(), true, false)
		if b.Host != first.Host || b.Failed["io"] != "timeout" || len(b.Failed) != 1 || len(b.Info)+len(b.Frames) != 0 {
			t.Errorf("incomplete sample %v", b)
		}
		s.fs = f
		f.put("proc/diskstats", diskRow(8, 0, "vda", diskBusy))
		f.put("proc/net/dev", netRows(netBusy, "eth0"))
		b = s.Sample(t.Context(), time.Now(), true, false)
		checkGap(t, frame(t, b, "io").Families["io.iops"], "vda Read")
		checkValue(t, frame(t, b, "network").Families["network.traffic"], "eth0 IN", 1000)
	})
}

func TestRefreshTimeoutKeepsUndueCounters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, f := setup(config.OSMetricsConfig{HostInfo: true, Memory: true, Network: true})
		f.put("proc/net/dev", netRows(netZero, "eth0"))
		f.put("proc/meminfo", "MemTotal: 8192 kB\n")
		s.Sample(t.Context(), time.Now(), true, true)
		s.fs = slowFS{f, "proc/meminfo"}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		b := s.Sample(ctx, time.Now(), false, true)
		if b.Failed["host_info"] != "timeout" || len(b.Failed) != 1 || len(b.Info)+len(b.Frames) != 0 {
			t.Errorf("refresh timeout %v", b)
		}
		s.fs = f
		f.put("proc/net/dev", netRows(netBusy, "eth0"))
		b = s.Sample(t.Context(), time.Now(), true, false)
		if b.Info["host.memory"].Value != 8388608 {
			t.Error("missed information retry")
		}
		checkValue(t, frame(t, b, "network").Families["network.traffic"], "eth0 IN", 1000)
	})
}

func TestDiskTimeoutKeepsEarlierFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, f := setup(config.OSMetricsConfig{Network: true, IO: true})
		// proc/net/dev is unavailable before the disk read stalls.
		s.fs = slowFS{f, "proc/diskstats"}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		b := s.Sample(ctx, time.Now(), true, true)
		if b.Failed["network"] != "unavailable" || b.Failed["io"] != "timeout" || len(b.Failed) != 2 || len(b.Frames) != 0 {
			t.Errorf("failures after timeout: %v", b.Failed)
		}
	})
}

func TestRefreshTimeoutKeepsUntouchedBaselines(t *testing.T) {
	for _, path := range []string{"etc/os-release", "proc/stat", "proc/meminfo"} {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s, f := setup(config.OSMetricsConfig{HostInfo: true, CPU: true, IO: true, IODevices: []string{"vda"}})
				f.put("proc/stat", "cpu 0 0 0 0 0 0 0 0\n"+processors)
				f.put("proc/loadavg", "1 1 1\n")
				f.put("proc/diskstats", diskRow(8, 0, "vda", diskZero))
				s.Sample(t.Context(), time.Now(), true, true)
				s.fs = slowFS{f, path}
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				b := s.Sample(ctx, time.Now(), false, true)
				if b.Failed["host_info"] != "timeout" {
					t.Fatal(b.Failed)
				}
				s.fs = f
				f.put("proc/stat", "cpu 1 0 0 3 0 0 0 0\n"+processors)
				f.put("proc/diskstats", diskRow(8, 0, "vda", diskBusy))
				b = s.Sample(t.Context(), time.Now(), true, false)
				if path == "proc/stat" {
					checkGap(t, frame(t, b, "cpu").Values, "cpu.user")
				} else {
					checkValue(t, frame(t, b, "cpu").Values, "cpu.user", 25)
				}
				checkValue(t, frame(t, b, "io").Families["io.iops"], "vda Read", 10)
			})
		})
	}
}
