package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/bazaruzero/yama/internal/collect"
	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/postgres"
	"github.com/bazaruzero/yama/internal/store"
	web "github.com/bazaruzero/yama/internal/web/config"
)

func checkMonitoring(ctx context.Context, agentPath, metricsPath, graphsPath string, fixture bool, stdout, stderr io.Writer) int {
	mode := "template"
	if fixture {
		mode = "fixture"
	}
	cfg, metrics, err := config.Load(agentPath, metricsPath, slog.New(slog.DiscardHandler))
	if err != nil {
		file := "config"
		if cfg != nil {
			file = "metrics"
		}
		return fileFailure(stderr, mode, file, err)
	}
	graphs, err := web.LoadGraphs(graphsPath)
	if err != nil {
		return fileFailure(stderr, mode, "graphs", err)
	}
	outputs, enabled := publishedOutputs(metrics.Metrics)
	for i, graph := range graphs.Graphs {
		if field, cause := outputs.check(graph); field != "" {
			fmt.Fprintf(stderr, "mode=%s status=failed file=graphs graph=%d field=%s cause=%q\n", mode, i+1, field, cause)
			return 78
		}
	}
	if !fixture {
		fmt.Fprintf(stdout, "mode=template status=ok graphs=%d enabled=%d disabled=%d executed=0\n",
			len(graphs.Graphs), enabled, len(metrics.Metrics)-enabled)
		return 0
	}
	pool, err := postgres.Open(ctx, cfg.Postgres, cfg.Postgres.ConnectTimeout.Duration)
	if err != nil {
		return fixtureFailure(stderr, 0, err)
	}
	defer pool.Close()
	timeout := cfg.Collector.QueryTimeout.Duration
	collector := collect.NewCollector(pool, discardStore{}, timeout)
	checked, major := 0, pool.MajorVersion()
	for i, job := range metrics.Metrics {
		if err := ctx.Err(); err != nil {
			return fixtureFailure(stderr, i+1, err)
		}
		selected, matches := job.ForVersion(major)
		reason := ""
		switch {
		case !job.IsEnabled():
			reason = "disabled"
		case !matches:
			reason = "version"
		default:
			excluded, err := pool.CheckFixture(ctx, selected, timeout, func(ctx context.Context) error {
				return collector.CollectOnce(ctx, selected, time.Now())
			})
			if err != nil {
				return fixtureFailure(stderr, i+1, err)
			}
			if excluded {
				reason = "role"
			}
		}
		if reason != "" {
			fmt.Fprintf(stdout, "job=%d status=skipped reason=%s\n", i+1, reason)
		} else {
			checked++
			fmt.Fprintf(stdout, "job=%d status=checked\n", i+1)
		}
	}
	fmt.Fprintf(stdout, "mode=fixture status=ok graphs=%d major=%d checked=%d skipped=%d\n",
		len(graphs.Graphs), major, checked, len(metrics.Metrics)-checked)
	return 0
}

// Use flag names and positions rather than echoing paths, YAML or SQL.
func fileFailure(w io.Writer, mode, file string, err error) int {
	input, known := errors.AsType[*config.InputError](err)
	if known && input.Field == "sql_dir" {
		file = "config"
	}
	fmt.Fprintf(w, "mode=%s status=failed file=%s", mode, file)
	if known {
		if input.Line > 0 {
			fmt.Fprintf(w, " line=%d", input.Line)
		}
		if input.Index > 0 {
			item := "job"
			if file == "graphs" {
				item = "graph"
			}
			fmt.Fprintf(w, " %s=%d", item, input.Index)
		}
		if input.Field != "" {
			fmt.Fprintf(w, " field=%s", input.Field)
		}
	}
	fmt.Fprintln(w, ` cause="invalid or unreadable input"`)
	return 78
}

func fixtureFailure(w io.Writer, job int, err error) int {
	d := postgres.FixtureDiagnostic(err)
	fmt.Fprint(w, "mode=fixture status=failed")
	if job > 0 {
		fmt.Fprintf(w, " job=%d", job)
	}
	fmt.Fprintf(w, " cause=%q", d.Cause)
	if d.SQLState != "" {
		fmt.Fprintf(w, " sqlstate=%s", d.SQLState)
	}
	fmt.Fprintln(w)
	return 1
}

// Exercise the collector's normal query and decoding paths without opening
// history or retaining values, including changes_only and group observations.
type discardStore struct{}

func (discardStore) Write(store.Point) error                                       { return nil }
func (discardStore) WriteIfChanged(store.Point) error                              { return nil }
func (discardStore) WriteGroup(context.Context, store.Group) error                 { return nil }
func (discardStore) WriteSnapshot(context.Context, string, dynamic.Snapshot) error { return nil }
func (discardStore) WriteSnapshotIfChanged(context.Context, string, dynamic.Snapshot) error {
	return nil
}
func (discardStore) Query(string, time.Time, time.Time) ([]store.Point, error) { return nil, nil }
func (discardStore) Close() error                                              { return nil }
