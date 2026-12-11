# Horizontal Chart Guide Implementation Plan

> Execute the plan with superpowers:subagent-driven-development and use superpowers:test-driven-development for the chart behavior.

**Goal** Show a matching horizontal dashed guide at the pointer's height during chart inspection.

**Architecture** Add the horizontal SVG line beside the vertical guide in the existing inspection path. Use the plot's current transform and reuse the existing re-inspection lifecycle.

**Tech Stack** Embedded JavaScript and CSS, Go 1.27, and the existing Playwright fixtures.

**Spec** [Chart presentation and inspection](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

- Work directly on the checked-out `main`. Capture reviews from the working diff. The operator reviews Apply before OpenSpec archival and the single final commit.
- Use the project's embedded assets and existing dependencies. Write repository text in English.
- Keep the vertical guide aligned to sample time or interval midpoint. The horizontal guide takes its Y coordinate from the pointer.

## Review Focus

- Movement within one hit region must update the horizontal line even when the sample and readings are reused.
- Visible guides must match and stop at plot edges, including in a transformed standalone chart.
- Entering an empty averaging interval and starting a drag must remove the guides before the next inspection.
- Refresh and resize re-evaluate the stationary pointer on the current plot. Threshold details must still work at a crossing.

## Task 1. Implement and check the horizontal guide

**Files** `internal/web/server/assets/app.js`, `internal/web/server/assets/app.css`, `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/server_test.go`, `internal/web/server/zoom_test.go`, `internal/web/server/testdata/reuse_samples_on_zoom.cjs`, `internal/web/server/testdata/chart_tab.cjs`, `internal/web/server/testdata/graph_thresholds.cjs`, and `README.md`.

- [x] Extend the named-series hover test in `reuse_samples_on_zoom.cjs`. Use two Y positions at the same X within one hit region. Assert the displayed horizontal segment's screen height, its two plot edges and its matching stroke. Assert stable time and readings, then move to a label or legend and check dismissal. Add an occupied and empty interval case using dense fixture data, checking that the vertical guide selects the interval midpoint and both guides clear in the gap.
- [x] In `chart_tab.cjs`, extend focused sample inspection to check the horizontal segment against the transformed plot. Check real hover after resize, replacement and zoom using the existing fixtures. Include restoration with the pointer stationary over a still-inspectable portion of the plot.
- [x] Extend the threshold crossing test in `graph_thresholds.cjs`. Along with the readings and threshold details, verify both guides show on hover and vanish while dragging. Check that a column or stack chart uses the same guide behavior.
- [x] Run the affected checks against the Windows binary built from the existing `main` at `91f0756`. Record a failure caused by the missing horizontal guide before editing production assets.
- [x] In `app.js`, create the decorative, non-interactive `.crosshair-horizontal` line in the vertical guide's plot group and share the inspection cleanup. Project the pointer into the current plot and position the line independently of sample tooltip updates. In `app.css`, share the vertical guide's style rule. Set both asset versions to `chart-hover-crosshair-1` in the template and update the Go asset expectations.
- [x] Rebuild and rerun the affected Go and browser checks. Compare SVG renderer output with both transient guides excluded from the hover-dependent part of the comparison.
- [x] Verify the long-threshold tooltip can be entered outside the plot without retaining the guides. Verify that the tooltip still scrolls and that a refresh or returning to the plot updates the guides.
- [x] Describe the guide behavior in the README. Run `make lint`, `make test`, `make build`, the chart and threshold browser checks, `openspec validate --all --strict`, and `git diff --check`. Present Apply for the operator's review.
