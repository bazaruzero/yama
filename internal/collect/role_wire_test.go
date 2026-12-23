package collect

import (
	"context"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/jackc/pgx/v5/pgproto3"
)

// Force a second physical session by holding the first metric's reply.
// Both sessions must be checked before SQL. The second sees a new role.
func TestRoleWire(t *testing.T) {
	for _, limit := range []int{1, 2} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			var wg sync.WaitGroup
			var sessions atomic.Int32
			firstSQL := make(chan struct{})
			secondRead := make(chan struct{})
			traffic := make(chan string, 16)
			wg.Go(func() {
				for {
					conn, err := ln.Accept()
					if err != nil {
						return
					}
					wg.Go(func() {
						defer conn.Close()
						_ = conn.SetDeadline(time.Now().Add(4 * time.Second))
						b := pgproto3.NewBackend(conn, conn)
						if msg, err := b.ReceiveStartupMessage(); err != nil {
							return
						} else if _, ok := msg.(*pgproto3.StartupMessage); !ok {
							return
						}
						n := sessions.Add(1)
						b.Send(&pgproto3.AuthenticationOk{})
						b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
						if b.Flush() != nil {
							return
						}
						var sql string
						checked := false
						for {
							msg, err := b.Receive()
							if err != nil {
								return
							}
							switch m := msg.(type) {
							case *pgproto3.Query:
								b.Send(&pgproto3.EmptyQueryResponse{})
							case *pgproto3.Parse:
								sql = m.Query
								continue
							case *pgproto3.Sync:
								if sql == "SELECT pg_catalog.pg_is_in_recovery()" {
									checked = true
									value := "f"
									if n == 2 {
										value = "t"
										select {
										case <-firstSQL:
										case <-ctx.Done():
											return
										}
										close(secondRead)
									}
									b.Send(&pgproto3.ParseComplete{})
									b.Send(&pgproto3.BindComplete{})
									b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("role"), DataTypeOID: 16, DataTypeSize: 1}}})
									b.Send(&pgproto3.DataRow{Values: [][]byte{[]byte(value)}})
									b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
								} else {
									if n == 1 && limit == 2 {
										select {
										case <-firstSQL:
										default:
											close(firstSQL)
										}
										select {
										case <-secondRead:
										case <-ctx.Done():
											return
										}
									}
									if !checked || n == 2 {
										sql = "unsafe " + sql
									}
									// Reject the metric at prepare time, keeping SQL visible to the fixture.
									b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "42501", Message: "denied"})
								}
								traffic <- sql
							case *pgproto3.Terminate:
								return
							default:
								continue
							}
							b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
							if b.Flush() != nil {
								return
							}
						}
					})
				}
			})
			defer func() { cancel(); ln.Close(); wg.Wait() }()
			cfg := config.PostgresConfig{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, SSLMode: "disable", User: "monitor", Database: "metrics", MaxDBConnections: &limit}
			pool, err := postgres.Open(ctx, cfg, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			ms := []config.Metric{roleMetric("a", config.RoleMaster), roleMetric("b", config.RoleMaster), roleMetric("other", config.RoleReplica)}
			s := NewScheduler(NewCollector(pool, &roleHistory{}, time.Second), ms, time.Hour, limit, slog.New(slog.DiscardHandler))
			done := make(chan struct{})
			go func() { s.Run(ctx); close(done) }()
			var got []string
			for len(got) < 3 {
				select {
				case sql := <-traffic:
					got = append(got, sql)
				case <-ctx.Done():
					t.Fatalf("incomplete SQL: %v", got)
				}
			}
			cancel()
			<-done
			pool.Close()
			for len(traffic) > 0 {
				got = append(got, <-traffic)
			}
			const check = "SELECT pg_catalog.pg_is_in_recovery()"
			if len(got) != 3 || sessions.Load() != int32(limit) || got[0] != check {
				t.Fatalf("sessions %d, SQL %v", sessions.Load(), got)
			}
			if limit == 1 && !slices.Equal(got, []string{check, "a", "b"}) {
				t.Fatalf("SQL %v", got)
			}
			if limit == 2 && (!slices.Contains(got[1:], check) || (!slices.Contains(got, "a") && !slices.Contains(got, "b"))) {
				t.Fatalf("SQL %v", got)
			}
		})
	}
}
