## 1. Apply the WebUI defaults

- [x] 1.1 Update the expectation for an omitted interval in `internal/web/config/config_test.go`. Verify the new default fails first, then change `internal/web/config/config.go` and run the config package tests.
- [x] 1.2 Update the request and control tests in `internal/web/server/ranges_test.go` and `internal/web/server/range_controls_test.go`. Test the default, invalid input, and panel refresh URLs with an explicit hour. Verify the new expectations fail first, then change `internal/web/server/ranges.go` and run the server package tests.
- [x] 1.3 Use the fixtures in `internal/web/server/testdata/source_history.cjs` and `internal/web/server/testdata/chart_tab.cjs` to verify five-second polling, advancing rolling bounds, standalone navigation and configured or URL overrides. Match fixture expectations to the intended range.

## 2. Update operator documentation and verify

- [x] 2.1 Align `configs/webui.yaml.example` and `sandbox/webui.yaml` with the five-second cadence. Document the new window and cadence, including config precedence, in `README.md`.
- [x] 2.2 Run `make lint`, `make test`, and the affected browser suites. Verify the OpenSpec change and leave the implementation ready for operator review on `main`.
