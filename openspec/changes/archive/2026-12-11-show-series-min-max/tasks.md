## 1. Report the range of each visible named series

- [x] 1.1 Update the multi-series expectations under `internal/web/chart/` and in `internal/web/server/testdata/{dynamic_history,graph_rate}.cjs`. Reproduce missing extrema on the reviewed legend build and check Mean with literal expected values.
- [x] 1.2 Update `internal/web/chart/chart.go` to expose independent extrema for each visible named series with usable values. Verify clipping, signed values, zero, missing data, stacks and valid rates with Go chart tests.
- [x] 1.3 Update `internal/web/server/assets/zoom.js` and its embedded asset version. Check that local zoom, a fetched view, refresh and standalone charts agree on Min, Max and Mean without changing request behavior.

## 2. Document and verify the statistics

- [x] 2.1 Update the legend section of `README.md`. Verify the description against the Transaction Rate and Wait Event Types examples.
- [x] 2.2 Run `make lint`, `make test`, the browser suites and `openspec validate --all --strict`. Review the isolated working diff against the legend commit. Stop after Apply for manual review.
