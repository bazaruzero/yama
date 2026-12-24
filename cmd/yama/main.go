// yama — Yet Another Monitoring Agent. Collects PostgreSQL metrics on a
// schedule, stores them in embedded BadgerDB, and serves them over HTTP.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/bazaruzero/yama"
	"github.com/bazaruzero/yama/internal/api"
	"github.com/bazaruzero/yama/internal/collect"
	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	"github.com/bazaruzero/yama/internal/monitor"
	"github.com/bazaruzero/yama/internal/osmetrics"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/selfmon"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to the agent config YAML")
	metricsPath := flag.String("metrics", "metrics.yaml", "path to the metrics config YAML")
	graphsPath := flag.String("graphs", "graphs.yaml", "path to the graphs YAML for template or fixture checks")
	template := flag.Bool("check-template", false, "check monitoring files offline and exit")
	fixture := flag.Bool("check-fixture", false, "check files and run eligible SQL on a read-only fixture, then exit")
	showVersion := flag.Bool("version", false, "print the build identity and exit")
	flag.Parse()
	check := *template || *fixture
	var checkFlags bool
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "graphs" || f.Name == "check-template" || f.Name == "check-fixture" {
			checkFlags = true
		}
	})
	if flag.NArg() != 0 || checkFlags && !check || *template && *fixture || *showVersion && check {
		fmt.Fprintln(os.Stderr, "invalid arguments: use --check-template or --check-fixture alone with optional --config, --metrics and --graphs")
		os.Exit(2)
	}
	if *showVersion {
		fmt.Println(yama.CurrentBuild("yama"))
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var status int
	if check {
		status = checkMonitoring(ctx, *configPath, *metricsPath, *graphsPath, *fixture, os.Stdout, os.Stderr)
	} else {
		status = run(ctx, *configPath, *metricsPath, os.Stderr)
	}
	stop()
	os.Exit(status)
}

func run(ctx context.Context, configPath, metricsPath string, stderr io.Writer) (status int) {
	started := time.Now().UTC()
	build := yama.CurrentBuild("yama")
	cfg, err := config.LoadAgent(configPath)
	if err != nil {
		log, _ := logging.New(config.LogConfig{}, "unknown", stderr)
		build.WithIdentity(log).Error("startup_failed", "component", "config", "cause", err)
		return 78
	}

	instance := cfg.InstanceName()
	protectSQL := cfg.Log.Output != "stderr" && cfg.SQLDir != ""
	// Creating a log directory must never satisfy the SQL directory prerequisite.
	if protectSQL {
		info, err := os.Stat(cfg.SQLDir)
		if err == nil && !info.IsDir() {
			err = errors.New("not a directory")
		}
		if err != nil {
			log, _ := logging.New(cfg.Log, instance, stderr)
			build.WithIdentity(log).Error("startup_failed", "component", "config",
				"config_file", configPath, "sql_dir", cfg.SQLDir, "cause", err)
			return 78
		}
	}
	reported := false
	emergency := func(err error) {
		if reported {
			return
		}
		reported = true
		log, _ := logging.New(cfg.Log, instance, stderr)
		build.WithIdentity(log).Error("logging_failed", "component", "logger", "cause", err)
	}
	mcfg, metricsErr := config.LoadMetrics(metricsPath)
	if err := cfg.ValidateStorageInputs(metricsPath, mcfg); err != nil {
		log, _ := logging.New(cfg.Log, instance, stderr)
		build.WithIdentity(log).Error("startup_failed", "component", "config", "cause", err)
		return 78
	}
	inputs := []string{configPath, metricsPath}
	if protectSQL {
		// Without the complete list of query files we cannot safely open the log.
		if metricsErr != nil {
			log, _ := logging.New(cfg.Log, instance, stderr)
			build.WithIdentity(log).Error("startup_failed", "component", "config", "cause", metricsErr)
			return 78
		}
		for _, m := range mcfg.Metrics {
			for file := range m.EnabledQueries() {
				if file != "" {
					// Joining would collapse a symlink followed by "..".
					inputs = append(inputs, cfg.SQLDir+string(os.PathSeparator)+file)
				}
			}
		}
	}
	out, err := logging.OpenOutput(cfg.Log, stderr, inputs...)
	if err != nil {
		emergency(err)
		return 1
	}
	defer func() {
		if err := out.Close(); err != nil {
			emergency(err)
			if status == 0 {
				status = 1
			}
		}
	}()
	out.StartMaintenance(instance)
	events, stats := logging.New(cfg.Log, instance, out)
	a := agent{events: events, stats: stats, startup: build.WithIdentity(events), out: out, emergency: emergency}
	version, commit := build.VersionAndCommit()
	a.launch = selfmon.Launch{Started: started, Version: version, Commit: commit}
	a.startup.Info("startup", "component", "agent")
	if out.Err() != nil {
		return 1
	}
	if metricsErr != nil {
		a.startup.Error("startup_failed", "component", "config", "cause", metricsErr)
		return 78
	}
	// Output failure must also interrupt the first connection attempt,
	// before the HTTP server and scheduler have started.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-out.Failed():
			cancel()
		case <-ctx.Done():
		}
	}()
	return a.start(ctx, cfg, mcfg, configPath, metricsPath)
}

