// yama-web serves a directory of configured YAMA agents and their dashboards.
package main

import (
	"context"
	"crypto/tls"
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
	"syscall"
	"time"

	"github.com/bazaruzero/yama"
	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/logging"
	webconfig "github.com/bazaruzero/yama/internal/web/config"
	webserver "github.com/bazaruzero/yama/internal/web/server"
)

func main() {
	configPath := flag.String("config", "webui.yaml", "path to the frontend system config YAML")
	graphsPath := flag.String("graphs", "graphs.yaml", "path to the graphs config YAML")
	showVersion := flag.Bool("version", false, "print the build identity and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(yama.CurrentBuild("yama-web"))
		return
	}
	// The HTTP transport can print unsolicited response bytes to the
	// standard logger. Only scoped diagnostics have safe request context.
	log.SetOutput(io.Discard)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	status := run(ctx, *configPath, *graphsPath, os.Stderr)
	stop()
	os.Exit(status)
}

func run(ctx context.Context, configPath, graphsPath string, stderr io.Writer) (status int) {
	build := yama.CurrentBuild("yama-web")
	cfg, err := webconfig.LoadSystem(configPath)
	if err != nil {
		log, _ := logging.New(config.LogConfig{}, "unknown", stderr)
		build.WithIdentity(log).Error("startup_failed", "component", "config", "cause", err)
		return 1
	}
	instance := cfg.InstanceName()
	configFile := webconfig.DiagnosticPath(configPath)
	inputs, err := cfg.LogInputs(configPath, graphsPath)
	if err != nil {
		log, _ := logging.New(cfg.Log, instance, stderr)
		logGraphFailure(build.WithIdentity(log).With("config_file", configFile), err)
		return 1
	}
	reported := false
	emergency := func(err error) {
		if reported {
			return
		}
		reported = true
		log, _ := logging.New(cfg.Log, instance, stderr)
		build.WithIdentity(log).Error("logging_failed", "component", "logger", "config_file", configFile, "cause", cfg.LogOutputCause(err))
	}
	out, err := logging.OpenOutput(cfg.Log, stderr, inputs...)
	if err != nil {
		emergency(err)
		return 1
	}
	defer func() {
		if err := out.Close(); err != nil {
			emergency(err)
			status = 1
		}
	}()
	out.StartMaintenance(instance)
	events, _ := logging.New(cfg.Log, instance, out)
	startup := build.WithIdentity(events)
	startup.Info("startup", "component", "dashboard")
	if out.Err() != nil {
		return 1
	}

	tlsConfig, err := loadTLS(cfg.HTTPS)
	if err != nil {
		startup.Error("startup_failed", "component", "config", "config_file", configFile, "cause", err)
		return 1
	}
	graphs, err := webconfig.LoadAgentGraphs(cfg, configPath, graphsPath)
	if err != nil {
		logGraphFailure(startup, err)
		return 1
	}
	srv, err := webserver.NewDirectory(*cfg, graphs, events)
	if err != nil {
		startup.Error("startup_failed", "component", "dashboard", "cause", "cannot initialize dashboard")
		return 1
	}

	listener, err := net.Listen("tcp", cfg.UI.Listen)
	if err != nil {
		if op, ok := errors.AsType[*net.OpError](err); ok && op.Op == "listen" {
			if addr, ok := op.Addr.(*net.TCPAddr); ok && addr != nil {
				// Report the resolved endpoint without the raw host or IPv6 zone.
				endpoint := net.TCPAddr{IP: addr.IP, Port: addr.Port}
				startup = startup.With("address", endpoint.String())
			}
		}
		startup.Error("startup_failed", "component", "http", "config_file", configFile, "cause", "cannot bind ui.listen")
		return 1
	}
	scheme := "http"
	if tlsConfig != nil {
		scheme = "https"
	}
	events.Info("ready", "component", "dashboard", "message", "dashboard listening",
		"scheme", scheme, "address", listener.Addr().String(), "agents", len(cfg.Agents),
		"refresh_interval_ms", cfg.Refresh.EffectiveInterval().Milliseconds())
	if out.Err() != nil {
		listener.Close()
		return 1
	}
	return serve(ctx, listener, tlsConfig, srv.Handler(), events, out, emergency)
}

func logGraphFailure(log *slog.Logger, err error) {
	if graphErr, ok := errors.AsType[*webconfig.AgentGraphError](err); ok {
		log = log.With("agent_id", graphErr.AgentID)
		err = graphErr.Err
	}
	log.Error("startup_failed", "component", "config", "cause", err)
}

func serve(ctx context.Context, listener net.Listener, tlsConfig *tls.Config, handler http.Handler, events *slog.Logger, out *logging.Output, emergency func(error)) (status int) {
	httpLog := events.With("component", "http")
	exports, stopExports := context.WithCancel(ctx)
	defer stopExports()
	httpServer := &http.Server{
		TLSConfig: tlsConfig,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Exports are the dashboard's only POST operation. Let live
			// reads finish normally during graceful shutdown.
			if r.Method == http.MethodPost {
				job, cancel := context.WithCancel(r.Context())
				defer cancel()
				unsubscribe := context.AfterFunc(exports, cancel)
				defer unsubscribe()
				r = r.WithContext(job)
			}
			handler.ServeHTTP(w, r)
		}),
		ErrorLog: log.New(serverDiagnostics{httpLog}, "", 0),
	}
	if tlsConfig != nil {
		// net/http also uses this limit for the TLS handshake.
		httpServer.ReadHeaderTimeout = 10 * time.Second
	}
	serveDone := make(chan struct{})
	var serveErr error
	go func() {
		defer close(serveDone)
		if tlsConfig != nil {
			serveErr = httpServer.ServeTLS(listener, "", "")
			return
		}
		serveErr = httpServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		events.Info("shutdown_requested", "component", "dashboard", "reason", "signal")
	case <-out.Failed():
		emergency(out.Err())
		status = 1
	case <-serveDone:
	}

	// Stop in-flight exports and their upstream calls before the grace
	// period, even on a fatal logging error with no shutdown signal.
	stopExports()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		httpLog.Error("shutdown_failed", "cause", "HTTP shutdown deadline exceeded")
		httpServer.Close()
		status = 1
	}
	<-serveDone
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		httpLog.Error("serve_failed", "cause", "HTTP server stopped unexpectedly")
		status = 1
	}
	events.Info("shutdown_completed", "component", "dashboard", "status", status)
	return status
}

// net/http diagnostics can contain a request URL, panic value or stack trace.
type serverDiagnostics struct{ log *slog.Logger }

func (d serverDiagnostics) Write(p []byte) (int, error) {
	d.log.Error("server_error", "cause", "HTTP server error")
	return len(p), nil
}
