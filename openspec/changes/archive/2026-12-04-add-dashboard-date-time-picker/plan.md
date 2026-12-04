# Dashboard Date and Time Picker Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development to implement this plan with RED-GREEN-REFACTOR and independent review. The user requires one final commit after operator review; do not make intermediate commits.

**Goal:** Let a DBA apply an exact incident period from browser-local calendar inputs without constructing a URL.

**Architecture:** Extend the existing embedded dashboard template and `app.js` closure. Render the canonical UTC bounds already resolved by the server when serving a fixed URL. Resolve local drafts to unambiguous instants, then use the existing URL, history, redraw, and refresh paths. The server's existing range parser and agent client remain unchanged.

**Tech Stack:** Go 1.27.1, net/http, html/template, embedded JavaScript and CSS, native datetime-local controls, development-only Node and Playwright browser tests.

**Spec:** `specs/web-dashboard/spec.md` in this change directory; design decisions are in the adjacent `design.md`.

## Global Constraints

- All work stays on `ui-enhancements-p2` in the requested fresh checkout. Do not create another branch or worktree.
- One enhancement is one final commit. Do not commit, sync main specs, archive, push, or begin UI-03 before the user's review and explicit commit authorization.
- All code, comments, documentation, and interface text are English.
- Scope is `yama-web`; no new runtime dependencies or agent, API, configuration, CLI, or storage changes.
- Use existing RFC 3339 `from`/`to`, panel override, series selection, zoom reset, refresh, and history rules.
- Follow TDD: add missing-behavior tests, observe the intended failure, implement minimally, and run the tests again.

## Review Focus

1. Browser Date normalization must not turn a daylight saving gap into a different time; assert the invalid draft leaves requests, URL, and history unchanged.
2. Repeated and half-hour transition times require explicit offset choices; assert request instants and ordering, including a later end instant with an earlier wall-clock time.
3. A fixed shared URL may have nanosecond precision; assert an unchanged Apply preserves exact instants and restored overlap occurrences.
4. Dashboard Apply must preserve panel-prefixed and unrelated URL fields, and refresh only inheriting panels; assert recorded agent requests and selected series.
5. URL history and draft state can diverge; assert reload, Back, relative reversion, and fixed manual/automatic refresh against real browser requests.

## Task 1: Deliver the absolute-period picker

**Files:**
- Modify: `internal/web/server/server.go` — supply the validated UTC bounds to the form on a fixed dashboard.
- Modify: `internal/web/server/templates/dashboard.tmpl` — native form, timezone, validation, and per-bound overlap controls.
- Modify: `internal/web/server/assets/app.js` — local-time resolution, draft state, restored instants, and atomic application within existing event handling.
- Modify: `internal/web/server/assets/app.css` — responsive form layout using existing tokens.
- Create: `internal/web/server/date_time_picker_test.go` — table-driven HTTP tests of form semantics and actual agent bounds.
- Modify: `internal/web/server/server_test.go` — verify the current version of the same-origin stylesheet.
- Create: `internal/web/server/testdata/date_time_picker.cjs` — executable browser tests with a local agent fixture and the real web binary.
- Modify: `README.md` — operator behavior and browser test command.
- Update: this change's `tasks.md` checkboxes and `plan.md` steps with verification evidence.

**Interfaces:**
- Consumes: existing `dashboardRange`/`readRange`, `redrawPanel(panel)`, `cancelDrag(false)`, `setPanelPicker(panel, value)`, `epochNanos(text)`, global range change handling, and htmx's current-URL request hook.
- Produces: `setupAbsoluteRange()` called on page initialization; all helper functions stay private to the current browser closure. The observable interface is the labeled form and existing query parameters, not a new public API.

- [x] **Step 1: Write the failing boundary tests.** In `date_time_picker_test.go`, add table-driven `TestDashboardAbsoluteRangeControls` for rolling and fixed dashboard URLs. Assert a labeled form, two `datetime-local` inputs with `step="1"`, timezone and feedback relationships, and a submit action that cannot send naive local times to the server. Add `TestAbsoluteDashboardRequestBounds` recording the agent requests for initial page and `/panels/...`: inherited Moscow instants are `2026-01-01T09:00:01Z` / `2026-01-03T11:00:02Z`; a panel-fixed override retains its own pair; a relative override spans 15 minutes. Run `go test ./internal/web/server -run 'Test(DashboardAbsoluteRangeControls|AbsoluteDashboardRequestBounds)' -count=1`. Expected: missing-form assertions fail; existing URL-bound behavior is characterized independently.

