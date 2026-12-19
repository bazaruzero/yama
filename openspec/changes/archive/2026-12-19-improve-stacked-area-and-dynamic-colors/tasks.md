## 1. Area configuration

- [x] 1.1 Add failing named area and priority tests under internal/web/config, verify the specific rejections and missing behavior.
- [x] 1.2 Update VERSION to 0.10.0 once, run make check-version, implement mode and priority validation in internal/web/config/config.go and verify go test ./internal/web/config.

## 2. Server rendering

- [x] 2.1 Exercise stack order, membership, opacity, rates, resets, empty results, errors and interval geometry in internal/web/chart and internal/web/server tests, verify RED.
- [x] 2.2 Implement named area routing, linear sparse layers and true empty inspection in internal/web/chart and internal/web/server, verify targeted Go tests and preserve column and line behavior.

## 3. Browser rendering

- [x] 3.1 Add failing local redraw and interaction checks to internal/web/server/testdata for both area types, empty results and existing controls.
- [x] 3.2 Update internal/web/server/assets and private zoom metadata for area rendering, missing values and inspection. Verify matched Go and browser output and graph regressions.

## 4. Dynamic colors and documentation

- [x] 4.1 Cover contrast, persistence, bounded source isolation, local parity and divider contacts in Go and browser tests, verify RED.
- [x] 4.2 Implement stable dynamic color assignment and stack-only dividers in internal/web/chart and internal/web/server. Verify with targeted Go, race and browser tests.
- [x] 4.3 Align README.md, docs/graphs.md, docs/charts.md and configs/graphs.yaml.example with effective modes, colors, tapering, rates and migration. Verify template loading and links.

## 5. Review and handoff

- [x] 5.1 Complete task and full-diff reviews, resolve findings and verify make build, make check-version, make lint and make test.
- [x] 5.2 Run dashboard browser checks, go test -race ./internal/web/..., OpenSpec schema and strict validation, and tracked and new-file whitespace checks. Leave changes uncommitted for maintainer review.

## 6. Feedback on area settings and sandbox

- [x] 6.1 Reproduce the missing smoothing setting, default, strict validation, effective modes and panel annotation with config and HTTP tests.
- [x] 6.2 Add smoothing_px, set 11 on both sandbox wait graphs, verify config loading, sandbox modes, server tests and version policy.

## 7. Adaptive moving mean

- [x] 7.1 Add failing numerical tests for adaptive windows, centered weights, edge normalization, cadence bypass, sparse membership, barriers, interval means and resets.
- [x] 7.2 Implement and verify the reusable browser filter with bounded series runs and immutable base values.

## 8. Live chart integration and guides

- [x] 8.1 Reproduce missing visual and inspection behavior on initial HTML, live replacement, resize, zoom and selection using Go and Chromium fixtures.
- [x] 8.2 Connect original server and local resolution data to the filter and stack painter. Verify both values, color contacts, accessibility, thresholds, rate resets, zero breaks and redraw parity.
- [x] 8.3 Update the graph template, operator guides and test instructions. Verify links, examples and both sandbox graphs.

## 9. Feedback review and handoff

- [x] 9.1 Resolve independent task and full-change review findings. Run make build, make check-version, make lint, make test, race checks and the dashboard browser suite.
- [x] 9.2 Check strict OpenSpec validation, whitespace and working tree scope. Hold the active change unstaged for renewed maintainer approval.

## 10. Inherited settings and operator configurations

- [x] 10.1 Reproduce configuration gaps with failing loader and HTTP tests for stack_groups, smoothing_missing and both example setups.
- [x] 10.2 Resolve and validate references, pass the policy to panels and configure the optional examples and live sandbox graph file. Verify with the loader.

## 11. Family order and color inheritance

- [x] 11.1 Cover grouped order, named base colors, shade stability and remote versus local legend, tooltip and plot alignment in Go and Chromium.
- [x] 11.2 Implement shared inherited ordering, stable shade assignment and coverage. Check unknown keys, selection, cancellation, isolation and bounds.

## 12. Common window and original readings

- [x] 12.1 Test common weights, barriers, sparse expansion and dash inspection on raw and dense plots, including restoration and zoom.
- [x] 12.2 Apply the common projection and bounded temporary hits without changing observed values or unconfigured behavior.
- [x] 12.3 Update operator guidance, verify examples and run the affected suites.

## 13. Renewed review

- [x] 13.1 Complete all task and full-change reviews and resolve findings. Repeat build, version, lint, Go tests, race and documented browser checks.
- [x] 13.2 Validate the schema and OpenSpec, inspect new files, whitespace and index. Stop after apply for maintainer approval.
