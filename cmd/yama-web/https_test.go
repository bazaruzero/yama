package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type testIdentity struct {
	cert            *x509.Certificate
	key             ed25519.PrivateKey
	certPEM, keyPEM string
}

func issueIdentity(t *testing.T, name string, issuer *testIdentity, usage x509.ExtKeyUsage, offset time.Duration) *testIdentity {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Add(offset)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: "PRIVATE-" + name},
		NotBefore:    now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		BasicConstraintsValid: true, IsCA: usage == 0,
	}
	if template.IsCA {
		template.KeyUsage = x509.KeyUsageCertSign
	} else {
		template.ExtKeyUsage = []x509.ExtKeyUsage{usage}
		template.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
	}
	if issuer == nil {
		issuer = &testIdentity{cert: template, key: key}
	}
	der, err := x509.CreateCertificate(rand.Reader, template, issuer.cert, pub, issuer.key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return &testIdentity{cert, key,
		string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})),
	}
}

func TestHTTPSStartup(t *testing.T) {
	root := issueIdentity(t, "root", nil, 0, 0)
	issuer := issueIdentity(t, "intermediate", root, 0, 0)
	server := issueIdentity(t, "server", issuer, x509.ExtKeyUsageServerAuth, 0)
	expired := issueIdentity(t, "expired", issuer, x509.ExtKeyUsageServerAuth, -2*time.Hour)
	future := issueIdentity(t, "future", issuer, x509.ExtKeyUsageServerAuth, 2*time.Hour)
	client := issueIdentity(t, "client", root, x509.ExtKeyUsageClientAuth, 0)
	other := issueIdentity(t, "other", nil, 0, 0)
	chain, key, ca := server.certPEM+issuer.certPEM, server.keyPEM, root.certPEM
	bad := "-----BEGIN CERTIFICATE-----\nUFJJVkFURQ==\n-----END CERTIFICATE-----\n"
	owner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	for _, tc := range []struct{ name, cert, key, ca, field string }{
		{"complete chain", chain, key, ca, ""},
		{"key with surrounding whitespace", chain, " \r\n\t" + key + " \r\n", ca, ""},
		{"client checks trust", chain, key, "", ""},
		{"missing certificate", "", key, "", "https.server_cert"},
		{"missing key", chain, "", "", "https.server_key"},
		{"missing CA", chain, key, "missing", "https.ca_cert"},
		{"bad certificate", "PRIVATE", key, "", "https.server_cert"},
		{"bad key", chain, "PRIVATE", "", "https.server_key"},
		{"key with truncated second block", chain, key + "-----BEGIN PRIVATE KEY-----\nPRIVATE", "", "https.server_key"},
		{"key with leading junk", chain, "PRIVATE\n" + key, "", "https.server_key"},
		{"key after broken block", chain, "-----BEGIN PRIVATE KEY-----\nPRIVATE\n" + key, "", "https.server_key"},
		{"key after certificate", chain, server.certPEM + key, "", "https.server_key"},
		{"key with extra key", chain, key + other.keyPEM, "", "https.server_key"},
		{"key with trailing junk", chain, key + "PRIVATE", "", "https.server_key"},
		{"bad CA", chain, key, "PRIVATE", "https.ca_cert"},
		{"bad intermediate", server.certPEM + bad, key, "", "https.server_cert"},
		{"indented intermediate", server.certPEM + " " + issuer.certPEM, key, ca, "https.server_cert"},
		{"indented leaf with issuer key", " " + chain, issuer.keyPEM, ca, "https.server_cert"},
		{"broken PEM", chain + "-----BEGIN CERTIFICATE-----\nPRIVATE", key, "", "https.server_cert"},
		{"broken CA bundle", chain, key, ca + bad, "https.ca_cert"},
		{"wrong key", chain, other.keyPEM, "", "https.server_key"},
		{"expired", expired.certPEM, expired.keyPEM, "", "https.server_cert"},
		{"future", future.certPEM, future.keyPEM, "", "https.server_cert"},
		{"client use only", client.certPEM, client.keyPEM, ca, "https.server_cert"},
		{"client use without CA", client.certPEM, client.keyPEM, "", "https.server_cert"},
		{"CA as server", ca, root.keyPEM, ca, "https.server_cert"},
		{"CA without issuer check", ca, root.keyPEM, "", "https.server_cert"},
		{"incomplete chain", server.certPEM, key, ca, "https.ca_cert"},
		{"unrelated issuer", chain, key, other.certPEM, "https.ca_cert"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if tc.cert != "" {
				writeFile(t, "PRIVATE.pem", tc.cert)
			}
			if tc.key != "" {
				writeFile(t, "PRIVATE.key", tc.key)
			}
			settings := dashboard + "https:\n  server_cert: PRIVATE.pem\n  server_key: PRIVATE.key\n"
			if tc.ca != "" {
				settings += "  ca_cert: PRIVATE.ca\n"
				if tc.ca != "missing" {
					writeFile(t, "PRIVATE.ca", tc.ca)
				}
			}
			if tc.name == "unrelated issuer" {
				// A bind error must never mask a TLS validation failure.
				settings = strings.Replace(settings, "127.0.0.1:0", owner.Addr().String(), 1)
			}
			writeFile(t, "graphs.yaml", "graphs: []")
			for _, format := range []string{"text", "json"} {
				for _, level := range []string{"error", "info", "debug"} {
					t.Setenv("YAMA_WEB_LOG_LEVEL", level)
					writeFile(t, "custom.yaml", settings+"log: {format: "+format+"}")
					ctx, cancel := context.WithCancel(t.Context())
					cancel()
					var output bytes.Buffer
					status := run(ctx, "custom.yaml", "graphs.yaml", &output)
					got := output.String()
					for _, secret := range []string{"PRIVATE", "-----BEGIN", "tls:", "x509:", "asn1:", strings.Split(key, "\n")[1]} {
						if strings.Contains(got, secret) {
							t.Fatal("exposed a private input or raw diagnostic")
						}
					}
					if tc.field == "" {
						if status != 0 || strings.Contains(got, "ready") != (level != "error") {
							t.Fatalf("%s/%s status=%d logs=%s", format, level, status, got)
						}
						continue
					}
					if status != 1 || strings.Count(got, "startup_failed") != 1 || strings.Contains(got, "ready") ||
						!strings.Contains(got, tc.field) || level == "error" && strings.Count(got, "\n") != 1 {
						t.Fatalf("%s/%s want failure naming %s before readiness, status=%d logs=%s", format, level, tc.field, status, got)
					}
					lines := strings.Split(strings.TrimSpace(got), "\n")
					failure := lines[len(lines)-1]
					if format == "json" {
						var rec struct {
							Event, Component, Level string
							ConfigFile              string `json:"config_file"`
						}
						if json.Unmarshal([]byte(failure), &rec) != nil || rec.Event != "startup_failed" ||
							rec.Component != "config" || rec.Level != "ERROR" || rec.ConfigFile != "custom.yaml" {
							t.Fatalf("missing failure context: %s", failure)
						}
					} else if !strings.Contains(failure, "component=config ") || !strings.Contains(failure, "level=ERROR ") ||
						!strings.Contains(failure, "config_file=custom.yaml") {
						t.Fatalf("missing failure context: %s", failure)
					}
				}
			}
		})
	}
}

