# Server Role Selection Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task by task. Steps use checkbox syntax for tracking.

**Goal:** Run only eligible PostgreSQL queries for the connected major and current role on each host, including during a switchover.

**Architecture:** Validate at the SQL parent and select one query by major before evaluating role. Check the server once per relevant cycle with physical session verification before first restricted use. Coordinate selection for one connected period, independently of history and dashboard requests.

**Tech Stack:** Go, yaml.v3, pgx/v5, existing logging and Self Monitoring.

**Spec:** [Design](design.md), [decisions](brainstorm.md), [tasks](tasks.md) and the five [capability deltas](specs/).

## Global Constraints

- Work in the existing main checkout. Use English for all files. Leave every change unstaged and uncommitted for one later approved commit.
- Test first. Keep SQL private and all jobs under the configured connection ceiling. Do not change storage, HTTP, source identity, dependencies or existing version-independent behavior.
- The controller updates VERSION once, records task completion and performs final checks. Each task ends at a review checkpoint.

## Review Focus

- Inclusive version boundaries, disjoint ranges, inherited roles, file handling and fresh selection after an upgrade.

- Exact YAML types, duplicate selectors, group boundaries and disabled file behavior.
- No unnecessary SQL with unrestricted jobs. No role state leaks to new sessions or periods.
- Slow checks cannot create duplicate pending jobs, starve available workers or change timestamps.
- Stale work, failed checks and concurrent 55000 responses cannot authorize a wrong-role query.
- Verify health, privacy, repeat suppression, recovery and the distinction between exclusions and failures.

---

### Task 1: Validate selectors and provide session-safe role reads

**Files:** `internal/config/config.go`, `internal/config/group.go` as needed, `internal/config/role_test.go`, `internal/postgres/connection.go`, `internal/postgres/role.go` and `internal/postgres/role_test.go`. The controller owns `VERSION`.

- [x] The controller checks `git show HEAD:VERSION`, changes 0.17.1 to 0.18.0 during apply, and runs `make check-version`.
- [x] Use loader tests with `role: master`, `role: replica`, `role: any`, omission, invalid strings, YAML aliases, null, booleans, duplicates and invalid placement. Assert errors identify file, parent and role. Include disabled groups and missing SQL files. Run `go test ./internal/config -run Role` and observe valid selectors rejected or diagnostics missing.
- [x] Decode the field using strict YAML nodes while preserving unknown field checks and legal names such as a column called role. Add `Metric.Role` and a small typed selector with zero value unrestricted. Run `go test ./internal/config` and expect success.
- [x] Extend the protocol fixture to assert both server states, no duplicate check on reuse, a new physical session before restricted execution, cancellation, failed reads and release with one and multiple connections. Run `go test ./internal/postgres -run Role` and observe missing behavior.
- [x] Provide a narrow pool interface for the next task. The following signatures describe the contract. A bound context carries a leased session through any existing typed query. Release on every exit. An empty observation means the session was confirmed earlier. Errors must remain safe to diagnose.

```go
CheckRole(context.Context) (role config.MetricRole, release func(), err error)
AcquireForRole(context.Context) (bound context.Context, release func(), observed config.MetricRole, err error)
```

- [x] Confirm with `SELECT pg_catalog.pg_is_in_recovery()`. Remember successful verification on the physical connection only. Keep unrestricted queries on their current path. Run `go test -race ./internal/config ./internal/postgres` and `go build ./internal/config ./internal/postgres`. Review config and pool changes before integration.

### Task 2: Coordinate dispatch, incidents and telemetry

**Files:** `internal/collect/scheduler.go`, `internal/collect/role.go`, `internal/collect/telemetry.go`, `internal/collect/reporting.go`, `internal/collect/incidents.go` and adjacent collection and test files as needed.

- [x] Use fake role reads and controlled channels in `internal/collect/role_test.go`. Assert no check with only unrestricted jobs and correct SQL names on both roles, including all excluded. Block checks across two wakes and assert the original timestamp, no duplicate jobs and independent unrestricted scheduling. Run `go test ./internal/collect -run Role` to observe incorrect dispatch.
- [x] Use the pool methods from task 1 through a small interface. Keep state local to `runPeriod`. Advance due times once. Keep at most one pending wake per restricted job and one routine check using `context.WithTimeout(ctx, s.collector.globalTimeout)`. Release waiting work in order or discard it on failure. Stop and drain on period cancellation. Re-run the focused tests.
- [x] Add red tests for pending jobs on role change, connection replacement, a failed check, concurrent 55000, unrelated statement errors and stale results. Assert a real failure stays open and a later valid result resumes eligible jobs only. Use a wire fixture to check what reaches PostgreSQL at limits one and two.
- [x] Revalidate at dispatch and after session acquisition. Pause on the first restricted statement with SQLSTATE `55000` per cycle, invalidate earlier results and coalesce requests. Keep actual job errors in the existing reporter. Re-run `go test ./internal/collect -run 'Role|Reconnect'` and expect success.
- [x] Write red tests for paused health counts and incidents using captured text and JSON at ERROR, INFO and DEBUG. Check secrets, SQLSTATE, minute reminders and successful recovery. Confirm exclusions add no job outcomes, history or in-flight skips.
- [x] Use `role_selected`, `role_check_failed` and `role_check_recovered` under `postgres`. Count each suspended parent once. Keep job incidents and check incidents independent. Verify `go build ./internal/collect` and `go test -race ./internal/collect ./internal/postgres` before review.

### Task 3: Select SQL for the connected major

**Files:** `internal/config/config.go`, `internal/config/group.go`, `internal/config/startup.go`, `internal/config/housekeeping.go`, `cmd/yama/main.go`, `internal/postgres/session.go`, `internal/postgres/postgres.go`, `internal/collect/scheduler.go`, `internal/collect/telemetry.go`, adjacent version-specific files and tests.

