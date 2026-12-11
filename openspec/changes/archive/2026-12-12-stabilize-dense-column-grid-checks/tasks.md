## 1. Grid sampling

- [x] 1.1 In `internal/web/server/testdata/dense_column_opacity.cjs`, reproduce the default-opacity failure and add a failing check for a fully hidden grid.
- [x] 1.2 Correct the raster sampling in the same file. Verify the opacity cases and exposed grid at both scales, including a quarter-pixel vertical shift.

## 2. Verification

- [x] 2.1 Run both dense-column and transparency browser suites, `make lint`, `make test`, `make build`, strict OpenSpec validation and `git diff --check`.
