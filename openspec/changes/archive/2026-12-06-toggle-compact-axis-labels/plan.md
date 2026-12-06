# Compact Axis Toggle Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development with TDD, independent task review and final whole-change review. The operator has selected this workflow. No intermediate commits; stop after verified apply for operator testing.

**Goal:** Toggle readable Y-axis captions independently per chart without changing metric data or editing configuration.

**Architecture:** Share a numeric formatting contract between Go and one browser helper, carry exact raw ticks separately, then integrate a URL-backed persistent control with the existing redraw hooks. Coverage snapshots and original geometry remain authoritative.

**Tech Stack:** Go 1.27, embedded JavaScript/CSS/SVG, htmx, development-only Node/Playwright.

**Spec:** `specs/web-dashboard/spec.md`, `design.md` and the approved `brainstorm.md` in this change.

## Global Constraints

- Use the requested checkout on `ui-enhancements-p2`; UI-05 base is `284535364f88a43e358d444897eacb483cedd5c9`.
- No commits, main-spec sync, retrospective, archive, merge or push before later operator acceptance. One final UI-05 commit only.
- All source, comments, UI text and documentation are English. No new runtime dependencies.
- No YAML fields, units, unit conversion, agent/API/storage/CLI change or unrelated renderer repair.
- Default Off retains existing display. Only Y-axis captions change; keep ranges, numeric domains, original paths/samples, tooltip/legend precision, mean arithmetic, decimation and source coverage unchanged.
- Exactly one `p.<name>.compact=1` enables the mode. Invalid/repeated/missing values mean Off. Turning Off removes the key.
- Native selected-chart links carry their own mode; panels and tabs remain independent. Preserve exact names and Go-compatible raw query behavior.
- Toggling requires no metric request or cadence change. Preserve existing recovery of a range request interrupted by a cancelled drag.
- Keep UI-04 fit, font, accessibility and usable-plot protections and all calendar/zoom/request/focus behavior.

## Review Focus

1. Cross-language threshold/half rounding, suffix promotion and nearby large ticks must agree and remain distinct (Task 1 vectors).
2. Raw values and logical compact mode must survive focused fitting, local render and default renderer comparison without interpreting `12K` as numeric data (Task 1 metadata/layout checks; Task 2 actions).
3. A response begun before a toggle must use the current URL's mode when installed, without discarding original-sample coverage (Task 2 pending-response/local-zoom checks).
4. Exact names, malformed/repeated parameters, history and new-tab links must preserve per-panel mode alongside existing raw query state (Task 2 HTTP/browser cases).
5. A format change during a held drag or narrow reflow must cancel/recover safely and preserve accessible full values and usable hover/zoom (Task 2 real interactions).

## Task 1: Matching formatting and raw-value renderers

**Maps to:** tasks 1.1–1.2. Task 2 consumes its exact interfaces.

**Files:**
- Create `internal/web/chart/axis_labels.go`, `axis_labels_test.go`, `testdata/axis_labels.json`: pure Go formatting and shared explicit vectors.
- Create `internal/web/server/assets/axis-labels.js` and `testdata/compact_axis_labels.cjs`: matching client helper and Node vector checks.
- Modify `internal/web/chart/chart.go`: `Options.CompactYAxis bool`, tick metadata and selected captions while retaining the original full-label gutter.
- Modify `internal/web/server/assets/zoom.js`: matching raw metadata and an optional current-mode argument to local rendering.
- Modify `internal/web/server/assets/chart-layout.js`: raw-value fitting and preferred mode preservation.
- Modify `internal/web/server/assets.go`, `templates/dashboard.tmpl` and `server_test.go`: embed/serve the helper before zoom/layout/app and verify delivery/order.

**Interfaces:**
- Go private `axisLabels(values []float64, compact bool) []string` preserves order and returns one label per finite tick. `Options.CompactYAxis` defaults false. Full mode uses existing decimal strings; compact mode follows Design D2 exactly.
- Browser `window.YamaAxis.labels(values, compact)` returns the same array. `setCaption(node, caption, fullValue)` writes caption text with the exact accessible name when abbreviated, using the proven decorative-child technique. Helper-internal functions are implementation choices.
- Every Y tick emits `data-value` as its original full decimal string. SVG emits `data-compact="true"` or `"false"`. Numeric domains, original gutter, paths, hits and legends are unaffected by mode. Use raw metadata for any later fitting.
- Extend `YamaZoom.render(snapshot, from, to, visibleNames, parseInstant, compact = false)` without changing snapshot format or eligibility. The current app omits the new argument until Task 2; default behavior remains valid.
- The focused adapter computes preferred captions from raw ticks and SVG mode through the shared helper, then applies its existing fit fallback if necessary. Widening restores the selected mode's captions, not an unrelated full/scientific representation.

