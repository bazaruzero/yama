# Chart Edge Zoom Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development with TDD and independent reviews. Track progress in [tasks.md](tasks.md).

**Goal** Keep the selection visible through overshoot and apply its exact period on release.

**Architecture** Separate plot hit testing from the captured endpoint calculation in the embedded script. Reuse the current pointer capture, time conversion and zoom paths.

**Tech stack** Go 1.27.1, embedded JavaScript, SVG, Node and Playwright.

**Spec** [Dashboard delta](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

Use the existing main checkout. Keep repository content in English and all work unstaged. No new dependencies, configuration, network operations or diagnostics. Use loopback fixtures. Keep both applications at the shared patch target through review.

## Review Focus

1. A fast movement past either edge must select the exact boundary, including fractional seconds.
2. A held band must stay visible at the edge and follow the mouse on re-entry.
3. Vertical movement alone must neither cancel nor widen the period.
4. Travel outside the plot cannot turn seven visible pixels into eight.
5. Escape or starting outside must leave no selection, navigation or extra data request.

---

## Task 1. Constrain mouse zoom in both chart layouts

**Files** `VERSION`, `internal/web/server/testdata/reuse_samples_on_zoom.cjs`, `internal/web/server/{server_test.go,zoom_test.go,assets/app.js,templates/dashboard.tmpl}`, `docs/charts.md`, `README.md`, `configs/graphs.yaml.example`.

**Interfaces** Retain strict `plotPoint(chart, clientX, clientY)` for inspection and mouse down. Resolve captured endpoints against `plotSurface(chart)` for movement and release. Pass ordered plot coordinates to `zoomTime(chart, x)` and reuse `applyZoom`.

- [x] Set `VERSION` once to 0.11.1. Run `make check-version` and expect a pass.
- [x] Replace the old outside-cancellation expectation. Use the 720-pixel fixture and real mouse input on the dashboard and standalone view. Assert the held rectangle, unchanged URL until release, one history entry, cleanup and exact chart and URL bounds. From pixel 180 the two edge outcomes are `[hour[0], five[0]]` and `[five[0], hour[1]]`. Returning to 240 above or below the plot gives `assert.deepEqual(bounds(page), five)`. Check seven versus eight visible pixels, outside starts and Escape with the existing traffic helper.
- [x] Require `/static/app.js?v=zoom-edges-1` in both Go test files, keeping the smoothing script unchanged. Run `go test ./internal/web/server -run 'Test(DashboardOnlySameOriginAssets|ChartScriptOrder|ZoomAssetDelivery)$'` and the new cases in `node --test internal/web/server/testdata/reuse_samples_on_zoom.cjs` against the baseline build. Confirm failures for the missing revision and lost selections.
- [x] Constrain only the captured endpoint to the visible time axis. Use its screen displacement for the eight-pixel minimum. Keep cleanup and actual pointer location intact. Update only the app script revision in the template.
- [x] Rebuild the dashboard, repeat the gesture tests and run `go test ./internal/web/server`. Expect green. Document starting inside, edge release, return and Escape in the guide, with concise notes in the README and graph example. Obtain independent spec and code quality reviews.

## Integrated acceptance

- [x] Run `make build`, `make check-version`, `make lint`, `make test` and the [browser suites](../../../docs/development.md#dashboard-browser-checks) against rebuilt assets. Expect all checks to pass.
- [x] Verify `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, English text and whitespace including new files. Review the complete diff independently.
- [x] Hand off the active change without staging. After explicit maintainer approval follow `AGENTS.md` for verification, retrospective, version recheck, archive and one local commit.
