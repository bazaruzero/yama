# Store metric changes and read the latest value

> **For agentic workers:** Use superpowers:subagent-driven-development for each task. Track progress in tasks.md.

**Goal** — Poll normally and preserve only real transitions when configured, including textual state.

**Architecture** — Parse the opt-in once. The collector sends validated results to a source-bound store whose reverse lookups serve both comparisons and latest reads.

**Tech stack** — Go 1.27.1, pgx, Badger v4, yaml.v3 and net/http.

**Spec** — [Design](design.md), [tasks](tasks.md) and the five deltas under [specs](specs/).

## Global Constraints

- Use the existing main checkout, English throughout, no new dependencies.
- Keep all work unstaged and uncommitted through maintainer review.
- Use test-driven development for each behavior. Verify red, then green, then refactor. Run package builds and tests. Get an independent specification and quality review per task and for the full diff.
- Preserve SQL privacy, source isolation, fixed connection limits, query deadlines, cycle UTC times, shutdown, existing event levels and numeric JSON.

## Review Focus

- A null flag or disabled definition still gets strict validation.
- An empty text value must survive a restart and stay distinct from absence.
- Reordered snapshots compare equal while empty, missing and zero remain distinct.
- A failed write must be retried even when a later query returns the same value.
- A source switch must never expose another source's latest reading.
- No future reading can affect a historical lookup. Text ranges contain only stored samples.

## Task 1. Configuration and text query contract

Files in `internal/config` and `internal/postgres` produce `config.Metric.ChangesOnly bool`, `config.MetricTypeText` and `(*Pool).QueryText(ctx context.Context, query string) (string, error)`. The controller owns VERSION.

- [x] Confirm `git show HEAD:VERSION` gives 0.5.1, set `VERSION` to 0.6.0 once and run `make check-version`.
- [x] Add table cases in `internal/config/changes_test.go` for all five types, omitted/false/true, disabled null and non-booleans, file and inline SQL, text with type-specific fields and numeric-only subtypes. Check valid defaults and file, name and field diagnostics.
- [x] Run `go test ./internal/config -run 'ChangesOnly|TextMetric'` and see the unimplemented option fail.
- [x] Update `internal/config/config.go` using a YAML node to distinguish absence from invalid values and enforce the scalar rules. Rerun until green.
- [x] In `internal/postgres/text_test.go` exercise one column of text, varchar, bpchar and name with the existing fake cursor. Assert `got == " Replica "`, empty text, Unicode, invalid UTF-8, NULL, wrong OID, row and field counts, decode and final cursor errors, close and privacy.
- [x] Run `go test ./internal/postgres -run Text` to see missing behavior. Add `internal/postgres/text.go` with QueryText and a testable row reader using existing column-count and result errors. Rerun both packages and inspect `git diff --check`.

## Task 2. Source-scoped durable changes

Use `internal/store/store.go`, `scoped.go`, `snapshots.go`, `latest.go` and shared numeric decoding in `badger.go` as needed. Extend Point with `Text string`. ScopedStore provides these methods alongside its existing writes.

```go
Latest(name string) (Point, bool, error)
WriteIfChanged(p Point) error
WriteSnapshotIfChanged(ctx context.Context, family string, snapshot dynamic.Snapshot) error
```

- [x] In `internal/store/latest_test.go` write cases for absent, first, equal, changed, return to earlier value, source isolation, type switches, zero signs, exact string and empty text, unfiltered repeats, reopen, corruption and numeric ranges. Check `found && got.Timestamp.Equal(first)` after a repeat, and durable history length.
- [x] Run `go test ./internal/store -run 'Latest|Changed|Text'` and confirm missing support.
- [x] Preserve numeric records. Give scoped text its own kind, reuse name checks, and reverse-seek the newest candidates with bounded iteration. Compare type and value inside the conditional write. Return any read error before writing. Check the point tests turn green.
- [x] In `internal/store/snapshots_test.go` cover reordered observations, value, type and membership changes, empty repeats, zero signs, source/reopen, cancellation and conflicting replay. Verify red with `go test ./internal/store -run Snapshot`.
- [x] Share the snapshot validation and publication path. Preserve identical replay and conflict checks. Compare new snapshots as a whole on the opt-in path only. Run `go test ./internal/store` and check the diff.

## Task 3. Collection and latest API

Consume the interfaces above in `internal/collect/collector.go` and `internal/api/api.go`. Keep test doubles and existing callers compatible.

