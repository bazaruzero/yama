# Reuse Loaded Samples on Zoom Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development with fresh implementers and independent task reviews. Steps follow RED-GREEN-REFACTOR. The user requires one final commit after operator review; do not make intermediate commits.

**Goal:** Render an eligible panel zoom from complete loaded observations without a request, with fresh data on Reset.

**Architecture:** Successful server responses carry bounded original-sample coverage metadata. A focused browser helper validates snapshots and prepares equivalent SVG/legend output; the existing application owns panel state, history, requests and swaps. Unknown or incomplete coverage uses the existing fetch path.

**Tech Stack:** Go 1.27, net/http, html/template, embedded JavaScript/SVG, development-only Node and Playwright.

**Spec:** `specs/web-dashboard/spec.md` and `design.md` in this change directory.

## Global Constraints

- Work stays on `ui-enhancements-p2` in the existing requested checkout.
- No intermediate commit, archive, main-spec sync, retrospective, push, or merge. Stop after verified apply for operator review; one final UI-03 commit requires later authorization.
- All code, comments, documentation, and interface text are English.
- Scope is `yama-web`. Do not change the agent API, configuration fields, CLI, storage, runtime dependencies, or external asset policy.
- Reuse samples only when every visible series has explicit complete coverage of the selected inclusive instants. First/last sample timestamps are not a completeness proof.
- Share the current `maxPlottedPoints` budget, 1,000 points per series; do not ship all dense raw arrays or fetch hidden series solely for reuse.
- Local redraws preserve the last successful fetch timestamp. Reset always fetches the restored range; manual and automatic refresh retain their existing fetch behavior.
- Preserve nanosecond bounds, configured series/palette identity, URL/history, other panels, UI-02 calendar behavior, and the existing gesture/request lifecycle.
- Use TDD and real request-boundary assertions; record genuine expected failures before implementation. Keep development reports and logs in this plan's ignored SDD workspace.

## Review Focus

1. Empty and sparse data do not prove missing coverage: test complete empty periods without requests, and partial or unknown coverage with a fetch.
2. One dense or newly visible series invalidates local reuse for the whole panel: test mixed coverage and visibility changes, with no extra hidden-series fetch.
3. Rounded hover text and JavaScript milliseconds lose original information: test raw fractional values, inclusive nanosecond bounds, negative halves, negative zero, and duplicate timestamps against server output.
4. Local DOM replacement can silently alter freshness or release a stale request: test unchanged last-success indicators, a delayed interrupted response, then manual/automatic refresh and fresh Reset.
5. A previously idle browser is not a new no-request observation: register observers before each action, use a fresh interval, and make the fixture return the same original observations for the same bounds.

## Task 1: Deliver proven sample coverage in panel responses

**Maps to:** tasks 1.1 and 1.2.

**Files:**
- Create: `internal/web/chart/zoom.go` — serialize bounded original observations and coverage.
- Create: `internal/web/chart/zoom_test.go` — table-driven coverage and encoding tests.
- Modify: `internal/web/server/zoom_test.go` — table-driven initial-page and fragment integration tests alongside the existing zoom cases.
- Modify: `internal/web/server/server.go` — successful panel metadata and contextual serialization-error logging.
- Modify: `internal/web/server/templates/panelbody.tmpl` — inert metadata inside the existing panel root.

**Interfaces:**
- Consumes: `chart.Series`, `chart.Options`, `chart.Clip`, `maxPlottedPoints`, existing `fetchPanel`, `panelView`, and server test helpers.
- Produces: `chart.ZoomSnapshot(series []Series, opts Options) ([]byte, error)`.
- Wire contract: JSON object `{version: 1, panel: string, from: RFC3339Nano UTC, to: RFC3339Nano UTC, maxPoints: integer, series: [...]}`. Each configured series is `{index: integer, name: string, hidden: boolean, complete: boolean, points?: [{timestamp: RFC3339Nano UTC, value: number}]}`. Index equals configured order. Complete visible series include all clipped points, including `[]`; incomplete or unfetched hidden series omit `points`.
- HTML contract: `script.zoom-data[type="application/json"]` under the existing root carrying `data-updated-at`. Add `panelView.ZoomData template.JS` only from safely JSON-marshaled bytes; JSON markup escapes must remain intact. A failed panel has no metadata. Serialization failure logs context and omits the payload without changing the normal panel result.

