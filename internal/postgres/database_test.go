package postgres

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

func TestDatabaseSessionBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	const target = " D'b = c host=elsewhere "
	starts := make(chan string, 8)
	var setups atomic.Int32
	peer := loginPeer{
		database: func(_ int, name string) { starts <- name },
		setup: func(_ int, _ string, params []string) string {
			if !slices.Equal(params, []string{"search_path", "pg_catalog"}) {
				return "22023"
			}
			setups.Add(1)
			return ""
		},
		role:  func(int) (bool, string) { return false, "" },
		query: func() string { return "42501" },
	}
	cfg := peer.listen(t, 2)
	cfg.SessionParams = []config.SessionParam{{Name: "search_path", Value: "pg_catalog"}}
	p, err := Open(ctx, cfg, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	_, release, _, err := p.AcquireForRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	bound, second, role, err := p.AcquireForRole(WithDatabase(ctx, target))
	if err != nil {
		t.Fatal(err)
	}
	defer second()
	if role != config.RoleMaster || p.Stat().AcquiredConns() != 2 {
		t.Fatalf("missing second physical lease or role: %v", role)
	}
	if _, err = p.QueryValue(bound, "SELECT 1"); Diagnose(err).SQLState != "42501" {
		t.Fatal("query did not use the verified lease")
	}
	wait, stop := context.WithTimeout(WithDatabase(ctx, "third"), 25*time.Millisecond)
	defer stop()
	if _, err = p.QueryValue(wait, "SELECT 1"); !errors.Is(err, context.DeadlineExceeded) || peer.starts.Load() != 2 {
		t.Fatalf("third database bypassed limit or timeout: %v", err)
	}
	second()
	for _, name := range []string{target, "third", "metrics"} {
		if _, err = p.QueryValue(WithDatabase(ctx, name), "SELECT 1"); Diagnose(err).SQLState != "42501" {
			t.Fatalf("missing statement response: %+v", Diagnose(err))
		}
	}
	var got []string
	for len(starts) > 0 {
		got = append(got, <-starts)
	}
	if !slices.Equal(got, []string{"metrics", target, "third", "metrics"}) || setups.Load() != 4 {
		t.Fatalf("logins %q, setups %d", got, setups.Load())
	}
	checkPoolHealthy(t, p)
}

func TestDatabaseStartupFailure(t *testing.T) {
	for _, code := range []string{"3D000", "42501", "55000", "57P01", "57P04"} {
		t.Run(code, func(t *testing.T) {
			peer := loginPeer{
				startup: func(n int) string {
					if n == 2 {
						return code
					}
					return ""
				},
				query: func() string { return "42501" },
			}
			p := peer.open(t, 1, time.Second)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			_, _, _, err := p.AcquireForRole(WithDatabase(ctx, "secret target"))
			if d := Diagnose(err); d.Connection || d.SQLState != code || !IsDatabaseError(err) || LoginStatus(err) != 0 || strings.Contains(err.Error(), "secret") {
				t.Errorf("target admission: %+v, status %d", d, LoginStatus(err))
			}
			checkPoolHealthy(t, p)
			for _, name := range []string{"", "secret target"} {
				if _, err := p.QueryValue(WithDatabase(ctx, name), "SELECT 1"); Diagnose(err).SQLState != "42501" || IsDatabaseError(err) {
					t.Fatalf("statement after isolated refusal: %+v", Diagnose(err))
				}
			}
			if peer.starts.Load() != 4 {
				t.Errorf("missing retry or wrong fallback: %d", peer.starts.Load())
			}
		})
	}
}

