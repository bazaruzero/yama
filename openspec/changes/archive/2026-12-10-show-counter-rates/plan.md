# Counter Rate Implementation Plan

> Use Superpowers TDD for behavior changes and request an independent review after integration.

**Goal** Show the increase per second of chosen counter series on configured graphs.

**Architecture** Compute rates at the display boundary in Go for fetched charts and in JavaScript for local zoom. Preserve the existing source-scoped history and rendering paths.

**Tech stack** Go, strict YAML configuration, SVG and browser JavaScript.

**Spec** [Configuration](specs/ui-config/spec.md) and [dashboard](specs/web-dashboard/spec.md).

## Constraints

Work in the current `main` checkout. Use the existing API and dependencies. Only named graphs can enable rates. The selected inclusive range provides the baseline and the last reading.

## Task 1. Strict graph option

- [x] Add table cases in `internal/web/config/config_test.go` for omission, scalar and list inputs, explicit Boolean false, quoted values, null, nested field and a family with true. Run `go test ./internal/web/config -run TestGraphRate` and observe failure at the new option.
- [x] Add `Graph.Rate` and decode it in `internal/web/config/config.go`. Run `go test ./internal/web/config`.

## Task 2. Derived observations and HTTP integration

- [x] In `internal/web/chart/rate_test.go`, test the intent example, a clipped baseline, a duplicate timestamp, a tiny fractional rate, a reset ending the range, dense intervals and a reset in one stacked series. Run `go test ./internal/web/chart -run Rate` and observe failure.
- [x] Add `Options.Rate`. Derive rates from the result of inclusive clipping in the named renderers. Preserve reset gaps independently from rate values and reuse the resolution, axis, and stack paths. Run `go test ./internal/web/chart`.
- [x] In `internal/web/server/rate_test.go`, serve original readings for totals and rates and exercise requests for dashboard, standalone, and fragments. Assert the chart values and source-bound original zoom samples. Verify the test fails before wiring `Graph.Rate` to `Options.Rate` and recording it in the coverage payload. Run `go test ./internal/web/server`.

## Task 3. Browser and release checks

- [x] In `internal/web/server/testdata/graph_rate.cjs`, compare original and narrowed ranges, reset gaps, and column values using a real drag with refresh paused. Assert zero network requests for a covered local zoom and compare it with the same range loaded via HTTP. Run the browser test against a build with the server behavior and verify that the local view still fails.
- [x] Teach `zoom.js` to derive per-series rates after clipping. Use the existing named stack rendering and coverage checks. Verify it preserves an explicit zero and represents a final reset without a stale current value. Run the rate test and existing browser regressions.
- [x] Update the README and graph example, run the repository lint, tests, and build, and obtain independent review.
- [x] Record verification and sync the OpenSpec change.
