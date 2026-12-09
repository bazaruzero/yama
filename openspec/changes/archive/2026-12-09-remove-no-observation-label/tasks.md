## 1. Dynamic legend

- [x] 1.1 Add Go coverage for missing current values, real zero, and a latest empty snapshot in `internal/web/chart/stacked_test.go` and `testdata/stacked.json`.
- [x] 1.2 Omit the missing current value in `internal/web/chart/stacked.go`. Run the chart tests.
- [x] 1.3 Exercise conditional legend values through local zoom and refresh in `internal/web/server/testdata/dynamic_history.cjs` and `stacked_vectors.cjs`. Apply the browser behavior in `internal/web/server/assets/stacked.js` and update its asset URL.

## 2. Documentation and review

- [x] 2.1 Update `README.md` and validate the OpenSpec delta, Go tests, and Chromium checks. Prepare a local demo for operator testing.
