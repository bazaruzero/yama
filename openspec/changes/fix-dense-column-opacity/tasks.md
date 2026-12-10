## 1. Reproduce the visible defect

- [x] 1.1 Add Chromium screenshot regressions at `internal/web/server/testdata/dense_column_opacity.cjs`. Verify that the baseline fails on color and grid bleed in the raw and averaged Wait Event Types bands.

## 2. Render dense columns

- [x] 2.1 Mark the column layer in `internal/web/chart` and the browser redraws. Apply screen-dependent solid paint for explicit 100% in `internal/web/server/assets`. Verify all four column layouts and both resolutions in Chromium.
- [x] 2.2 Check fill continuity, real gaps, small positive observations, overlays and unmodified inspection through resize, refresh, series selection, local zoom and fetched zoom. Cover the dashboard and standalone chart at device pixel ratios 1 and 2.

## 3. Verify and document

- [x] 3.1 Document visible behavior in `README.md` and `configs/graphs.yaml.example`. Run `make lint`, `make test`, `make build`, strict OpenSpec validation and the dashboard browser suite. The verification report records the results.
