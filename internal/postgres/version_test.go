package postgres

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

func TestVersionFromStartup(t *testing.T) {
	for value, want := range map[string]int{
		"16.2 (Debian 16.2-1)": 16, "17": 17, "18.0": 18,
		"": 0, "-17": 0, "0.3": 0, "secret": 0, "9999999999999999999999.1": 0,
	} {
		peer := loginPeer{version: func(int) string { return value }}
		p := peer.open(t, 1, time.Second)
		if got := p.MajorVersion(); got != want {
			t.Errorf("major for %q = %d, want %d", value, got, want)
		}
		checkPoolHealthy(t, p)
	}
}

func TestVersionChangeRequiresNewPeriod(t *testing.T) {
	for _, next := range []string{"16.6", "17.1 (secret)", ""} {
		t.Run(next, func(t *testing.T) {
			peer := loginPeer{version: func(n int) string {
				if n == 1 {
					return "16.3"
				}
				return next
			}}
			p := peer.open(t, 2, time.Second)
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			first, err := p.pool.Acquire(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer first.Release()
			second, err := p.pool.Acquire(ctx)
			if err == nil {
				second.Release()
			}
			if next == "16.6" {
				if err != nil {
					t.Fatal(err)
				}
				checkPoolHealthy(t, p)
			} else {
				if err == nil {
					t.Fatal("different version admitted")
				}
				checkPoolFailure(t, p, 0, "")
			}
		})
	}
}

func TestVersionIdleLoss(t *testing.T) {
	var pings atomic.Int32
	peer := loginPeer{ping: func(c net.Conn) {
		if pings.Add(1) == 2 {
			c.Close()
		}
	}}
	p := peer.open(t, 1, time.Second)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	p.CheckConnection(ctx)
	checkPoolFailure(t, p, 0, "")
}
