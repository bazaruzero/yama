package osmetrics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Normalize ASCII host labels without a resolver or Unicode case folding.
func hostName(raw string) string {
	raw = strings.TrimSuffix(raw, ".")
	if len(raw) == 0 || len(raw) > 253 {
		return ""
	}
	for part := range strings.SplitSeq(raw, ".") {
		if len(part) == 0 || len(part) > 63 || part[0] == '-' || part[len(part)-1] == '-' {
			return ""
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return ""
			}
		}
	}
	if _, err := netip.ParseAddr(raw); err == nil {
		return ""
	}
	return strings.ToLower(raw)
}

func (c *cycle) identify(refresh bool) Identity {
	raw, err := c.read("proc/sys/kernel/hostname", 256)
	name := hostName(strings.TrimSuffix(raw, "\n"))
	if name == "" {
		c.fail("identity", err)
		return Identity{}
	}
	if !refresh && c.kernelName == name && c.host.ID != "" {
		return c.host
	}
	c.kernelName = name
	kind := "fqdn"
	if !strings.Contains(name, ".") {
		if canonical := c.lookupAlias(name); canonical != "" {
			name = canonical
		} else {
			kind = "short"
		}
	}
	sum := sha256.Sum256([]byte("yama:os-host:v1\x00" + kind + "\x00" + name))
	return Identity{ID: hex.EncodeToString(sum[:]), Name: name, Kind: kind}
}

func (c *cycle) lookupAlias(name string) string {
	if name == "localhost" {
		return ""
	}
	body, err := c.read("etc/hosts", maxFile)
	if err != nil {
		return ""
	}
	var found string
	for line := range strings.Lines(body) {
		if c.ctx.Err() != nil {
			return ""
		}
		line, _, _ = strings.Cut(line, "#")
		// An unexamined hosts record could make a candidate ambiguous.
		if len(line) > maxLine {
			return ""
		}
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		if addr, err := netip.ParseAddr(f[0]); err != nil || addr.Zone() != "" {
			continue
		}
		canonical := hostName(f[1])
		if !strings.Contains(canonical, ".") || strings.HasPrefix(canonical, "localhost.") || strings.HasSuffix(canonical, ".localhost") {
			continue
		}
		for _, alias := range f[2:] {
			if c.ctx.Err() != nil {
				return ""
			}
			if hostName(alias) != name {
				continue
			}
			if found != "" && found != canonical {
				return ""
			}
			found = canonical
			break
		}
	}
	return found
}

func localAddresses(ctx context.Context) ([]netip.Addr, error) {
	links, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	if len(links) > 4096 {
		return nil, errLimit
	}
	var addrs []netip.Addr
	for _, link := range links {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		list, err := link.Addrs()
		if err != nil {
			return nil, err
		}
		if len(list)+len(addrs) > 4096 {
			return nil, errLimit
		}
		for _, item := range list {
			netIP, ok := item.(*net.IPNet)
			if !ok {
				continue
			}
			addr, ok := netip.AddrFromSlice(netIP.IP)
			if !ok {
				continue
			}
			addr = addr.Unmap()
			if addr.Is6() && addr.IsLinkLocalUnicast() {
				addr = addr.WithZone(link.Name)
			}
			addrs = append(addrs, addr)
		}
	}
	return addrs, nil
}

func addressesText(ips []netip.Addr) string {
	slices.SortFunc(ips, netip.Addr.Compare)
	var parts []string
	for _, ip := range slices.Compact(ips) {
		if ip.IsValid() {
			parts = append(parts, ip.String())
		}
	}
	return strings.Join(parts, ", ")
}

func validText(value string) bool {
	return len(value) > 0 && utf8.ValidString(value) && strings.IndexFunc(value, unicode.IsControl) < 0 && strings.TrimSpace(value) == value
}

func distribution(ctx context.Context, body string) string {
	values := make(map[string]string)
	for line := range strings.Lines(body) {
		if ctx.Err() != nil {
			return ""
		}
		key, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || !(key == "PRETTY_NAME" || key == "NAME" || key == "VERSION" || key == "VERSION_ID") {
			continue
		}
		if strings.HasPrefix(v, "\"") {
			decoded, err := strconv.Unquote(v)
			if err != nil {
				continue
			}
			v = decoded
		} else if strings.HasPrefix(v, "'") {
			if len(v) < 2 || !strings.HasSuffix(v, "'") {
				continue
			}
			v = v[1 : len(v)-1]
		}
		if validText(v) {
			values[key] = v
		}
	}
	if pretty := values["PRETTY_NAME"]; pretty != "" {
		return pretty
	}
	if values["NAME"] == "" {
		return ""
	}
	version := values["VERSION"]
	if version == "" {
		version = values["VERSION_ID"]
	}
	return strings.TrimSpace(values["NAME"] + " " + version)
}

func (c *cycle) hostInfo() {
	text := func(name, value string, err error) {
		if err != nil || !validText(value) {
			c.fail("host_info", err)
			return
		}
		c.Info[name] = Field{Text: value}
	}
	if c.ctx.Err() != nil {
		return
	}
	ips, err := c.addresses(c.ctx)
	text("host.ip_addresses", addressesText(ips), err)
	osRelease, err := c.read("etc/os-release", 64<<10)
	if errors.Is(err, fs.ErrNotExist) {
		osRelease, err = c.read("usr/lib/os-release", 64<<10)
	}
	text("host.os", distribution(c.ctx, osRelease), err)
	kernel, err := c.read("proc/sys/kernel/osrelease", 256)
	text("host.kernel", strings.TrimSuffix(kernel, "\n"), err)
}