- [x] **Step 2: Add the first executable browser regression before product behavior.** The Node script starts a local fake agent, writes temporary web/graph configs, starts a built `yama-web` binary, and launches Chromium through Playwright. Use two graphs, including a multi-series graph with a panel override, and record actual agent query bounds. A Moscow test opens `?range=1h&refresh=off`, edits January 1, 2026 12:00:01 to January 3 14:00:02, verifies draft editing issues no request, applies once, and asserts the exact UTC bounds, one history entry, inherited-only redraw, and preserved panel/series/unrelated parameters. Run the script against the baseline binary. Expected: the form is absent and the browser test fails for that missing behavior.

- [x] **Step 3: Implement the form and basic apply.** Add native fields and an expandable region beside the existing dashboard selector, with browser timezone and accessible nearby feedback. Implement `setupAbsoluteRange()` inside `app.js`, separating draft state from the applied URL. Resolve normal valid input to whole-second UTC instants, reject missing/invalid/non-increasing values, preserve unrelated parameters, update the fixed picker, push history once, cancel any affected drag, and use the existing redraw path only for inheriting panels. Use CSS tokens and hide expanded-only UI correctly. Run the targeted Go tests, rebuild the browser-test binary, and run the Moscow regression. Expected: all pass with the exact request bounds.

- [x] **Step 4: Add failing timezone and precision regressions, then implement them.** Browser fixtures use literal expected bounds: UTC shows the Moscow link at 09:00:01 / 11:00:02; Kolkata 12:00:01 / 13:00:02 maps to `06:30:01Z` / `07:30:02Z`. New York `2026-03-08T02:30:00` is rejected. New York `2026-11-01T01:30:00` offers `05:30:00Z` and `06:30:00Z` with offsets `UTC-04:00` and `UTC-05:00`, neither selected initially. Choosing earlier 01:30 to later 01:15 applies `05:30:00Z` / `06:15:00Z`. Lord Howe `2026-04-05T01:45:00` offers `2026-04-04T14:45:00Z` / `15:15:00Z`. Reload a link with start `2026-11-01T06:30:00Z` and verify the later occurrence is restored. For unchanged bounds `2026-01-01T09:00:01.123456789Z` / `2026-01-03T11:00:02.987654321Z`, assert Apply preserves both exact instants. Observe each missing branch fail before implementing candidate resolution, explicit choices, and preservation of originals; then run the full browser suite.

- [x] **Step 5: Add failing lifecycle and error regressions, then finish integration.** With polling paused, test each missing bound, equal/reversed bounds, and an unresolved repeated time; assert inline feedback, invalid-state accessibility, unchanged URL/history, and zero induced agent requests. Verify clearing/changing a repeated bound clears its old occurrence. Reload after Apply, then Back to the original 1h; verify the picker, fields, and actual requests. Verify manual and automatic refresh retain fixed bounds and the 1h preset restores rolling bounds. Verify inherited panels and overridden panels keep their correct series, and test a narrow viewport plus keyboard submission. Implement only missing behavior, observing RED then GREEN. Re-run the full browser suite and Go server tests.

- [x] **Step 6: Document and verify the complete apply result.** Update README calendar and daylight saving guidance and the executable browser-test instructions. Run `make lint`, `make test`, `make build`, browser regressions, and `openspec validate --all --json`. The browser script accepts the binary and Playwright location through environment variables; no Node toolchain is required to run the dashboard. Have an independent reviewer check spec compliance and quality against the full uncommitted UI-02 diff. Resolve material findings with regression tests. Mark the apply tasks complete only with passing evidence, then deliver the result for operator review. Do not archive or commit.

## Apply evidence

| Step | Result |
| --- | --- |
| 1 | Both rendered-form cases failed against baseline. All six initial-page and fragment request cases passed. The form tests passed after implementation. |
| 2 | The browser test failed on the missing Absolute period control against the baseline executable and passed against the updated executable. |
| 3 | The real dashboard requested `2026-01-01T09:00:01Z` through `2026-01-03T11:00:02Z` once for the inheriting panel. The test verified draft isolation, one history entry, and preservation of all other selections. |
| 4 | Browser tests reproduced the missing restoration and occurrence controls, normalized-away DST gap, and lost nanoseconds. The fixed-link, timezone, DST, and precision cases all passed after implementation. |
| 5 | The invalid-draft tests reproduced missing accessibility state, stale feedback, and missing server-bound validation. The corrected controls passed validation, history, refresh, drag cancellation, and narrow keyboard checks. |
| 6 | Documentation, verification commands, and independent review are complete. Operator acceptance and finalization are recorded below. |

