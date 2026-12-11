# Short Chart Series Labels Implementation Plan

> **For agentic workers** Use superpowers:subagent-driven-development and superpowers:test-driven-development. Track the Apply checklist in `tasks.md`.

**Goal** Use shorter series labels in related named charts.

**Architecture** Derive the shared prefix in the dashboard server using the full graph definition. Render one display label per series and carry it into browser-local redraws from the matching legend row.

**Tech Stack** Go 1.27, embedded JavaScript, Go HTTP tests and Node Playwright.

**Spec** [Display labels for named chart series](specs/web-dashboard/spec.md). See [design](design.md) for the rendering paths.

## Global Constraints

- Use the last dot, a nonempty parent and suffix, and at least two configured named series. Compare names case-sensitively.
- Use the configured identity in queries, selection, and links. Preserve labels through filtering, refresh, and browser-local and fetched views.
- Keep the change within `yama-web` and its documentation. Use embedded assets and existing dependencies.
- The operator requested implementation on `main` and a review of the working changes after Apply. Archive and the single commit follow approval.

## Review Focus

- A hidden or empty series still participates in naming. Check isolation and error legends at the HTTP boundary.
- Different parents with the same suffix, a plain metric, and a single dotted metric show full names. Test each at the HTTP boundary.
- A dotted parent or mixed-case suffix uses the last dot and preserves text. Include HTML-sensitive punctuation.
- Dynamic category keys can have dots. Verify that existing dynamic labels are preserved.
- Interval localization and browser-local stacked redraws can regenerate reading descriptions. Verify them with browser tests.

## Task 1: Render the configured labels

**Files** `internal/web/config/config.go`, `internal/web/server/server.go`, `internal/web/chart/{chart,metric_stack,stacked,stacked_svg,dynamic_lines}.go`, `internal/web/server/assets/{app,zoom,stacked}.js`, `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/{series_test,server_test,zoom_test}.go`, `internal/web/server/testdata/{dynamic_history,graph_rate,dense_column_opacity}.cjs`, `README.md`, and `configs/graphs.yaml.example`.

1. Add `TestNamedSeriesDisplayLabels` in `series_test.go`. Check ordered legend labels and hit descriptions from the panel HTTP handler using literal expectations. Test `tx.total → total`, `wet.CPU → CPU`, and a dotted parent. Test `tx.total + io.total`, `wet.CPU + CPU`, and a single `wet.CPU` with their original captions. Include an isolated line and a missing-data or error result. Assert that the original names identify the rows and matching readings.
2. Run `go test ./internal/web/server -run '^TestNamedSeriesDisplayLabels$' -count=1`. The grouped labels should fail with their full names.
3. In `dynamic_history.cjs`, check `CPU · 0.00` and the labels `CPU`, `IO`, `Lock` in the existing named stack test while keeping the geometry and full-name selectors. Check the accessible reading name and the dynamic category labels. In `graph_rate.cjs`, expect `CPU` and `IO` for selected multi-series labels and keep `we.CPU` on the single-series case. Check the interval tooltip and accessible name with only one series producing rates. In `dense_column_opacity.cjs`, check `Lock` in the named stack tooltip for zero readings and interval means. Use the existing zoom and refresh fixtures.
4. Run the affected browser tests against the baseline `yama-web` binary. The grouped name assertions should fail with the full names.
5. Replace the column-specific group check with `Graph.SharedMetricPrefix() string`. Return the common parent plus dot or an empty string. Use the prefix in `Server.fetchPanel` for stack eligibility and set `chart.Series.Label` to the suffix when appropriate. The zero label falls back to `Name`. Use the label in the legend and named raw and interval sample descriptions. Carry both escaped names in shared stack rendering so exact identities continue to index the plotted data.
6. In the browser preserve the server's label in `YamaZoom.read` and pass it to the client's legend and hit descriptions. Read name text from the matching legend row when composing sample tooltips, accessible legend rows, and localized interval descriptions. Preserve the full-name fallback. Update the query-string versions for modified scripts and their existing delivery tests.
7. Run the focused Go and browser tests against the rebuilt dashboard. Check that the same names are selected in URLs when opening and refreshing a standalone chart. Keep both renderers green after any cleanup.
8. Explain label eligibility and the continued use of full configured identities in `README.md` and `configs/graphs.yaml.example`. Run `make lint`, `make test`, `make build`, the three updated browser suites, and `openspec validate --all --strict`. Mark the verified entries in `tasks.md` and hand off the Apply result for operator review.
