package source_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/source"
)

func TestSourceIdentity(t *testing.T) {
	// Independently hashed the documented v1 byte framing for db01:5432/postgres.
	const defaultID = "87871cbe05fc5a3bce3e4b2b50e3ce294378834c82cc25489e4564aaaf5eafdb"
	for _, fields := range []string{"", "  port: 5432\n  database: postgres\n"} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte("postgres:\n  host: db01\n  user: monitor\n"+fields), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.LoadAgent(path)
		if err != nil {
			t.Fatal(err)
		}
		desc, err := source.New(cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.Database)
		if err != nil {
			t.Fatal(err)
		}
		want := source.Descriptor{ID: defaultID, Host: "db01", Port: 5432, Database: "postgres"}
		if desc != want {
			t.Errorf("descriptor = %+v, want %+v", desc, want)
		}
	}

	tests := []struct {
		name, host, database string
		port                 int
	}{
		{"host", "db02", "postgres", 5432},
		{"port", "db01", "postgres", 5433},
		{"database", "db01", "reporting", 5432},
		{"host case", "DB01", "postgres", 5432},
		{"database case", "db01", "Postgres", 5432},
		{"unicode", "déb.local", "观察", 5432},
		{"unicode spelling", "de\u0301b.local", "观察", 5432},
		{"IPv6 compressed", "::1", "postgres", 5432},
		{"IPv6 expanded", "0:0:0:0:0:0:0:1", "postgres", 5432},
		{"delimiter in database", "db01", "west:5432/postgres", 5432},
		{"delimiter in host", "db01:5432/west", "postgres", 5432},
	}
	seen := map[string]string{defaultID: "default target"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc, err := source.New(tt.host, tt.port, tt.database)
			if err != nil {
				t.Fatal(err)
			}
			if desc.Host != tt.host || desc.Port != tt.port || desc.Database != tt.database {
				t.Errorf("descriptor changed tuple: %+v", desc)
			}
			if other, ok := seen[desc.ID]; ok {
				t.Errorf("source ID collides with %s: %s", other, desc.ID)
			}
			seen[desc.ID] = tt.name
			if !source.ValidID(desc.ID) {
				t.Errorf("invalid wire ID: %q", desc.ID)
			}
			if err := desc.Validate(); err != nil {
				t.Fatalf("validate: %v", err)
			}
			desc.Database += "!"
			if err := desc.Validate(); err == nil {
				t.Error("accepted descriptor with a changed database and original ID")
			}
		})
	}
}

func TestSourceValidation(t *testing.T) {
	for _, tt := range []struct {
		host, database string
		port           int
	}{
		{"", "postgres", 5432},
		{"db01", "", 5432},
		{"db01", "postgres", 0},
		{"db01", "postgres", 65536},
		{"db01\x00", "postgres", 5432},
		{"db01", "bad\xff", 5432},
	} {
		if _, err := source.New(tt.host, tt.port, tt.database); err == nil {
			t.Errorf("accepted invalid source (%q, %d, %q)", tt.host, tt.port, tt.database)
		}
	}
	for _, id := range []string{"", strings.Repeat("a", 63), strings.Repeat("A", 64), strings.Repeat("g", 64)} {
		if source.ValidID(id) {
			t.Errorf("accepted invalid source ID %q", id)
		}
	}
}
