## 1. Header layout

- [x] 1.1 Extend internal/web/server/testdata/chart_tab.cjs and source_history.cjs to check inline placement, the panel divider and narrow fallback. Reproduce the failure against the previous build.
- [x] 1.2 Update internal/web/server/assets/app.css and the dashboard.tmpl stylesheet version. Check internal/web/server/server_test.go and run Go and Chrome regressions for the dashboard and standalone chart.
- [x] 1.3 Exercise narrow screens, long values, unavailable sources, custom refresh feedback and the period editor. Check resizing, control alignment and the complete legend.

## 2. Delivery

- [x] 2.1 Update README.md and run make lint test build. Verify the configuration examples need no changes.
- [x] 2.2 Run integration review, browser checks and strict OpenSpec validation. Present the review build and pause after Apply.

## 3. Place Last updated in Metrics source

- [x] 3.1 Test both views for timestamp placement, height and spacing. Reproduce the failure with the initial inline header.
- [x] 3.2 Move the existing label and time under the address. Remove the old spacing, version the stylesheet and run the focused tests.
- [x] 3.3 Verify refresh states, source changes, long values, compact charts and narrow screens. Check dashboard and chart regressions.
- [x] 3.4 Update README.md, run build and validation checks, review the integrated change and present both views for operator review.