- [x] **Step 1: Add and run the failing HTTP coverage tests.** In `TestPanelZoomSnapshot`, fetch both the dashboard and `/panels/Queries` with fixed bounds `2026-01-01T00:00:00.123456789Z` through `2026-01-01T01:00:00.987654321Z`. Assert JSON metadata is present and decodable, its bounds equal the actual agent request, empty successful responses have complete empty arrays, hidden metrics are not fetched, a panel override supplies its own bounds, and a failed response supplies no reusable payload. Run `go test ./internal/web/server -run TestPanelZoomSnapshot -count=1 -v`. Expected baseline failure: missing coverage metadata, not a fixture or syntax error.
- [x] **Step 2: Add the focused serializer tests and minimal implementation.** `TestZoomSnapshot` covers original in-window counts 0, 1, 1,000 and 1,001; outside-window observations must not consume the budget. Verify complete/incomplete visible mixtures, hidden series retaining configured indices without raw arrays, unchanged original values and nanosecond timestamps, UTC canonicalization, and safe JSON names containing `</script>`, `&` and Unicode separators. Verify an unencodable numeric value returns an error rather than unsafe data. Share the existing budget constant and clip logic; never infer coverage from the observation extents. After the HTTP behavior RED, a minimal API stub can make the new unit tests compile so their behavior assertions fail before implementation. A missing-symbol compilation error alone is not the behavior RED. Run the chart assertions through RED and GREEN.
- [x] **Step 3: Integrate successful metadata and pass the HTTP tests.** Add the view field, create the snapshot after visible fetches succeed, safely embed it in the root, and omit it on errors. Preserve existing chart/no-data states, successful timestamp, API requests and legends. Run both focused Go test functions; expected: all pass.
- [x] **Step 4: Verify and self-review.** Run `make lint` and `make test`. Inspect the complete Task 1 diff, including new files. Mark tasks 1.1/1.2 only when evidence supports them. Write RED/GREEN commands, results, files and concerns to `task-1-report.md` in this plan's SDD workspace. This is an uncommitted review checkpoint, not a commit.

## Task 2: Render eligible local zooms and verify their lifecycle

**Maps to:** tasks 2.1–3.1; controller owns the whole-change review and task 3.2.

**Files:**
- Create: `internal/web/server/assets/zoom.js` — snapshot validation and bounded local SVG/legend rendering.
- Create: `internal/web/server/testdata/reuse_samples_on_zoom.cjs` — executable real-browser regressions.
- Modify: `internal/web/server/assets.go` — embed and serve the same-origin helper.
- Modify: `internal/web/server/templates/dashboard.tmpl` — load the helper before deferred `app.js`.
- Modify: `internal/web/server/assets/app.js` — snapshot lifecycle, local attempt, and existing request fallback.
- Modify: `internal/web/server/zoom_test.go` — table-driven asset delivery and script ordering checks.
- Modify: `README.md` — behavior, fresh Reset, and reproducible development-only browser setup.
- Update: this change's task checkboxes and plan evidence, without claiming the controller's final review is complete.

**Interfaces:**
- Consumes: Task 1's wire and HTML contracts; existing private `epochNanos`, `applyZoom`, `resetZoom`, `redrawPanel`, `localizeCharts`, `restore`, cadence and gesture handling; existing chart rendering rules and CSS.
- Produces: `window.YamaZoom.read(body, panelName, parseInstant)` returning a normalized snapshot or `null`, and `window.YamaZoom.render(snapshot, from, to, visibleNames, parseInstant)` returning a detached panel-root element or `null`. `parseInstant` is the existing `epochNanos` callback. Internal helpers and normalized types are private implementation details; no new runtime dependency.
- Integration: `app.js` keeps a WeakMap per panel body, installs snapshots on initial content and server swaps, and clears eligibility on invalid/error responses. Local swaps retain the source snapshot and source `data-updated-at`; they do not emit a synthetic fetch success. `applyZoom` keeps existing URL/history behavior, then tries local rendering and otherwise calls `redrawPanel`. Reset is unchanged as a fetch path.

