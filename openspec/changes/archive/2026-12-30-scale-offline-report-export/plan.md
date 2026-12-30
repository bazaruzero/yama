# Scalable offline export implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** Export a complete retained interval with offline zoom and comparison in one file.
**Architecture:** Capture verified evidence in bounded blocks, stage compressed blocks in a private spool and expose an indexed manifest to the embedded reader. Replay the selected blocks with the existing chart semantics.
**Tech Stack:** Go 1.27.1, standard library, embedded JavaScript and WebAssembly, Playwright.
**Spec:** [design](design.md), [requirements](specs/web-dashboard/spec.md), [settings](specs/ui-config/spec.md), [guide](specs/project-documentation/spec.md), [tasks](tasks.md).

## Global Constraints

- Existing main checkout. English throughout. Test first. No staging, commits, archive or publication during apply.
- One complete HTML with all selectable detail, independent A/B evidence and no network on replay. Keep live limits, source and host checks, privacy, safe diagnostics, original precision and existing dependencies.
- Two shared export slots, 64 KiB settings, 10 s request-body timeout, 1GB final file and 30m preparation defaults. No period limit. Release temporary data on every exit.
- The controller owns integration, shared configuration, packaging, version and final checks. Each task has a dedicated implementer and an independent review covering both the implementer and integration changes.

## Review Focus

- Two legal readings at one timestamp must survive pagination and splitting exactly once.
- A reset, label change or missing member at a block edge must survive zoom.
- A compressed payload can fit while the final attachment exceeds its budget.
- An interrupted transfer must release storage and never publish a partial download.
- A late selection or damaged block must never substitute results for another panel or period.

---

### Task 1: Capture and stage

**Files** — Implementer owns `internal/web/server/report_capture.go`, `report_chart.go`, `report_table.go`, `internal/web/agent/gauge_history.go`, `internal/web/chart/report.go` and accompanying tests and helpers. Controller owns `VERSION`, `internal/web/config/{agents,config}.go`, `internal/web/server/directory.go`, `report_spool*.go`, `report_blocks.go` and tests.

**Interfaces** — Produce `func (s *Server) walkReport(ctx context.Context, g config.Graph, window timeRange, sourceID string, os agent.OSState, emit func(timeRange, reportEvidence) error) (*reportChart, error)`. Emit bounded evidence with its absolute inclusive interval in chronological order. Each chart piece covers all its inputs. A table may instead emit chunks newest first per metric with only that metric in Metrics, its original opening once at the end. Represent empty or disabled inputs explicitly. Return chart metadata including eligible keys and colors for preferences. Never retain the emitted history. Controller supplies `reportSpool` with Write, ReadAt and Close and `config.SystemConfig.Export` with EffectiveMaxSize() int64 and EffectiveTimeout() time.Duration.

- [x] Run `make check-version` to see the old version rejected. Controller writes 1.1.0 once. Rerun for PASS.
- [x] Add `TestWalkReport` cases for 3,201 and 5,760 precision-only gauge readings, repeated zeros, a later conflict, verified split bounds, typed and table continuity, status and OS. Force multiple pieces and verify all points. Example assertion:
  ```go
  if count != 5760 || zeros != 5760 { t.Fatalf("count=%d zeros=%d", count, zeros) }
  ```
- [x] Run `go test ./internal/web/server -run WalkReport` for RED. Implement the walker with bounded windows and cursor progress. Carry lookback, totals, reset and global rank eligibility correctly. Preserve optional evidence and one diagnostic per logical input. Keep live behavior unchanged. Verify GREEN.
- [x] Controller tests strict export defaults, invalid YAML, spill, random access, deduplication, lossless encoding and cleanup. Run `go test ./internal/web/... -run 'ExportConfig|ReportSpool|ReportBlock'` red then green. Store compressed blocks separately from small metadata, using original timestamp precision.
- [x] Run `go test ./internal/web/...`. Review the uncommitted task diff and record a checkpoint.

### Task 2: Deliver and replay

**Files** — Implementer owns incremental chart replay in `internal/web/chart`, `internal/web/server/report_replay.go`, `report_chart.go`, `os_metrics.go` and focused tests. Controller owns `internal/web/server/report{,_html,_reader,_blocks}.go`, `templates/report.tmpl`, `reader/start.js`, `cmd/yama-report/main_js.go`, `cmd/yama-web/main.go`, table indexing, attachment tests and related integration.

**Interfaces** — Implementer supplies `func (s *Server) replayBlocks(ctx context.Context, view panelView, q url.Values, visit func(func(*reportChart) error) error) (panelView, error)` using a repeatable chronological traversal intersecting the requested bounds. Controller supplies the iterator, initial palette and paired scale. The controller consumes Task 1's walker and spool, exposes `OpenReportBlocks(raw []byte, load func(int) ([]byte,error)) (*ReportReader,error)` and keeps the reader's Panel, PanelPair, History and HistoryB behavior.

- [x] Add `TestReplayBlocks` comparing multi-piece output to uninterrupted input for named lines, stacks, OS, dynamic families, rank, reset, denominator, sampled settings, gaps and narrowed windows:
  ```go
  if got.Chart != want.Chart || got.Legend != want.Legend { t.Fatal("block boundary changed replay") }
  ```
- [x] Run `go test ./internal/web/... -run ReplayBlocks` for RED. Carry baselines and exact statistics over pieces. Reuse bounded resolution and use additional passes for global ranking and scale. Do not assemble the complete raw panel. Verify GREEN.
- [x] Controller adds RED tests at the export route and reader for the old payload ceiling, indexed table cutoffs and ties, damaged references, cancellation and a final size smaller than the HTML. Verify no attachment for failures.
- [x] Replace full-buffer generation with a prepared response, exact byte count and bounded copy, apply settings and shutdown cancellation. Embed separate inert blocks and load them on demand from Wasm. Preserve the existing paired selection, history and privacy contracts.
- [x] Run `make build && go test ./internal/web/...`, inspect any stale expectations and verify the new cases pass. Obtain independent review and record a checkpoint.

### Task 3: Exercise and document real downloads

**Files** — Implementer owns `internal/web/server/testdata/offline_report.cjs` and related browser fixtures. Controller owns `README.md`, `configs/webui.yaml.example`, `docs/charts.md`, `docs/dashboard.md`, `docs/development.md` and large fixture verification.

**Interfaces** — Consume Task 2's built dashboard, dashboard POST and ordinary single-file controls. No extra service.

- [x] Add browser coverage for long single and A/B downloads including a boundary spike and hidden category. Verify the former failure with a baseline binary. Check reload and rapid zoom changes, original readings, paging and no network:
  ```js
  assert.deepEqual(networkRequests, []);
  ```
- [x] Run `node --test internal/web/server/testdata/offline_report.cjs` against the review build. Verify GREEN. Record representative data volume, memory, timing and HTML size.
- [x] Document settings, staging, privacy, supported deployments, rollback and recovery. Verify the example loads with the new binary.
- [x] Run `make build`, `make check-version`, `make lint`, `make test`, `go test -race ./internal/web/...`, documented browser checks, `openspec schema validate superpowers-bridge`, `openspec validate --all --strict` and whitespace checks including new files. Review the task and entire uncommitted change. Stop for the DBA. Only after approval rerun the version check and follow the repository's verify, retrospective, archive and single-commit workflow.