- [x] **Step 1: Establish genuine RED.** Add an existing-`Render` test asserting raw tick metadata; observe missing metadata before production changes. Add shared vectors and formatter tests before implementing their behavior; distinguish an initial missing-symbol failure from the meaningful full-caption-versus-compact failure. Cover 0/-0, fractions, 999.5/1000, ±1125, 12000, 1250000, single 999995 versus neighbors 999995/1000000, 1000000/1000001, duplicate values, 10^12 and 10^15, and large finite scientific output. Expected arrays are explicit, not computed by the implementation under test.
- [x] **Step 2: Implement Go labels and metadata through GREEN.** Use bounded precision and canonical scientific output; test negative half-away rounding and neighbor uniqueness. Assert `Render` shows compact ticks with full original hit/legend values, unchanged domain/path/hit coordinates between modes and unchanged default summary behavior. Run focused Go tests and the existing chart package.
- [x] **Step 3: Implement the client contract through matching GREEN.** Load the actual embedded helper in Node using `node:vm`; read the same vector JSON and assert both modes. Add same-origin asset/order tests with an initial missing-asset RED. Update local render and the focused adapter using raw metadata, preserving existing accessibility and geometry. Do not add a second client compact formatter or put display mode in coverage snapshots.
- [x] **Step 4: Verify compatibility and report.** Run `make lint`, `make test`, Windows build, the numeric Node suite, the existing detached Go/local renderer agreement cases, and focused existing standalone font/extreme-label cases. Run syntax/new-file whitespace checks. Record exact RED/GREEN commands, results, files and concerns in this plan workspace's `task-1-report.md`. Mark only Task 1 steps and tasks 1.1–1.2. No commit.

## Task 2: URL-backed per-panel control and redraw integration

**Maps to:** tasks 2.1–2.3; depends on approved Task 1 interfaces. Controller owns task 3.1.

**Files:**
- Create `internal/web/server/compact.go`, `compact_test.go` and `testdata/compact_axis_toggle.cjs`: URL mode and end-to-end behavior.
- Modify `internal/web/server/server.go`: `panelView.Compact bool` and pass resolved mode into existing chart options for initial/fetched SVGs.
- Modify `internal/web/server/chart_view.go`: project the selected panel's compact key without changing other query rules.
- Modify `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/app.css`, `internal/web/server/server_test.go`: persistent accessible square button before Reset/new-tab, orange active styling and stylesheet revision `compact-axis-3` after the operator's visual refinements.
- Modify `internal/web/server/assets/axis-labels.js`: DOM `apply(root, compact)` using raw metadata and the Task 1 contract.
- Modify `internal/web/server/assets/app.js`: read current mode, toggle/history/link updates and presentation restoration before existing layout/hover hooks; pass current mode to local render.
- Modify `README.md`: control, defaults, URL state, full-value and unchanged-YAML behavior.
- Modify `internal/web/config/config_test.go` only if needed to explicitly pin rejection of unsupported `compact_y_axis` alongside the existing `unit` rejection; do not change the loader or examples.

**Interfaces:**
- `compactMode(q url.Values, name string) bool` is true only for one exact `"1"` value under `p.<name>.compact`. Keep this key separate from range/reset keys.
- `.compact-toggle` is a native square button with a centered icon, English name/tooltip, `aria-pressed`, orange active styling, and persistent focus. Do not render a checkmark or reserve space for one. Place it before the existing Reset/new-tab pair. Its state reflects the current URL even without a chart body.
- The final button symbol is operator-selected option A: two horizontal inward arrows, replacing the initial `1K` caption without changing the toggle behavior. Treat this static template/CSS refinement with covering existing checks and rebuilt embedded assets; do not repeat unrelated passing suites.
- `YamaAxis.apply(root, compact)` rewrites only Y captions/raw accessibility and SVG mode metadata. `restorePanelView(body)` applies the current panel URL mode before localization/layout/hover. Initial setup also synchronizes buttons/presentation. Current URL wins over an old response's mode.
- Toggle cancels any invalidated drag using existing recovery, changes only its compact key through `writeViewHistory`, updates native links and presentation without `redrawPanel` or data fetch. Ordinary active polling remains independent. All existing range, series, Reset and cadence writes preserve compact state.