type agent struct {
	launch                 selfmon.Launch
	events, stats, startup *slog.Logger
	out                    *logging.Output
	emergency              func(error)
}

// Resolve once under the store lock for both initial and replacement pools.
// Publish the sanitized settings only after the store verifies the saved pair.
func resolvePassword(cfg *config.AgentConfig, db *store.Segments, log *slog.Logger) error {
	var pending *config.PasswordImport
	var err error
	if runtime.GOOS == "linux" && cfg.Postgres.InlinePassword {
		pending, err = cfg.PreparePasswordImport()
		if err != nil {
			return err
		}
		defer pending.Close()
	}
	password, err := db.ResolvePassword(cfg.Postgres)
	if err != nil {
		return err
	}
	if pending != nil {
		if err := pending.Commit(); err != nil {
			return err
		}
		log.Info("credential_imported", "config_file", cfg.Postgres.ConfigFile)
	}
	cfg.Postgres.Password = password
	return nil
}

func (a agent) start(ctx context.Context, cfg *config.AgentConfig, mcfg *config.MetricsConfig, configPath, metricsPath string) (status int) {
	startup, events, out := a.startup, a.events, a.out
	cfgLog := events.With("component", "config")
	if err := cfg.ResolveMetrics(configPath, metricsPath, mcfg, cfgLog); err != nil {
		startup.Error("startup_failed", "component", "config", "cause", err)
		return 78
	}
	desc, err := source.New(cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.Database)
	if err != nil {
		startup.Error("startup_failed", "component", "config", "config_file", configPath, "cause", err)
		return 78
	}
	timeout := cfg.Postgres.ConnectTimeout.Duration
	if runtime.GOOS == "linux" && cfg.Postgres.InlinePassword {
		// Reject invalid connection settings before replacing a saved credential.
		if err := postgres.ValidateConnectionConfig(cfg.Postgres); err != nil {
			return collect.LogTerminalLogin(startup, "startup_failed", err, timeout)
		}
	}
	enabled := 0
	for _, m := range mcfg.Metrics {
		if m.IsEnabled() {
			enabled++
		}
	}
	cfgLog.Info("config_loaded", "config_file", configPath, "metrics_file", metricsPath,
		"metrics_enabled", enabled, "metrics_disabled", len(mcfg.Metrics)-enabled,
		"interval_ms", cfg.Collector.Interval.Milliseconds(), "query_timeout_ms", cfg.Collector.QueryTimeout.Milliseconds(),
		"log_level", cfg.Log.Level, "log_output", cfg.Log.Output, "stats_enabled", cfg.Log.Stats.Enabled)
	if out.Err() != nil {
		return 1
	}

	// Deferred in reverse order: release pool and storage before the
	// completion record, and check output.Close even for a late write error.
	ready := false
	defer func() {
		if ready {
			events.Info("shutdown_completed", "component", "agent", "status", status)
		}
	}()
	dir := cfg.StorageDir()
	db, err := store.OpenSegmentsWithCompression(dir, cfg.Housekeeping, cfg.Storage.CompressionMethod)
	if err != nil {
		startup.Error("startup_failed", "component", "storage", "data_dir", dir, "cause", "cannot open storage")
		return 1
	}
	defer func() {
		if err := db.Close(); err != nil {
			if errors.Is(err, store.ErrUsageSave) {
				monitor.ReportCheckpoint(events, "usage_save", err)
			}
			events.Error("storage_close_failed", "component", "storage", "data_dir", dir, "cause", "cannot close storage")
			if status == 0 {
				status = 1
			}
		}
	}()
	// Opening storage restores the checkpoint before registration. Close saves
	// the last checkpoint after all writers and maintenance have stopped.
	monitor.ReportCheckpoint(events, "usage_restore", db.RestoreLogicalUsage())
	if err := resolvePassword(cfg, db, cfgLog); err != nil {
		startup.Error("startup_failed", "component", "config", "config_file", configPath, "field", "postgres.password", "cause", err)
		return 78
	}
	st, err := db.ForSource(desc)
	if err != nil {
		startup.Error("startup_failed", "component", "storage", "data_dir", dir, "cause", "cannot register source")
		return 1
	}
	if err := st.RegisterDatabases(ctx, mcfg.Metrics); err != nil {
		if errors.Is(err, store.ErrDatabaseConflict) {
			startup.Error("startup_failed", "component", "config", "metrics_file", metricsPath, "field", "database", "cause", err)
			return 78
		}
		if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
			return 0
		}
		startup.Error("startup_failed", "component", "storage", "data_dir", dir, "cause", "cannot register metric databases")
		return 1
	}
	events.Info("storage_opened", "component", "storage", "compression_method", cfg.Storage.CompressionMethod, "data_dir", dir)
	if out.Err() != nil {
		return 1
	}

	pool, openErr := postgres.Open(ctx, cfg.Postgres, timeout)
	if status := collect.LogTerminalLogin(startup, "startup_failed", openErr, timeout); status != 0 {
		return status
	}
	maxConns := cfg.Postgres.EffectiveMaxDBConnections()
	if pool != nil {
		defer func() {
			if !ready {
				pool.Close()
			}
		}()
		events.Info("connected", "component", "postgres", "source_id", desc.ID, "max_db_connections", maxConns)
	}
	if ctx.Err() != nil {
		return 0
	}
	if out.Err() != nil {
		return 1
	}

	// Bind before starting any workers. A bind failure is a startup error.
	listener, err := net.Listen("tcp", cfg.API.Listen)
	if err != nil {
		startup.Error("startup_failed", "component", "api", "config_file", configPath, "cause", "cannot bind api.listen")
		return 1
	}
	apiLog := events.With("component", "api")
	apiLog.Info("listening", "address", listener.Addr().String())
	if out.Err() != nil {
		listener.Close()
		return 1
	}
	handler := api.NewServer(st, apiLog)
	collector := collect.NewCollector(pool, st, cfg.Collector.QueryTimeout.Duration)
	scheduler := collect.NewScheduler(collector, mcfg.Metrics, cfg.Collector.Interval.Duration, maxConns, events)
	scheduler.ConfigureLogging(cfg.Log, a.stats)
	var telemetry *collect.Telemetry
	if cfg.SelfMonitoring.Enabled {
		telemetry = collect.NewTelemetry(time.Now())
		scheduler.SetTelemetry(telemetry)
	}
	var workers sync.WaitGroup
	defer workers.Wait()
	m := monitor.New(cfg.SelfMonitoring, dir, cfg.InstanceName(), db, telemetry, a.launch, events)
	if cfg.SelfMonitoring.Enabled {
		handler.SetSelfMonitoring(m)
		defer handler.StopSelfMonitoring()
	}
	var local *monitor.OSMonitor
	if cfg.OSMetrics.Enabled() {
		local = monitor.NewOS(cfg.OSMetrics, db, events)
		handler.SetOSMetrics(local, db)
		defer handler.StopOSMetrics()
	}
	server := &http.Server{
		Handler:  handler.Handler(),
		ErrorLog: log.New(serverDiagnostics{apiLog}, "", 0),
	}
	ready = true
	return a.serve(ctx, listener, server, func(ctx context.Context) int {
		workers.Go(func() { m.Run(ctx) })
		if local != nil && osmetrics.Supported() {
			workers.Go(func() { local.Run(ctx) })
		}
		workers.Go(func() { db.Run(ctx, events) })
		return scheduler.RunManaged(ctx, cfg.Postgres, pool, openErr)
	})
}

