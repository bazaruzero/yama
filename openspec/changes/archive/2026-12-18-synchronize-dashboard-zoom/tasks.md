## 1. Resolve and share one dashboard window

- [x] 1.1 Update `VERSION` once from 0.8.0 to 0.9.0 and verify `make check-version`.
- [x] 1.2 Add failing table-driven tests under `internal/web/server` for zoom precedence, invalid input, exact fragment bounds, controls and scoped links. Verify the expected failures with `go test ./internal/web/server`.
- [x] 1.3 Implement range resolution, server-rendered controls and standalone link projection in `internal/web/server`. Verify `go test ./internal/web/... ./cmd/yama-web` and independent review.

## 2. Apply and restore the selection in the browser

- [x] 2.1 Add failing browser checks in `internal/web/server/testdata` for shared drags, mixed coverage, late expansion, table snapshots and history, delayed requests, links, both Reset locations, calendar, navigation and narrow layouts. Verify the failures against a rebuilt dashboard.
- [x] 2.2 Implement shared zoom, local reuse, restoration and controls in `internal/web/server/assets`. Preserve standalone behavior. Verify the new checks and update affected browser assertions for the shared contract without losing coverage.
- [x] 2.3 Update `README.md`, `docs/charts.md`, `docs/dashboard.md` and the browser check list in `docs/development.md` as needed. Align the placement notes in `configs/graphs.yaml.example` with the guide and keep the configuration compatible. Verify focused browser regressions and independent review.

## 3. Clarify agent status in the directory

- [x] 3.1 Update the server-rendered and browser tests for the five directory columns, cell order and sorting. Verify both fail against the previous view.
- [x] 3.2 Move and rename the status column, preserve room for the final source column and update the operator guide. Check the directory suite and obtain independent review.

## 4. Validate and hand off

- [x] 4.1 Run `make build`, `make check-version`, `make lint`, `make test`, web race checks and the dashboard browser suites. Verify OpenSpec schema and strict validation, English content and whitespace.
- [x] 4.2 Complete independent spec and quality review of the integrated diff and fixes. Keep the active change unstaged for maintainer review. Recheck version after feedback and before approved archival.
