package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
)

func TestFixtureLease(t *testing.T) {
	traffic := make(chan string, 32)
	peer := loginPeer{
		command: func(n int, sql string) { traffic <- fmt.Sprint(n, " ", sql) },
		role: func(n int) (bool, string) {
			traffic <- fmt.Sprint(n, " role")
			return false, "42501"
		},
	}
	p := peer.open(t, 1, time.Second)
	for _, tc := range []string{"role failure", "cancel after query", "timeout", "success"} {
		t.Run(tc, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			m := config.Metric{}
			want := []string{"1 begin read only", "check", "1 rollback"}
			if tc == "role failure" {
				m.Role = config.RoleMaster
				want[1] = "1 role"
			}
			if tc == "timeout" {
				m.QueryTimeout.Duration = 50 * time.Millisecond
			}
			excluded, err := p.CheckFixture(ctx, m, time.Second, func(ctx context.Context) error {
				traffic <- "check"
				if tc == "cancel after query" {
					cancel()
				}
				if tc == "timeout" {
					<-ctx.Done()
				}
				return nil
			})
			if excluded || (err == nil) != (tc == "success") || tc == "role failure" && Diagnose(err).SQLState != "42501" ||
				tc == "timeout" && !errors.Is(err, context.DeadlineExceeded) ||
				tc == "cancel after query" && !errors.Is(err, context.Canceled) {
				t.Fatalf("unexpected outcome excluded=%v err=%v", excluded, err)
			}
			var got []string
			for len(traffic) > 0 {
				got = append(got, <-traffic)
			}
			if !slices.Equal(got, want) || p.Stat().AcquiredConns() != 0 {
				t.Fatalf("traffic %v, want %v, leased %d", got, want, p.Stat().AcquiredConns())
			}
		})
	}
}
