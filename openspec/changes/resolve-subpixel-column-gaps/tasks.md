## 1. Cover the reported zoom

- [x] 1.1 Add Chromium pixel checks in `internal/web/server/testdata/dense_column_opacity.cjs`. Verify that an approximately 24-minute local and fetched selection at two-second sampling fails on the baseline while horizontal center spacing exceeds two pixels.

## 2. Correct the paint rule

- [x] 2.1 Measure the horizontal edge gap in `internal/web/server/assets/column-paint.js`. Use the new rule for the existing opacity filter and check that the screenshot regressions pass.
- [x] 2.2 Verify that resizing, further zoom, gaps, and opacity settings less than 100 keep their expected rendering. Run the Go and Chromium suites and document verification.
