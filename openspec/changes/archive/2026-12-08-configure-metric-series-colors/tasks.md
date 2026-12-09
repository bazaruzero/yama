## 1. Graph configuration

- [x] 1.1 Add table-driven coverage in `internal/web/config/config_test.go` for scalar and mixed metric entries, one-entry lists, and invalid values or fields. Verify that the new cases fail against the original loader.
- [x] 1.2 Load and validate overrides in `internal/web/config/config.go` while preserving ordered metric names. Verify with `go test ./internal/web/config`.

## 2. Rendering and zoom

- [x] 2.1 Add server coverage in `internal/web/server/zoom_test.go` for configured line and column colors, legend and zoom metadata, hidden series, and palette fallback. Verify the tests fail before wiring the overrides.
- [x] 2.2 Resolve effective colors in `internal/web/chart/chart.go` and `internal/web/chart/zoom.go`, populated by `internal/web/server/server.go`. Verify with `go test ./internal/web/chart ./internal/web/server`.
- [x] 2.3 Exercise custom color during browser-local zoom and fetched rendering in `internal/web/server/testdata/reuse_samples_on_zoom.cjs`. Use the server's effective color in `internal/web/server/assets/zoom.js` and refresh the asset URL in `internal/web/server/templates/dashboard.tmpl`. Verify with the Chromium regression suite.

## 3. Operator documentation and checks

- [x] 3.1 Document both forms and partial overrides in `README.md` and `configs/graphs.yaml.example`.
- [x] 3.2 Run `make lint`, `make test`, and `openspec validate --all --strict`. Prepare a reviewable dashboard with example colors.
