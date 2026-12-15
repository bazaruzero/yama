# Agent logging implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task by task. Use checkboxes to track progress.

**Goal:** Replace per-job INFO noise with safe, actionable diagnostics.
**Architecture:** Synchronous scoped slog loggers share an output. A collector observer owns windows and incidents. Main owns resources and exit status.
**Tech Stack:** Go 1.27.1, slog, gzip, yaml.v3, pgx, Badger and Make.
**Spec:** openspec/changes/configure-agent-logging/design.md and adjacent specs/

## Global Constraints

Use English and existing Go dependencies only. Work in yama on main. Leave
everything unstaged and uncommitted. Never archive. Keep yama-web behavior,
HTTP and storage contracts, deadlines, connection ceiling and cadence.
Write a failing test before each behavior, run it, implement the smallest
change and rerun. Record evidence, run gofmt, go test for the package and
make test before handing off. Use temporary directories and fixtures only.

## Review Focus

- Missing vs explicit false, zero, null and overflow in optional YAML.
- Parallel records, rotation on restart and unrelated neighbor files.
- Credential or row leakage through driver errors and inline or file SQL.
- Mixed worker completions across window, incident and signal boundaries.
- Late active file write errors during service and shutdown.

---

### Task 1: Agent settings and structured records

**Files:** internal/config/config.go, internal/config/logging.go, internal/config/logging_test.go, internal/logging/logger.go and logger_test.go.
**Interfaces:** LoadAgent returns AgentConfig with Agent.Name, Log (LogConfig) and InstanceName() string on the agent config. LogConfig uses Level, Output, File, Format strings, IncludeSQL bool, SlowQueryThresholdPct int and nested Stats and Rotation with Enabled bool, ReportInterval, Interval and Retention as time.Duration, MaxSize and MaxTotalSize as int64 bytes and Compress bool. logging.New(cfg config.LogConfig, instance string, w io.Writer) (events, stats *slog.Logger) shares its writer.

- [x] Read agent-config and agent-logging deltas. The controller handles the single VERSION update to 0.2.0 and make check-version.
- [x] TestAgentLoggingSettings loads real YAML with omission, explicit disable, env override, host:port fallback and custom name independent of PGAPPNAME. Prove failure with go test ./internal/config -run Logging.
- [x] Parse strict nested YAML at startup. Table-test null, type, unknown keys, invalid modes, blank file, out-of-range threshold, days, overflow and malformed sizes. Preserve existing durations elsewhere. Verify go test ./internal/config.
- [x] TestStructuredLogging captures fixed records in text and JSON, levels, UTC .000Z, newline escaping and bypass of error by stats only. Use event identifiers as slog messages mapped to event and .With("component", name) at call sites. Verify go test ./internal/logging before and after implementation. No global logger mutation.
- [x] Review and report without staging.

### Task 2: Rotating synchronous output

**Files:** internal/logging/output.go, archive.go, output_test.go and archive_test.go. Read agent-logging and agent-config deltas.
**Interfaces:** logging.OpenOutput(cfg config.LogConfig, stderr io.Writer) (*Output, error). Output implements io.WriteCloser. Provide Failed() <-chan struct{}, Err() error for first fatal failure and a safe nonrecursive way to report maintenance ERROR through the configured logger. Consume LogConfig and logging.New from task 1.

- [x] TestOutputDestinations with temporary paths, missing parent, both, no file in stderr mode, a failing writer or /dev/full, short writes and concurrent writers. Run go test ./internal/logging -run Output to see red.
- [x] Implement serialized synchronous writes with the same line for both. Capture fatal errors for main even on close. Verify destination tests.
- [x] TestRotation using a controllable clock, nonempty size or age boundaries, age across restart, distinct successive UTC names, disabled rotation and active open/rename failure. Run focused tests before and after implementing append and rotation.
- [x] TestArchives with valid gzip round trips, interrupted compression, failed cleanup, old and oversized archives, unrelated names and symlinks. Implement one background worker for closed files with startup cleanup, age then byte budget eviction, bounded shutdown and no recursive maintenance on error.
- [x] Verify go test -race ./internal/logging. Review and report.

### Task 3: Measure jobs, aggregate stats and group incidents

**Files:** internal/collect/collector.go, scheduler.go, reporting.go, incidents.go and nearby tests. Adjust internal/postgres/postgres.go, dynamic.go and internal/dynamic/snapshot.go and tests for safe error classification as needed. Read agent-logging, metric-collection and metric-storage deltas.
**Interfaces:** Preserve NewScheduler and CollectOnce callers. Provide (*Scheduler).ConfigureLogging(cfg config.LogConfig, stats *slog.Logger) called before Run. Scheduler attaches component to the plain events and stats loggers. Use stable event IDs as slog messages. Work with task 1 LogConfig and its time.Duration fields. No imports from command packages.

