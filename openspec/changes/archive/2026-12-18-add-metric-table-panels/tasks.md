## 1. Serve bounded history

- [x] 1.1 Update `VERSION` once from 0.6.0 to 0.7.0 and run `make check-version`.
- [x] 1.2 Add failing table-driven tests for `internal/store` and `internal/api` before each history behavior. Cover bounds, ties, source, cancellation, limits, safe diagnostics and continuation.
- [x] 1.3 Implement page reads and the new route in `internal/store` and `internal/api`. Verify `go test ./internal/store ./internal/api ./cmd/yama` and independent review.

## 2. Load table panels and serve verified rows

- [x] 2.1 Test invalid and valid table settings in `internal/web/config` before implementation. Add format and label handling. Verify `go test ./internal/web/config`.
- [x] 2.2 Add failing table-driven tests in `internal/web/agent` for latest and page contracts, time precision, type handling, absence and conflicts. Implement verified client reads. Verify `go test ./internal/web/agent`.
- [x] 2.3 Test panel and drawer handlers in `internal/web/server` for lazy requests, membership, failures, redaction and source scope before wiring the handlers and templates. Verify `go test ./internal/web/... ./cmd/yama-web` and independent review.

## 3. Deliver the table and drawer in the browser

- [x] 3.1 Add failing Playwright checks under `internal/web/server/testdata` for layout, interaction, time handling, refresh and invalidation before each behavior.
- [x] 3.2 Update embedded assets and hooks in `internal/web/server` to support the full-width table, local time, labels, scroll and independent chart pairs. Verify desktop and mobile sizes in the browser.
- [x] 3.3 Implement accessible history, frozen paging and cleanup in `internal/web/server/assets`. Verify the browser checks for errors, old agents, fixed and rolling windows, standalone and source changes. Review the UI independently.

## 4. Guide operators and validate the complete change

- [x] 4.1 Update `README.md`, `docs/`, `configs/graphs.yaml.example`, `sandbox/graphs.yaml` and `openspec/config.yaml`. Check the instructions, examples, links and default chart behavior.
- [x] 4.2 Verify an isolated end-to-end example, `make build`, `make check-version`, `make lint`, `make test`, affected race tests, dashboard browser checks, `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, whitespace and English content.
- [x] 4.3 Complete independent spec and quality reviews of the full diff and corrections. Hand off the active, uncommitted change after apply. Repeat the checks after feedback and check version before approved archival.

## 5. Apply review feedback on column widths

- [x] 5.1 Reproduce version truncation in the browser, enforce 27%, 50% and 23% column widths, and verify both panel views on desktop and narrow screens.

## 6. Display selected panels above categories

- [x] 6.1 Write failing Go and browser checks for mixed, ungrouped-only and legacy dashboards. Test Boolean `category: false` and the existing string and type rules.
- [x] 6.2 Implement the typed category opt-out, separate grid and first load. Verify ordering, layout, controls, refresh, source handling and lazy history. Complete independent review.

## 7. Document placement and review the integrated change

- [x] 7.1 Document Boolean `category: false`, upgrades and rollback. Show the option on the first sandbox table. Validate examples and review the documentation.
- [x] 7.2 Run integrated checks, strict OpenSpec validation and final independent review. Return to the maintainer without archiving or committing.

## 8. Fit table panels to their rows

- [x] 8.1 Reproduce unused space below a short table. Size tables to their rendered rows, retain the existing scrolling limits, document the behavior, test both views and independently review the updated change.
