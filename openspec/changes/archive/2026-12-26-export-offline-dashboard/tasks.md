## 1. Report data

- [x] 1.1 Set VERSION once to 0.37.0 from the 0.36.0 baseline and verify with make check-version.
- [x] 1.2 Test original detail, clipping and calculations in internal/web/server/report_chart_test.go and internal/web/chart, verify failures before code.
- [x] 1.3 Implement chart capture and replay in internal/web/server/report_chart.go and internal/web/chart, verify chart and server tests.
- [x] 1.4 Test opening state, pages, record snapshots, OS and failures in internal/web/server/report_table_test.go, verify failures before code.
- [x] 1.5 Implement table capture and replay in internal/web/server/report_table.go, verify with focused Go tests.

## 2. Portable reader

- [x] 2.1 Add tests for scope, limits, download and local rendering in internal/web/server/report_test.go, verify failures before code.
- [x] 2.2 Build the reader with Makefile and cmd/yama-report, integrate the endpoint and embedded assets under internal/web/server and verify with make build and server tests.
- [x] 2.3 Test the export editor and offline use in internal/web/server/testdata/offline_report.cjs, verify failures before code.
- [x] 2.4 Implement the editor and report interactions under internal/web/server/templates and internal/web/server/assets and verify a download from disk without services.

## 3. Handoff

- [x] 3.1 Update README.md, docs/charts.md, docs/development.md, relevant examples and THIRD_PARTY_NOTICES.md, verify links and build inventory.
- [x] 3.2 Complete independent reviews, make build, make check-version, make lint, make test, web race and browser checks, strict OpenSpec validation and whitespace checks. Leave work unstaged for maintainer review.

## 4. Maintainer feedback

- [x] 4.1 Test and implement the dashboard download icon, its position and keyboard order, and the compact report time summary. Update the user guides.
- [x] 4.2 Rebuild, check the affected browser workflows and offline example, review the revision and rerun project checks. Leave the change active for review.

## 5. Report identification

- [x] 5.1 Test and implement the new action order, verified PostgreSQL source label and agent/period filenames. Update the guides and review the implementation.
- [x] 5.2 Check the actual download and offline sample, repeat project checks and full review, and return to maintainer review without staging.
