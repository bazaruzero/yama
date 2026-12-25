## 1. Automatic PostgreSQL line presentation

- [x] 1.1 Update VERSION once to 0.33.0 and run `make check-version`.
- [x] 1.2 Add failing configuration, chart and browser coverage in internal/web and cmd/yama. Verify both new targets initially fail.
- [x] 1.3 Implement strict settings, selection and formatting in internal/web/config, internal/web/chart and internal/web/server. Verify named and family calculations, both threshold types and both views with focused Go and browser tests. Obtain independent spec and quality review.

## 2. Usable byte templates and operator guidance

- [x] 2.1 Cover bundled and working template bindings and portable settings in grouped_examples_test.go. Verify the previous MB examples fail these checks.
- [x] 2.2 Update template/ and configs/ SQL and definitions, protect private settings, and align README.md and docs/. Verify examples, offline validation and independent spec and quality review.

## 3. Integration and handoff

- [x] 3.1 Run make build, make check-version, make lint, make test, dashboard race tests, relevant browser suites and template checks. Inspect both programs' diagnostics.
- [x] 3.2 Check whitespace, schema and strict OpenSpec validation. Complete an independent full diff review and resolve findings before maintainer review.
