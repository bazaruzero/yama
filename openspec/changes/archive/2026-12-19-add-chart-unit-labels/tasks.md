## 1. Configure chart units

- [x] 1.1 Set `VERSION` once from the committed 0.11.1 to 0.12.0 during apply and verify with `make check-version`.
- [x] 1.2 Add table-driven unit cases in `internal/web/config/config_test.go` and `internal/web/config/table_test.go`. Verify valid chart units fail against the existing loader and keep coverage of unknown and misplaced fields.
- [x] 1.3 Implement optional chart units in `internal/web/config/config.go`. Verify with `go test ./internal/web/config` and independent spec and code quality review.

## 2. Display units on both chart views

- [x] 2.1 Test server rendering, asset versions and browser interactions in `internal/web/server` and `internal/web/server/testdata`. Verify missing labels on the build from step 1.
- [x] 2.2 Render one safe caption via `internal/web/server/templates`, `internal/web/server/assets/app.js` and `internal/web/server/assets/app.css`. Verify Go and browser cases on both layouts after redraw, recovery and resize.
- [x] 2.3 Update `README.md`, `docs/graphs.md`, `docs/charts.md`, `configs/graphs.yaml.example` and the two requested charts in `sandbox/graphs.yaml`. Verify both files load and obtain independent spec and quality review.

## 3. Integrated acceptance

- [x] 3.1 Run `make build`, `make check-version`, `make lint`, `make test` and the browser checks from `docs/development.md`. Check schema and strict OpenSpec validation, whitespace and English text across the change.
- [x] 3.2 Review the complete diff independently. Resolve findings and leave the change active and unstaged for maintainer review. Recheck the version after feedback and immediately before approved archival.