- [x] Add `internal/collect/changes_test.go` cases for scalar, text, multi, dynamic and failed writes with retry. Assert `len(points) == 2` for 1,1,2 when enabled and three by default. Check shared timestamps and independent children, failed queries, statistics, recovery and safe diagnostics.
- [x] Run `go test ./internal/collect -run 'ChangesOnly|Text'` to observe failures. Route validated candidates through the appropriate writer. Count unchanged success once. Preserve error classification. Rerun until green.
- [x] In `internal/api/latest_test.go` check `GET /api/v1/metrics/{name}/latest` for an old reading, empty and escaped text, numeric children, type, UTC time, selectors, cache headers, absence, method rejection, non-finite numeric readings and safe read errors. Numeric ranges must stay numeric.
- [x] Run `go test ./internal/api -run Latest` and see the route fail. Add Latest to the reader, register the handler and reuse source selection. Return exactly `timestamp`, `type` and `value`, JSON 404 on absence and safe 500 on read errors. Rerun `go test ./internal/collect ./internal/api ./cmd/yama`.

## Task 4. Operator examples and handoff

- [x] Review `README.md`, `configs/metrics.yaml.example`, `docs/metrics.md`, `docs/agent.md`, `docs/api.md`, `docs/logging.md` and `docs/graphs.md` against the documentation delta. The controller aligns the metric contract in `openspec/config.yaml`.
- [x] Keep the default select_1 example unchanged and add commented role and version examples. Explain comparisons, polling, sparse chart and rate behavior, latest responses, minimum agent version and rollback. Validate configuration and sample requests with an isolated fixture.
- [x] The controller runs `make build`, `make check-version`, `make lint`, `make test`, `go test -race ./internal/config ./internal/postgres ./internal/store ./internal/collect ./internal/api`, `openspec schema validate superpowers-bridge` and `openspec validate --all --strict`. Expect success.
- [x] Check English, whitespace including new files, complete diff, independent review and task progress. Hand off after apply. Only after approval repeat the version check, verify, document the retrospective, archive and make one local commit.

## Task 5. Historical state and text samples requested during review

Read the active design and the metric-api, metric-storage and project-documentation deltas under `openspec/changes/store-metrics-on-change/`. The controller owns OpenSpec, VERSION, independent review and final checks. Work only on store and API code, tests and the affected English operator guides. Leave the dashboard untouched.

- [x] Add cases in `internal/store/latest_test.go` and `internal/api/latest_test.go` or adjacent history tests. Use version 15, an unchanged poll, upgrade to 16 and two empty windows straddling the upgrade. Check exact nanosecond, offset, before first, out-of-domain, omission, malformed or duplicate cutoff (including invalid URL escapes), source isolation, restart, numeric children and a type switch. Replace the pre-review test that ignored invalid `to` with the new contract. Observe red with `go test ./internal/store ./internal/api -run 'Latest|AsOf'`.
- [x] In `internal/store/latest.go` implement `LatestAt(name string, to time.Time) (Point, bool, error)`. Bound each reverse seek, preserve commit-order ties and original timestamps. Retain unbounded `Latest`, comparison and snapshot behavior in `internal/store/scoped.go` and `internal/store/snapshots.go`. In `internal/api/api.go`, extend the reader and latest handler. For `/latest?to=...` select the last state through the cutoff even before `from`. On an invalid or repeated cutoff return 400, on absence return 404. Keep omitted cutoff unbounded. Rerun the focused tests to green.
- [x] Cover actual inclusive text history, empty strings, escaping, unchanged repeats, mixed numeric and text, source, cancellation, safe errors, size limit and unchanged numeric default in adjacent store and API tests. Confirm red with `go test ./internal/store ./internal/api -run 'Text|History'`.
- [x] Add a scoped text reader in `internal/store/latest.go` or `internal/store/text.go` and wire `/data?type=text` in `internal/api/api.go` or `internal/api/text.go`. A suitable interface is `VisitText(ctx context.Context, name string, from, to time.Time, visit func(Point) error) error`. Reuse key bounds, name verification, UTF-8 checks, source, time defaults and the bounded history buffer where practical. Require one valid type selector when supplied. Honor cancellation and reject encoded results above 32 MiB with a source-identified 422, discarding partial results. Keep existing safe logging and dynamic behavior. Rerun to green, gofmt touched Go files and run `go build ./cmd/yama` with an output under a temporary directory and `go test ./internal/store ./internal/api ./cmd/yama`.
- [x] Align `docs/api.md`, `docs/metrics.md`, `README.md` and affected guides such as `docs/agent.md` and `docs/logging.md`. Check links and other statements about latest, bounds and text ranges. Include curl examples for `server_version` through an end time and complete stored text history. Explain sparse windows, the original timestamp, missing state, changed types, large ranges and how to reconstruct an interval with the opening state and changes.
- [x] The controller runs a real HTTP and Badger fixture across restart, repeats the checks from Task 4 and commissions task and full reviews. Hand off for maintainer testing after apply. Retain the single 0.6.0 target and defer archival and the single commit until explicit approval.
