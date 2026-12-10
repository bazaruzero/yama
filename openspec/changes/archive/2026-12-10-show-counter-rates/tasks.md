## 1. Graph configuration

- [x] 1.1 In `internal/web/config`, cover valid, omitted, and invalid `rate` settings with table-driven tests, then implement strict graph-level validation. Verify with `go test ./internal/web/config`.

## 2. Server chart rendering

- [x] 2.1 In `internal/web/chart`, test and implement calculation from clipped source readings, per-series resets and summary rules, and reuse in named line and column renderers. Verify raw, dense and stacked charts with `go test ./internal/web/chart`.
- [x] 2.2 In `internal/web/server`, test and wire the setting through dashboard, chart, and fragment routes. Preserve raw source readings and record the rate option in bounded zoom coverage. Verify with `go test ./internal/web/server`.

## 3. Browser zoom and documentation

- [x] 3.1 Test a real browser drag on rate graphs before implementing local rate calculation in `internal/web/server/assets/zoom.js`. Compare local and fetched views, inspection and no-data behavior using `internal/web/server/testdata/graph_rate.cjs`.
- [x] 3.2 Document use and limitations in `README.md` and `configs/graphs.yaml.example`. Run `make lint`, `make test`, `make build`, and strict OpenSpec validation.
