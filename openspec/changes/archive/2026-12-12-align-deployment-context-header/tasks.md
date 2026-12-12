## 1. Header alignment

- [x] 1.1 Update `internal/web/server/testdata/source_history.cjs` to check equal sections and the actual chart gap after resize. Update the stylesheet revision expectation in `internal/web/server/server_test.go`. Verify the new checks fail against the existing layout and stylesheet reference.
- [x] 1.2 Center the divider in `internal/web/server/assets/app.css` and update the stylesheet URL in `internal/web/server/templates/dashboard.tmpl`. Rebuild and verify the targeted browser and Go checks pass.

## 2. Documentation and verification

- [x] 2.1 Describe the visible alignment in `README.md` and verify it matches the dashboard layout in the delta specification.
- [x] 2.2 Run `make lint`, `make test`, and `make build`. Run `internal/web/server/testdata/source_history.cjs` and `internal/web/server/testdata/chart_tab.cjs` against the rebuilt dashboard.
- [x] 2.3 Compare before and after dashboard renders and verify the divider, source address, header height and chart positions. Capture previews for operator review and run strict OpenSpec validation.
