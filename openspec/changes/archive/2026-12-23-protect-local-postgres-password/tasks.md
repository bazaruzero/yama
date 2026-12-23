## 1. Configuration and version

- [x] 1.1 Update VERSION once from HEAD 0.18.0 to 0.19.0 and verify with `make check-version`.
- [x] 1.2 Add failing precedence and safe rewrite tests in `internal/config` and verify the expected failures.
- [x] 1.3 Implement strict source selection and staged YAML replacement in `internal/config/config.go` and credential helpers. Verify with `go test ./internal/config` and independent review.

## 2. Managed credential pair

- [x] 2.1 Add failing Linux persistence, binding, recovery and housekeeping cases in `internal/store`. Verify with targeted tests.
- [x] 2.2 Add authenticated storage and ownership checks in `internal/store`, integrating `segment_catalog.go` and `housekeeping.go`. Verify with `go test ./internal/store` and independent review.

## 3. Agent startup and operator workflow

- [x] 3.1 Add failing lifecycle, driver, rejection and safe text/JSON tests in `cmd/yama` and `internal/postgres`. Verify observed failures.
- [x] 3.2 Integrate credentials under the store lock in `cmd/yama/main.go` and keep passwords out of DSNs in `internal/postgres/postgres.go`. Verify both packages, recovery tests and independent review.
- [x] 3.3 Update `README.md`, `configs/config.yaml.example` and operator guides. Check permissions, recovery and migration against a private temporary installation.
- [x] 3.4 Run `make build`, `make check-version`, `make lint`, `make test`, Windows compilation, targeted race checks, schema and strict OpenSpec validation, whitespace checks and independent full review. Hold for maintainer review. Repeat `make check-version` before archival after approval.

## 4. Maintainer feedback on file names and YAML cleanup

- [x] 4.1 Add failing tests for the short names, removal without a replacement field, restart, rotation and partial or absent credential files.
- [x] 4.2 Apply the changes across configuration, storage, monitoring and startup. Align the example and operator guides. Verify focused tests and independent review.
- [x] 4.3 Recheck the build, version, lint, tests, race checks, Windows builds, CLI smoke, OpenSpec, whitespace and full review. Hold for maintainer review.