- [x] TestJobTimings with deterministic query and store durations for scalar, multi and dynamic jobs. Test failed writes and empty snapshots. Run go test ./internal/collect before and after timing the query method and total job separately.
- [x] TestStatsWindows for skips, timeout subset, reset, empty window, disabled stats, final partial window and concurrent updates. Add a bounded reporter owned by Run with independent periodic reporting even when no jobs finish. Stats use interval, final, metrics_enabled, success, failed, skipped, timeouts, slow_queries, query_avg_ms, query_max_ms, slowest_metric and collection_avg_ms. Use whole-window precision and omit undefined fields. Do not count normal shutdown cancellations.
- [x] TestIncidents with synthetic times for first, changed, repeated, recovery, DEBUG, disabled stats, confirmed cross-metric connection failures and ambiguous or timeout errors. Test safe SQLSTATE and omit row values, driver payloads and SQL, preserve useful mismatch diagnostics. Implement one-minute repeat windows independent of stats and count every failure. TestSlowQuery at zero, exact 80 percent of effective timeout, fast recovery and failed storage. Verify focused red and green.
- [x] TestSchedulerLogging for no per-job or cycle INFO, individual DEBUG details and shutdown with pending workers. Include cycle_started, collection_completed, collection_failed, collection_failure_repeated, collection_recovered, connection_lost, connection_unavailable, connection_restored, slow_query, query_performance_recovered and stats. Update existing event assertions only to reflect documented behavior. Verify go test -race ./internal/collect ./internal/postgres ./internal/dynamic. Review and report.

### Task 4: Wire the agent lifecycle

**Files:** cmd/yama/main.go and tests, cmd/internal/cmdtest/version.go as needed, internal/config/startup.go and tests, internal/api/api.go, dynamic.go and tests. Read all deltas except project-documentation.
**Interfaces:** LoadAgent, InstanceName, logging.OpenOutput, logging.New, Output failure and maintenance methods, Scheduler.ConfigureLogging. Inspect prior interfaces in the working tree.

- [x] Run go test ./internal/config ./cmd/yama with failing startup logging tests for disabled/file/inline SQL and no leaks on error. Split validation after LoadAgent to avoid loading settings twice. Replace old log message assertions with actual event checks. Retain file metadata and show inline SQL only at DEBUG with opt-in once per enabled definition.
- [x] Test startup errors, missing config identity, env precedence, quiet error, --version without side effects and structured output. Wire local loggers, build, state summaries and safe diagnostics. Keep yama-web behavior and tests. Protect YAML, driver, dynamic keys and API errors from secret leakage. Verify go test ./cmd/yama ./cmd/yama-web ./internal/api.
- [x] Exercise service startup, termination and injected fatal file failure with temporary paths and isolated fixture or controlled hooks. On fatal output, emit one direct stderr diagnostic, cancel and drain, return status 1 even in both mode. Do not leak workers on listen failure. Keep a bounded HTTP shutdown, close DB resources before shutdown_completed and close logging last. Test red to green before review.
- [x] Verify go test -race ./cmd/yama ./internal/config ./internal/api and report. The controller also runs a standalone isolated smoke test.

### Task 5: Document and enforce the contract

**Files:** .gitignore, configs/config.yaml.example, README.md, docs/{README,agent,metrics,api,logging}.md, AGENTS.md, openspec/config.yaml and internal/config/logging_test.go.
**Interfaces:** Operator-facing configuration and event names from tasks 1 through 4. Read project-documentation, agent-config and agent-logging deltas and final code.
- [x] TestExampleLoggingSettings loads the shipped template and checks the explicit file choice and full defaults. Run go test ./internal/config -run ExampleLogging before and after updating the template. Verify git check-ignore covers the example's /logs/ output, sidecar, temporary files and archives.
- [x] Explain example vs omitted sections, modes, timing/accounting, safe SQL, startup, fatal behavior, rotation budget, unique paths, UTC naming, migration and downgrade. Provide real text/JSON examples. Update stale troubleshooting and version guidance.
- [x] Add permanent contributor requirements for levels, fields, events, privacy, repetition, tests and logging impact on future features to AGENTS.md and openspec/config.yaml. Check links and run go test ./internal/config.
- [x] Exercise review findings in internal/logging and cmd/yama. Test retention on failed gzip, bounded cancellation cleanup, consistent parent resolution, missing sql_dir and aliases of input files. Update the guide, recheck the executable and review fixes.
- [x] Controller runs strict OpenSpec and schema validation, full review, make build, make check-version, make lint, make test, race and whitespace checks. Stop after apply for maintainer acceptance.

### Task 6: Reject a second log writer

