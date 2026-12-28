//go:build sandbox

// Package sandbox tests the Linux launcher in disposable directories.
package sandbox

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func write(t *testing.T, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(name, data, 0600); err != nil {
		t.Fatal(err)
	}
}

// Copy only the launcher. Keep build, process control and database tools
// off PATH and record any attempt to enter the normal startup sequence.
func isolate(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("Linux sandbox")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("requires Bash")
	}
	if version, err := exec.Command("openssl", "version").Output(); err != nil || !bytes.HasPrefix(version, []byte("OpenSSL 3.")) {
		t.Skip("requires OpenSSL 3")
	}
	script := read(t, "run.sh")
	bin := t.TempDir()
	for _, name := range []string{"bash", "dirname", "openssl", "mkdir", "chmod", "stat", "mktemp", "rm", "rmdir", "mv", "grep", "cmp", "flock"} {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Skipf("requires %s", name)
		}
		if err := os.Symlink(path, filepath.Join(bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"make", "pkill", "kill", "killall", "nohup", "psql"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho blocked > blocked\nexit 1\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(t.TempDir())
	write(t, "run.sh", script)
	write(t, "guard", []byte("enable -n kill\ntrap wait EXIT\n"))
	t.Setenv("PATH", bin)
	t.Setenv("CDPATH", "")
}

func prepare(t *testing.T, host string, ok bool) {
	t.Helper()
	cmd := exec.Command("bash", "run.sh", "--certs-only")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "CDPATH=" + os.Getenv("CDPATH"), "BASH_ENV=./guard", "YAMA_WEB_HOST=" + host}
	out, err := cmd.CombinedOutput()
	if _, blocked := os.Stat("blocked"); !os.IsNotExist(blocked) {
		t.Fatal("launcher attempted build, process control or database access")
	}
	if bytes.Contains(out, []byte("PRIVATE")) {
		t.Fatal("launcher disclosed private input")
	}
	if (err == nil) != ok {
		t.Fatalf("certificate preparation: %v, want success=%t", err, ok)
	}
}

