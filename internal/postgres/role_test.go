package postgres

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

func TestRoleOnPhysicalSessions(t *testing.T) {
	var checks atomic.Int32
	peer := loginPeer{
		role:  func(n int) (bool, string) { return n > 1 || checks.Add(1) > 1, "" },
		query: func() string { return "42501" },
	}
	p := peer.open(t, 2, time.Second)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for _, want := range []config.MetricRole{config.RoleMaster, config.RoleReplica} {
		got, release, err := p.CheckRole(ctx)
		acquired := p.Stat().AcquiredConns()
		if release != nil {
			release()
		}
		if err != nil || got != want {
			t.Fatalf("cycle check = %q, %v; want %q", got, err, want)
		}
		if acquired != 1 {
			t.Fatal("checked session reusable before dispatch received the role")
		}
	}
	first, release, got, err := p.AcquireForRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if got != "" || checks.Load() != 2 {
		t.Fatalf("reused session checked again: %q", got)
	}
	_, release2, got, err := p.AcquireForRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release2()
	if got != config.RoleReplica {
		t.Fatalf("new session role = %q", got)
	}
	if _, err := p.QueryText(first, "select local"); Diagnose(err).SQLState != "42501" {
		t.Fatalf("typed query did not reach the leased session with the pool full: %+v", Diagnose(err))
	}
}

func TestFailedRoleLeaseReleasesSession(t *testing.T) {
	var checks atomic.Int32
	peer := loginPeer{role: func(int) (bool, string) {
		if checks.Add(1) == 1 {
			return false, "42501"
		}
		return false, ""
	}}
	p := peer.open(t, 1, time.Second)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	_, _, _, err := p.AcquireForRole(ctx)
	if Diagnose(err).SQLState != "42501" || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unsafe or missing role error: %+v", Diagnose(err))
	}
	checkPoolHealthy(t, p)
	_, release, got, err := p.AcquireForRole(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if got != config.RoleMaster || checks.Load() != 2 {
		t.Fatalf("failed role read marked session checked: %q", got)
	}
	wait, stop := context.WithCancel(ctx)
	stop()
	if _, release, err := p.CheckRole(wait); release != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("waiting check ignored cancellation: %v", err)
	}
}

func TestRoleReadSignalsSourceLoss(t *testing.T) {
	peer := loginPeer{role: func(int) (bool, string) { return false, "57P01" }}
	p := peer.open(t, 1, time.Second)
	_, release, err := p.CheckRole(t.Context())
	if release != nil {
		release()
	}
	if !Diagnose(err).Connection {
		t.Fatalf("missing outage: %+v", Diagnose(err))
	}
	checkPoolFailure(t, p, 0, "57P01")
}
