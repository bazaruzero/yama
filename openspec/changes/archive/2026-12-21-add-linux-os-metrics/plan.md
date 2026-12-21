# Linux OS metrics implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver opt-in Linux observations and a host-aware OS category with a table and 14 charts.

**Architecture:** A single local worker gathers timestamped frames and changes to seven inventory fields. A separate host namespace shares Badger segments and retention with SQL and self-monitoring. Source-verified server-side reads supply the existing panel controls.

**Tech Stack:** Go 1.27.1, CGO_ENABLED=0, yaml.v3, Badger, embedded browser assets, Go tests and the existing Playwright fixtures.

**Spec:** [Design](design.md), [delta requirements](specs/), [operator copy](panel-help.md) and [checklist](tasks.md).

## Global Constraints

- Work on the existing main checkout at `4c7580cd7ea949ab2919dc95a36f3abbd6a12d69`. English only. No added dependencies.
- No probe traffic, shell commands or host changes from the sampler. Test with fixtures and private loopback services. Preserve unrelated files and do not run sandbox/run.sh.
- The maintainer approved planning and execution through implementation. Every task ends at an unstaged review point. No intermediate commits, staging, archival, verification artifact or publication. One final commit requires separate approval.
- Test-first every behavior. Record a meaningful failure before implementation and rerun after. A reviewer checks the covered requirements first, then a separate reviewer checks quality. Fix findings and repeat checks before marking the related tasks.md entries.
- Use the existing 30s deadline, 32 MiB cap, 100000 sample, 500000 value and 512 category budgets. Keep identities, times and disabled states explicit.

## Review Focus

1. Switching between ambiguous short names and a qualified identity must not bridge counters or reuse cached data.
2. An alias and kernel name may select the same disk. Replacing it resets just that baseline.
3. Empty observations, a real zero and a quiet latency interval must remain distinguishable under zoom.
4. Unchanged host fields must outlive raw segment retirement without becoming fresh observations.
5. A late response from a previous machine must never fill a new table or chart, even if SQL identity is unchanged.

## Shared contracts

The shared reference list in [ui-config](specs/ui-config/spec.md) is authoritative. Put these portable types in `internal/osmetrics/model.go`. The collector may depend on internal/config, never on store or web. All timestamps for transmission and storage are UTC. Represent the first five host fields as text (boot time in RFC3339), CPU and memory as gauges.

```go
type Identity struct { ID, Name, Kind string }
type Field struct { Text string; Value float64 }
type Frame struct {
    Timestamp time.Time
    Group string
    Values map[string]float64
    Families map[string]map[string]float64
}
type Batch struct {
    Host Identity
    Timestamp time.Time
    Frames []Frame
    Info map[string]Field
    Failed map[string]string
}
type Sample struct {
    Timestamp time.Time `json:"timestamp"`
    Values map[string]float64 `json:"values"`
}
```

Use `cpu`, `memory`, `network` and `io` as stable group names. A frame includes all available values in that group. Family keys end in a space and IN, OUT, RX Errors, TX Errors, RX Drops, TX Drops, Read or Write as applicable. IO utilization uses a device label alone. Both directions stay nonnegative in storage, transport and display. The history body is an ordered JSON array of Sample with an empty object for missing values. The info body maps names to the existing scalar JSON. Info history reuses the scalar page shape.

## Task 1. Linux sampler and settings (1.1–1.5)

Files: `VERSION`, `internal/config/{config,os_metrics,os_metrics_test}.go` and `internal/osmetrics/{model,host_linux,cpu_memory_linux,devices_linux,sample_linux,sample_other}.go` with adjacent tests.
Interfaces: `AgentConfig.OSMetrics OSMetricsConfig` with HostInfo, CPU, Memory, Network, IO bool, Interval time.Duration and NetworkInterfaces, IODevices []string. `Enabled() bool`, `Performance() bool` on the config. `osmetrics.Supported() bool`, `NewSampler(config.OSMetricsConfig) *Sampler`, `(*Sampler).Sample(ctx context.Context, now time.Time, performance, refresh bool) Batch`. `Group(name string) string`, `Unit(name string) string`, `IsFamily(name string) bool`, `IsText(name string) bool` and ordered `InfoNames []string` form the shared catalog.