func pair(t *testing.T, name string) tls.Certificate {
	t.Helper()
	p, err := tls.LoadX509KeyPair("tls/"+name+".crt", "tls/"+name+".key")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestIgnoreCDPATH(t *testing.T) {
	isolate(t)
	base := t.TempDir()
	decoy := filepath.Join(base, "tls")
	if err := os.Mkdir(decoy, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(decoy, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CDPATH", base)
	prepare(t, "", true)
	if info, err := os.Stat(decoy); err != nil || info.Mode().Perm() != 0755 {
		t.Error("launcher changed permissions outside the sandbox")
	}
	if entries, err := os.ReadDir(decoy); err != nil || len(entries) != 0 {
		t.Error("launcher wrote files outside the sandbox")
	}
	pair(t, "ca")
	pair(t, "server")
}

func TestCertificates(t *testing.T) {
	isolate(t)
	prepare(t, "", true)
	ca := pair(t, "ca").Leaf
	if !ca.IsCA || ca.CheckSignatureFrom(ca) != nil {
		t.Fatal("expected a self-signed CA")
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	for _, host := range []string{"", "dev.example.test", "192.0.2.50"} {
		prepare(t, host, true)
		server := pair(t, "server").Leaf
		if len(ca.SubjectKeyId) == 0 || !bytes.Equal(ca.SubjectKeyId, server.AuthorityKeyId) {
			t.Fatal("missing or mismatched issuer key identifiers")
		}
		if server.IsCA || !slices.Contains(server.ExtKeyUsage, x509.ExtKeyUsageServerAuth) || time.Until(server.NotAfter) <= 7*24*time.Hour {
			t.Fatal("expected a server leaf valid beyond the renewal window")
		}
		for _, name := range []string{"localhost", "127.0.0.1", "::1", host} {
			if _, err := server.Verify(x509.VerifyOptions{DNSName: name, Roots: roots}); err != nil {
				t.Fatal(err)
			}
		}
		for _, file := range []string{"tls", "tls/ca.key", "tls/server.key"} {
			if info, err := os.Stat(file); err != nil || info.Mode().Perm()&0077 != 0 {
				t.Fatalf("%s must be owner-only", file)
			}
		}
		prepare(t, host, true)
		if !ca.Equal(pair(t, "ca").Leaf) || !server.Equal(pair(t, "server").Leaf) {
			t.Fatal("replaced valid issuer or server certificate")
		}
	}
	prepare(t, "127.0.0.1", true)
	if pair(t, "server").Leaf.VerifyHostname("192.0.2.50") == nil {
		t.Fatal("kept stale SAN when reverting to loopback")
	}
}

func TestRepairServer(t *testing.T) {
	isolate(t)
	prepare(t, "", true)
	ca := pair(t, "ca")
	for _, damage := range []string{"missing", "mismatched", "expiring", "client only", "wrong names", "malformed"} {
		t.Run(damage, func(t *testing.T) {
			server := pair(t, "server").Leaf
			switch damage {
			case "missing":
				if err := os.Remove("tls/server.crt"); err != nil {
					t.Fatal(err)
				}
			case "mismatched":
				write(t, "tls/server.key", read(t, "tls/ca.key"))
			case "malformed":
				write(t, "tls/server.crt", append(read(t, "tls/server.crt"), "PRIVATE garbage"...))
			default:
				switch damage {
				case "expiring":
					server.NotAfter = time.Now().Add(6 * 24 * time.Hour)
				case "client only":
					server.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
				case "wrong names":
					server.IPAddresses = nil
				}
				der, err := x509.CreateCertificate(rand.Reader, server, ca.Leaf, server.PublicKey, ca.PrivateKey)
				if err != nil {
					t.Fatal(err)
				}
				write(t, "tls/server.crt", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
			}
			prepare(t, "", true)
			leaf := pair(t, "server").Leaf
			if leaf.CheckSignatureFrom(ca.Leaf) != nil || leaf.VerifyHostname("::1") != nil ||
				time.Until(leaf.NotAfter) <= 7*24*time.Hour || !slices.Contains(leaf.ExtKeyUsage, x509.ExtKeyUsageServerAuth) ||
				!bytes.Equal(read(t, "tls/server.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leaf.Raw})) {
				t.Fatal("did not repair server certificate with original issuer")
			}
		})
	}
}

func TestRejectBrokenIssuer(t *testing.T) {
	isolate(t)
	prepare(t, "", true)
	cert, key := read(t, "tls/ca.crt"), read(t, "tls/ca.key")
	for _, bad := range [][]byte{nil, []byte("PRIVATE"), read(t, "tls/server.key"), append(key, "PRIVATE garbage"...)} {
		if err := os.Remove("tls/ca.key"); err != nil {
			t.Fatal(err)
		}
		if bad != nil {
			write(t, "tls/ca.key", bad)
		}
		prepare(t, "", false)
		if !bytes.Equal(cert, read(t, "tls/ca.crt")) || bad != nil && !bytes.Equal(bad, read(t, "tls/ca.key")) {
			t.Fatal("replaced damaged issuer")
		}
		write(t, "tls/ca.key", key)
	}
	if err := os.Remove("tls/ca.crt"); err != nil {
		t.Fatal(err)
	}
	prepare(t, "", false)
	write(t, "tls/ca.crt", read(t, "tls/server.crt"))
	write(t, "tls/ca.key", read(t, "tls/server.key"))
	prepare(t, "", false)
	for _, file := range []string{"tls/ca.crt", "tls/ca.key"} {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	prepare(t, "", false)
}

func TestRejectUnsafeHost(t *testing.T) {
	isolate(t)
	for _, host := range []string{"a,DNS:PRIVATE", "a\nIP:1.2.3.4", "bad..name", "-bad", "999.1.2.3", "10.0.00.1", "a:443", strings.Repeat("a", 64)} {
		prepare(t, host, false)
	}
}
