## 1. Decode configuration

- [x] 1.1 In `internal/config/sql_query_config_test.go`, add table-driven tests for `sql_dir` and strict query source syntax, including disabled metrics and inline compatibility. Run the new tests and record the expected failures.
- [x] 1.2 In `internal/config/config.go`, decode the optional directory and explicit query source while preserving existing validation. Verify with `go build ./internal/config` and `go test ./internal/config`.

## 2. Read confined SQL files

- [x] 2.1 In `internal/config/sql_file_test.go` and the Unix-specific tests, exercise regular files, effective access, in-root links, escapes, cycles, non-regular targets, UTF-8 and the exact size boundary. Run the new checks against the initial loader behavior.
- [x] 2.2 Implement directory validation, confined file opens and bounded payload reads in `internal/config/sql_file.go` and the platform-specific open files. Verify with `go build ./internal/config` and `go test ./internal/config`.

## 3. Load files at agent startup

- [x] 3.1 In `internal/config/startup_test.go` and `cmd/yama/main_test.go`, cover file loading for all metric types, the disabled and shared-file cases, error ordering before storage, restart behavior and diagnostic fields. Verify the missing behavior with focused tests.
- [x] 3.2 In `internal/config/startup.go` and `cmd/yama/main.go`, wire configuration validation and file resolution into startup. Verify with `go build ./cmd/yama` and `go test ./internal/config ./cmd/yama ./internal/collect`.

## 4. Document and check Apply

- [x] 4.1 Document both query forms, permissions, startup behavior and restart in `README.md`, `configs/config.yaml.example` and `configs/metrics.yaml.example`. Verify that the shipped defaults load without a script directory.
- [x] 4.2 Run `make lint`, `make test` and `make build`. Validate the active change with OpenSpec and provide the Apply result for the DBA's review.