- [x] Reproduce the pending 0.16.0 test failure via `make check-version`, change VERSION once and rerun for a pass.
- [x] Add TestOSMetricsConfig with omitted, only-memory, explicit list, 7s inheritance, 2s override, duplicate, null and subsecond cases. Assert `cfg.OSMetrics.Memory && !cfg.OSMetrics.CPU && cfg.OSMetrics.Interval == 7*time.Second`. Run `go test ./internal/config -run OSMetric` for red.
- [x] Implement strict node parsing with existing logFields after collector defaults. Run `go test ./internal/config` for green.
- [x] Under a fixture filesystem test case normalization, repeated and conflicting hosts rows, no hostname, multiple local addresses, metadata read failures and Linux boot instant. Verify `short.ID != qualified.ID`. Run `go test ./internal/osmetrics -run Host` for red.
- [x] Implement local-only identity and sparse field sampling per D2/D4. Use a versioned name digest, sorted addresses, bounded reads and an unsupported stub. Prime rates at startup. Rerun host cases for green.
- [x] Test aggregate deltas, guest overlap, decreasing counters, missing fields, non-4K pages, zero swap and 16 GiB total with 6 GiB available. Assert `frame.Values["memory.utilization"] == 62.5`. Run `go test ./internal/osmetrics -run 'CPU|Memory|Swap'` for red.
- [x] Implement D3 conversions and separate clocked baselines. Rerun for green. Share a read of stat and meminfo when due together.
- [x] Test exclusions and exact overrides, NVMe partitions, md, duplicate mapper targets, hotplug, reset and idle write latency. For 20 reads, 30ms, 80 sectors and 500ms busy in 2s expect 10 IOPS, 1.5ms, 20480 B/s and 25%. Run `go test ./internal/osmetrics -run 'Network|Device|Disk'` for red.
- [x] Implement filtered topology and direction calculations. Enforce size bounds and cancellation. Verify `go test -race ./internal/config ./internal/osmetrics` and `GOOS=windows CGO_ENABLED=0 go build ./internal/osmetrics`. Hold for both reviews.

## Task 2. Host persistence (2.1–2.3)

Files: `internal/store/os_metrics.go`, `os_info.go`, `os_metrics_test.go`, `os_info_test.go`, `os_usage_test.go` in that directory, existing registration, checkpoint, segment state and usage paths, `internal/selfmon/model.go`.
Interfaces on *store.Segments consume task 1 types and expose:

```go
WriteOS(ctx context.Context, b osmetrics.Batch) error
VisitOS(ctx context.Context, id, group string, from, to time.Time, visit func(osmetrics.Frame) error) error
OSInfo(ctx context.Context, id string, to time.Time) (map[string]Point, error)
OSInfoHistory(ctx context.Context, id, name string, from, to time.Time, cursor *HistoryCursor) (HistoryPage, error)
```

- [x] Test two hosts, overlapping segments, failure midway, empty frames, cancellation and retained zeros. Assert `len(got) == 2 && got[0].Values["cpu.user"] == 0` with key presence. Run `go test ./internal/store -run TestOS` for red.
- [x] Add a versioned host prefix with stable type tags. Serialize compact bounded frames in one active update per batch and read via pinned segment walks. Rerun frame cases.
- [x] Test host field comparisons after restart, unchanged original timestamp after retirement, stale cursors, boundary state and full page of 25. Verify `page.AtStart.Timestamp.Equal(first) && len(page.Records) == 25` fails first.
- [x] Reuse scalar codecs and segmented lookup and pagination, retaining only the sparse fields as predecessors. Compare against committed state in the batch. Rerun info tests.
- [x] Test separate `os_metrics` totals across generation handoff and abrupt reopen with and without OS data. Check `totals[selfmon.OSStorage] > 0` and unchanged SQL/self totals before updating accounting.
- [x] Integrate owner validation, usage history, checkpoints, depth and retirement. Run `go test -race ./internal/store`. Hold for both reviews.

## Task 3. Worker and read-only API (2.4, 3.1–3.2)

Files: `internal/monitor/os_metrics.go`, `internal/api/{api,history,os_metrics}.go`, `cmd/yama/main.go`, matching package tests.
Interfaces: `monitor.NewOS(cfg config.OSMetricsConfig, db *store.Segments, log *slog.Logger) *OSMonitor`, `Run(ctx context.Context)`, `State() (state, hostID string, generation uint64)`. A generation change during a read invalidates the result even when the host has returned to its original identity. `(*api.Server).SetOSMetrics` installs the monitor with group availability and the task 2 read methods. `StopOSMetrics()` drains it.

