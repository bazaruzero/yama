package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestExtensionCatalogErrors(t *testing.T) {
	for _, tc := range []struct {
		db, response, state string
		outage              bool
	}{
		{"", "42501", "42501", false},
		{"", "missing", "", false}, // Missing count row cannot confirm anything.
		{"", "57P01", "57P01", true},
		{"other", "57P01", "57P01", false},
	} {
		t.Run(tc.db+"/"+tc.response, func(t *testing.T) {
			s := loginPeer{setup: func(_ int, _ string, _ []string) string { return tc.response }}
			p := s.open(t, 1, time.Second)
			ctx, cancel := context.WithTimeout(WithDatabase(t.Context(), tc.db), time.Second)
			defer cancel()
			_, release, err := p.AcquireForExtensions(ctx, []string{"secret_extension"})
			if release != nil {
				release()
				t.Error("failed check handed off a session")
			}
			d := Diagnose(err)
			if err == nil || errors.Is(err, ErrMissingExtension) || strings.Contains(err.Error(), "secret") ||
				d.SQLState != tc.state || d.Connection != tc.outage || p.Stat().AcquiredConns() != 0 {
				t.Fatalf("incorrect catalog failure: %v / %+v", err, d)
			}
			if tc.outage {
				checkPoolFailure(t, p, 0, tc.state)
			} else {
				checkPoolHealthy(t, p)
			}
		})
	}
}

func TestExtensionQueryUsesExistingLease(t *testing.T) {
	peer := loginPeer{
		role:  func(int) (bool, string) { return false, "" },
		setup: func(int, string, []string) string { return "" },
		query: func() string { return "42501" },
	}
	p := peer.open(t, 1, time.Second)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	lease, release, _, err := p.AcquireForRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	for _, names := range [][]string{{"one", "two"}, {"one"}} {
		bound, ownRelease, err := p.AcquireForExtensions(lease, names)
		if ownRelease != nil {
			ownRelease()
			t.Fatal("role lease ownership changed")
		}
		if len(names) == 2 {
			if !errors.Is(err, ErrMissingExtension) || p.Stat().AcquiredConns() != 1 {
				t.Fatalf("incomplete guard result or role session released: %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.QueryValue(bound, "SELECT 1"); Diagnose(err).SQLState != "42501" || peer.starts.Load() != 1 {
			t.Fatalf("query missed the session or lost the SQL error: %v", err)
		}
	}
	checkPoolHealthy(t, p)
}
