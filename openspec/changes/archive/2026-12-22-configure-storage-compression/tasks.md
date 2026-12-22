## 1. Configure and apply compression

- [x] 1.1 Derive the minor target from `git show HEAD:VERSION` and update `VERSION` once before the first apply suite. Verify with `make check-version`.
- [x] 1.2 Add strict selection tests in `internal/config/compression_test.go`. Verify rejection, redaction and omission with a failing `go test ./internal/config -run Compression`.
- [x] 1.3 Extend `internal/config/config.go` and `internal/config/housekeeping.go` with the six choices. Verify with `go test ./internal/config`.
- [x] 1.4 Add on-disk option, rotation, mixed-history and restart coverage in `internal/store/compression_test.go`. Verify the missing behavior before extending `internal/store/segments.go`, then run `go test ./internal/store`.
- [x] 1.5 Test startup failure, text and JSON success, filtering and safe fields in `cmd/yama/compression_test.go`. Wire the selection and event in `cmd/yama/main.go` after reproducing the failure. Verify with `go test ./cmd/yama` and review the task diff.

## 2. Measure and document the trade-offs

- [x] 2.1 Add a repeatable Linux fixture in `internal/store/compression_linux_test.go`. Verify identical retained samples after restart and rotation, including large values, with `go test ./internal/store` and focused benchmark runs.
- [x] 2.2 Measure all six presets in fresh processes on the same workload. Verify allocations, CPU, peak RSS, write percentiles, rotation, restart and range reads. Record results and limits in `docs/storage-compression.md`.
- [x] 2.3 Update `README.md`, `configs/config.yaml.example`, `docs/agent.md` and `docs/logging.md`. Verify links, sample parsing, upgrade, rollback and the measured guidance. Review the task diff.

## 3. Apply checks and handoff

- [x] 3.1 Verify `make build`, `make check-version`, `make lint`, `make test` and focused race tests in `internal/config`, `internal/store` and `cmd/yama`. Repeat the version check after feedback and immediately before eventual archival.
- [x] 3.2 Run `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, check whitespace including new files and obtain a full independent review of changes from the recorded baseline.
- [x] 3.3 Confirm `git status --short --branch` and `git diff --cached` show only the intended unstaged work. Leave this change active for maintainer review.