- [x] Test immediate priming, separate 60s cadence, retries with self off, no overlapping ticks, host change, cancellation and safe incident logging. Check `failures == 1 && recoveries == 1` after two identical failures within a minute and a success. Run `go test ./internal/monitor -run OS` for red.
- [x] Add the sequential worker and D8 diagnostics, skip unsupported platforms. Rerun with fake clocks, sensitive data and text and JSON capture.
- [x] For each OS route test discovery states, duplicate parameters, host and SQL mismatch before and during reads, disabled groups, range limits, cancellation and cursors. Assert `w.Code == 409 && !strings.Contains(w.Body.String(), sentinel)`. Run `go test ./internal/api -run OS` for red.
- [x] Implement D6 and [API scenarios](specs/metric-api/spec.md). Bind cursors to selectors and bounds. Buffer complete bounded output, release two reader slots on all paths, verify identities again. Rerun route cases.
- [x] Add a startup test that observes enabled host data while PostgreSQL is unavailable and self monitoring off. Verify failure before connecting worker lifetime to the existing context and wait group.
- [x] Run `go test -race ./cmd/yama ./internal/monitor ./internal/api` and `GOOS=windows CGO_ENABLED=0 go build ./cmd/yama/...` with output in a temporary path. Review both contracts and quality.

## Task 4. Dashboard contract and host navigation (4.1–4.3)

Files: `internal/web/config/{config,os_metrics}.go`, `internal/web/agent/{agent,os_metrics}.go`, `internal/web/server/{server,source_context,diagnostics}.go`, dashboard and panel templates, `internal/web/server/assets/app.js` and adjacent tests.
Interfaces: `config.Graph.OS bool`. Add `agent.OSState{State, HostID string}`, `(*Client).SourceWithOS(ctx context.Context) (source.Descriptor, OSState, error)` using one discovery request. Carry the host selection in the dashboard and each OS panel view. Implement these client methods:

```go
OSHistory(ctx context.Context, sourceID, hostID string, names []string, family string, from, to time.Time) ([]osmetrics.Sample, error)
OSInfo(ctx context.Context, sourceID, hostID string, to time.Time) (map[string]*Scalar, error)
OSInfoHistory(ctx context.Context, sourceID, hostID, name string, from, to time.Time, cursor string) (json.RawMessage, error)
```

- [x] Test equal SQL and OS names, invalid unit mixtures, unknown fields, rate, area and table rules. Assert `graphs[0].OS && !graphs[1].OS`. Run `go test ./internal/web/config -run OS` for red.
- [x] Decode strict optional source using task 1 catalog. Rerun all config tests.
- [x] Add client fixtures for malformed ordering, unknown keys, negative counters, unverified payload, conflicts and older versions. Assert `len(samples) == 0 && err != nil` for incomplete history before implementing.
- [x] Implement bounded verified reads, distinct host conflict and existing SQL conflict paths. Use D6 bodies and selectors. Verify `go test ./internal/web/agent`.
- [x] Test restored and live navigation with unchanged SQL scope, delayed fragments and cross-agent incidents. Assert stale content disappears and `Use current host` is offered only for pinned mismatches. Verify failure in `go test ./internal/web/server -run OS`.
- [x] Implement host selectors, status states, late result invalidation and D8 diagnostic policy. Existing SQL-only pages retain old behavior. Verify `go test -race ./internal/web/...` then both reviews.

## Task 5. OS table, charts and browser behavior (4.4–4.6)

Files: `internal/web/server/{table,os_metrics,self,self_units}.go`, `internal/web/server/templates/table.tmpl`, assets `table.js` and `zoom.js`, `internal/web/chart/{chart,zoom,dynamic_lines}.go`, associated tests and `internal/web/server/testdata/os_metrics.cjs`.
Interfaces: route OS graphs through `(*Server).fetchOS(ctx context.Context, view panelView, window chart.Options, q url.Values, sourceID string) panelView`. Consume task 4 methods and retain the existing `chart.Series` breaks, shared scaling and history view contracts.

- [x] Test a historical boot, missing field, 128 GiB memory, exact cutoff, escaped text and frozen drawer. Assert `value == "128 GiB"` and that the original observation time survives. Verify failure in `go test ./internal/web/server -run OSTable`.
- [x] Fetch the table in one request. Format host-specific values consistently in snapshots and row history, using the browser timezone for boot. Rerun table cases.
- [x] Add chart tests with 1024 B/s IN and 2097152 B/s OUT. Expect `out == 2 && unit == "MiB/s"` in the plot and unmodified positive input. Test nonnegative IO, zero versus missing, reload, gaps, hidden CPU Count and OS logical size display. Run affected server and chart tests for red.
- [x] Render named frames and changing members in existing controls. Show IN and OUT as separate nonnegative lines. Apply one scale per visible range, preserve independent breaks, units, statistics, colors and source identity on local redraw. Rerun tests.
- [x] Write browser tests for all 15 panels with fixture data. Exercise disabled/older agents, lazy loads, independent IN and OUT selection, dense range and zoom, standalone links, table history, stale hosts, popovers and narrow/wide layouts. Run `make build` and `node --test internal/web/server/testdata/os_metrics.cjs` and resolve observed failures test-first.
- [x] Run `go test -race ./internal/web/...` and the relevant existing browser suite. Hold for both reviews.

