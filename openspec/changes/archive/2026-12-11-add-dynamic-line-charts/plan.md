# Dynamic Family Lines Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development with test-driven development and scoped task reviews. Track completed work in tasks.md.

**Goal**
Allow an operator to select ordinary independent lines for any dynamic family panel.

**Architecture**
Propagate the validated graph mode to the server and browser renderers. Both renderers use family snapshot membership to determine line continuity and share the existing presentation and investigation behavior.

**Tech stack**
Go 1.27.1, embedded SVG and browser JavaScript, Playwright browser tests.

**Spec**
Read `design.md` and the `ui-config` and `web-dashboard` deltas in this change.

## Global Constraints

- Use the existing project dependencies and source-bound history.
- Keep the uncommitted change in the primary `main` checkout for operator acceptance.
- The operator approves the implementation at the Apply checkpoint. Archive and include the complete change in one commit after that approval.

## Review Focus

| Input or interaction | Expected behavior | Owner |
| --- | --- | --- |
| Explicit Boolean with `chart: line` | Both settings appear in the startup error | Task 1 |
| Category goes missing and returns at the same height | An independent mark on each side of the gap | Task 2 |
| Finite signed readings and a threshold | The axis covers the readings and threshold without a stack total | Task 2 |
| A category is absent during an entire averaged interval | Its path breaks while other categories and original legend statistics remain available | Task 2 |
| Exact local zoom and a later fetched redraw | The graph mode, gaps, colors and selected categories agree | Task 3 |

## Task 1: Accept the family line mode

**Files**

- Modify `internal/web/config/config.go`
- Test `internal/web/config/config_test.go`

**Interface**
Produce `Graph.FamilyLines bool` with no separate YAML field. It is true only for `chart: line` on a family graph.

- [x] Extend `TestLoadDynamicGraphs` to assert that a family with `chart: line` loads with `FamilyLines == true` and `ColumnChart == false`. Expect errors that identify both fields for explicit true and false conflicts. Verify invalid mode, wrong graph form and existing stack defaults in the table.
- [x] Run `go test -count=1 ./internal/web/config -run TestLoadDynamicGraphs` and observe the missing line mode.
- [x] Update graph loading to accept and normalize the line mode and report conflicting options. Preserve Boolean validation and stack setting precedence.
- [x] Run `go test -count=1 ./internal/web/config` and verify success.

## Task 2: Render family lines on the server

**Files**

- Modify `internal/web/chart/chart.go`, `internal/web/chart/stacked.go`, `internal/web/chart/stacked_svg.go` as needed for shared frame utilities, and `internal/web/server/server.go`.
- Create `internal/web/chart/dynamic_lines.go` and `internal/web/chart/dynamic_lines_test.go`.
- Test the server route in `internal/web/server/dynamic_panel_test.go`.

**Interfaces**
Consume `config.Graph.FamilyLines` via `chart.Options.FamilyLines bool`. Produce ordinary `path.line[data-series]` paths and the existing family hit and legend markup.

- [x] Add `TestDynamicLineMembership` with the intent's T1–T5 values. Verify three separate monitoring marks at 3, 3 and 0, the absent T2 hit and empty T4, the measured application zero at T3, and current values at T5 for monitoring and reporting. Check axis positions against individual values and confirm lines intersect the relevant hits. Add tests for signed values with thresholds, mixed base type state, and separate interval means including a missing interval that breaks one path. Test line selection through a configured dashboard or standalone request. Reuse existing SVG parsing and source fixtures.
- [x] Run `go test -count=1 ./internal/web/chart ./internal/web/server -run TestDynamic.*Line`. Record feature failure before implementation. A missing option can be introduced as a neutral option declaration to demonstrate the wrong runtime display.
- [x] Render line paths from visible frame readings by consecutive frame index using the named line interpolation. Use the existing family legend and per-frame inspection. Reuse time projection and hit bounds with stacks where that keeps the two paths clear. Keep per-frame cancellation and keep stack-only negative and non-finite-total checks out of the line mode. Pass the config option into panel rendering.
- [x] Run the focused tests, followed by `go test -count=1 ./internal/web/chart ./internal/web/server`.

## Task 3: Preserve line mode in interactive views

**Files**

- Modify `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/app.js`, `internal/web/server/assets/stacked.js` and `internal/web/server/assets/zoom.js` as needed to share existing line geometry.
- Test `internal/web/server/testdata/dynamic_history.cjs` using `dynamic_fixture.cjs`.
- Update `README.md` and `configs/graphs.yaml.example`.

**Interfaces**
Expose `data-family-lines` on the family panel and pass its presence into the local family renderer. Consume the same line and hit selectors as the server render.

- [x] Add a browser test for the intent fixture. Verify local zoom without a new request retains observed values and path gaps, a measured zero, legend isolation, and a stable color. Verify the mode with a fetched redraw, Reset and a native standalone chart link. Exercise opacity and a threshold on the family line panel. Include a dense range that fetches raw data on zoom.
- [x] Build `yama-web` and run the new browser scenario using the existing Node test runner. Record the original behavior on local redraw.
- [x] Carry the mode into the browser renderer. Use the named smooth path helper and the existing family frame hit bounds, axis, legend and thresholds. Render only consecutive runs and keep the shared family source checks and URL behavior.
- [x] Document the three family modes and the explicit-setting conflict, plus an example with `chart: line` and the gap semantics. Verify the configuration example against the parser.
- [x] Run `make lint`, `make test`, a fresh dashboard build and the browser suites for dynamic history, graph thresholds and transparency. Compare the changes against both specs and save verification results for operator review.

## Task 4: Match the gradient style of named lines

- [x] Add a Go regression in `internal/web/chart/dynamic_lines_test.go` for a matching gradient on each run, including gaps and both visibility counts.
- [x] Extend `internal/web/server/testdata/graph_transparency.cjs` to check the effective opacity and its preservation through local redraws and opening the standalone chart.
- [x] Share the existing named line gradient and fill code with the dynamic path in Go and browser JavaScript. Use unique gradient identifiers per panel and preserve the series color and geometry for each run.
- [x] Run the Go and browser regression suites with a temporary test executable. Update `README.md`, `configs/graphs.yaml.example` and the verification report.
