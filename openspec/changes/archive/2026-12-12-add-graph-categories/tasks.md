## 1. Configuration and server-rendered dashboard

- [x] 1.1 Add table-driven tests in `internal/web/config`, observe rejection of the new valid field, implement strict category parsing in `config.go` and verify the package.
- [x] 1.2 Add failing Go request-count and grouping cases in `internal/web/server`. Verify zero initial named and dynamic reads, ordered closed groups, links, controls and eager standalone views.
- [x] 1.3 Update `server.go`, `source_context.go` and `templates/dashboard.tmpl` for lightweight panel metadata and native category disclosures. Adapt affected Go assertions to the first real panel load and run the full Go suite.

## 2. Interaction and presentation

- [x] 2.1 Add browser tests in `internal/web/server/testdata/graph_categories.cjs`. Observe failures for the missing behavior, including cache, polling and invalidation.
- [x] 2.2 Implement and verify variant A in `internal/web/server/assets/app.css` and the embedded dashboard script. Check manual and bulk operation, narrow layout and keyboard access.
- [x] 2.3 Verify history reads, on-demand state, hidden ranges, errors, timestamps, interrupted responses and source ownership in Chrome against the rebuilt binary.

## 3. Regression coverage and delivery

- [x] 3.1 Exercise affected suites in `internal/web/server/testdata`, adapt the existing browser workflows to expand the relevant categories and verify their original chart and source assertions.
- [x] 3.2 Document the control and caching rules in `README.md` and update `configs/graphs.yaml.example`. Confirm parsing and retain the legacy configuration case.
- [x] 3.3 Run `make lint test build`, browser suites and `openspec validate --all --strict`. Inspect representative desktop and phone renders. Leave Apply ready for review on main.
