# Automatic PostgreSQL byte units implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development and TDD.

**Goal** Give each selected PostgreSQL line chart a readable byte scale.
**Architecture** Select units on verified numeric results and apply a shared
display conversion in the renderer. Use the existing typed panel read path.
**Tech stack** Go 1.27, embedded dashboard, YAML, PostgreSQL and Playwright.
**Spec** See [design](design.md), [tasks](tasks.md) and the ui-config,
web-dashboard and project-documentation deltas under specs/.

## Global Constraints

English only. Work in the current main checkout. Do not stage, commit,
archive or change unrelated files. The controller owns VERSION and OpenSpec.
Keep template/config.yaml private and untouched. Never expose credentials.
No new dependencies, background work, API, storage or logging changes.
Preserve existing fixed conversions, chart shapes and verified read limits.
Use `auto_iec` (1024) and `auto_si` (1000) with `from: bytes`.
Use IEC in the shipped PostgreSQL byte charts. Keep exact input names.

## Review Focus

- A hidden peak, excluded rank or historical baseline cannot select a unit.
- A counter reset stays missing, a valid zero stays zero and a small
  nonzero value remains readable beside a large one.
- Settings must survive repeated selection without cumulative rescaling.
- A byte throughput graph derives its time suffix once in every view.
- A fresh checkout must pass the template check without local secrets.

## Task 1: Typed graph conversion and dashboard display

**Files** internal/web/config/derived.go and derived_test.go, cmd/yama/check_test.go,
internal/web/chart/{chart,stacked,derived_format,dynamic_lines,axes}.go and
focused Go tests, internal/web/server/{server,dynamic_panel,self_units}.go,
internal/web/server/testdata/derived_metrics.cjs. Add focused chart helpers
as needed. Use the existing panel template and browser contract where possible.

**Interfaces** Graph.Derived carries an explicit automatic scale choice.
Graph.Unit and Derived.Unit hold the base B with the calculated suffix.
Expose the request-local unit on chart.View for server rendering. Keep
the shared graph immutable. Reuse the existing typed read path for zoom.

- [x] Write configuration and checker tests. Accept both targets on named
  and family lines with valid rate, delta and change options. Reject
  explicit unit including blank, invalid target, wrong input, ratio and
  unsupported shapes. Run `go test ./internal/web/config ./cmd/yama -run 'Derived|AutoByte|CheckTemplate'`.
  Verify automatic input fails before implementing.
- [x] Add named and dynamic chart tests and a browser case with zoom or
  visibility changes, Reset, refresh and standalone. Assert a binary
  boundary of 1024, decimal 1000, zero, tiny and signed values, rank and
  hidden peaks, pre-reduction selection, sum and reset behavior. Include
  literal and sampled thresholds and unchanged inputs across renders.
  Run `go test ./internal/web/chart -run 'AutoByte|Derived'` and the
  derived_metrics.cjs suite against the old binary to observe failures.
- [x] Extend strict validation and the calculated unit suffixes. Reuse
  byte unit definitions where practical. Choose from absolute extrema
  before averaging and after calculations. For a normalized rate check
  `5000000 / 5 == 1000000` and display `1 MB/s` for SI.
- [x] Scale named and bounded family results and threshold copies.
  Preserve the established numeric precision rules, using significant
  digits for otherwise false zeros. Feed the selected label into the
  panel fragment. Rebuild the test dashboard and rerun focused suites.
- [x] Check the diff and report test evidence for independent task review.

## Task 2: Distribute consistent templates and operating instructions

**Files** grouped_examples_test.go, .gitignore, template/config.yaml.example,
template/webui.yaml, template/metrics.yaml, template/graphs.yaml,
template/sql/{pg_database_size,pg_database,pg_stat_database,pg_settings}.sql,
configs/{metrics,graphs}.yaml.example, README.md and docs/{README,graphs,
charts,metrics,development}.md. Update other affected guides only as needed.

**Interfaces** Reuse Task 1 conversion settings. Keep matching group
aliases and graph references. Preserve current coverage and selection logic.

- [x] Add or adapt integration tests to load the distributed template,
  check byte inputs, SQL, settings, graphs and optional examples. Run
  `go test . -run 'Grouped|Template'` and see the previous fixtures fail.
- [x] Replace decimal size output with `database_size_bytes`. Rename
  the working full temporary counter to `temp_bytes` and keep the
  per-member `temp_bytes_by_database`. Remove SQL size division. Keep
  independent totals, cadence, status and omission references. Set
  `convert: {from: bytes, to: auto_iec}` on corresponding line graphs.
  Use base-unit thresholds and no explicit unit on these graphs.
- [x] Add a portable config.yaml.example with localhost, port 5432,
  postgres anchor, yama user, no password, relative sql_dir and safe
  paths. Ignore the private config, runtime data and logs. Check all
  public files for secrets and validate web settings. Rerun tests and
  the offline checker from template/ against the public example.
- [x] Explain both modes, default examples, thresholds, precision,
  version, setup, history names, old settings and rollback. Report checks
  for independent task review.

## Completion

The controller runs tasks 3.1 and 3.2, records findings, checks regressions
and requests maintainer review. The only commit point is after explicit
approval, final verification, retrospective and archival.