- [x] **Step 1: Prove the missing local behavior with a real browser.** Build the Windows web binary. Create a stable loopback fixture holding an hour of original samples and at least two panels; filter the same stored observations for every request. With polling Off, drag across a five-minute sub-period and assert one history entry, exact selected URL bounds, unchanged unrelated panel/series state, correct chart/summary/hover data, and zero new browser or agent requests during a fresh observation window. Run the focused test against the Task 1 binary. Expected RED: an actual extra panel/agent request, not missing dependencies or startup failure.
- [x] **Step 2: Add missing-helper asset tests, then implement the local path.** Add `TestZoomAssetDelivery` cases for the helper's content type, same-origin path, and ordering before the deferred application script. Observe failure before adding the helper route/embed/template script. Implement the narrow helper and app integration. Validate version, panel, unique configured indices/names, booleans, increasing bounds, timestamps, order, finite values, point budget, and per-series coverage. Resolve visible names with the existing URL rules. Any unknown/invalid/partial/incomplete visible coverage returns `null` and fetches. Never combine responses or fetch hidden data to satisfy eligibility. Run focused Go tests and the initial browser case to GREEN.
- [x] **Step 3: Prove renderer agreement before finishing it.** Add cases against separately fetched Go-rendered panels for the exact same original observations and selected bounds. Assert summaries and tick values, palette/hidden identities, existing hundredth-unit geometry precision, paths/gradients and accessible hover targets. Include large decimal readings, negative half means, negative zero, flat values, subnormal/large magnitudes, duplicate timestamps, and a non-UTC browser. Retain exact inclusive nanosecond comparisons and original timestamps. Use raw values, compensated/scaled mean calculation, rounding away from zero, and existing headroom/time-axis/curve/hit rules. Build detached content; unsupported inputs must return to the fetch path without partial live mutation. Run each intended failure before its correction, then the focused renderer cases.
- [x] **Step 4: Cover local eligibility and snapshot replacement.** Add tests for repeated local zoom, a covered empty sub-period, mixed complete/incomplete visible series, 1,001 original samples, missing/malformed/version-mismatched metadata, partial bounds, and visibility changes. Verify zero requests only for fully covered visible series, exact fallback agent bounds otherwise, configured identity/palette continuity, and no extra hidden-series fetch. Confirm a later server response replaces rather than merges source coverage. Run focused cases through RED/GREEN, then the new full browser suite.
- [x] **Step 5: Cover state, freshness, and interrupted gestures.** Verify local rendering leaves last-success timestamps unchanged; URL reload/Back restores the selected range; Reset requests the original fixed or freshly evaluated rolling range; manual and scheduled refresh fetch current fixed bounds and advance successful data normally. Delay an in-flight panel response, complete an eligible local zoom, then release the old response: it must not overwrite the local view or cause an immediate fetch. Keep small/outside/cancelled gesture behavior and UI-02's pending-drag/calendar behavior passing. Register request observers before actions and wait a fresh interval; do not reuse cached network-idle state.
- [x] **Step 6: Document and verify the complete task.** README explains complete-sample reuse, conservative fallback, unchanged fetch timestamp, and fresh Reset. Include concrete Playwright setup and environment overrides without adding runtime dependencies. Run `make lint`, `make test`, `make build`, Windows cross-build, `node --test internal/web/server/testdata/reuse_samples_on_zoom.cjs`, the existing `date_time_picker.cjs` suite, and OpenSpec validation. Self-review the task diff including untracked files and record full TDD and final test evidence in `task-2-report.md`. Mark tasks 2.1–3.1 only after passing. No commit.

## Controller completion

After both task reviews pass, obtain the independent whole-change review. Resolve material findings with focused regression tests and scoped re-review. Run required final checks only when changes or unresolved concerns justify a fresh run. Record `verify.md`, complete task 3.2 with passing evidence, and return UI-03 for operator review. Keep the ignored evidence workspace until the final authorized archive/commit preserves the cycle. No UI-04 work before UI-03's final commit.

Completed on 2026-12-05: both task reviews and the whole-change review are complete. Scoped re-reviews closed the focus, HTTP 204, and request-started-during-drag findings. The final build passed Go lint/tests/builds and 43 zoom plus 30 calendar browser checks. OpenSpec and tracked/new-file whitespace checks passed. The sample-data preview matches the tested executable and confirms zero local-zoom requests and one fresh Reset request. Apply is complete; the operator review gate remains before archive or commit. One optional dense-response allocation optimization is recorded in `verify.md`.

Finalization authorized on 2026-12-05: the operator accepted the result and requested the remaining OpenSpec workflow and one commit. The main specification is synchronized, preserving all unrelated requirements. Closeout Go checks passed, and source hashes match the browser-tested implementation. Retrospective and archive complete this cycle in the same commit. This acceptance supersedes the preceding review-pending status.

## Workspace commands and adaptations

Use Debian WSL Go 1.27.1 and Make from `/mnt/c/Users/admin/Documents/ChatGPT/YAMA-DEV/yama`. Native Node runs the browser scripts with `PLAYWRIGHT_MODULE` and `CHROME_PATH` set to the installed development tools. The Windows test binary is built using `CGO_ENABLED=0 GOOS=windows go build -o bin/yama-web.exe ./cmd/yama-web`. The local OpenSpec CLI is `../.tools/node_modules/.bin/openspec.cmd`.

The user-selected named checkout replaces worktree creation. The explicit full pipeline through apply and the approved design authorize execution without another planning-only stop. Intermediate commit points and automatic finishing are replaced by the user's apply review and one-final-commit gate. Baseline Go lint/tests/builds passed before implementation. Plan self-review checked coverage, interfaces, task boundaries and all five Review Focus cases.