## Task 6. Working examples, guides and handoff (5.1–5.4)

Files: `grouped_examples_test.go`, `configs/{config,graphs}.yaml.example`, `sandbox/{config,graphs}.yaml`, `README.md`, `docs/{README,agent,api,graphs,logging,self-monitoring,os-metrics}.md` and `internal/web/server/self_catalog.go` for the usage help.
Interfaces: the task 1 catalog, task 4 graph format and task 5 behavior. Verify against [operator scenarios](specs/project-documentation/spec.md).

- [x] Test `len(osPanels) == 15 && osPanels[0].Table`, all seven labels in order ending CPU and Memory, nonempty distinct help, exact series and families, agent defaults and unchanged UAT. Run `go test . -run Group` for red.
- [x] Populate both graph files with the same ordered panels and [descriptions](panel-help.md). Enable the primary sandbox groups and keep the agent example opt-in. Verify `go test . -run Group` and browser examples.
- [x] Explain activation, templates, calculation caveats, identities, read limits, API responses, logs and rollback. Verify links, example consistency and absence of Cyrillic characters in added repository content. Hold for both reviews.
- [x] Exercise Linux off, 5s and 1s with matching local fixtures and isolated temporary stores. Record CPU, RSS, writes and storage impact, limitations and observed UI results. Never touch shared services.
- [x] Run `make build`, `make check-version`, `make lint`, `make test`, affected race tests, Windows cross-builds, applicable browser checks, `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, `git diff --check`, `git diff --cached --check` and `git diff --no-index --check -- /dev/null FILE` for each addition. Expect clean diagnostics. New-file differences alone can return 1.
- [x] Reconcile all checklist entries, perform a full spec and quality review, resolve issues, repeat affected checks. Report the working tree and evidence to the maintainer, then pause before verification, archive and the single approved commit.

## Task 7. Maintainer feedback on OS ordering and CPU lines (6.1–6.3)

Files: `grouped_examples_test.go`, both graph YAML files, `internal/osmetrics/model.go`, `internal/api/os_metrics.go`, `internal/web/config/os_metrics.go`, `internal/web/server/os_metrics.go`, associated tests and browser fixtures, README and applicable user guides.

- [x] Add failing tests for `cpu.total` as a derived CPU percentage (request alone, alongside components, prior frames, zero and gaps). Implement without adding a storage slot, with no extra host reads. Check the catalog, API, labels and rejection of stacking the total. Keep optional component-only stacks supported.
- [x] Test both examples and browser rendering first. Keep the ungrouped Server State table on top. Make OS the first named category, preserve the Operating System row label and logical usage series. Put the example Connectivity chart under Activity. Plot Total first and seven modes as ordinary lines. Verify the Total tooltip, visibility, zoom and component-only custom area coverage.
- [x] Sync the panel copy and English guides. Run focused Go and browser checks and independent review. Keep the version at 0.16.0. Leave everything unstaged for further feedback.

## Linux sampling measurements during apply

Two local trials used Debian in WSL, temporary Linux filesystems for each
Badger store, one selected interface and four whole block devices. The
agent retried the same non-listening loopback PostgreSQL endpoint with
self-monitoring off. Enabled runs used all five groups. A two-second
warm-up preceded each measurement. The 5s runs inherited the collector
interval. The 1s runs set an explicit override.

| Seconds | OS sampling | CPU, % of one core | Mean RSS, MiB | Process writes, KiB | Store growth, KiB |
| --- | --- | ---: | ---: | ---: | ---: |
| 65 | Off | 0.862 | 16.55 | 12 | 0 |
| 65 | 5s | 0.923 | 17.21 | 44 | 16 |
| 65 | 1s | 1.123 | 19.81 | 92 | 76 |
| 90 | Off | 0.744 | 16.51 | 16 | 0 |
| 90 | 5s | 0.944 | 16.92 | 32 | 20 |
| 90 | 1s | 1.233 | 20.07 | 156 | 108 |

The CPU figure uses user and system ticks for the whole process. RSS
was sampled every second. Writes use the change in Linux process
`write_bytes`. Growth uses allocated file blocks in the open store.
These short trials include retry overhead, kernel caching, scheduling
and Badger allocation effects. Device counts, database work and segment
maintenance can change costs considerably. Do not extrapolate retention
or production resource requirements from these runs.
