## 1. Shared panel header

- [x] 1.1 Add a rendering test in `internal/web/server/server_test.go` covering escaped text, omission of blank descriptions, and the shared dashboard and standalone header. Verify the test fails before modifying the header.
- [x] 1.2 Render and style the title-adjacent button and initially hidden text in `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.css`. Use the template setup in `internal/web/server/server.go` for the blank check. Verify the server tests pass.

## 2. Description interactions

- [x] 2.1 Extend `internal/web/server/testdata/chart_tab.cjs` to cover hover, focus, activation, dismissal, refresh, the standalone chart and narrow touch input. Verify a failing interaction with only the new header in place.
- [x] 2.2 Implement the controller in `internal/web/server/assets/panel-description.js` and connect it through `internal/web/server/assets.go` and the shared template. Verify the site serves the embedded asset and the new browser scenarios pass.

## 3. Documentation and operator review

- [x] 3.1 Update the `README.md` graph field table and the description comment in `configs/graphs.yaml.example`. Check that existing YAML examples still describe valid graphs.
- [x] 3.2 Run `make lint`, `make test`, a frontend build, the Chromium tests, and strict OpenSpec validation. Prepare the local demo for operator testing.
