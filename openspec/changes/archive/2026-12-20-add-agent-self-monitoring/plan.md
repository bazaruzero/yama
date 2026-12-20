# Agent Self-Monitoring Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development. Track each step with checkboxes.

**Goal:** Provide the selected agent's own process and collector history through an embedded dashboard.

**Architecture:** Sample with an independent clock and cache the slower disk scan separately. Keep stable series identifiers and explicit missing values. The agent owns history and live state. The frontend owns presentation.

**Tech Stack:** Go 1.27.1, x/sys, Badger v4, pgxpool, Go templates and embedded JS/CSS.

**Spec:** [design](design.md), [decisions](brainstorm.md) and [capability deltas](specs/).

## Global Constraints

- Work in the existing main checkout. No staging, commits, archive or publication during apply.
- English repository content. No third-party additions. Use CGO_ENABLED=0 for builds.
- No SQL, privilege changes, new probes or host modifications for self monitoring.
- Use TDD, inspect each failing test, run focused tests, review each task and the complete diff.
- Work in the yama directory. The controller owns the integration steps within each task.
- Numeric samples use map[string]float64. Missing means unknown. Units are MiB, KiB/s for I/O,
  MiB/s for allocations, ms for durations, percent for CPU, /s for rates and counts for gauges.

## Review Focus

- Counter resets and missing proc fields must never yield a negative spike or a fake zero.
- A change of PostgreSQL target must retain self history and isolate database readings.
- Shutdown while a sweep or a reconnect is active must release workers before storage.
- Grouped and suppressed writes must contribute only committed values to the stored rate.
- Old or disabled agents must keep ordinary dashboards usable.

---

## Task 1: Local measurements and persistent history

**Sampler owner:** internal/selfmon/process*.go, runtime*.go, cgroup*.go and matching tests.
**Controller:** VERSION, internal/config, internal/store/self*.go, internal/selfmon/model.go and corresponding tests.

- [x] Verify baseline make test, change VERSION once to 0.14.0 and run make check-version.
- [x] Fail TestSelfConfig on settings defaults and rejection, implement strict self_monitoring in internal/config and pass go test ./internal/config.
- [x] Fail TestProcessRates and TestCgroupIO on fixtures. Implement selfmon.NewProcess(dataDir, cgroupMode string) *Process and (*Process).Sample(now time.Time) (map[string]float64, map[string]string). Second map contains only safe per-series reasons for unavailability. Keep no imports of project packages in this sampler. Support non-Linux builds with runtime metrics and absent Linux values.
- [x] Check 1.5 CPU seconds over 1s on 16 host CPUs gives 150 and 9.375 percent. Use getrusage, /proc/self/status, io, fd, host CPU count, statfs and runtime/metrics. Avoid forced GC. Read only own cgroup v2, auto requires credible exclusive membership, enabled confirms isolation, disabled skips cgroup reads. Avoid attributing shared or unavailable I/O in auto. No process enumeration, no new dependencies. Handle counter reset, missing data, first sample, zero and cancelled writes. Test real Linux, synthetic inputs and go test ./internal/selfmon.
- [x] Emit exactly these sampler keys when available. cpu_user cpu_system cpu_total host_user host_system host_total rss anon file shared swap heap_alloc heap_live heap_goal heap_released alloc_rate disk_read disk_write disk_cancel logical_read logical_write sys_read sys_write iops_read iops_write fs_total fs_used fs_available fs_percent goroutines threads gc_auto gc_forced gc_pause voluntary involuntary minor_faults major_faults fd_open fd_limit. Total/used/available filesystem values in MiB, GC pause milliseconds per second. Settings and modeling in other files come from controller.
- [x] Fail TestSelfHistory on inclusive ordered ranges across sources, expiry and cancellation. Add versioned keys, bounded scans, deletion and sizes to internal/store/self.go and model types in internal/selfmon/model.go. Pass go test ./internal/store.

## Task 2: Job telemetry and live agent endpoints

**Collector owner:** internal/collect, internal/postgres and write-count paths in internal/store (exclude self.go).
**Controller:** internal/monitor, internal/api, cmd/yama/main.go and shared status model.

