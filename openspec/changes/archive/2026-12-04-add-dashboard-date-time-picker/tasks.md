## 1. Calendar form and atomic selection

- [x] 1.1 Add table-driven HTTP tests in `internal/web/server/date_time_picker_test.go` for accessible second-resolution controls and actual fixed versus overridden agent request bounds; verify the new form test fails before implementation.
- [x] 1.2 Add the native absolute-period form to `internal/web/server/templates/dashboard.tmpl`, implement local-time resolution and atomic URL application in `internal/web/server/assets/app.js`, and style it with existing tokens in `internal/web/server/assets/app.css`; verify the targeted Go tests and embedded asset delivery.

## 2. Browser contracts through TDD

- [x] 2.1 Add executable browser regressions in `internal/web/server/testdata/date_time_picker.cjs` against the real binary and a local agent fixture; verify missing behavior fails before its implementation and then passes for Moscow bounds, validation, reload, Back, fixed polling, rolling presets, panel overrides, and preserved selections.
- [x] 2.2 Cover UTC and Kolkata shared links, New York daylight saving gaps and overlaps, Lord Howe half-hour overlaps, restored occurrences, and precise unchanged URL bounds in the browser regressions; verify each missing behavior through RED then GREEN and run the full browser suite.

## 3. Documentation and apply verification

- [x] 3.1 Update `README.md` with calendar use, timezone and daylight saving behavior, validation, and the development-only browser check command; verify all instructions against the working UI. No config examples need changes because the change adds no fields.
- [x] 3.2 Run `make lint`, `make test`, `make build`, the executable browser checks, and `openspec validate --all --json`; review the complete UI-02 diff, then stop for operator review without archive, spec sync, or commit.

   Initial apply checks passed, including 25 browser checks. Independent task review and the final scoped re-review passed after the precision, request-observation, and timezone-change corrections. The review revisions below supersede this initial handoff; final acceptance is recorded at the end of this file.

## 4. Operator review placement revision

- [x] 4.1 Verify that **Custom period** opens from **Dashboard range** immediately below **Last 24h**, preserves the applied range without new requests, URL changes, or history, and remains available through fixed and rolling selections. Re-run the full browser and Go checks.
- [x] 4.2 Independently review the placement diff and return the updated UI for operator review.

## 5. Operator review preset visibility revision

- [x] 5.1 Verify that switching to a predefined dashboard preset hides the calendar before and after Apply, fetches the rolling range only for inheriting panels, and preserves the draft for reopening. Verify that reselecting the already applied preset with the keyboard hides the form without another request or history entry.
- [x] 5.2 Independently review the visibility change and return the updated dashboard for operator review.

Placement revision: 26 browser checks, 9 focused HTTP subtests, the full Go suite, lint, builds, and OpenSpec passed. Independent scoped review found no Critical or Important issues. Updated UI-02 is awaiting operator review; no commit or archive.

Preset visibility revision: the full browser suite passed 28 cases, including native same-preset dismissal. Go lint/tests/builds, Windows build, OpenSpec and whitespace checks passed. Scoped independent review found no new issues; the updated uncommitted UI-02 is ready for operator review.

## 6. Operator review refresh pause revision

- [x] 6.1 Verify that choosing **Custom period** sets **Auto-refresh** to **Off**, replaces only the cadence in the current URL, and stops panel and banner polling. Check an already paused dashboard, a fixed link with an active cadence, manual refresh, explicit re-enabling, and persistence through Apply and a preset change.
- [x] 6.2 Independently review the refresh pause change and deliver the updated dashboard for operator review.

Refresh pause revision: 30 browser checks, Go lint/tests/builds, Windows build, OpenSpec and whitespace checks passed. Independent scoped code review found no blocking issues; its minor wording finding was clarified in the brainstorm and delta scenario. UI-02 is ready for operator review without a commit or archive.

## Final acceptance and closure

The operator approved UI-02 and authorized the complete OpenSpec workflow and one final commit on 2026-12-04. All 12 tasks are complete. A fresh final run passed all 30 browser checks, Go lint/tests/builds, and the Windows build. The main `web-dashboard` specification is synchronized; the retrospective and archive are included in the same final UI-02 commit. Earlier review handoffs above are chronological evidence, not pending gates.
