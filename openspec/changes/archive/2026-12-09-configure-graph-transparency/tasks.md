## 1. Validate graph transparency

- [x] 1.1 Add table-driven cases in `internal/web/config/config_test.go` for omitted and explicit opacity, the integer bounds, invalid values, and field placement. Observe the missing behavior before changing the loader.
- [x] 1.2 Implement optional graph-level decoding in `internal/web/config/config.go`. Verify the config package tests.

## 2. Apply opacity to the plotted marks

- [x] 2.1 Add Chromium cases using `internal/web/server/testdata/dynamic_fixture.cjs`. Verify that named and dynamic charts honor explicit opacity on the dashboard and standalone view, including inspection, refresh and local redraw. Observe the existing paint before implementation.
- [x] 2.2 Update `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.css` to apply graph-local opacity to both rendering paths. Update the stylesheet reference assertion in `internal/web/server/server_test.go`. Verify Chromium and Go server tests.

## 3. Document and verify

- [x] 3.1 Update `README.md` and `configs/graphs.yaml.example` with the field, bounds, chart coverage and omission behavior. Verify the example loads.
- [x] 3.2 Run `make lint`, `make test`, browser tests, a frontend build, and strict OpenSpec validation. Prepare a loopback preview for operator review.
