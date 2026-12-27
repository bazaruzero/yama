package osmetrics

import (
	"context"
	"io/fs"
	"net/netip"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

type fixture struct {
	fstest.MapFS
	opens map[string]int
}

func (f *fixture) Open(name string) (fs.File, error) {
	f.opens[name]++
	return f.MapFS.Open(name)
}
func (f *fixture) put(path, body string) {
	f.MapFS[path] = &fstest.MapFile{Data: []byte(body)}
}

var start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("local", 3600))

const hostnameFile = "proc/sys/kernel/hostname"

func setup(cfg config.OSMetricsConfig) (*Sampler, *fixture) {
	f := &fixture{fstest.MapFS{}, map[string]int{}}
	f.put(hostnameFile, "DB.Example.\n")
	s := NewSampler(cfg)
	s.fs = f
	s.addresses = func(ctx context.Context) ([]netip.Addr, error) { return nil, fs.ErrPermission }
	return s, f
}

func TestHostLocalIdentity(t *testing.T) {
	if !Supported() {
		t.Fatal("expected Linux support")
	}
	s, f := setup(config.OSMetricsConfig{Network: true})
	sample := func(refresh bool) Identity {
		b := s.Sample(t.Context(), start, false, refresh)
		if len(b.Info)+len(b.Frames) != 0 {
			t.Fatal("unexpected host info or frames")
		}
		return b.Host
	}
	qualified := sample(false)
	if qualified.Name != "db.example" || qualified.Kind != "fqdn" || len(qualified.ID) != 64 || f.opens["etc/hosts"] != 0 {
		t.Fatal(qualified)
	}
	f.put(hostnameFile, "Db.\n")
	short := sample(false)
	if short.Name != "db" || short.Kind != "short" || short.ID == "" || short.ID == qualified.ID {
		t.Fatal(short)
	}
	rows := strings.Repeat("# comment\n", 250) + "bad other.local db\n127.0.0.1 localhost.localdomain db\n::1 db2.local db1 # db\n192.0.2.1 DB.EXAMPLE. db2 DB\n::1 db.example db\n"
	f.put("etc/hosts", rows)
	if sample(false) != short || sample(true) != qualified {
		t.Fatal("refresh did not promote short name")
	}
	f.put("etc/hosts", rows+"192.0.2.2 db.other db\n")
	if sample(true) != short {
		t.Fatal("ambiguous alias")
	}
	f.put("etc/hosts", "::1 db.example db\n")
	if sample(true) != qualified {
		t.Fatal("failed to reopen original history")
	}
	for _, name := range []string{"\n", "(none)", "..", "a..b", "-host", "db_.local", "127.0.0.1", "bad name", strings.Repeat("x", 64)} {
		f.put(hostnameFile, name)
		b := s.Sample(t.Context(), start, true, true)
		if b.Host.ID != "" || len(b.Frames) != 0 || b.Failed["identity"] == "" {
			t.Errorf("%q accepted: %+v", name, b)
		}
	}
	delete(f.MapFS, hostnameFile)
	if sample(true).ID != "" {
		t.Fatal("absent name")
	}
	f.put(hostnameFile, "db")
	if sample(false) != qualified {
		t.Fatal("recovery")
	}
}

func TestHostInfo(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{HostInfo: true, NetworkInterfaces: []string{"lo"}})
	f.put("proc/sys/kernel/osrelease", "6.9-custom\n")
	f.put("etc/os-release", "NAME=Example\nVERSION=1\nPRETTY_NAME=\"Example Linux 1\"\n")
	f.put("proc/stat", "cpu 10 0 100 1 0 0 0 0\ncpu0 0 0 0 0\ncpu2 0 0 0 0\nbtime 1609459200\n")
	f.put("proc/meminfo", "MemTotal:  16777216 kB\n")
	var ips []netip.Addr
	for _, ip := range strings.Fields("::1 192.0.2.1 127.0.0.1 fe80::1%eth1 192.0.2.1 fe80::1%eth0") {
		ips = append(ips, netip.MustParseAddr(ip))
	}
	s.addresses = func(context.Context) ([]netip.Addr, error) { return ips, nil }
	b := s.Sample(t.Context(), start, false, false)
	want := map[string]Field{
		"host.fqdn": {Text: "db.example"}, "host.ip_addresses": {Text: "127.0.0.1, 192.0.2.1, ::1, fe80::1%eth0, fe80::1%eth1"},
		"host.os": {Text: "Example Linux 1"}, "host.kernel": {Text: "6.9-custom"}, "host.boot_time": {Text: "2021-01-01T00:00:00Z"},
		"host.cpu": {Value: 2}, "host.memory": {Value: 16 << 30},
	}
	if b.Timestamp != start.UTC() || !reflect.DeepEqual(b.Info, want) || len(b.Failed) != 0 {
		t.Fatalf("%+v", b)
	}
	ips[0], ips[1] = ips[1], ips[0]
	if len(s.Sample(t.Context(), start, true, false).Info) > 0 || f.opens["proc/stat"] != 1 {
		t.Fatal("premature info refresh")
	}
	if b = s.Sample(t.Context(), start.Add(time.Minute), false, true); !reflect.DeepEqual(b.Info, want) {
		t.Fatal(b.Info)
	}
	delete(f.MapFS, "etc/os-release")
	f.put("usr/lib/os-release", "NAME='Other OS'\nVERSION_ID=2\n")
	f.put(hostnameFile, "new")
	if b = s.Sample(t.Context(), start, false, false); b.Info["host.os"].Text != "Other OS 2" || b.Info["host.fqdn"].Text != "new" {
		t.Fatal(b.Info)
	}
}

func TestHostPartialAndBounded(t *testing.T) {
	s, f := setup(config.OSMetricsConfig{HostInfo: true})
	first := s.Sample(t.Context(), start, false, true)
	if len(first.Info) != 1 || first.Failed["host_info"] == "" || first.Info["host.fqdn"].Text != "db.example" {
		t.Fatal(first)
	}
	f.put("proc/stat", "btime 0\ncpuX 5 1\n")
	f.put("proc/meminfo", "MemTotal: 1 MB\n")
	f.put("etc/os-release", "PRETTY_NAME=\"unterminated\n")
	f.put("proc/sys/kernel/osrelease", strings.Repeat("x", 5<<20))
	b := s.Sample(t.Context(), start, false, true)
	if len(b.Info) != 1 || b.Host != first.Host || b.Failed["host_info"] == "" {
		t.Fatal("invalid or missing data must not replace prior observations")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	calls := f.opens[hostnameFile]
	if b = s.Sample(ctx, start, true, true); len(b.Failed)+len(b.Info)+len(b.Frames) != 0 || f.opens[hostnameFile] != calls {
		t.Fatal("cancelled sample")
	}
	off, offFiles := setup(config.OSMetricsConfig{})
	off.Sample(t.Context(), start, true, true)
	if len(offFiles.opens) != 0 {
		t.Fatal("read when disabled")
	}
}
