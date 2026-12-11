# Named Series Range Statistics Implementation Plan

> **For agentic workers** — Use Superpowers subagent-driven development and test-driven development.

**Goal** — Show and verify each visible named series' Min, Max and Mean in the operator's chosen period.

**Architecture** — Use the clipped, rate-aware series already supplied to both legend builders. Follow `design.md` and `specs/web-dashboard/spec.md` in this change. No extra source, network, YAML or storage work is needed.

**Tech stack** — Go, embedded JavaScript, Node test runner and Playwright with Chrome.

## Global Constraints

Keep the existing checkout on main. Keep all project material in English. Leave the change uncommitted after Apply for operator review. Preserve the approved dashboard disclosure, table layout and standalone behavior. Keep units, numeric precision, compensated arithmetic, current-value formatting, filtering and dynamic families unchanged.

## Review Focus

Compare the same visible series through server rendering and browser-local zoom. A peak outside the selected period, a neighboring series or the total of a stack must never contribute. Check real zeros, missing observations, counter resets and unavailable current rates separately.

## Task 1 — Correct named legend summaries across both renderers

Read `openspec/changes/show-series-min-max/design.md` and its `specs/web-dashboard/spec.md`. The operator expects several named lines with rates and named stacks with wait counts. Keep the existing divider and five-column table intact. Do not edit OpenSpec files, README or git state. The controller owns documentation, final checks and tracking.

- [x] **Red in Go** — Replace the old negative expectation in `internal/web/chart/chart_test.go` with independent series checks for Min, Max and Mean. Include a partially empty selection, out-of-window points and measured zeros. Strengthen existing stack and rate cases in `internal/web/chart/metric_stack_test.go` or `internal/web/chart/rate_test.go` as needed. Use independently derived literal values and check individual rows. Run `go test ./internal/web/chart` and verify the failure is missing extrema.
- [x] **Red in Chrome** — In `internal/web/server/testdata/dynamic_history.cjs`, update the signed balance expectation to Min -2, Max -1.25 and Mean -1.63 and check named wait rows across the existing stack workflow. In `internal/web/server/testdata/graph_rate.cjs`, cover rates for multiple named lines with distinct per-series extrema and means. Use the existing drag and request checks, prove the selected window changes at least one statistic, and compare the local result with a fetched result. Reuse the existing reset test for a missing current rate where practical. Check the failures against the baseline executable before changing either renderer.
- [x] **Green** — In `internal/web/chart/chart.go` and `internal/web/server/assets/zoom.js`, remove the single-visible-series restriction on extrema. Keep current formatting and summary math intact. Publish a fresh version of the embedded zoom script in `internal/web/server/templates/dashboard.tmpl` and update the corresponding asset expectation in `internal/web/server/zoom_test.go`. Keep the change focused. Run `go test ./internal/web/...`, build a fresh WebUI binary and run the focused browser tests again. Confirm zero, missing rates, hidden rows and precision retain their meanings.
- [x] **Document** — In `README.md`, explain independent statistics for named series, original observations, per-second values and unavailable cells. Check with a transaction and a stacked wait example.
- [x] **Review** — Run `make lint && make test`, all browser tests, `openspec validate --all --strict` and `git diff --check`. Inspect the working diff against `44a51a0`, verify the previous archive is unchanged and hand off after Apply. The single commit follows the operator's approval.
