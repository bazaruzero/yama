## 1. Automatic duration presentation

- [x] 1.1 Set VERSION once to 0.34.0 and verify with `make check-version`.
- [x] 1.2 Reproduce unsupported duration settings with failing cases in internal/web/config, internal/web/chart, cmd/yama and the browser fixtures.
- [x] 1.3 Implement the validated duration scale in internal/web/config and internal/web/chart. Verify named and family displays, thresholds and zoom with focused Go and Chrome tests.
- [x] 1.4 Add a failing grouped_examples_test.go check for optional checkpoint settings in configs/ and template/.
- [x] 1.5 Provide the checked examples and update README.md and docs/. Verify the examples offline and get independent implementation review.

## 2. Integration and completion

- [x] 2.1 Run `make build`, `make check-version`, `make lint`, `make test`, race and browser tests. Assess both programs' diagnostics.
- [x] 2.2 Run independent whole-change review, resolve findings, check whitespace and validate the schema and all specs strictly before archival.
