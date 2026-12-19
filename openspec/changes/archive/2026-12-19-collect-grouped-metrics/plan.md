# Grouped metrics implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development with test-driven development and separate task reviews.

**Goal** — Collect one SQL row and publish every retained output together.

**Architecture** — Top-level jobs use the existing scheduler. The PostgreSQL adapter validates one result, the collector translates it and the source-scoped store performs one atomic update.

**Tech stack** — Go 1.27.1, pgx v5, yaml.v3, Badger v4 and PostgreSQL. Run Go and Make in WSL Debian from the YAMA root.

**Spec** — [design.md](design.md), [specs](specs), [tasks.md](tasks.md) under openspec/changes/collect-grouped-metrics. Read the relevant deltas.

## Global Constraints

Work directly in yama on main per AGENTS.md. English repository content only. No new dependencies, staging, commits, archive, releases or pushes. The controller owns VERSION, tracking, final checks and maintainer handoff. Use one query, one connection slot, one bounded timeout, one UTC cycle time and one atomic publication. Preserve ordinary definitions, API, disk records, logs and source scope. Follow RED, GREEN and refactor for each unit. Add tests first, capture failures, run the package tests and build affected packages. Keep progress in tasks.md through the controller. Defer all commit points to the single approved post-review commit.

## Review Focus

- Collision between a group child and a later definition or a disabled output.
- Invalid nested JSONB, nonfinite numbers and final cursor errors, including sensitive data.
- A conflict after a point has already been added to the write transaction.
- A group that outlasts the next due cycle or times out without publishing.
- Inherited wait category prefixes and renamed series on both dashboards.

## Task 1: Definitions and PostgreSQL results

**Files** — internal/config/config.go, internal/config/group.go, internal/config/group_test.go, internal/postgres/group.go and internal/postgres/group_test.go.

**Interfaces** — Add config.MetricTypeGroup, Metric.Outputs []MetricOutput and config.MetricOutput with Name, Type, ChangesOnly, Columns and ValueType following Metric. Expose (*postgres.Pool).QueryGroup(ctx context.Context, query string, outputs []config.MetricOutput) (map[string]GroupValue, error) with postgres.GroupValue fields Number float64, Text string and Values map[string]float64.

- [x] Write TestGroupConfig cases for one file or inline job with all output types, legacy definitions, changes_only, disabled declarations, collisions in either order, nulls, duplicates, unknown fields and unsupported output settings. Run go test ./internal/config -run Group and observe rejection of the valid group.
- [x] Implement strict node validation and namespace registration in internal/config. Check the enabled file resolver, interval inheritance and timeout validation. Run go test ./internal/config.
- [x] Add TestGroupRows using existing row fakes for reordered aliases, exact types, NULL, surplus or absent rows and columns, malformed objects, invalid children, dynamic limits, empty objects and cursor failure. Check sanitized diagnoses. Run go test ./internal/postgres -run Group before implementation.
- [x] Implement the adapter using p.query and pgx row metadata, existing conversions and safe invalid-result diagnostics. Validate every output before returning. Check no sensitive values in runtime diagnoses. Run go test ./internal/config ./internal/postgres and go build ./internal/config ./internal/postgres.

## Task 2: Atomic publication and job behavior

**Files** — internal/store/{scoped,snapshots,group,group_test}.go and internal/collect/{collector,group,group_test}.go.

**Interfaces** — Consume config.Metric.Outputs []config.MetricOutput and (*postgres.Pool).QueryGroup(context.Context, string, []config.MetricOutput) (map[string]postgres.GroupValue, error). Values have Number float64, Text string or Values map[string]float64. Add (*store.ScopedStore).WriteGroup(context.Context, store.Group) error and a narrow group writer and querier in collect. Carry each point or named family with its changes-only flag.

- [x] Write TestGroupStorage using real source-scoped Badger for late snapshot conflicts after earlier points, canceled context, first and repeated observations across reopen, source isolation and mixed filtered/unfiltered siblings. Run go test ./internal/store -run Group and observe the missing behavior.
- [x] Extract transaction helpers that preserve existing point/snapshot registration, filtering, exact replays and comparisons. Stage the entire job with one update, retry only as a unit and honor context. Run go test ./internal/store.
- [x] Test TestGroupCollection with one query, exact output names, child and dynamic timestamps, empty snapshot, recovery, missing row, timeout or cancellation, storage failure, overlap and one statistics record. Check safe collector diagnostics in text/JSON including grouped failures and recovery. Run go test ./internal/collect -run Group before wiring.
- [x] Branch on group in Collector.collect and convert fully validated results under one deadline to the single WriteGroup call. Preserve existing reporting, shutdown and connection handling. Run go test ./internal/store ./internal/collect ./cmd/yama and go build ./internal/collect ./internal/store.

## Task 3: Working configuration and operator guidance

**Files** — sandbox/{metrics.yaml,graphs.yaml,graphs_uat.yaml,sql/activity.sql} and superseded SQL, configs/{config,metrics,graphs}.yaml.example, README.md, docs/{README,metrics,agent,graphs,logging}.md and relevant guide links, grouped_examples_test.go in the repo root.

**Interfaces** — Load config.MetricTypeGroup with Outputs []config.MetricOutput and the exact six SQL aliases specified in design.md. A grouped dynamic output uses value_type only, and grouped multi uses columns. Query fallback uses collector.interval and collector.query_timeout. Keep the existing agent YAML schema intact.

- [x] Test both dashboards against the shared metrics and file resolver, wait color inheritance, the single materialized activity input and matching outputs. Exercise the grouped example with the actual loaders. Run go test . -run Group before modifying examples.
- [x] Use postgres_activity and the six descriptive outputs from design.md, transactions and dead_tuples. Keep the same SQL filters, percent calculation, zero-valued fixed keys and successful empty JSONB objects. Reuse a common set of wait rows. Expand avw.curr to autovacuum_workers.current and retain all other child names, server role/version history and panel styling. Retire the two superseded SQL files. Check both sandbox agent files and update any relevant references without changing endpoints, access settings or data.
- [x] Include a concrete commented group example for metrics.yaml inside config.yaml.example. Supply a working opt-in example in metrics.yaml.example, update related graph references and document adoption, exact result contracts, name mapping, rollback, logging, errors and limits. Run go test . ./internal/config ./internal/web/config and go build ./... with no new dependencies.

## Controller checks and review

- [x] Confirm the version check fails before the single VERSION change to 0.11.0. Re-run make check-version before dispatch.
- [x] Run make build, make check-version, make lint, make test, openspec schema validate superpowers-bridge and openspec validate --all --strict. Check staged, unstaged and untracked files for whitespace. Use isolated fixtures with the real binaries for the agent and dashboard when practical. Do not invoke sandbox/run.sh.
- [x] Obtain separate spec and quality verdicts per task and for the full implementation. Recheck changes and leave the files unstaged for maintainer approval before verify, retrospective, archive or commit.