func TestDatabaseLossDuringExecution(t *testing.T) {
	for _, step := range []string{"role", "prepare", "cursor", "group"} {
		t.Run(step, func(t *testing.T) {
			peer := loginPeer{
				role:  func(int) (bool, string) { return false, "57P01" },
				query: func() string { return "57P01" },
			}
			if step == "cursor" || step == "group" {
				peer.terminal = "57P01"
			}
			p := peer.open(t, 1, time.Second)
			ctx := WithDatabase(t.Context(), "secret target")
			var err error
			switch step {
			case "role":
				_, _, _, err = p.AcquireForRole(ctx)
			case "group":
				_, err = p.QueryGroup(ctx, "SELECT 1", []config.MetricOutput{{Name: "value", Type: "gauge"}})
			default:
				_, err = p.QueryValue(ctx, "SELECT 1")
			}
			if d := Diagnose(err); d.Connection || d.SQLState != "57P01" || !IsDatabaseError(err) || strings.Contains(err.Error(), "secret") {
				t.Errorf("target loss: %+v", d)
			}
			checkPoolHealthy(t, p)
			p.CheckConnection(t.Context())
			checkPoolHealthy(t, p)
			if peer.starts.Load() != 3 {
				t.Errorf("missing anchor reconnection: %d", peer.starts.Load())
			}
		})
	}
}

func TestDatabaseSharedFailures(t *testing.T) {
	for _, tc := range []struct {
		step, code string
		status     int
	}{
		{"auth", "28P01", 77}, {"outage", "57P03", 0}, {"setup", "42501", 78}, {"major", "", 0},
	} {
		t.Run(tc.step, func(t *testing.T) {
			peer := loginPeer{
				startup: func(n int) string {
					if n == 2 && (tc.step == "auth" || tc.step == "outage") {
						return tc.code
					}
					return ""
				},
				setup: func(n int, _ string, _ []string) string {
					if n == 2 && tc.step == "setup" {
						return tc.code
					}
					return ""
				},
				version: func(n int) string {
					if n == 2 && tc.step == "major" {
						return "17.1"
					}
					return "16.1"
				},
			}
			cfg := peer.listen(t, 1)
			cfg.SessionParams = []config.SessionParam{{Name: "search_path", Value: "secret"}}
			p, err := Open(t.Context(), cfg, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			_, err = p.QueryValue(WithDatabase(t.Context(), "secret"), "SELECT 1")
			if err == nil || IsDatabaseError(err) {
				t.Errorf("missed shared failure: %v", err)
			}
			checkPoolFailure(t, p, tc.status, tc.code)
		})
	}
}

func TestDatabaseTerminationDuringSetup(t *testing.T) {
	peer := loginPeer{
		setup: func(n int, _ string, _ []string) string {
			if n == 2 {
				return "57P04"
			}
			return ""
		},
	}
	cfg := peer.listen(t, 1)
	cfg.ConfigFile = "agent.yaml"
	cfg.SessionParams = []config.SessionParam{{Name: "search_path", Value: "secret"}}
	p, err := Open(t.Context(), cfg, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	_, err = p.QueryValue(WithDatabase(t.Context(), "secret"), "SELECT 1")
	d := Diagnose(err)
	if !IsDatabaseError(err) || d.Connection || d.SQLState != "57P04" || d.Field != "" || d.ConfigFile != "" || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "parameter") {
		t.Errorf("expected a job-local termination, got %+v", d)
	}
	checkPoolHealthy(t, p)
}

func TestDatabaseLateRefusal(t *testing.T) {
	for _, code := range []string{"3D000", "28P01"} {
		t.Run(code, func(t *testing.T) {
			delayed := make(chan struct{})
			peer := loginPeer{startup: func(n int) string {
				if n != 2 {
					return ""
				}
				<-delayed
				return code
			}}
			p := peer.open(t, 1, time.Second)
			ctx, cancel := context.WithTimeout(WithDatabase(t.Context(), "other"), 100*time.Millisecond)
			defer cancel()
			_, _, _, err := p.AcquireForRole(ctx)
			close(delayed)
			if !errors.Is(err, context.DeadlineExceeded) || !IsDatabaseError(err) || peer.starts.Load() != 2 {
				t.Errorf("lease did not time out locally: %v", err)
			}
			if code == "28P01" {
				checkPoolFailure(t, p, 77, code)
			} else {
				p.CheckConnection(t.Context())
				checkPoolHealthy(t, p)
			}
		})
	}
}
