package collect

import (
	"bytes"
	"context"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/store"
	"github.com/jackc/pgx/v5/pgproto3"
)

// Record the actual startup database for each role check and metric SQL.
// One backend slot forces reuse or replacement before the next job.
func databasePeer(t *testing.T) (*postgres.Pool, <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	traffic := make(chan string, 32)
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			func() {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(3 * time.Second))
				b := pgproto3.NewBackend(c, c)
				msg, err := b.ReceiveStartupMessage()
				start, ok := msg.(*pgproto3.StartupMessage)
				if err != nil || !ok {
					return
				}
				db := start.Parameters["database"]
				if db == "private" {
					traffic <- "denied"
					b.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: "42501", Message: "secret login"})
					_ = b.Flush()
					return
				}
				b.Send(&pgproto3.AuthenticationOk{})
				b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
				if b.Flush() != nil {
					return
				}
				var value []byte
				for {
					msg, err := b.Receive()
					if err != nil {
						return
					}
					switch m := msg.(type) {
					case *pgproto3.Query:
						b.Send(&pgproto3.EmptyQueryResponse{})
					case *pgproto3.Parse:
						b.Send(&pgproto3.ParseComplete{})
						sql := m.Query
						if sql == "SELECT pg_catalog.pg_is_in_recovery()" {
							sql = "check"
						}
						traffic <- db + " " + sql
						continue
					case *pgproto3.Describe:
						oid := uint32(16)
						if m.ObjectType == 'S' {
							b.Send(&pgproto3.ParameterDescription{})
							oid = 23
						}
						b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("value"), DataTypeOID: oid}}})
						continue
					case *pgproto3.Bind:
						b.Send(&pgproto3.BindComplete{})
						value = []byte("f")
						if m.PreparedStatement != "" {
							value = []byte{0, 0, 0, 7}
						}
						continue
					case *pgproto3.Execute:
						b.Send(&pgproto3.DataRow{Values: [][]byte{value}})
						b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
						continue
					case *pgproto3.Sync:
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
			}()
		}
	})
	t.Cleanup(func() { ln.Close(); wg.Wait() })
	cfg := config.PostgresConfig{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, SSLMode: "disable", User: "monitor", Database: "anchor"}
	pool, err := postgres.Open(t.Context(), cfg, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool, traffic
}

type databaseHistory struct {
	roleHistory
	stop context.CancelFunc
}

func (h *databaseHistory) Write(p store.Point) error {
	if p.Name == "last" {
		defer h.stop()
	}
	return h.roleHistory.Write(p)
}

func (h *databaseHistory) WriteGroup(_ context.Context, g store.Group) error {
	for _, item := range g.Points {
		if err := h.Write(item.Point); err != nil {
			return err
		}
	}
	return nil
}

func TestDatabaseJobRoutingAndRestrictedFailure(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "info", "debug"} {
			t.Run(format+"/"+level, func(t *testing.T) {
				pool, traffic := databasePeer(t)
				var logs bytes.Buffer
				cfg := config.LogConfig{Level: level, Format: format, Stats: config.LogStatsConfig{Enabled: true, ReportInterval: time.Hour}}
				log, stats := logging.New(cfg, "test", &logs)
				denied := availabilityMetric()
				denied.Role, denied.Database = config.RoleMaster, "private"
				target := roleMetric("restricted", config.RoleMaster)
				target.Database = "sales"
				last := roleMetric("last", config.RoleMaster)
				ctx, stop := context.WithTimeout(t.Context(), time.Second)
				defer stop()
				st := &databaseHistory{stop: stop}
				c := NewCollector(pool, st, time.Second)
				plain := roleMetric("plain", "")
				plain.Database = "first"
				if err := c.CollectOnce(ctx, plain, time.Now()); err != nil {
					t.Fatal(err)
				}
				s := NewScheduler(c, []config.Metric{denied, target, last}, time.Hour, 1, log)
				s.ConfigureLogging(cfg, stats)
				enabled, r, finish := s.startReports(ctx)
				r.sourceErr = pool.Err
				s.runPeriod(ctx, enabled, r, pool.Failed())
				window := r.window
				finish()
				var got []string
				for len(traffic) > 0 {
					got = append(got, <-traffic)
				}
				want := []string{"first plain", "anchor check", "denied", "sales check", "sales restricted", "anchor check", "anchor last"}
				if !slices.Equal(got, want) || pool.Err() != nil {
					t.Fatalf("wrong routing or source failure: %q, %v", got, pool.Err())
				}
				if len(st.points) != 4 || st.points[1].Name != "sizes_status" || st.points[1].Text != "insufficient_privileges" || st.points[2].Value != 7 || st.points[1].Timestamp != st.points[2].Timestamp || st.points[2].Timestamp != st.points[3].Timestamp {
					t.Fatalf("wrong measurements or cycle time: %+v", st.points)
				}
				out := logs.String()
				if window.success != 2 || window.failed != 1 || strings.Count(out, "collection_failed") != 1 || !strings.Contains(out, "42501") || !strings.Contains(out, "database") || strings.Contains(out, "role_check_failed") || strings.Contains(out, "secret") || strings.Contains(out, "private") || strings.Contains(out, "sales") {
					t.Fatalf("accounting or diagnostics %+v / %s", window, out)
				}
			})
		}
	}
}
