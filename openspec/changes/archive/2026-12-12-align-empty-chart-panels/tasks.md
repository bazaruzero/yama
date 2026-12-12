## 1. Server rendering and empty named legends

- [x] 1.1 Add failing tests in `internal/web/chart` and `internal/web/server` for single and multi-series empties, rate windows, dynamic families, errors, fixed or rolling bounds, real zeros and standalone output. Verify the targeted Go tests fail for the missing presentation.
- [x] 1.2 Implement the inert time grid in `internal/web/chart` and `internal/web/server`, including `templates/panelbody.tmpl`. Preserve source verification, messages, freshness and real legend identities. Verify Go tests and build the dashboard.

## 2. Presentation, redraw and layout

- [x] 2.1 Add real Chrome checks in `internal/web/server/testdata/empty_chart_panels.cjs`. Observe failing row geometry, loading, local redraw, recovery, script-free access, timezone, resize and standalone cases against the intermediate build.
- [x] 2.2 Update `internal/web/server/assets` and embedded asset revisions in `templates/dashboard.tmpl` for local redraws, loading, error frames, localized time labels and standalone reflow. Verify fixed and rolling ranges, filtering, rate and zero semantics.
- [x] 2.3 Align neighboring collapsed cards in `internal/web/server/assets/app.css`, including wrapped headers and missing legend space. Verify independent growth, mobile stacking, no extra requests and recovery with the browser suite.

## 3. Operator documentation and regression checks

- [x] 3.1 Update `README.md` and relevant checks in `internal/web/server/testdata` to describe and verify end-to-end behavior. Retain existing guarantees for category caching, source ownership, chart rendering and interaction.
- [x] 3.2 Run `make lint test build`, all browser checks and `openspec validate --all --strict`. Inspect desktop and narrow renders including an empty standalone view. Stop after Apply for operator review.