func TestHTTPSLogConflicts(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	for _, tc := range []struct {
		cert, key, ca string
		rotate        bool
	}{
		{"yama-web-ops-2026-12-15-1.log", "key", "ca", false},
		{"cert", ".yama-web-ops.yama-lock", "ca", true},
		{"cert", "PRIVATE.key", "ca", true},
		{"cert", "key", ".yama-web-ops.yama-start", true},
	} {
		t.Run(tc.cert+"-"+tc.key+"-"+tc.ca, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFile(t, "webui.yaml", dashboard+fmt.Sprintf("https: {server_cert: %s, server_key: %s, ca_cert: %s}\nlog: {output: file, dir: ., rotation: {enabled: %t}}", tc.cert, tc.key, tc.ca, tc.rotate))
			for _, file := range []string{tc.cert, tc.key, tc.ca} {
				writeFile(t, file, "PRIVATE")
			}
			if tc.key == "PRIVATE.key" {
				if err := os.Link(tc.key, ".yama-web-ops.yama-lock"); err != nil {
					t.Fatal(err)
				}
			}
			var stderr bytes.Buffer
			ctx, stop := context.WithCancel(t.Context())
			stop()
			if run(ctx, "webui.yaml", "graphs.yaml", &stderr) != 1 || !strings.Contains(stderr.String(), "event=logging_failed ") ||
				!strings.Contains(stderr.String(), "conflicts with input") || strings.Contains(stderr.String(), "PRIVATE") {
				t.Fatal("expected a log conflict without disclosure of the protected input")
			}
			for _, file := range []string{tc.cert, tc.key, tc.ca} {
				if readFile(t, file) != "PRIVATE" {
					t.Fatal("log writer modified a protected file")
				}
			}
		})
	}
}