- [x] Fail TestJobTelemetry for a four-worker 250ms peak during 5s, repeated failure, recovery, source retry and log window reset. Verify actual grouped, dynamic, multi, text and changes_only writes with real Badger. Include empty snapshots, partial writes and cancelled jobs.
- [x] Implement collect.NewTelemetry(now time.Time) *Telemetry, (*Scheduler).SetTelemetry(*Telemetry), (*Telemetry).Sample(now time.Time) map[string]float64 and (*Telemetry).Status() selfmon.Collection. Use the shared types in internal/selfmon/model.go. One owner per scheduler. Use existing pool and job hooks with no extra SQL. Update count paths in store only as needed to count persisted values. Don't modify existing public behavior. Verify go test -race ./internal/collect ./internal/postgres ./internal/store.
- [x] Emit jobs values stored failed timeouts skipped (per second), healthy failing untested suspended (mutually exclusive), query_avg query_max collection_avg collection_max wait_avg wait_max (ms), running_avg running_max pending_avg pending_max workers acquired idle connections max_connections connected (0 or 1) retries (attempts per interval). Timeouts subset of failures. Show safe last success, incident and connection data. An ongoing full outage suspends jobs rather than causing extra failures.
- [x] Fail TestMonitoring and TestSelfAPI for disabled/startup/outage, retention cutoff, header, bounded requests, shutdown, safe errors and recovery. Wire selfmon.Process and collect.Telemetry through internal/monitor, cmd/yama/main.go and internal/api. Verify with go test -race ./cmd/yama ./internal/api ./internal/monitor.

## Task 3: Agent directory and built-in dashboard

**Directory owner:** internal/web/agent/agent.go discovery, internal/web/server/health.go, directory.go, templates/agents.tmpl, assets/agents.js and agents.css and corresponding Go/browser tests.
**Controller:** catalog, history client, page, charts and annotations under internal/web, embedded assets, browser tests.

- [x] Fail directory fixtures for enabled, disabled, missing header, unavailable and recovery. Preserve original source JSON and one request per check. Carry Yama-Self-Monitoring response header into status. Render a sixth unsorted Self monitor column with accessible SVG icons. View links to /agents/{id}/self-monitoring, other hints Disabled, Unavailable, Unsupported. Preserve five original sortable columns, filters, narrow layout and alignment. Test go test ./internal/web/... and testdata/agent_directory.cjs.
- [x] Fail TestSelfCatalog and TestSelfDashboard for 29 panels, eight groups, status and range requests, no closed history and disabled states. Build a fixed catalog and sibling dashboard with a current overview at /agents/{id}/self-monitoring. Add safe live status and per-panel history clients, first-party chart integration and no new web YAML.
- [x] Check CPU three-place presentation, threshold lines, markers, outage shading, focused zoom, tooltips and hidden categories with browser fixtures in internal/web/server/testdata/self_monitoring.cjs. Verify go test -race ./internal/web/....

## Task 4: Operator guidance and handoff

**Guide owner:** README.md, docs/agent.md, docs/dashboard.md, docs/api.md, docs/logging.md, docs/README.md, docs/self-monitoring.md and configs/config.yaml.example.
**Controller:** Linux overhead comparison, integration checks, final review and task tracking.

- [x] Explain scope, configuration, units, data visibility, permissions, version support, temporary outage, cleanup, logs, limits, API and rollback. Verify examples against actual settings and validate links. Run go test ./... from the root.
- [x] Compare off, 5s and 1s on the same loopback workload. Run make build, make check-version, make lint, make test, race and browser checks, schema and strict validation and whitespace checks. Report actual evidence and any limitations.
- [x] Review the whole unstaged diff against the base. Stop for the maintainer. Only after explicit approval run make check-version, verify, retrospective, archive and the single authorized local commit.

## Task 5: Allocated disk usage after maintainer review

**Disk reader owner:** internal/selfmon/disk_linux.go, disk_other.go and disk_linux_test.go only.
**Controller:** internal/monitor, internal/selfmon/model.go, internal/store/self*.go, internal/web/server, docs and change artifacts.

- [x] Fail a sparse-file test, then implement selfmon.DiskUsage(ctx context.Context, dir string) (map[string]float64, error). Return allocated MiB for lsm, vlog, memtable_wal, badger_other and size from Linux metadata. Scan direct regular files in batches without recursion or symlink traversal. Respect cancellation, skip duplicate hard links, return errors for incomplete scans and provide an unsupported stub elsewhere. Run go test -race ./internal/selfmon.
- [x] Fail and pass focused tests for independent startup and 60s refresh, hourly growth, missing values and compatibility with old history. Keep stored filesystem units intact.
- [x] Fail and pass dashboard tests for the five KiB series, growth, GiB volume charts and all four descriptions. Update the operator guide. Compare a disposable Linux fixture with du, check the browser, run project gates and review before returning to the maintainer.

## Task 6: Automatic units after maintainer review

**Guide owner:** internal/web/server/self_catalog.go (descriptions only), internal/web/server/self_descriptions_test.go, docs/self-monitoring.md and docs/api.md.
**Controller:** scaling, rendering, cached zoom, web and browser tests, integration and change tracking.

