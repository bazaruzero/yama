## 1. Configuration and text queries

- [x] 1.1 Update `VERSION` once from HEAD 0.5.1 to 0.6.0 and verify with `make check-version`.
- [x] 1.2 Add table tests in `internal/config` and `internal/postgres` for strict flags, scalar text, invalid results and cursor failures. Verify failing tests before each feature.
- [x] 1.3 Implement parsing in `internal/config/config.go` and text queries in `internal/postgres`. Verify with `go test ./internal/config ./internal/postgres`.

## 2. Durable storage

- [x] 2.1 Test filtered point and snapshot histories, source changes, restarts, errors, replay and latest reads in `internal/store`. Verify each new behavior fails first.
- [x] 2.2 Add typed text persistence, reverse lookups and conditional point and snapshot writes in `internal/store`. Verify with `go test ./internal/store`.

## 3. Collection and HTTP reads

- [x] 3.1 Add tests in `internal/collect` and `internal/api` covering default and filtered cycles, independent columns, snapshots, retries, statistics, redaction and HTTP contracts. Verify each new behavior fails first.
- [x] 3.2 Wire the query and storage paths in `internal/collect/collector.go` and the latest route in `internal/api/api.go`. Verify with `go test ./internal/collect ./internal/api ./cmd/yama`.

## 4. Operator guidance and handoff

- [x] 4.1 Update `README.md`, `configs/metrics.yaml.example`, the guides under `docs/` and the metric context in `openspec/config.yaml`. Verify the default example and opt-in queries against the documented API with an isolated fixture.
- [x] 4.2 Check the entire diff and independent reviews. Verify `make build`, `make check-version`, `make lint`, `make test`, affected race tests, OpenSpec schema and strict validation, whitespace and English content. Leave the change active for maintainer review. Repeat `make check-version` after edits and before approved archival.

## 5. Historical state and text samples requested during review

- [x] 5.1 Add failing historical state and text range tests in `internal/store` and `internal/api`. Check sparse windows, exact boundaries, absence, source selection and errors.
- [x] 5.2 Implement inclusive cutoff lookups, text history and HTTP handling. Verify with `go test ./internal/store ./internal/api ./cmd/yama` and an isolated version-upgrade fixture.
- [x] 5.3 Update the guides and OpenSpec context. Repeat the independent reviews and the full checks in 4.2 before returning the active change for maintainer review.
