## 1. One automatic scale per chart

- [x] 1.1 Move VERSION once from 0.34.0 to 0.35.0 and run `make check-version`.
- [x] 1.2 Add failing cases in internal/web/config, cmd/yama and internal/web/server for valid shapes, incompatible inputs, hidden series and source changes. Implement validation and bounded reads, then rerun focused tests.
- [x] 1.3 Test independent and simultaneous peaks, reduced frames, ranks, precision and thresholds in internal/web/chart. Implement shared stack scaling and verify the Go tests pass.
- [x] 1.4 Exercise visibility, inspection, area smoothing and range changes in internal/web/server/testdata. Verify behavior in Chrome before and after fixing rendering.
- [x] 1.5 Extend grouped_examples_test.go and verify optional public examples in configs/ and template/. Update README.md and docs/ and obtain independent task review.

## 2. Integration and completion

- [x] 2.1 Run `make build`, `make check-version`, `make lint`, `make test`, web race and browser checks. Verify both programs' diagnostics and published examples.
- [x] 2.2 Complete independent full review, resolve findings and verify whitespace and strict OpenSpec validation before archival.