func TestHTTPSArchiveProtection(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "info")
	t.Chdir(t.TempDir())
	root := issueIdentity(t, "root", nil, 0, 0)
	server := issueIdentity(t, "server", root, x509.ExtKeyUsageServerAuth, 0)
	const prefix = "yama-web-ops-2000-01-01-"
	const key, archive, control = prefix + "2.log", prefix + "3.log", prefix + "4.log"
	writeFile(t, key, server.keyPEM)
	writeFile(t, archive, "closed log")
	writeFile(t, archive+".gz", server.certPEM)
	writeFile(t, control, "ordinary archive")
	writeFile(t, "webui.yaml", dashboard+
		"https: {server_cert: "+archive+".gz, server_key: "+key+"}\n"+
		"log: {output: file, dir: ., rotation: {enabled: true, compress: true}}")
	writeFile(t, "graphs.yaml", "graphs: []")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stderr bytes.Buffer
	if status := run(ctx, "webui.yaml", "graphs.yaml", &stderr); status != 0 || stderr.Len() != 0 {
		t.Fatalf("archive name prevented HTTPS startup or shutdown, status=%d", status)
	}
	active, err := filepath.Glob("yama-web-ops-*-1.log")
	if err != nil || len(active) != 1 {
		t.Fatalf("expected a separate active log, got %v, %v", active, err)
	}
	got := readFile(t, active[0])
	if !strings.Contains(got, "scheme=https ") || !strings.Contains(got, "event=shutdown_completed ") ||
		strings.Contains(got, "level=ERROR") {
		t.Fatal("expected successful HTTPS startup, maintenance and shutdown")
	}
	if _, err := os.Stat(control + ".gz"); err != nil {
		t.Fatalf("ordinary archive was not compressed: %v", err)
	}
	if readFile(t, key) != server.keyPEM || readFile(t, archive+".gz") != server.certPEM || readFile(t, archive) != "closed log" {
		t.Fatal("archive maintenance changed a TLS input or its colliding archive")
	}
	if _, err := os.Stat(key + ".gz"); !os.IsNotExist(err) {
		t.Fatal("archive maintenance published a compressed copy of the private key")
	}
}

func TestHTTPSUnrelatedLogConflict(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "error")
	t.Chdir(t.TempDir())
	const graph = ".yama-web-ops.yama-lock"
	writeFile(t, graph, "graphs: []")
	for _, settings := range []string{"", "https: {server_cert: ops, server_key: lock}"} {
		writeFile(t, "webui.yaml", dashboard+"log: {output: file, dir: .}\n"+settings)
		var output bytes.Buffer
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if run(ctx, "webui.yaml", graph, &output) != 1 || !strings.Contains(output.String(), graph) ||
			!strings.Contains(output.String(), "event=logging_failed ") {
			t.Fatalf("expected the unrelated graph path to remain visible: %s", &output)
		}
	}
}

type readySink struct {
	bytes.Buffer
	ready chan string
}

func (s *readySink) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("ready")) {
		s.ready <- string(p)
	}
	return s.Buffer.Write(p)
}

