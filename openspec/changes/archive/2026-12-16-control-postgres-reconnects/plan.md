# PostgreSQL connection recovery implementation plan

> For agentic workers, use superpowers:subagent-driven-development.
> The operator chose main and one commit only after post-apply approval.
> Every intermediate checkpoint is an unstaged review.

**Goal** Stop logins at the first confirmed rejection and recover automatically from temporary outages.

**Architecture** One serialized login path per pool reports a failed generation.
One supervisor owns retries, collection periods and independent reporting.
The service owns shutdown and the history API.

**Tech stack** Go 1.27.1, pgx v5.11.0, YAML v3, Badger and systemd.

**Spec** [Design](design.md), [tasks](tasks.md) and [delta requirements](specs/).

## Global Constraints

English only. No new dependencies. No staging, commits, archive or branch
changes. Use TDD with captured red and green results for code. Use local
protocol fixtures without production credentials. Retain the hard connection
ceiling, per-metric timeout, source, timestamps and query shapes. Protect
all sensitive information. Keep yama-web behavior and diagnostics unchanged.
The controller updates VERSION to 0.4.0 once and owns the OpenSpec checklist.

## Review Focus

- A multi-address or SSL fallback must stop on the first 28000.
- A late rejection must not vanish behind a shorter acquisition deadline.
- A statement raising class 28 or 42501 must leave the agent running.
- Repeated downtime must neither accumulate work nor generate final reports.
- An operational shutdown must not overwrite a confirmed access failure.

---

### Task 1: Optional PostgreSQL timing settings

**Files** internal/config/config.go, internal/config/reconnect_test.go,
configs/config.yaml.example and optionally internal/config/reconnect.go.

**Interfaces** PostgresConfig.ConnectTimeout of type Duration and
PostgresConfig.Reconnect of type ReconnectConfig with InitialDelay and
MaxDelay of type Duration and Jitter bool, resolved by LoadAgent.

- [x] Write TestPostgresReconnectSettings and invalid-input tables for
  absent, partial and explicit settings, integer seconds, subsecond values,
  explicit false, zero, negative, overflow, reversed limits, nulls,
  wrong types, unknown keys and credential-safe errors with file and field.
- [x] Run `go test ./internal/config -run Reconnect` and observe failure.
- [x] Implement optional strict fields with connect_timeout 5s,
  reconnect.initial_delay 2s, max_delay 30s and jitter true. Preserve
  query_timeout validation. Update the example to match.
- [x] Run `go test ./internal/config` and `go build ./internal/config`,
  expect pass. Review this checkpoint.

### Task 2: Guard physical sessions and classify failures

**Files** internal/postgres/postgres.go, dynamic.go, diagnostic.go,
new connection.go and connection_test.go in internal/postgres. Add focused
test files in that package as needed.

**Interfaces** Keep `Open(ctx context.Context, cfg config.PostgresConfig, timeout time.Duration) (*Pool, error)`
as one bounded verified attempt, with caller passing ConnectTimeout.Duration.
Expose `(*Pool).Failed() <-chan struct{}`, `(*Pool).Err() error` and
`postgres.LoginStatus(err error) int` returning 77, 78 or 0 for retry.
The latter is only used for Open and confirmed pool failures. Preserve
wrapped errors for safe Diagnose. Query methods retain their signatures.

- [x] Write red protocol tests for concurrent new logins and SSL or
  multiple address fallback (count actual startup messages), a delayed
  rejection after caller timeout, ordinary query errors, resource limits
  and bounded connection attempts. Run `go test ./internal/postgres`.
- [x] Serialize physical session creation including pgxpool background
  construction. Prevent further network attempts before releasing the
  login slot on denial. Preserve successful fallback on TLS unavailability.
  Enforce a single timeout covering the entire attempt. Surface confirmed
  source loss from scalar, multi and dynamic queries. If a healthy pool
  cannot expand due to 53300, throttle expansion and keep usable sessions.
- [x] Test login codes 28P01, 28000, 42501, 3D000, certificate verification,
  malformed connection settings, unknown server failures, startup/restart,
  refusal and timeout. No localized text matching. Retain the strongest
  terminal outcome across cancellation and fallback. Run
  `go test -race ./internal/postgres` and `go build ./internal/postgres`.
  Review this checkpoint.

### Task 3: Supervise collection and service lifetime

**Files** internal/collect/scheduler.go, reporting.go, incidents.go,
new reconnect.go and reconnect_test.go in internal/collect, cmd/yama/main.go,
cmd/yama/main_test.go, cmd/yama/service_test.go, cmd/yama/reconnect_test.go
and the shared missing-config assertion in cmd/internal/cmdtest/version.go.
Split service-specific helpers in cmd/yama if needed.

