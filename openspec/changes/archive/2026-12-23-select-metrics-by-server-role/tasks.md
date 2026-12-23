## 1. Configuration and database sessions

- [x] 1.1 Derive the minor target from `git show HEAD:VERSION`, update `VERSION` once during apply and verify with `make check-version`.
- [x] 1.2 Add failing table tests in `internal/config` for selector values, placement, duplicates and SQL files. Verify the expected loader failures.
- [x] 1.3 Implement strict parent selection in `internal/config/config.go` and related validation. Verify with `go test ./internal/config`.
- [x] 1.4 Exercise live role reads and first use of new and reused sessions in `internal/postgres` tests. Verify the missing support before implementation.
- [x] 1.5 Implement pool checks and same-session dispatch in `internal/postgres`. Verify protocol traffic, cancellation and connection limits with package tests and race detection.

## 2. Scheduled selection and observability

- [x] 2.1 Add failing tests in `internal/collect` for both roles, all excluded, slow and failed checks, overlapping cycles, queued jobs, reconnect, cancellation and SQLSTATE 55000. Verify failures before coding.
- [x] 2.2 Integrate role checks with `internal/collect/scheduler.go` and dispatch. Verify timestamps, continuous unrestricted work, deadlines and stale-result protection under race detection.
- [x] 2.3 Test health, statistics and captured text and JSON events in `internal/collect`. Verify level filtering, redaction, repeats and recovery before implementing reporting.
- [x] 2.4 Update `internal/collect/telemetry.go` and reporting. Verify suspended counts, preserved incidents and actual SQL sent with one and multiple connections using package tests.

## 3. PostgreSQL major version selection

- [x] 3.1 Add red tests in `internal/config` for ranges, invalid fields, gaps, role inheritance and SQL files. Verify both classic and versioned definitions.
- [x] 3.2 Extend `internal/config` and `cmd/yama/main.go` for validated variants and all input paths. Verify enabled and disabled file handling, redaction and collisions with package tests.
- [x] 3.3 Test version changes, unknown majors, idle recovery and role selection in `internal/postgres` and `internal/collect`. Verify the tests fail without version selection.
- [x] 3.4 Implement server major detection and selection before dispatch, version diagnostics and suspension in `internal/postgres` and `internal/collect`. Verify with protocol, race and captured log tests.

## 4. Operator guidance and dashboard

- [x] 4.1 Add a failing Metric Health help assertion in `internal/web/server`. Verify the missing explanation, update `internal/web/server/self_catalog.go` and rerun server tests.
- [x] 4.2 Update `README.md`, `configs/metrics.yaml.example` and relevant guides in `docs/`. Verify the example loads and links and diagnostic names match the implementation.
- [x] 4.3 Add loader assertions in `grouped_examples_test.go` before adapting `sandbox/metrics.yaml` and the example to demonstrate explicit minima, role restrictions and distinct SQL across versions. Set `zstd-1` in `configs/config.yaml.example` and `sandbox/config.yaml`. Verify both pairs with `go test . -run TestGrouped`.
- [x] 4.4 Test graph coverage and display modes in `grouped_examples_test.go`. Add the matching panels in `configs/graphs.yaml.example` and `sandbox/graphs.yaml`, and document their use in `docs/graphs.md`. Verify with `go test . -run TestGrouped`.

## 5. Apply checks and handoff

- [x] 5.1 Run `make build`, `make check-version`, `make lint`, `make test`, relevant race and Self Monitoring browser checks. Verify no regressions.
- [x] 5.2 Review the complete diff including new files, verify whitespace and English content, run `openspec schema validate superpowers-bridge` and `openspec validate --all --strict`. Leave the active change for DBA review. Repeat `make check-version` after feedback and immediately before any later authorized archive.
- [x] 5.3 Review the graph feedback diff, check rendered panels with sample data, repeat build, version, lint, test and OpenSpec checks and return the active change for review.