func TestHTTPSLifecycle(t *testing.T) {
	root := issueIdentity(t, "root", nil, 0, 0)
	issuer := issueIdentity(t, "intermediate", root, 0, 0)
	server := issueIdentity(t, "server", issuer, x509.ExtKeyUsageServerAuth, 0)
	roots := x509.NewCertPool()
	roots.AddCert(root.cert)
	for _, tc := range []struct{ scheme, format, level string }{
		{"http", "text", "info"}, {"http", "json", "debug"},
		{"https", "text", "debug"}, {"https", "json", "info"},
	} {
		t.Run(tc.scheme+"/"+tc.format, func(t *testing.T) {
			t.Setenv("YAMA_WEB_LOG_LEVEL", tc.level)
			dir := t.TempDir()
			config := filepath.Join(dir, "dashboard.yaml")
			graphs := filepath.Join(dir, "graphs.yaml")
			settings := "ui: {name: ops, listen: '127.0.0.1:0'}\nagents: {local: {host: 127.0.0.1, port: 1, timeout: 100ms}}\nlog: {format: " + tc.format + "}\n"
			if tc.scheme == "https" {
				settings += "https: {server_cert: PRIVATE.pem, server_key: PRIVATE.key, ca_cert: PRIVATE.ca}\n"
				writeFile(t, filepath.Join(dir, "PRIVATE.pem"), server.certPEM+issuer.certPEM)
				writeFile(t, filepath.Join(dir, "PRIVATE.key"), server.keyPEM)
				writeFile(t, filepath.Join(dir, "PRIVATE.ca"), root.certPEM)
			}
			writeFile(t, config, settings)
			writeFile(t, graphs, "graphs: []")
			sink := &readySink{ready: make(chan string, 1)}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			done := make(chan struct{})
			var status int
			go func() {
				defer close(done)
				status = run(ctx, config, graphs, sink)
			}()
			defer func() {
				cancel()
				<-done
			}()
			var address string
			select {
			case line := <-sink.ready:
				if tc.format == "json" {
					var rec struct{ Event, Level, Address, Scheme string }
					if json.Unmarshal([]byte(line), &rec) != nil || rec.Event != "ready" || rec.Level != "INFO" || rec.Scheme != tc.scheme {
						t.Errorf("unexpected ready event: %s", line)
					}
					address = rec.Address
				} else {
					if !strings.Contains(line, "level=INFO ") || !strings.Contains(line, "scheme="+tc.scheme+" ") {
						t.Errorf("unexpected ready event: %s", line)
					}
					_, tail, _ := strings.Cut(line, "address=")
					address, _, _ = strings.Cut(tail, " ")
				}
			case <-done:
				t.Fatalf("dashboard exited before readiness, status=%d", status)
			}
			transport := &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{RootCAs: roots, MaxVersion: tls.VersionTLS12}}
			client := &http.Client{Transport: transport, Timeout: 2 * time.Second}
			get := func(path, marker string) {
				t.Helper()
				resp, err := client.Get(tc.scheme + "://" + address + path)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				body, err := io.ReadAll(resp.Body)
				if err != nil || resp.StatusCode != http.StatusOK || len(body) == 0 || !bytes.Contains(body, []byte(marker)) {
					t.Fatalf("GET %s status=%d bytes=%d err=%v", path, resp.StatusCode, len(body), err)
				}
				if tc.scheme == "https" && (resp.TLS == nil || len(resp.TLS.PeerCertificates) != 2 || len(resp.TLS.VerifiedChains) == 0) {
					t.Fatal("expected a verified leaf and intermediate")
				}
			}
			get("/", `id="directory"`)
			get("/agents/local/", `id="dashboard"`)
			get("/static/app.css", "")
			if tc.scheme == "https" {
				resp, err := client.Get("http://" + address + "/")
				if err == nil {
					body, readErr := io.ReadAll(resp.Body)
					resp.Body.Close()
					if readErr != nil || resp.StatusCode < 400 || bytes.Contains(body, []byte("directory")) {
						t.Fatalf("plaintext status=%d bytes=%d err=%v", resp.StatusCode, len(body), readErr)
					}
				}
				legacy := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS11, MaxVersion: tls.VersionTLS11}
				conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 2 * time.Second}, "tcp", address, legacy)
				if err == nil {
					conn.Close()
					t.Fatal("accepted TLS 1.1")
				}
				get("/", `id="directory"`)
			}
			cancel()
			<-done
			got := sink.String()
			if status != 0 || ctx.Err() != context.Canceled || !strings.Contains(got, "shutdown_completed") ||
				strings.Contains(got, "PRIVATE") || strings.Contains(got, "tls:") || strings.Contains(got, "TLS handshake") {
				t.Fatalf("unexpected shutdown or diagnostics, status=%d", status)
			}
			if tc.scheme == "https" && (!strings.Contains(got, "server_error") || !strings.Contains(got, "ERROR")) {
				t.Fatal("missing sanitized handshake error")
			}
		})
	}
}