**Files:** internal/logging/output.go, internal/logging/lock*.go including tests, cmd/yama/main_test.go, docs/logging.md, configs/config.yaml.example. Update go.mod only to promote the existing golang.org/x/sys v0.41.0 if imported. Reuse cmd/yama/main.go's existing logging_failed handling. Read the active agent-logging and agent-config deltas and design decision 7.
**Interfaces:** OpenOutput retains its signature. Own a stable .<basename>.yama-lock handle and protect the active regular file. Avoid changing the configuration schema or adding services. Keep existing rotation, marker, output errors and protected input behavior.

- [x] Test competing file/both owners with rotation on and off, text and JSON logging_failed at startup, status 1 before storage or network, no change to existing records, readers, independent paths and stderr. See failures with go test ./internal/logging ./cmd/yama -run 'Lock|Ownership|Busy'.
- [x] Test a real subprocess, release on crash, failed setup and restart, alias conflicts and protection during rotation and after replacement. Verify an OS lock held by a separate process and detection of existing ordinary Linux writers where leases are supported. Run tests before each behavior.
- [x] Implement nonblocking guard and active file ownership using appropriate OS primitives. Fail closed on unsupported required locking. Keep the sibling in place on close, reject unsuitable guard paths and close all acquired handles on failure. Preserve read-only access. The extra Linux lease probe is opportunistic. Skip it on unsupported filesystems and never delay the startup path with process scans. Check the inactive and active paths separately.
- [x] Document one writer, the persistent lock and safe restart, diagnostic and recovery, directory permissions, external writers and filesystem limits. Verify gofmt, go test -race ./internal/logging ./cmd/yama and make test. The controller runs the executable, platform build and project checks, independent reviews and final handoff. Leave everything unstaged on main.
- [x] Address whole-change review in internal/logging, internal/config, cmd/yama, docs/logging.md and openspec/config.yaml. Test interrupted marker publication, preservation of enabled SQL inputs through aliases, and gzip cleanup. Verify portable tests, real Windows and Linux binaries and the dependency inventory. Review the correction diff.

### Task 7: Protect SQL inputs when definitions cannot be loaded

**Files:** cmd/yama/main.go, cmd/yama/main_test.go and docs/logging.md.
**Interfaces:** Keep valid metrics and SQL resolution unchanged. Do not use partial configuration data.

- [x] Test duplicate and malformed definitions with configured sql_dir and an overlapping output. Reject unsafe setup on stderr before file creation. Check the executable, docs and independent review and leave the change for the maintainer.

### Task 8: Prefix log support filenames with a dot

**Files:** internal/logging/{lock,output}.go and affected tests including archive_test.go, lock_linux_test.go and output_linux_test.go, cmd/yama/{main,service}_test.go, configs/config.yaml.example, docs/logging.md, AGENTS.md and openspec/config.yaml.
**Interfaces:** Keep the public interfaces, file identity checks, symlink handling and OS locks intact. Follow decision 8 in design.md. All support files use a leading dot on all platforms. Temporary files already do. No compatibility handling for the unshipped names. No automatic cleanup of old files.

- [x] First add independent filesystem assertions and update path-sensitive test fixtures. Run go test -count=1 ./internal/logging ./cmd/yama before production edits. Confirm failures for the old names. Include nested paths, restart, competing owners, rotation with marker replacement and append-only mode. Protect nearby unprefixed files. A log named .agent.log must remain independent of agent.log.
- [x] Use one internal path builder that prefixes the full basename with a dot in its current directory. For logs/yama.log use logs/.yama.log.yama-lock and logs/.yama.log.yama-start. Cover guard acquisition after symlink resolution, marker read, publication, empty-file cleanup and removal on rotation. Preserve the active file, archives and temporary naming.
- [x] Update the operator guide, example and contributor instructions with the naming convention. No new settings or events. Run gofmt, focused tests, make test and self-review. Record red and green evidence. The controller owns OpenSpec change artifacts, independent reviews, compiled binary checks and the final acceptance suite.
- [x] Include the maintainer's sandbox/config.yaml, sandbox/config_uat.yaml and sandbox/run.sh unchanged. Align docs/development.md with their launcher and ignore /sandbox/logs/ in .gitignore. Check the script syntax without running it and test both log destinations in isolation.

## Option A supersedes the initial single-path design

Tasks 1–8 record the implementation before the operator selected dynamic
active names. Decisions 7–11 and the current specs govern the revised
behavior. Preserve protection against competing writers and input loss.

### Task 9: Filename templates and numbered file discovery

