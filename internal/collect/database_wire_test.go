package collect

import (
	"bytes"
	"context"
	"errors"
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
				b.Send(&pgproto3.ParameterStatus{Name: "server_version", Value: "16.1"})
				b.Send(&pgproto3.ReadyForQuery{TxStatus: 'I'})
				if b.Flush() != nil {
					return
				}
				var value []byte
				var catalog bool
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
						catalog = strings.Contains(sql, "pg_catalog.pg_extension")
						if catalog {
							if !strings.Contains(sql, "$1") || strings.Contains(sql, "private_ext") {
								t.Errorf("non-parameterized catalog SQL: %q", sql)
							}
							sql = "extensions"
						}
						if sql == "SELECT pg_catalog.pg_is_in_recovery()" {
							sql = "check"
						}
						traffic <- db + " " + sql
						continue
					case *pgproto3.Describe:
						oid := uint32(16)
						if catalog {
							oid = 20
						}
						if m.ObjectType == 'S' {
							b.Send(&pgproto3.ParameterDescription{})
							oid = 23
						}
						b.Send(&pgproto3.RowDescription{Fields: []pgproto3.FieldDescription{{Name: []byte("value"), DataTypeOID: oid}}})
						continue
					case *pgproto3.Bind:
						b.Send(&pgproto3.BindComplete{})
						value = []byte("f")
						if catalog {
							if len(m.Parameters) != 1 || string(m.Parameters[0]) != `{private_ext,"A ' B"}` {
								t.Errorf("unexpected extension parameters %q", m.Parameters)
							}
							value = []byte("2")
							if db == "missing" {
								value = []byte("1")
							}
						}
						if m.PreparedStatement != "" {
							value = []byte{0, 0, 0, 7}
						}
						continue
					case *pgproto3.Execute:
						if catalog && db == "catalog_denied" {
							b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "42501", Message: "secret catalog denial"})
							continue
						}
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

func TestExtensionWireRouting(t *testing.T) {
	pool, traffic := databasePeer(t)
	ctx, stop := context.WithTimeout(t.Context(), 2*time.Second)
	defer stop()
	st := &databaseHistory{stop: stop, pool: pool}
	c := NewCollector(pool, st, time.Second)
	required := []string{"private_ext", "A ' B"}
	plain := roleMetric("plain", "")
	plain.Database, plain.Extensions = "sales", required
	if err := c.CollectOnce(ctx, plain, time.Now()); err != nil {
		t.Fatal(err)
	}
	missing, denied := availabilityMetric(), availabilityMetric()
	missing.Database, missing.Extensions = "missing", required
	denied.Name, denied.Database, denied.Role, denied.Extensions = "denied", "catalog_denied", config.RoleMaster, required
	denied.Outputs[1].StatusMetric, denied.Outputs[2].Name = "denied_status", "denied_status"
	guarded := roleMetric("restricted", config.RoleMaster)
	guarded.Database, guarded.Extensions = "other", required
	excluded := roleMetric("excluded", config.RoleReplica)
	excluded.Extensions = required
	future := versionMetrics(t)[2]
	future.Extensions = required
	ms := []config.Metric{missing, denied, guarded, excluded, future, roleMetric("last", config.RoleMaster)}
	var logs bytes.Buffer
	log, _ := logging.New(config.LogConfig{Level: "info", Format: "text"}, "test", &logs)
	s := NewScheduler(c, ms, time.Hour, 1, log)
	s.Run(ctx)
	var got []string
	for len(traffic) > 0 {
		got = append(got, <-traffic)
	}
	// The anchor check and unrestricted job may acquire the single slot in either order.
	if len(got) >= 4 && got[2] == "missing extensions" {
		got[2], got[3] = got[3], got[2]
	}
	want := []string{"sales extensions", "sales plain", "anchor check", "missing extensions",
		"catalog_denied check", "catalog_denied extensions", "other check", "other extensions", "other restricted", "anchor check", "anchor last"}
	if !slices.Equal(got, want) || pool.Err() != nil || pool.Stat().AcquiredConns() != 0 {
		t.Fatalf("unexpected SQL or lease state: %q, %v, %d", got, pool.Err(), pool.Stat().AcquiredConns())
	}
	if len(st.points) != 5 || st.points[1].Text != "missing_extension" || st.points[2].Text != "insufficient_privileges" ||
		st.points[3].Value != 7 || st.points[1].Timestamp != st.points[3].Timestamp {
		t.Fatalf("unexpected history: %+v", st.points)
	}
	out := logs.String()
	if strings.Count(out, "collection_failed") != 2 || !strings.Contains(out, "42501") || strings.Contains(out, "role_check_failed") || strings.Contains(out, "secret") || strings.Contains(out, "private_ext") {
		t.Fatalf("unexpected log: %s", out)
	}
}

type databaseHistory struct {
	roleHistory
	stop context.CancelFunc
	pool *postgres.Pool
}

func (h *databaseHistory) Write(p store.Point) error {
	if h.pool != nil && p.Name == "plain" && h.pool.Stat().AcquiredConns() != 0 {
		return errors.New("plain job held the check session during storage")
	}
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