func (a agent) serve(ctx context.Context, listener net.Listener, server *http.Server, runScheduler func(context.Context) int) (status int) {
	apiLog := a.events.With("component", "api")
	// Cancel blocked storage reads and maintenance on every shutdown path,
	// including a terminal login failure or the HTTP listener closing.
	workCtx, stop := context.WithCancel(ctx)
	defer stop()
	server.BaseContext = func(net.Listener) context.Context { return workCtx }
	serveDone := make(chan struct{})
	var serveErr error
	go func() {
		defer close(serveDone)
		serveErr = server.Serve(listener)
	}()
	schedDone := make(chan struct{})
	var schedStatus int
	go func() {
		defer close(schedDone)
		schedStatus = runScheduler(workCtx)
	}()

	agentLog := a.events.With("component", "agent")
	agentLog.Info("ready")
	select {
	case <-ctx.Done():
	case <-serveDone:
	case <-schedDone:
	}

	stop()
	if err := a.out.Err(); err != nil {
		a.emergency(err)
		status = 1
	} else if ctx.Err() != nil {
		agentLog.Info("shutdown_requested", "reason", "signal")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		apiLog.Error("shutdown_failed", "cause", "HTTP shutdown deadline exceeded")
		server.Close()
		status = 1
	}
	<-serveDone
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		apiLog.Error("serve_failed", "cause", "HTTP server stopped unexpectedly")
		status = 1
	}
	<-schedDone
	if schedStatus != 0 {
		return schedStatus
	}
	return status
}

// net/http diagnostics can include request data or a handler's panic value.
type serverDiagnostics struct{ log *slog.Logger }

func (d serverDiagnostics) Write(p []byte) (int, error) {
	d.log.Error("server_error", "cause", "HTTP server error")
	return len(p), nil
}
