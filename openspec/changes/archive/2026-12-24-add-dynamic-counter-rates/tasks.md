## 1. Server-side rate projection

- [x] 1.1 Confirm the baseline, update VERSION once from 0.19.0 to 0.20.0 and run make check-version.
- [x] 1.2 Add failing tests in internal/web/chart for counter pairs, resets, types, gaps, dense summaries and original coverage.
- [x] 1.3 Implement rate projection and bounded zoom results in internal/web/chart and verify with go test ./internal/web/chart.

## 2. Configuration and retrieval

- [x] 2.1 Add failing startup cases in internal/web/config and request and diagnostic tests in internal/web/server.
- [x] 2.2 Extend internal/web/config/config.go for family rates and reset_family and verify with go test ./internal/web/config.
- [x] 2.3 Read and merge source-bound histories in internal/web/server/dynamic_panel.go and verify split, timeout, failure, recovery and conflict handling with go test ./internal/web/server.

## 3. Browser consistency

- [x] 3.1 Add failing browser cases in internal/web/server/testdata for independent rates, mixed coverage, reset gaps and selection boundaries.
- [x] 3.2 Validate and clip pair results in internal/web/server/assets/stacked.js and app.js. Compare local zoom, Reset, refresh, standalone and fresh fetch in the browser.
- [x] 3.3 Cover active area smoothing across resets in internal/web/chart and browser tests. Preserve reset boundaries in dense charts and shared windows with a continuing peer, including after local redraw.

## 4. Operator guidance and acceptance

- [x] 4.1 Update README.md, docs/graphs.md and both configs/graphs.yaml.example and configs/metrics.yaml.example. Check the paired example with grouped_examples_test.go and a private PostgreSQL fixture.
- [x] 4.2 Exercise the additional area in local template/graphs.yaml against a least-privilege PostgreSQL fixture. Verify ten panels and unchanged Transaction Rate lines.
- [x] 4.3 Run make build, make check-version, make lint, make test, go test -race ./internal/web/..., browser regression checks, whitespace checks and strict OpenSpec validation.
- [x] 4.4 Complete independent reviews and report to the DBA with the change active and unstaged. After approval recheck make check-version before archival.
