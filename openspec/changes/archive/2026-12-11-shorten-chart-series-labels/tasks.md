## 1. Series display labels

- [x] 1.1 Add table-driven HTTP regression cases in `internal/web/server/series_test.go` for the configured label rule, exact identity, filtering and no-data/error legend rows. Run the focused Go test and confirm the existing grouped labels cause a failure.
- [x] 1.2 Cover reading labels and redraws in `internal/web/server/testdata/{dynamic_history,graph_rate,dense_column_opacity}.cjs`. Run the focused browser cases against the baseline binary and confirm the grouped readings still use full names there.
- [x] 1.3 Share the existing parent detection in `internal/web/config/config.go` and assign display labels in `internal/web/server/server.go`. Render the labels in `internal/web/chart/` and carry them through `internal/web/server/assets/`. Verify the Go regression and focused browser cases pass, with the existing full names in requests and links.

## 2. Documentation and checks

- [x] 2.1 Describe the display rule in `README.md` and `configs/graphs.yaml.example` with the transaction and wait type examples.
- [x] 2.2 Run `make lint`, `make test`, `make build`, the affected dashboard browser suites, and strict OpenSpec validation. Prepare the checkout for operator review.