- [x] Add table-driven loader tests for classic query compatibility and the following example, versions 11, 12, 16, 17 and 18, one-sided ranges, gaps, reversed, duplicate, overlapping and malformed variants, missing queries, nested role and unknown fields. Include disabled parents, mixed inline and file variants, alias safety, deduplication, log and storage collision paths. Run `go test ./internal/config ./cmd/yama -run 'Version|Variant'` and confirm the missing behavior.

```yaml
metrics:
  - name: checkpoint_write_time_ms
    type: counter
    role: any
    pg_version:
      - min: 12
        max: 16
        query: SELECT checkpoint_write_time FROM pg_catalog.pg_stat_bgwriter
      - min: 17
        query: SELECT write_time FROM pg_catalog.pg_stat_checkpointer
```

- [x] Decode a strict sequence of variants with the same SQL rules. Reject two parent query sources. Use a helper such as `func (m Metric) ForVersion(major int) (Metric, bool)` returning a copy with the chosen query and filename. Preserve all parent fields. Provide one way to enumerate every enabled query input for loading, logging and path isolation. Count parents once and distinct files once. Verify `go test ./internal/config ./cmd/yama`.
- [x] Use new tests in `internal/postgres` and `internal/collect` to simulate startup version metadata, changed major on a subsequent session, missing metadata, selection with a parent role, all variants excluded, preserved history, safe events and resume. Observe red with `go test ./internal/postgres ./internal/collect -run 'Version|Variant'`.
- [x] Read the immutable major from the PostgreSQL startup parameter on a verified session. Handle release strings with distribution suffixes. Force a new supervised period if an additional session changes major. Select a copy of compatible jobs before role dispatch on each pool, with a narrow interface for tests. No extra query for a normal version decision. Ensure bounded checks when all enabled jobs are version-excluded so restart is detected. Unknown or unsupported majors exclude versioned parents only. Keep telemetry health mutually exclusive.
- [x] At INFO log `version_selected` once per pool with the major and parent counts for versioned configurations. At ERROR log `version_unavailable` once per pool when needed. Use the postgres component. Test text and JSON filtering and privacy. Run `go test -race ./internal/config ./cmd/yama ./internal/postgres ./internal/collect` and `go build ./cmd/... ./internal/...` before review.

### Task 4: Explain restrictions to operators

**Files:** `internal/web/server/self_catalog.go`, adjacent server test, `configs/metrics.yaml.example`, `README.md`, `docs/README.md`, `docs/metrics.md`, `docs/logging.md` and affected operator guides.

- [x] Assert that the Metric Health help mentions Suspended, source outages, excluded roles and unknown roles. Run the targeted `go test ./internal/web/server -run 'Self|MetricHealth'` and observe missing help.
- [x] Update the existing English description. Keep series, diagnostics and requests unchanged. Run `go test ./internal/web/server` and `go build ./internal/web/server`, expecting success.
- [x] In `grouped_examples_test.go`, assert that the opt-in template and sandbox demonstrate both restricted roles and that `configs/config.yaml.example` and `sandbox/config.yaml` explicitly load `zstd-1`. Observe failures with `go test . -run TestGrouped`. Keep the existing jobs available on both roles. Use explicit minima on all example and sandbox parents. Include working checkpoint_write_time_ms examples across PostgreSQL 12–16 and 17+, master-only current WAL location and a replica-specific metric. Only select_1 runs by default in the template. Include active restricted examples in the sandbox. Configure storage only in the paired agent files. Keep `sandbox/config_uat.yaml` and the default compression untouched. Re-run the tests expecting success.
- [x] Document version ranges, open bounds, gaps, reconnection and upgrade behavior, the default and exact role values, minimum agent version, group boundaries, file validation, selection cost, next due time, race with SQL in flight, recovery, history gaps and log fields. Include a valid opt-in example such as `role: master` for `SELECT pg_catalog.pg_current_wal_lsn()::text`. Keep the active example safe by default. Check `go test ./internal/config` and review guide links.

### Task 5: Pair example queries with dashboard panels

**Files:** `grouped_examples_test.go`, `configs/graphs.yaml.example`, `sandbox/graphs.yaml`, `docs/graphs.md` and `docs/metrics.md`.

- [x] Extend the existing example checks. Test the main sandbox and the expanded template against the metric types. Verify the three panels are absent from the default template. Run `go test . -run TestGrouped` and confirm the missing panels.
- [x] Add **WAL and Checkpoints** with a text table for the last master LSN, a replica pause gauge chart and a single checkpoint write time rate chart in ms/s. Explain stale LSN values and missing readings. Document activation and check the examples again. No new agent queries, graph syntax or UAT override changes.

## Final checks

- [x] Reproduce the final review findings before correcting them. Verify that dispatch publishes a role change or failure before releasing the checked session, selector aliases keep SQL private and worker counts follow the selected version. Include the `active_sessions` boundary at PostgreSQL 10. Repeat targeted tests and review the fixes.

- [x] The controller runs `make build`, `make check-version`, `make lint`, `make test`, race checks for affected packages and `node --test internal/web/server/testdata/self_monitoring.cjs` with Playwright.
- [x] Check all intended files, whitespace and English content. Run `openspec schema validate superpowers-bridge`, `openspec validate --all --strict` and confirm apply progress. Request independent whole-change review and resolve findings. Stop for maintainer review before verification artifacts, archive and the single authorized commit.
- [x] Review the additional graph examples and test the rendered panels. Recheck build, version, lint, tests, whitespace, schema and strict validation after feedback. Stop at the same review gate.
