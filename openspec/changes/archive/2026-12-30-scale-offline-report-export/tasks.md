## 1. Capture long histories with bounded resources

- [x] 1.1 Derive the shared target from `git show HEAD:VERSION`, update `VERSION` once and verify with `make check-version`.
- [x] 1.2 Add failing traversal, boundary, cleanup and settings tests alongside `internal/web/server/report_chart_test.go`, `internal/web/server/report_table_test.go` and `internal/web/config/agents_test.go`. Verify the original limits and the absence of the new controls.
- [x] 1.3 Implement verified export traversal and lossless block staging in `internal/web/server`, `internal/web/agent` and `internal/web/chart`. Validate optional resource settings in `internal/web/config/agents.go`. Verify with `go test ./internal/web/...` and review this task.

## 2. Deliver and investigate one complete file

- [x] 2.1 Add failing tests in `internal/web/chart` and `internal/web/server` for incremental replay, exact comparisons, table navigation, damage, complete delivery and cancellation. Verify failures with `go test ./internal/web/...`.
- [x] 2.2 Integrate prepared downloads in `internal/web/server/report.go`, `internal/web/server/report_html.go` and `internal/web/server/templates/report.tmpl`. Verify exact size, cleanup, safe limits and both periods with focused Go tests.
- [x] 2.3 Implement on-demand replay in `internal/web/chart`, `internal/web/server/report_reader.go`, `cmd/yama-report/main_js.go` and `internal/web/server/reader/start.js`. Verify with `make build`, `go test ./internal/web/...` and independent review.

## 3. Verify the operator workflow

- [x] 3.1 Extend `internal/web/server/testdata/offline_report.cjs` and Go fixtures to cover long single and paired files, resource failures and offline navigation. Verify real downloads in Chromium and record size, timing and memory observations.
- [x] 3.2 Update `README.md`, `configs/webui.yaml.example`, `docs/charts.md`, `docs/dashboard.md` and `docs/development.md`. Verify configuration examples, build steps and failure guidance.
- [x] 3.3 Review task and full diff, run `make build`, `make check-version`, `make lint`, `make test`, `go test -race ./internal/web/...`, browser, OpenSpec and whitespace checks. Leave work active for DBA inspection. Rerun `make check-version` after feedback and immediately before archival following approval.
