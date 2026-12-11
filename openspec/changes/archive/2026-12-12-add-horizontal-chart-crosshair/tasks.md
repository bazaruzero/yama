## 1. Chart inspection

- [x] 1.1 Add browser assertions in `internal/web/server/testdata/reuse_samples_on_zoom.cjs`, `chart_tab.cjs`, and `graph_thresholds.cjs` under the same directory. Verify the expected missing-guide failures against the baseline dashboard binary.
- [x] 1.2 Implement the guide in `internal/web/server/assets/app.js` and `app.css`. Refresh their references in `internal/web/server/templates/dashboard.tmpl` and the matching Go assertions in `internal/web/server/server_test.go` and `zoom_test.go`. Rebuild the dashboard and verify both chart views, refresh, resize and zoom.

## 2. Documentation and verification

- [x] 2.1 Document the two guide coordinates in the chart behavior section of `README.md`. Verify that the description matches the rendered behavior.
- [x] 2.2 Run `make lint`, `make test`, `make build`, the affected browser checks, `openspec validate --all --strict`, and `git diff --check` from the repository root. Confirm the approved Apply review checkpoint.
