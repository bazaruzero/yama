## 1. Web UI endpoint

- [x] 1.1 Extend `internal/web/server/source_context_test.go` to assert the actual listener port in the dashboard and standalone chart, including a request with proxy host and port headers. Verify that the baseline shows the hostname alone.
- [x] 1.2 Render the process hostname with the local TCP port in `internal/web/server/server.go` and the shared `internal/web/server/templates/dashboard.tmpl`. Verify the focused Go test and the server package tests.

## 2. Source-first presentation

- [x] 2.1 Extend `internal/web/server/testdata/source_history.cjs` to cover source priority, wide and narrow layouts, and unavailable discovery. Confirm the layout checks fail against the baseline binary.
- [x] 2.2 Implement variant 3 in `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.css`. Align the stylesheet version in `internal/web/server/server_test.go`. Run `source_history.cjs` and `chart_tab.cjs` against the rebuilt binary to verify responsive endpoints, source transitions, and standalone viewport fit.

## 3. Documentation and checks

- [x] 3.1 Document the layout and port in `README.md` and clarify the `ui.listen` comment in `configs/webui.yaml.example`. Run `make lint`, `make test`, `make build`, and strict OpenSpec validation. Check the browser previews and prepare Apply for operator review.