**Files:** internal/logname/name.go and name_test.go, with a small separate discovery file if useful. Only this package. Use Go standard library.
**Interfaces:** A small pure naming package used by both config and logging. Export DefaultMask, Compile(mask, agent string) (*Pattern, error), a date/sequence key with numeric comparison, pattern methods to render a basename and parse exact owned filenames including optional .gz, and a selection function taking existing basenames, now and rotation enabled. Make the API clear in the report. Leave YAML, filesystem IO, config fallback and locking to Task 10. Read decisions 7–11 and active agent-config and agent-logging deltas.

- [x] First table-test and observe failing go test -count=1 ./internal/logname. Use yama-{agent.name}-{date}-{seq}.log as the default. Require exactly one of each placeholder, rearrangeable, and validate portable literal text and agent name. Reject traversal, separators, controls, unknown/missing/repeated tokens, reserved .gz, ambiguous adjacent agent and sequence and unsafe output. Keep common labels like agent-uat, db.01 and monitor-5432. Invalid fields must be identifiable without echoing arbitrary data. Use an anchored, escaped matcher or an equivalent exact parser.
- [x] Test strict calendar dates, positive canonical decimal sequences, ordering 2 before 10, custom ordering, correct UTC conversion, malformed filenames and neighbors with overlapping names. Return only owned names, never interpret agent or literal text as a glob or regex. Include compression and overflow cases.
- [x] Test restart selection. Allocate 1 for a fresh UTC day. Resume the highest plain file for that day if no matching gzip at that sequence. With rotation disabled resume across dates. Account for both plain and .gz when allocating. Never fill older gaps, wrap a sequence or resume a lower file when the highest is compressed. Keep this logic testable independently of disk state. Run gofmt, targeted tests and make test. The controller owns platform and CLI checks.

### Task 10: Integrate generated log files end to end

**Files:** internal/config/{config,logging,logging_test}.go, configs/config.yaml.example, internal/logging and its tests, cmd/yama/main.go and affected command tests. Use Task 9's naming API. No sandbox or operator guide edits. See active configuration and logging deltas plus design decisions 7–11.
**Interfaces:** Keep logging.OpenOutput and other consumer interfaces where practical. Replace the single-file path throughout. No old YAML fallback, dead fixed-path mode or new services.

- [x] Test typed log.dir and optional log.file_mask, error diagnostics, omitted mask, unsafe values and removal of log.file. Apply defaults before deriving the hostname-port fallback. Retain instance hostname:port and stderr behavior. In configs/config.yaml.example replace the old path and comments with dir ./logs and the explicit default mask. Ensure example and startup tests cover actual generated filenames.
- [x] Exercise the filesystem with go test -count=1 ./internal/logging ./cmd/yama before production edits. Adapt path-sensitive tests to generated fixtures. Preserve safety coverage for source aliases, ownership, crash/restart, reader access, setup failures, marker publication, rotation failure and concurrent writes. Use an injectable initial clock as well as write-time clock for deterministic tests.
- [x] Resolve the actual directory, keeping symlink/.. semantics. Claim .yama-<agent>.yama-lock before choosing the active file, including append-only. A busy lock fails immediately even if a different mask or number is free. Lock the active identity too. Protect input aliases and nonregular files and avoid overwriting collisions on every open. Track first write and matching basename in .yama-<agent>.yama-start when rotation is enabled. Keep atomic, no-clobber publication and failure cleanup. A crash between files must not corrupt recovery.
- [x] Exercise same-day size and interval rotation, UTC midnight, append-only, restart, clock/date changes, high sequence numbers and existing gzip files. Do not rename the old log at rotation. Keep the first oversized record whole. Maintain only exact closed, regular, owned files and never the active or newly created files, other agents or input aliases. Keep compression asynchronous and preserve mtime for retention. Check numeric oldest-first eviction, isolation, dropped signals, cancellation and nonfatal housekeeping. Avoid locking out synchronous writers during directory scans or compression.
- [x] Run gofmt, focused tests, make test and self-review. Report any platform-specific concerns. Controller owns executable tests, full checks and review.

### Task 11: Operator documentation and deployment settings

**Files:** README.md, docs/agent.md, docs/logging.md, docs/development.md as needed, AGENTS.md and openspec/config.yaml. Controller updates only the two log destinations in sandbox/config.yaml and sandbox/config_uat.yaml and checks the supplied script unchanged.
**Interfaces:** Follow the final implementation of Tasks 9–10 and active specs. Do not change the agent, dashboard, test code, sandbox files or OpenSpec change artifacts.

- [x] Update operator and contributor instructions to describe masks, defaults, allowed names, UTC day numbering, restart, append-only, identity locks, retention, input isolation and migration from the unreleased file key. Give an accurate way to find the current log with dynamic names. Warn that tail -F on a single numbered path will not follow the next file.
- [x] Check both example names, guide links, field references and any stale filename advice. Verify make test. Controller runs the remaining project checks, independent review and pauses after apply without staging or approval steps.
