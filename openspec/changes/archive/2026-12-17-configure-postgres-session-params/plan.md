# PostgreSQL session parameters implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development
> to implement this plan task-by-task.

**Goal:** Let DBAs set arbitrary PostgreSQL session parameters and stop
the agent on a confirmed bad setting before collecting on that session.

**Architecture:** Parse the ordered settings once. Keep the application
name in the startup packet and set the rest in the guarded connection
constructor. Route setup failures through the existing supervisor.

**Tech Stack:** Go 1.27.1, pgx v5.11.0, yaml.v3, existing protocol fixtures.

**Spec:** [Design](design.md), [deltas](specs/) and [checklist](tasks.md)
under openspec/changes/configure-postgres-session-params.

## Global Constraints

- Use main in place, English only, no new dependencies. No staging,
  commits, archival, shared launcher, or changes to local credentials.
- Test first, observe the expected red result, implement and rerun.
  Keep each checkpoint unstaged for review. One commit after approval.
- Preserve source identity, max_db_connections, serialized login,
  connection and query deadlines, API, store, metric and dashboard contracts.
- Keep parameter values, credentials, SQL and driver messages out of logs.

## Review Focus

- Empty mappings inherit all but the application name.
- Mixed case duplicates and malformed YAML must fail without value leaks.
- Dotted typos can silently become placeholders on a real server.
- A slow expansion can be refused after its requesting job has timed out.
- A permission denial at setup has a different outcome from login and job errors.

## Task 1: Agent settings and examples

**Files:** internal/config/config.go, internal/config/session.go,
internal/config/config_test.go, internal/config/session_test.go,
configs/config.yaml.example, sandbox/config.yaml, sandbox/config_uat.yaml.

**Interface:** Keep PostgresConfig.ApplicationName for the resolved name
only. Expose SessionParams []SessionParam (Name, Value string in YAML
order, excluding application_name) and ConfigFile string for reporting
the path received by LoadAgent. Mark these internal fields yaml:"-".

- [x] Controller checks failing make check-version, writes VERSION 0.5.0 once and reruns the check before implementation.
- [x] Move the existing name tests to the nested key. Add table cases for omitted, empty, blank and mixed case names, environment precedence, NUL, old key including null, duplicates, nulls, bad names, nested/sequence values, unknown outer fields and private values. Run go test ./internal/config and see rejection of valid input and acceptance of the old key.
- [x] Add assertions for ordered text values (0, true, on, 16MB, 1.2, quoted whitespace, a dotted name) and the file. Test both explicit and omitted overrides. Implement loadSessionParams using yaml.Node, preserving scalar text and guarding field names. Keep application_name a string. Provide a migration diagnostic for the old key. Verify go test ./internal/config.
- [x] Test all three shipped configurations for exactly the following active settings. See failures before editing the files. In the template keep the five optional lines commented. Keep sandbox files limited to the active settings.

```yaml
  session_params:
    application_name: "yama monitoring"
    max_parallel_workers_per_gather: 0
    default_transaction_read_only: on
    # work_mem: "16MB"
    # statement_timeout: "30s"
    # lock_timeout: "2s"
    # jit: off
    # search_path: "pg_catalog,public"
```

- [x] Verify go test ./internal/config and make test. Inspect the configuration diff and submit for independent review.

## Task 2: Configure and diagnose each physical connection

**Files:** internal/postgres/{postgres,connection,diagnostic,session}.go
and package tests, internal/collect/reconnect.go and reconnect_test.go,
cmd/yama/reconnect_test.go as needed, README.md, docs/agent.md,
docs/postgres-connections.md, docs/logging.md.

**Interface:** Consume config.PostgresConfig.ApplicationName,
SessionParams []config.SessionParam (Name, Value string) and ConfigFile
string. Keep postgres.Open and the scheduler interfaces unchanged. Carry
the file and field via a typed setup error and postgres.Diagnostic.

- [x] Extend the pgproto3 fixture in internal/postgres. Verify startup name, ordered bound settings including literal quotes, no per-job resets, expansion and replacement. Run go test ./internal/postgres -run Session and see missing setup.
- [x] In pgconn.AfterConnect run setup on every new connection under the existing guard and context. Preserve the first ping only. Use ExecParams with bound text and `SELECT pg_catalog.set_config($1, $2, false)`. For dotted names ensure the setting is visible in pg_catalog.pg_settings before applying it. Drain results and propagate errors. Verify the fixture turns green.
- [x] Add failing table tests for an unregistered dotted name, 42704, 22023, 55P02 and 42501 at setup, loss or timeout during setup, recovery and late rejection on expansion. Confirm failures before coding each behavior. Check existing login and statement tests too.
- [x] Test startup_failed and connection_failed in text and JSON across error, info and debug. Assert file, field, safe cause, retryable=false, available SQLSTATE and exit_status=78. Inject private text and verify its absence. Test temporary recovery and no spurious job counts or extra logins.
- [x] Classify confirmed setup rejections before generic login errors. Preserve transport loss, timeout, shutdown and temporary SQLSTATE handling. Prevent admission and further attempts after a terminal error. Extend LogTerminalLogin for setup context. Verify go test ./internal/postgres ./internal/collect ./cmd/yama.
- [x] Update the four guides for 0.5.0, migration and rollback, inheritance, dotted settings, read-only defaults, connection versus job timeouts, and safe errors. Check relative links, examples and exit statuses.
- [x] Run go test -race ./internal/postgres ./internal/collect ./cmd/yama and make test. Submit the unstaged checkpoint for independent review.

## Apply handoff

- [x] Controller checks make build, make check-version, make lint, make test,
  an isolated smoke test, both OpenSpec validations and whitespace including
  new files. Obtain a full diff review, resolve findings and repeat checks.
- [x] Wait for maintainer testing. Verify the version again before archival.
  Reserve verify, retrospective, archive and a single commit for approval.