The final review added a browser timezone change regression. Change the IANA timezone between bound edits, before Apply, and back to the starting timezone after an input event. Verify inline reload guidance and the current timezone, unchanged applied state, and zero requests. Reload and verify that both bounds apply in the new timezone. Check before reusing cached candidates so a same-value input event also detects a change.

## Operator review placement revision

- [x] Add failing HTTP and real-browser cases for the enabled **Custom period** option immediately below **Last 24h**, the previous button's removal, and repeated opening after successful Apply and preset changes.
- [x] Move the entry point into **Dashboard range** while keeping the applied selection separate from the menu action. Verify that opening the draft cannot change URL, history, or requests. Exercise the keyboard on the narrow layout and rerun the full verification suite.
- [x] Independently review the placement diff and deliver the updated dashboard for operator review.

The new HTTP and browser cases failed on the old placement and passed after the change. The full browser suite passed all 26 cases. Go lint, tests, builds, and OpenSpec validation also passed. The scoped review passed with no Critical or Important findings. The updated preview is ready for operator review.

## Operator review preset visibility revision

- [x] Reproduce the visible calendar after selecting **Last 1m** or **Last 1h**. Hide it when changing to a predefined dashboard preset, and verify that **Custom period** reopens the same draft. Exercise both unapplied and applied drafts, verify inherited agent requests, and run the full verification suite.
- [x] Verify that the menu shows **Custom period** while editing so reselecting the already applied preset can dismiss the form. Use keyboard interaction and check that dismissal preserves the current range, URL, history, and requests.
- [x] Independently review the visibility change and deliver the updated dashboard for operator review.

The browser suite passed all 28 checks. Go lint, tests, builds, and OpenSpec validation passed. Scoped review subsequently passed with no new issues.

## Operator review refresh pause revision

- [x] Reproduce the visible cadence remaining active and observe real panel and banner polling beyond the scheduled tick. Reuse the Off cadence path when the operator chooses **Custom period**, retaining the other URL parameters and replacing the current history entry. Verify persistence through Apply and preset choices, manual refresh, re-enabling a cadence, and fixed URL load behavior. Run the full browser and Go checks.
- [x] Independently review the refresh pause change and deliver the updated dashboard for operator review.

The two new browser cases failed against the previous executable and passed after the change. All 30 browser cases passed. Go lint, tests, builds, and OpenSpec validation passed. Independent scoped review found no blocking issues. The updated dashboard is ready for operator review.

## Workspace verification commands

This Windows workspace has the existing Go 1.27.1 toolchain and `make` in Debian WSL. Run the Makefile checks from `/mnt/c/Users/admin/Documents/ChatGPT/YAMA-DEV/yama`. For Windows browser tests, cross-build with `CGO_ENABLED=0 GOOS=windows go build -o bin/yama-web.exe ./cmd/yama-web`, then run the Node test script on Windows using the bundled Playwright package or an explicitly installed development copy. The workspace-local OpenSpec 1.12.0 CLI is `../.tools/node_modules/.bin/openspec.cmd`.

Baseline on 2026-12-03: `make test` passed all 9 tested packages; `make build` passed both binaries; `make lint` passed after restoring LF in the otherwise unchanged Windows checkout. No baseline source changes were needed. Native Windows Go archive download returned HTTP 404, so the already-installed Debian toolchain is used instead.

The preset-visibility handoff above preceded the refresh-pause revision. The final suite contains 30 passing checks.

## Final acceptance and closure

The operator approved the completed UI-02 behavior and authorized archive and its single final commit on 2026-12-04. The fresh final run passed Go lint/tests/builds, the Windows build, and all 30 browser checks. Two main requirements were updated and one added while preserving the Purpose and 12 unrelated requirements. The retrospective and archived artifacts belong in the same commit as the implementation. This approval supersedes all earlier review-pending notes; no intermediate commit, push, or merge is required.
