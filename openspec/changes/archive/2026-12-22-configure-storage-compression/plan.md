# Storage compression implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development for each task.

**Goal:** Let a DBA choose the compression used to build new tables and compare costs.
**Architecture:** Parse once at agent startup, pass a fixed method into segmented storage and configure Badger through the common options builder. Keep existing table decoding and record encodings.
**Tech Stack:** Go 1.27.1, Badger v4.9.6, yaml.v3, Linux measurement fixtures.
**Spec:** [Design](design.md), [tasks](tasks.md) and the four [capability deltas](specs/).

## Global Constraints

- Work in the existing `main` checkout. Keep repository content in English. No staging, commits, branches, archive, verify or retrospective during apply.
- Accept exactly `none`, `snappy` (omission default), `zstd-1`, `zstd-3`, `zstd-6`, `zstd-10`. Do not normalize input.
- Preserve native 32 KiB value routing, caches, logical accounting, retention, agent HTTP and all dashboard behavior. No new dependencies or services. Keep static builds.
- Use test-first changes, temporary directories and local fixtures. Never start the shared sandbox. Each task ends with independent review. The controller tracks checkboxes, owns VERSION and runs the final checks in tasks.md section 3.

## Review Focus

- Quoted spaces, null and non-strings must fail before storage is created.
- A valid explicit setting must reach the actual writer after restart and rotation.
- A read crossing differently compressed tables must preserve values and timestamps.
- Rejected values must stay private even in startup diagnostics.
- Per-process Zstd initialization must not bias comparisons across levels.

---

### Task 1: Agent configuration, segmented tables and startup diagnostics

**Files:** `internal/config/{config,housekeeping,compression_test}.go`,
`internal/store/{segments,compression_test}.go`, `cmd/yama/{main,compression_test}.go`.
**Interfaces:** Expose `StorageConfig.CompressionMethod` as a string or string-backed
type. Provide `store.OpenSegmentsWithCompression(dir string, policy config.HousekeepingConfig, method string) (*Segments, error)` using that same type.
Keep `OpenSegments` for default callers. The controller changes VERSION once from 0.16.0 to 0.17.0.

- [x] Test `LoadAgent` using `startupAgentYAML` with missing storage, data_dir alone, every method, duplicate keys and invalid values such as `' snappy'`, `null`, `false`, `ZSTD-1`, `zstd-2`, bare `zstd`, lists and secret sentinels. Assert valid input is accepted and invalid method diagnostics include file, field and six choices without raw input.
- [x] Run `go test ./internal/config -run Compression` for the expected rejection of valid settings. Extend the strict storage reader with a default and exact validation. Assert the effective method, including omission. Pass `go test ./internal/config`.
- [x] Start a disk test at the existing default opener. Assert a non-default codec on the active handle to observe the missing selection with `go test ./internal/store -run Compression`. Introduce the configured opener and pass the method through all segment opens. Check the six choices against `db.active.db.Opts()` including exact Zstd levels, threshold and cache. Handle unsupported internal selections before acquiring storage.
- [x] Exercise writer handoff and reopening the same directory with Snappy, Zstd, none and back to default. Assert ordered history, changes_only and reads of large values after rotation. Test mixed methods on disk. Use a single Zstd level for round trips within a process and option checks for all levels. Pass `go test ./internal/store`.
- [x] Test startup with the existing agent fixture. Check default and explicit methods, text and JSON at DEBUG/INFO, filtering at ERROR, and a rejected private value with exit 78 and no storage. Run `go test ./cmd/yama -run Compression` and observe the missing field.
- [x] Wire the configured opener in `cmd/yama/main.go`. Include `"compression_method", cfg.Storage.CompressionMethod` in INFO `storage_opened` before the existing final `data_dir` field. Preserve the safe failure path. Run `go test ./cmd/yama` and build touched packages. Submit an unstaged review checkpoint for task 1.

### Task 2: Reproducible comparison and operator instructions

**Files:** `internal/store/compression_linux_test.go`, `docs/storage-compression.md`,
`README.md`, `configs/config.yaml.example`, `docs/agent.md`, `docs/logging.md`.
**Interfaces:** Use task 1's opener, existing source, group, OS and self writes, segment rotation, readback and `selfmon.DiskUsage`. Use an opt-in Linux benchmark `BenchmarkStorageCompression` selected by `YAMA_COMPRESSION` and `-benchtime=1x`.

- [x] Establish readback checks for a deterministic mixed fixture with counters, gauges, dynamic families, small text, values at or above 32 KiB, OS and self samples. Confirm that a missing write is detected before completing the fixture. Keep ordinary tests small.
- [x] Hold duration and observations constant across methods, disable deletion and force identical rotation points. Include the final flush in write cost. Validate retained counts and representative values across rotation and reopen. Check `go test ./internal/store`.
- [x] Run `TMPDIR=/var/tmp GOMAXPROCS=2 YAMA_COMPRESSION=snappy go test ./internal/store -run '^$' -bench '^BenchmarkStorageCompression$' -benchtime=1x -count=1 -timeout=3m` on Linux. Repeat in a fresh process for each other method. Check the filesystem, print and record allocated SST, value log, WAL, other and total bytes at a comparable point, process CPU, peak RSS, write p50/p95/p99, rotation, restart, first and repeated range reads. State timing boundaries. Avoid performance assertions.
- [x] Document the observed results, environment, reproduction commands and caveats. Cover all tokens, omission, 0.17.0 minimum, limits, filtering, restart, pre-existing tables, log archives and downgrade. Link the guide, keep the example backward friendly with the key commented out and parse it in a check.
- [x] Verify links and examples, build touched packages, report evidence for task 2 review and leave the work unstaged for the controller's final checks.