- [x] **Step 1: Reproduce missing UI/state behavior.** Add HTTP tests for strict defaults/valid/invalid/repeated mode, selected-chart projection and unchanged request bounds/metrics. Add an actual browser test with two identical panels and paused cadence; assert the missing control/state before implementing. Checkboxes must fail for absent behavior, not an invalid fixture.
- [x] **Step 2: Implement control and HTTP state through GREEN.** Add the parser, view flag, options, template, styles and both link projections. Implement client on/off updates from raw ticks with no request or cadence/selection/domain/path/legend changes. Assert real keyboard activation, pressed state/focus and independent panels. Keep full and compact metadata/accessible labels consistent.
- [x] **Step 3: Verify persistence and response ownership.** Cover reload, Back/Forward, copied native links and real new tabs with null opener/source independence. Include space/Unicode/path/CR names and malformed/repeated compact parameters. Change modes during a held refresh response; release it and assert the latest mode, exact values and retained coverage. Exercise local no-fetch zoom, fetched/dense zoom, Reset, manual refresh, series changes and error/no-data recovery without losing the preference. Compare actual compact-mode Go and detached local markup for identical bounds/observations, supplementing Task 1's default-mode direct comparison and separate compact assertions.
- [x] **Step 4: Verify interactions and final source.** Toggle/resize a focused chart at desktop and 320px widths; inspect actual sample hover, full accessibility, selection alignment and a real subsequent drag. Change mode via keyboard during a held drag and verify cancellation without mismatched bounds. Verify ordinary toggles and idle resize make no metric requests. Keep default YAML rejection and existing mean/legend contracts. Run `make lint`, `make test`, `make build`, Windows build, both new Node suites and all existing calendar/zoom/chart-tab browser suites once on final source. Check OpenSpec, syntax and tracked/new-file whitespace/EOF; update README and `task-2-report.md`, Task 2 steps and tasks 2.1–2.3. No commit.

## Controller completion and environment

Complete independent task reviews and final whole-change review, fix material findings with scoped re-review and record `verify.md` plus task 3.1. Stop for operator testing before main-spec sync, retrospective, archive or commit. Retain evidence while the single commit is pending.

Use Debian WSL Go 1.27.1 and make under `/mnt/c/Users/admin/Documents/ChatGPT/YAMA-DEV/yama`; native Go/make are absent. Build Windows with `CGO_ENABLED=0 GOOS=windows go build -o bin/yama-web.exe ./cmd/yama-web`. Native Node uses `PLAYWRIGHT_MODULE=C:/Users/admin/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright` and `CHROME_PATH=C:/Program Files/Google/Chrome/Application/chrome.exe`. WSL and Chromium calls require elevated execution. The local CLI is `../.tools/node_modules/.bin/openspec.cmd`, with `DO_NOT_TRACK=1`.

Self-review maps every new requirement to a task and all five Review Focus cases to named checks. Shared interfaces agree; no unsupported config changes, snapshot version changes or extra renderer are included. The approved design and full workflow authorize execution without another plan-only approval. The existing branch and uncommitted snapshots replace worktree/intermediate-commit defaults by explicit user instruction.

Apply evidence: both implementation tasks and all eight steps are complete. Independent task reviews and the final whole-change review approved the source with no findings. The final Go lint/nine packages, Linux and Windows builds, 9 formatter vectors, 9 compact-toggle browser cases, 35 chart-tab, 43 zoom and 30 calendar checks passed, together with OpenSpec, syntax and whitespace. A service usage-limit interruption was recovered by continuing the saved tests/stubs and RED evidence with an available worker. The history fixture was synchronized with the established reload; production history behavior was unchanged. The matching sample preview confirms zero toggle/resize requests, full readings and responsive/native-tab behavior. `verify.md` records coverage and evidence limits. Operator acceptance, main-spec sync, retrospective, archive and the single final UI-05 commit remain pending.

Icon refinement evidence: operator-selected option A replaces only the visible control caption with inward arrows. The server package, Linux and Windows builds, nine compact-toggle Chromium cases and one Reset/new-tab keyboard case passed on the four-file refinement. Scoped independent review approved it without findings; the rebuilt sample preview was refreshed and inspected. Earlier passing functional suites are retained because application, URL and formatter code did not change. This remains part of the same uncommitted UI-05 change awaiting operator review.

Square-button refinement: the operator explicitly replaced the checkmark with orange active styling and requested a square centered-arrow control. The disposable before/after probe confirms 50.75 × 30 px with an offset icon becomes 30 × 30 px with a centered icon and no checkmark; inactive hover retains a neutral border. The server package, Linux/Windows builds, all nine compact-toggle Chromium cases and the refreshed desktop/320px preview passed. The scoped report and source hashes identify the five changed files; unrelated passing suites are retained. Operator acceptance is still required before specification sync, retrospective, archive and the single final commit.

Closeout, 2026-12-06: the operator accepted the final presentation and authorized workflow completion and the single commit. All twenty accepted source hashes remain unchanged. The main Web specification is synced, the retrospective is complete and all eight artifacts are archived in `2026-12-06-toggle-compact-axis-labels`. Strict validation passed seven items before archive and all six remaining main specifications afterward; no active changes remain. Implementation and workflow artifacts are included in the same final UI-05 commit on the requested branch.
