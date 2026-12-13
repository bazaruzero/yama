# YAMA Logo Implementation Plan

> Use Superpowers subagent-driven development with TDD.

**Goal** Use the approved mountain logo in both views and arrange the header in two rows to match its height.

**Architecture** Serve one SVG from `logo/` through the existing Go embed and same-origin route. Use the shared heading and CSS for both pages.

**Tech Stack** Go 1.27, HTML templates, CSS, SVG and the existing Chrome test fixtures.

**Spec** [Dashboard](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

- Preserve the approved artwork, titles, deployment context, control behavior and agent behavior. No new dependencies.
- Keep the working diff in the current feature checkout. Leave staging, publishing and archive for operator review.

## Review Focus

- Desktop alignment, narrow layouts, keyboard order, category state, custom periods, manual cadence and dense legends.

### Task 1: Shared logo and browser layout

- [x] Serve the approved mountain SVG with a tight viewport in the accessible shared heading. Verify both routes and offline states.
- [x] Replace the old artwork under `logo/` and verify the approved paths, aligned caption and transparent exports.

### Task 2: Align two rows of controls with the smaller logo

**Files** `internal/web/server/{templates/dashboard.tmpl,assets/app.css,server_test.go,testdata/chart_tab.cjs,testdata/graph_categories.cjs}`.

- [x] Update Go and browser assertions for two rows and logical keyboard order. Observe failures on the one-row header.
- [x] Put Dashboard range and Show All above Auto-refresh and Refresh. Align the two select fields and buttons, use a 68 px standard logo, and keep the second row aligned with the lettering. Preserve the chart without category controls, custom inputs, feedback and narrow layouts. Version the stylesheet.
- [x] Verify the web server tests and focused Chrome coverage on both routes.

### Delivery checks

- [x] Update the documentation and provide matching transparent exports for the new header size.
- [x] Verify `make lint test build`, browser layouts, strict OpenSpec validation and the integrated diff.

### Task 3: Coffee and copper palette

**Files** `logo/yama.svg`, `internal/web/server/{templates/dashboard.tmpl,server_test.go,testdata/chart_tab.cjs}`.

- [x] Change the embedded logo and browser expectations to require the approved colors and a new logo URL. Confirm the previous version fails.
- [x] Use `#493B30` on the ridge and lettering and `#C56D3A` on the sun. Keep all geometry, layout and the original route. Switch both views to `/static/yama.svg?v=3` and run the targeted checks.

### Palette delivery checks

- [x] Refresh all seven PNGs and their documentation. Check dimensions, alpha and paint against the master.
- [x] Verify both views in Chrome, the build, Go tests, strict OpenSpec validation and the working diff.