- [x] Test and explain adaptive units in the 12 affected English descriptions and operator docs. Size and byte rate units use B through EiB (1024), retaining /s or /h. Duration units use ns, µs, ms, s (1000). GC pause time per second uses ns/s through ms/s. Preserve the meaning, examples, limits and prior source and scope explanations. API and stored units remain unchanged.
- [x] Fail and pass tests for visible in-window peaks before averaging, negative growth, zeros, missing data and precision. Implement a shared scale per panel and preserve the other 17 graphs.
- [x] Check initial, focused, refreshed and locally zoomed plots, labels, legends, hidden series and small components. Validate project gates, perform reviews and hold for feedback without a commit.

## Task 7: Logical storage by source

**Accounting owner:** internal/store transactional accounting and focused tests, including writeSelf and cleanup mutations in self.go.
**Controller:** history read path and prefix in internal/store/self.go, internal/store/usage_history.go, selfmon, monitor, API, web, documentation, integration and checks.

- [x] Fail tests for baseline and committed mutations then implement (*BadgerStore).StartLogicalUsage(ctx context.Context) error and (*BadgerStore).LogicalUsage() map[string]int64 returning estimated bytes keyed by self_monitoring, bare source IDs and optional unassigned. Include metadata, overwrites, suppression, grouped and snapshot writes and cleanup. Test offline use with go test -race ./internal/store.
- [x] Fail and pass minute measurement, retention, restart and isolation tests. Store separate usagePrefix records, add exclusive storage_by_source history query and validate source identities and aligned arrays.
- [x] Fail and pass dashboard, unit and browser checks for a thirtieth chart with separate logical and physical meanings, prior targets, zoom and visibility. Update documentation.
- [x] Verify a real directory across restarts, project gates and independent reviews. Stop before archive or commit.

## Task 8: Restartable low-impact logical accounting

**Scanner owner:** internal/store/logical.go and new internal/store/logical_scan_test.go only.
**Controller:** checkpoint implementation, startup, settings, monitor, API, UI, integration, documentation and verification.

- [x] Fail and pass bounded scan tests. Replace the long snapshot with short transactions over successive ordered ranges. Pause outside transactions and locks. Budget keys, approximate bytes and active time. Back off on concurrent writes. Preserve exact committed changes before, during and after each chunk, including deletes and replacements. Support cancellation, restore of partial progress and a ready fast path. Run store race tests.
- [x] Fail and pass config and checkpoint tests. Consume a valid, latest checkpoint before registration, invalidate stale data, and save one small snapshot at orderly shutdown. Skip incomplete publications and prevent per-write persistence. Update both YAML files.
- [x] Fail and pass monitor, API and UI tests for the independent switch, disabled and initializing states. Keep stable behavior for ready and older agents. Align English guides.
- [x] Test disk writes, cold recovery, normal restart, disabled runs and forced interruption. Run all gates, inspect reviews and wait for maintainer testing.

## Task 9: Incremental recovery after maintainer review

**Settings and web owner:** internal/config/self*.go, configs/config.yaml.example, sandbox/config.yaml, internal/selfmon/model.go, internal/web/agent/self*.go, internal/web/server/self*.go and testdata/self_monitoring.cjs.
**Controller:** internal/store, cmd/yama, internal/monitor, API integration, docs, OpenSpec, browser and live checks.

- [x] Test then implement strict self_monitoring.storage_by_source.checkpoint_interval using SelfMonitoringConfig.CheckpointInterval (time.Duration), default 60s and minimum 10s. Check integer seconds, durations, invalid, overflow, duplicate and disabled settings. Add explicit 60s to both YAMLs and explain the independent switch. Run go test -race ./internal/config.
- [x] Fail and pass tests for selfmon.StorageUnavailable ("unavailable") in the history state allowlist, isolated empty response and panel text Unavailable. Extend the Chrome fixture alongside existing disabled/initializing cases. Update the built-in English description for permanent internal accounting, tail-only recovery, missing metadata, opt-out and minute samples. Run focused go test -race ./internal/web/agent ./internal/web/server. Controller runs Chrome.
- [x] Fail and pass store tests with go test -race ./internal/store. Bootstrap before registration. Keep prefix registration atomic, checkpoint compact time boundaries, tail seeks, exceptional adjustments and closed snapshot recovery. Check trusted clean restarts, failed writes, replacement, deletion, source changes, grouped and dynamic records, cancellation, corruption and repeated interruption.
- [x] Test then integrate independent cadence and combined saves in internal/monitor, live startup and shutdown in cmd/yama. Check suppressed history with accounting active, safe logs and recovery in go test -race ./cmd/yama ./internal/monitor ./internal/api.
- [x] Test and rename the final Agents column and mobile label to Self monitor in internal/web/server/templates/agents.tmpl. Verify directory_render_test.go and testdata/agent_directory.cjs. Preserve the page title and links.
- [x] Check abrupt process termination, write volume, browser regression and Go gates. Update operator instructions. Run strict OpenSpec, diff checks, task and full reviews. Hold on main for maintainer review.
