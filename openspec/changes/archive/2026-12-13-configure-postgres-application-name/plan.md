# PostgreSQL Application Name Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development to execute the steps and track each checkbox.

**Goal:** Give DBAs a predictable name for every YAMA session in `pg_stat_activity`.

**Architecture:** Resolve the name once at configuration load. Pass it to pgx before the pool starts.

**Tech Stack:** Go 1.27, yaml.v3, pgx/v5, Debian WSL and a disposable PostgreSQL 17 instance for acceptance checks.

**Spec:** [Configuration](specs/agent-config/spec.md), [connectivity](specs/metric-collection/spec.md) and [design](design.md).

## Global Constraints

- Work in the existing `main` checkout. Use English. End each task with review of the working diff. Leave staging, archive and the single commit for the operator's approval after Apply.
- Preserve startup validation, source identity, connection limits and query behavior. No extra SQL in the connection path and no new dependencies.

## Review Focus

- A conflicting `PGAPPNAME` must lose to a configured name.
- Blank values must fall through to a recognizable name.
- Preserve meaningful whitespace, quotes and backslashes.
- Reject NUL before attempting a connection.
- A second connection or a replacement must have the same name. A rename must preserve history.

---

### Task 1: Configuration

**Files:** `internal/config/config_test.go`, `internal/config/config.go`.

**Interfaces:** `LoadAgent(path string) (*AgentConfig, error)` supplies `PostgresConfig.ApplicationName string`.

- [x] Add a failing test for a YAML name containing an escaped NUL. Require the file, field and cause in the error. Run `go test ./internal/config -run ApplicationName` to see the unknown-field failure.
- [x] Declare the YAML field and reject NUL before connecting. Verify the error test passes.
- [x] Add `TestLoadAgentApplicationName` with per-case `t.Setenv("PGAPPNAME", env)`. Assert `cfg.Postgres.ApplicationName == want` for a file override with punctuation, omitted and blank values, environment fallback and `"yama monitoring"`. Run the focused tests to see missing fallback behavior.
- [x] Apply the design's precedence in `LoadAgent`. Check `go test ./internal/config`, formatting and diff.

### Task 2: PostgreSQL startup parameters

**Files:** `internal/postgres/postgres_test.go`, `internal/postgres/postgres.go`.

**Interfaces:** `Open(ctx context.Context, cfg config.PostgresConfig, timeout time.Duration) (*Pool, error)` consumes the name from Task 1.

- [x] In `TestOpenApplicationName`, use the empty socket directory pattern from `TestOpenParsesExactDatabaseName`. Check `connectErr.Config.RuntimeParams["application_name"] == want` against the supplied name with a conflicting environment and with the default. Run `go test ./internal/postgres -run ApplicationName` and observe the absent or wrong name.
- [x] Set the parameter on the parsed pool configuration before creating the pool. Verify `go test ./internal/postgres`, the unchanged connection ceiling and the diff.

### Task 3: Operator guidance and acceptance

**Files:** `README.md`, `configs/config.yaml.example`. Run acceptance checks against a temporary cluster outside the checkout.

**Interfaces:** Run `bin/yama` with isolated configuration, storage and two concurrent metrics. Inspect `pg_stat_activity` and the agent's source and history endpoints.

- [x] Document the precedence, restart behavior and session lookup. Leave the example key commented. Check the example with `PGAPPNAME` unset.
- [x] Run `make build`. Confirm the default, environment and explicit names by starting the agent with each. Check two distinct backend PIDs, replace a test connection, verify its new name and confirm history survives a rename.
- [x] Check `make lint`, `make test`, `openspec validate --all --strict` and `git diff --check` for success. Review the complete diff, confirm all Apply tasks are checked and pause for operator acceptance.
