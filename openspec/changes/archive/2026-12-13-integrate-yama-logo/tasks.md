## 1. Shared identity

- [x] 1.1 Embed the approved SVG from `logo/` and verify the accessible heading using `internal/web/server/server_test.go` on both routes including offline agents.
- [x] 1.2 Verify the artwork and remove superseded versions from `logo/`.

## 2. Two-row header

- [x] 2.1 Update tests in `internal/web/server/server_test.go` and `internal/web/server/testdata/{graph_categories,chart_tab}.cjs`. Confirm the one-row layout fails.
- [x] 2.2 Update `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.css`. Verify the control layout, keyboard order, compact logo and category behavior.
- [x] 2.3 Refresh `README.md` and the PNG sizes documented in `logo/README.md`. Check dimensions and links.

## 3. Verification

- [x] 3.1 Verify both views, custom period and cadence, narrow screens and the dense chart legend in Chrome.
- [x] 3.2 Run `make lint test build`, check strict OpenSpec validation and review the diff.

## 4. Coffee and copper palette

- [x] 4.1 Check the selected colors and new asset URL in `internal/web/server/server_test.go` and `internal/web/server/testdata/chart_tab.cjs` against the previous build.
- [x] 4.2 Apply the two approved fills to `logo/yama.svg` and revise the reference in `internal/web/server/templates/dashboard.tmpl`. Run the affected tests.
- [x] 4.3 Regenerate all seven transparent PNGs from the master and document the palette in `logo/README.md`. Check that the geometry and transparency remain unchanged.
- [x] 4.4 Rebuild and verify the dashboard and standalone chart against the selected previews. Run lint, Go tests and strict OpenSpec validation.
