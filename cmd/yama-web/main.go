// yama-web serves a directory of configured YAMA agents and their dashboards.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bazaruzero/yama"
	webconfig "github.com/bazaruzero/yama/internal/web/config"
	webserver "github.com/bazaruzero/yama/internal/web/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "webui.yaml", "path to the frontend system config YAML")
	graphsPath := flag.String("graphs", "graphs.yaml", "path to the graphs config YAML")
	showVersion := flag.Bool("version", false, "print the build identity and exit")
	flag.Parse()

	build := yama.CurrentBuild("yama-web")
	if *showVersion {
		fmt.Println(build)
		return nil
	}

	log := slog.Default()
	build.Log(log)

	cfg, err := webconfig.LoadSystem(*configPath)
	if err != nil {
		return err
	}
	graphs, err := webconfig.LoadAgentGraphs(cfg, *configPath, *graphsPath)
	if err != nil {
		return err
	}

	srv, err := webserver.NewDirectory(*cfg, graphs, log)
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", cfg.UI.Listen)
	if err != nil {
		return fmt.Errorf("listen on ui.listen %s: %w", cfg.UI.Listen, err)
	}
	log.Info("dashboard listening",
		"address", listener.Addr(),
		"agents", len(cfg.Agents),
		"refresh_interval", cfg.Refresh.EffectiveInterval())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpServer := &http.Server{Handler: srv.Handler()}
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- httpServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("ui server on %s: %w", cfg.UI.Listen, err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("ui shutdown failed", "error", err)
	}
	log.Info("shutdown complete")
	return nil
}
