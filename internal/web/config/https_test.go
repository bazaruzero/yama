package config

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHTTPSSettings(t *testing.T) {
	t.Setenv("YAMA_WEB_LOG_LEVEL", "")
	t.Chdir(t.TempDir())
	key := filepath.Join(t.TempDir(), "server.key")
	graphs := filepath.Join(t.TempDir(), "graphs.yaml")
	for _, tc := range []struct {
		name, settings string
		files          []string
	}{
		{"plain HTTP", "ui: {}", nil},
		{"server pair", "https: {server_cert: site.pem, server_key: site.key}", []string{"site.pem", "site.key"}},
		{"mixed paths", "https: {server_cert: site.pem, server_key: '" + key + "', ca_cert: issuer.pem}", []string{"site.pem", key, "issuer.pem"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "custom.yaml", tc.settings)
			cfg, err := LoadSystem(path)
			if err != nil {
				t.Fatal(err)
			}
			inputs, err := cfg.LogInputs(path, graphs)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{path, graphs}
			for _, file := range tc.files {
				if file != key {
					file = filepath.Join(filepath.Dir(path), file)
				}
				want = append(want, file)
			}
			slices.Sort(inputs)
			slices.Sort(want)
			if !slices.Equal(inputs, want) {
				t.Fatalf("protected inputs = %v, want %v", inputs, want)
			}
		})
	}

	for _, tc := range []struct{ name, settings, field string }{
		{"misspelled section", "http: {server_cert: secret, server_key: secret}", "unknown field config.http"},
		{"null", "https: null", "https"},
		{"sequence", "https: [secret]", "https"},
		{"scalar", "https: secret", "https"},
		{"empty", "https: {}", "https.server_cert"},
		{"missing certificate", "https: {server_key: secret}", "https.server_cert"},
		{"missing key", "https: {server_cert: secret}", "https.server_key"},
		{"unknown", "https: {client: secret}", "https.client"},
		{"duplicate map", "https: {}\nhttps: {}", "config.https"},
		{"duplicate field", "https: {server_cert: secret, server_cert: secret}", "https.server_cert"},
		{"null key", "https: {server_cert: secret, server_key: null}", "https.server_key"},
		{"blank certificate", "https: {server_cert: ' ', server_key: secret}", "https.server_cert"},
		{"empty key", "https: {server_cert: secret, server_key: ''}", "https.server_key"},
		{"numeric certificate", "https: {server_cert: 1, server_key: secret}", "https.server_cert"},
		{"boolean key", "https: {server_cert: secret, server_key: false}", "https.server_key"},
		{"null CA", "https: {server_cert: secret, server_key: secret, ca_cert: null}", "https.ca_cert"},
		{"blank CA", "https: {server_cert: secret, server_key: secret, ca_cert: '  '}", "https.ca_cert"},
		{"CA map", "https: {server_cert: secret, server_key: secret, ca_cert: {}}", "https.ca_cert"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, "custom.yaml", tc.settings)
			_, err := LoadSystem(path)
			if err == nil || !strings.Contains(err.Error(), "custom.yaml") ||
				!strings.Contains(err.Error(), tc.field) || strings.Contains(err.Error(), "secret") {
				t.Fatalf("want safe diagnostic naming file and %s, got %v", tc.field, err)
			}
		})
	}
}
