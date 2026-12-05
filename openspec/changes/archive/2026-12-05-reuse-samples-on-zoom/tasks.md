## 1. Proven sample coverage

- [x] 1.1 Add table-driven tests in `internal/web/chart/zoom_test.go` and `internal/web/server/zoom_test.go` for complete and empty coverage, the shared 1,000-point limit, hidden and dense series, exact timestamps, safe serialization, effective panel bounds, and failed responses; verify the intended failures before implementation.
- [x] 1.2 Implement `internal/web/chart/zoom.go` and integrate the snapshot into `internal/web/server/server.go` and `internal/web/server/templates/panelbody.tmpl`; verify the focused Go tests and the complete Go suite with no agent API changes.

## 2. Local rendering and zoom lifecycle

- [x] 2.1 Add executable regressions in `internal/web/server/testdata/reuse_samples_on_zoom.cjs` against the real binary and loopback agent; verify the paused five-minute zoom fails its zero-request assertion before the local path exists.
- [x] 2.2 Add `internal/web/server/assets/zoom.js`, embed and serve it through `internal/web/server/assets.go`, load it in `internal/web/server/templates/dashboard.tmpl`, and integrate it with `internal/web/server/assets/app.js`; verify local/server rendering agreement, exact original readings, and conservative coverage fallback, with table-driven asset checks in `internal/web/server/zoom_test.go`.
- [x] 2.3 Cover repeated and empty local zooms, mixed/partial/invalid coverage, inclusive nanosecond bounds, series identity, URL/history, fresh Reset, manual/automatic refresh, freshness, non-UTC display, and interrupted/cancelled gestures; verify intended failures before corrections and rerun both browser suites.

## 3. Documentation and apply verification

- [x] 3.1 Update `README.md` with reuse/fallback/fresh Reset behavior and reproducible browser-check setup; verify `make lint`, `make test`, `make build`, the Windows browser-test build, both browser suites, and `openspec validate --all --json`. No configuration example changes are needed because no fields change.
- [x] 3.2 Independently review the complete UI-03 diff and record the verified apply result in this change's `verify.md`; verify whitespace for tracked and new files, then stop for operator review without main-spec sync, retrospective, archive, or commit.

## Acceptance and finalization

The operator accepted UI-03 and authorized the complete OpenSpec closeout and its single commit on 2026-12-05. All 7 implementation/review tasks are complete. Specification synchronization, retrospective and archive accompany the implementation in that commit; the earlier apply review stop is satisfied.
