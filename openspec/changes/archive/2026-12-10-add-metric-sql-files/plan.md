# Metric SQL Files Implementation Plan

> Use superpowers:subagent-driven-development and test-driven-development for the tasks below. The DBA reviews the working tree after Apply. The single repository commit follows that review and the remaining OpenSpec steps.

**Goal** Enable readable, explicitly named SQL files as a metric query source.

**Architecture** Parse both query forms in `internal/config`. Constrain file reads to an open SQL directory, populate enabled metrics with SQL text during configuration loading, and pass the existing metric shape to collection.

**Tech stack** Go 1.27.1, `gopkg.in/yaml.v3`, the Go standard library, and Make.

**Specification** [agent-config delta](specs/agent-config/spec.md), [design](design.md) and [tasks](tasks.md).

## Global constraints

- Use the dedicated worktree for `add-metric-sql-files`. Keep changes available for review in that worktree.
- Preserve scalar and multiline SQL, all metric result types, effective timeouts, connection ceilings and stored history. Keep the same runtime query path and PostgreSQL role.
- Keep strict YAML checks for disabled definitions. Their file references do not trigger I/O. Always check a configured `sql_dir`.
- Build with `CGO_ENABLED=0` using the repository target. Use the standard library for new filesystem logic. Use Debian WSL for Go and Make.
- Use tests with real files in temporary directories. Exercise Unix-only behavior under a non-root Linux account.
- Apply uses isolated Go tests and builds. The DBA performs live PostgreSQL checks after Apply.

## Review focus

- YAML presence and type for explicit nulls, duplicates, file paths and disabled definitions belong to Task 1.
- Links with an absolute in-root target, intermediate escapes that return, and special files belong to Task 2.
- Unsearchable directories, oversize files including the BOM, and empty payloads after BOM removal belong to Task 2.
- The missing-file recovery path, unchanged query text at runtime, and startup errors before Badger belong to Task 3.
- A file shared by two metrics, including a disabled third reference, counts as one file and two metrics. Task 3 verifies the counters and logging.

## Task 1: Decode query sources and directory syntax

**Files** `internal/config/config.go` and `internal/config/sql_query_config_test.go`.

**Interfaces** Keep `LoadAgent(path string)` and `LoadMetrics(path string)`. Add `AgentConfig.SQLDir string` and unexported `Metric.queryFile string`. Only populate `Query` from inline text at this step.

- [x] Add `TestSQLDirectoryConfig` and `TestMetricQuerySource`. Check omitted and valid directory values, explicit null, blank and non-string values. Check inline `SELECT 1`, multiline SQL and `we.sql` as a string, both mapping styles, plus null, list, empty mapping, duplicate and extra keys, invalid filename and missing query. Include malformed and valid file declarations under `enabled: false`.
- [x] Run `go test ./internal/config -run 'TestSQLDirectoryConfig|TestMetricQuerySource' -count=1` and confirm the new behavior is missing.
- [x] Decode the added settings with YAML nodes. Validate a present `sql_dir` as a nonblank string. Validate the mapping explicitly because nested node decoding must keep the same strictness as the outer decoder. Reject absolute, drive-qualified, separator-containing and NUL-containing filenames. Preserve alias use with YAML strings. Keep required-field and effective duration behavior.
- [x] Run the focused red command again, `go build ./internal/config` and `go test ./internal/config`.

## Task 2: Read SQL files safely

**Files** `internal/config/sql_file.go`, `internal/config/sql_file_test.go`, `internal/config/sql_open_unix.go`, `internal/config/sql_open_other.go` and `internal/config/sql_file_unix_test.go`.

**Interfaces** Add `openSQLDir(path string) (*sqlDirectory, error)`, `(*sqlDirectory).Close() error` and `(*sqlDirectory).read(name string) (loadedQuery, error)`. The returned `loadedQuery` has `text string` and `size int` for the complete original byte count. Provide the effective directory path on `sqlDirectory.path`. The caller in Task 3 adds configuration context to errors.

- [x] Write `TestSQLDir`, `TestSQLFileContents` and `TestSQLFileLinks` with temporary files. Assert exact SQL and byte count, LF and CRLF, BOM stripping, invalid UTF-8, whitespace, the inclusive 1,048,576-byte limit, directory targets, links to root and nested files, an absolute in-root link, and paths escaping directly or through a chain. Add Unix tests for a FIFO, unreadable file and unsearchable directory. Run `go test ./internal/config -run 'TestSQLDir|TestSQLFile' -count=1` and observe missing behavior before implementation.
- [x] Resolve the configured directory against the working directory. Require a directory before opening it. Pin the root with `os.OpenRoot` and check that the agent can search it. Resolve file targets one component at a time with root-relative operations. Descend only within the root. Convert an absolute target beginning under the configured or resolved absolute root to its relative remainder without cleaning away path components. Reject traversal above the root, broken or cyclic links, and non-regular targets.
- [x] Open through the pinned root. Use nonblocking read-only open on Unix and a read-only open elsewhere. Check the handle type. Read at most 1 MiB plus one byte. Reject oversize, invalid UTF-8 and blank payloads. Remove a single leading BOM and return the remaining bytes unchanged as a string.
- [x] Run the focused command again, `go build ./internal/config` and `go test ./internal/config`. Exercise the Unix cases as the normal WSL account.

## Task 3: Wire the startup path and document operation

**Files** `internal/config/startup.go`, `internal/config/startup_test.go`, `cmd/yama/main.go`, `cmd/yama/main_test.go`, `README.md` and `configs/{config,metrics}.yaml.example`.

**Interfaces** Add `config.Load(agentPath, metricsPath string, log *slog.Logger) (*AgentConfig, *MetricsConfig, error)`. The agent starts using this function in place of the separate configuration calls.

- [x] Test omitted directory with inline and disabled file queries, relative paths, malformed disabled definitions, file failures for enabled metrics, enabled files for all four types, and a shared filename with different timeouts or intervals. Assert file and metric counts, DEBUG fields, absence of SQL in diagnostics and stable loaded text across a file edit until reloading. Verify through an in-process `cmd/yama` test that a required file error takes priority over an intentionally invalid storage path. Run the focused config and command tests to demonstrate the missing behavior.
- [x] Parse agent configuration, validate its optional directory, parse metrics, validate effective timeouts and resolve only enabled file references. Wrap errors with the appropriate config, field, metric and path. Cache by filename during one load. On success, log the summary and per-metric details at their respective levels. Use the resulting configuration in `cmd/yama` before storage and PostgreSQL.
- [x] Verify with an in-process command test that `YAMA_LOG_LEVEL=debug` produces file detail records and omission produces the INFO summary. Enable DEBUG before loading configuration when the environment value is `debug`.
- [x] Run `go test ./internal/config ./cmd/yama ./internal/collect -count=1`. Update README and the agent YAML templates with an optional commented file example that preserves the usable defaults.
- [x] Run `make lint`, `make test`, `make build` and `openspec validate add-metric-sql-files --type change --strict`. Report the tested Apply result for review.
