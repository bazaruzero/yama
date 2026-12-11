## 1. Family chart configuration

- [x] 1.1 Extend the table-driven cases in `internal/web/config/config_test.go` to cover `chart: line`, both explicit conflicts, the named graph error and existing defaults. Run the focused tests and reproduce the missing mode.
- [x] 1.2 Normalize and validate the family mode in `internal/web/config/config.go`. Run all frontend configuration tests.

## 2. Server-rendered family lines

- [x] 2.1 Add chart and server tests for independent values, isolated points, missing and empty frames, measured zero, signed values, mixed types, interval means and configured line selection. Reproduce the stacked output on the existing path.
- [x] 2.2 Render family lines from the verified plot frames in `internal/web/chart/` and wire the option in `internal/web/server/server.go`. Run the chart and server suites.

## 3. Browser redraw and operator documentation

- [x] 3.1 Add a Playwright scenario in `internal/web/server/testdata/dynamic_history.cjs` for line geometry, inspection and visibility through local zoom, Reset, fetched zoom and a standalone chart. Reproduce the browser-local mode mismatch.
- [x] 3.2 Preserve line mode in `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/app.js` and the browser plot modules. Run the dynamic history suite with a fresh dashboard build.
- [x] 3.3 Document the syntax, stacked mode defaults, conflict behavior, and line gaps in `README.md` and `configs/graphs.yaml.example`. Run `make lint`, `make test`, and the related browser regressions.

## 4. Match named line fills

- [x] 4.1 Add server and browser coverage for family gradient color, opacity, continuous runs and local redraws. Observe failure before the fix.
- [x] 4.2 Reuse named line gradient rendering in `internal/web/chart/` and `internal/web/server/assets/`. Verify Go and browser regressions and update the operator documentation.