**Interfaces** Use Task 1 settings and Task 2 Pool.Failed, Pool.Err,
LoginStatus and Open. Add a managed scheduler entry point in internal/collect
that returns terminal status to the service and shares the ordinary Run
dispatch logic. Keep scheduler unit tests and caller contracts intact.

- [x] Write failing tests for deterministic delays, capped doubling
  including overflow, jitter bounds and reset. Add service fixtures for
  startup outage then recovery, runtime disconnect, rejected login during
  recovery, cancellation mid-attempt and mid-backoff, readable history and
  log failure. Exercise INFO, ERROR and DEBUG in text and JSON with secrets.
  Run `go test ./internal/collect ./cmd/yama` and observe focused failures.
- [x] Keep storage, API, signal and output failure handling alive across
  retries. Run one reporter with periodic statistics and one final report.
  Stop dispatch, drain workers and close the failed pool before a new
  attempt. Resume immediately on verification with a fresh cycle. Protect
  per-metric incidents. Suppress duplicate source failures and recoveries.
- [x] Emit first and changed failures immediately and aggregate identical
  source errors each minute. Include safe SQLSTATE, wait, retry decision,
  terminal status and outage totals. Keep startup identity and shutdown
  checks. Exit 77 for login denial, 78 for invalid configuration, missing
  database, certificate or permanent login error, 1 for operational
  failures and 0 for signals. Update existing status tests intentionally.
- [x] Run `go test -race ./internal/collect ./internal/postgres ./cmd/yama`
  and `go build ./cmd/yama`. Review this checkpoint.

### Task 4: Operator documentation

**Files** README.md, docs/README.md, docs/agent.md, docs/logging.md and docs/postgres-connections.md.

- [x] Check current guidance against the implemented settings, logging,
  startup and runtime behavior. Identify obsolete claims before editing.
- [x] Explain the decisions, timing, gaps, API semantics, manual and
  systemd operation, redaction, migration and rollback. Include a complete
  service unit with direct ExecStart, safe credential handling,
  Restart=on-failure, RestartSec=10s and RestartPreventExitStatus=77 78.
  Explain installation, diagnosis, correction, restart and reboot limits.
- [x] Link a detailed scenario table to the agent guide. Include operator
  actions, collection and API availability, events, exits, default and
  custom timing examples, jitter ranges, timeout boundaries and recovery.
- [x] Check local links and extract the example for systemd-analyze verify
  where available. Review the operator walkthrough against actual events.

### Task 5: PostgreSQL minute reminders after operator review

**Files** internal/collect/incidents.go, reconnect.go and reconnect_test.go
in internal/collect, docs/logging.md and docs/postgres-connections.md.
Use internal/logging/logger.go only if needed for UTC formatting.

- [x] Verify failing tests first using Go synctest and captured text and
  JSON. Check INFO and ERROR reminders, DEBUG per-attempt behavior, UTC
  milliseconds, repeated windows, changed cause, recovery, redaction and
  absence of retry_in_ms on connection_unavailable.
- [x] Reuse the incident totals from connection_restored. On minute
  reminders report failed_attempts, outage_ms, last_attempt_at for the
  latest completed failure and next_attempt_at for the retry scheduled
  from that failure. Use the exact scheduled deadline, including jitter,
  for both the wait and the log. Preserve the last pair during a pending
  attempt. Keep repeats per window and retry_in_ms on connection_lost.
  Preserve other incidents, shutdown behavior and the authentication guard.
- [x] Explain the fields, timing and a worked example in the operator
  guides. Run focused tests and go test -race ./internal/collect.
  Have the controller check a real minute of logs and all project gates.

### Task 6: Log each supervised retry

**Files** internal/collect/reconnect.go, internal/collect/reconnect_test.go,
cmd/yama/reconnect_test.go, docs/logging.md and docs/postgres-connections.md.

- [x] First capture RED for text and JSON at INFO, DEBUG and ERROR,
  one event per actual retry, reset after recovery, cancellation,
  unchanged summaries and terminal behavior. Use deterministic time
  for planned and actual waits and include jitter and slow logging.
- [x] Promote reconnecting to INFO after the wait and cancellation
  check. Include retry_attempt starting at 1, planned_delay_ms sampled
  once and actual_delay_ms measured from the failure with monotonic
  time. Preserve the existing schedule, incident totals, redaction
  and retry_in_ms on connection_lost only. No extra timers or settings.
- [x] Document the fields with a practical example, levels and how to
  separate the delay from connection time. Run focused tests then
  go test -race ./internal/collect ./cmd/yama. The controller verifies
  the assembled agent and project gates.

## Completion

The controller reviews the entire working diff including new files and
runs make build, make check-version, make lint, make test, race tests,
strict OpenSpec, schema and whitespace checks. Keep the change active for
operator review after apply. Only after explicit approval proceed through
verify, retrospective, archive and a single local commit.
