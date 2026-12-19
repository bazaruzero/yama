## 1. Keep a drag on the time axis

- [x] 1.1 Update `VERSION` once from the committed 0.11.0 to 0.11.1 and verify with `make check-version`.
- [x] 1.2 Add table-driven gesture cases to `internal/web/server/testdata/reuse_samples_on_zoom.cjs` and update the expected script revision in `internal/web/server/server_test.go` and `internal/web/server/zoom_test.go`. Verify the browser and Go checks fail on the previous behavior.
- [x] 1.3 Limit captured drag endpoints in `internal/web/server/assets/app.js` and refresh its revision in `internal/web/server/templates/dashboard.tmpl`. Verify the browser regressions on both chart layouts and run `go test ./internal/web/server`.
- [x] 1.4 Update `docs/charts.md`, `README.md` and the gesture note in `configs/graphs.yaml.example`. Verify instructions against the tests and obtain independent spec and code quality review.

## 2. Check the complete change

- [x] 2.1 Run `make build`, `make check-version`, `make lint`, `make test` and the dashboard checks in `docs/development.md`. Verify OpenSpec schema and strict validation, English content and whitespace including new files.
- [x] 2.2 Obtain independent spec and quality review of the full diff and resolve findings. Leave the active change unstaged for maintainer testing. Recheck the version after feedback and before approved archival.
