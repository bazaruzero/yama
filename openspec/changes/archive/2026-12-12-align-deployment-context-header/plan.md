# Deployment Header Alignment Implementation Plan

> Use Superpowers subagent-driven development and TDD. Keep the working changes in the existing `main` checkout for operator review.

**Goal**

Center the deployment header divider over the two-column chart gap.

**Architecture**

The dashboard and standalone chart share a header template and stylesheet. Equal grid tracks on the shared header align the divider with the center of the dashboard's equal chart columns.

**Tech stack**

Go 1.27, embedded CSS and Go templates, Node.js and Playwright for browser checks.

**Spec**

[`specs/web-dashboard/spec.md`](specs/web-dashboard/spec.md) and [design](design.md) in this change.

## Global Constraints

- Use the existing `main` checkout. Leave the change available for operator review after Apply. Archive it and make its single commit only after approval.
- Keep the shared header’s content, emphasis and narrow layout. Keep address wrapping, selection and standalone desktop viewport fit.
- Use the existing build and test tools. All project text is English.

## Review Focus

- Fractional rounding after resize at an odd viewport width and at the two-column breakpoint.
- The range of widths where the dashboard has one chart column but the header still has two sections.
- Unavailable and long endpoints in the existing source-context cases, including IPv6 on a phone.
- Standalone plot and legend sizing in the existing chart-tab cases.
- Cached stylesheet URLs on existing installations.

---

### Task 1: Align the shared header

**Files**

- Test `internal/web/server/testdata/source_history.cjs` and `internal/web/server/server_test.go`.
- Modify `internal/web/server/assets/app.css`, `internal/web/server/templates/dashboard.tmpl`, and `README.md`.

- [x] **Write the browser assertions.** In `assertWideDeploymentContext`, require `Math.abs(primary.width - web.width) <= 1` and that the source meets the service section on its right. Keep the tests of the source's priority, row alignment, narrow layout and source availability. Add a dashboard test named `the dashboard centers the deployment divider as the chart columns reflow`. Start at 1826 CSS pixels and resize to 1365 and 901. At each width check that the cards share a row. Compute `(leftCard.right + rightCard.left) / 2` from the two card rectangles and compare it with the source section's right edge within one CSS pixel. At 900 pixels check that the cards stack and run the equal-width header assertion.
- [x] **Set the stylesheet revision expectation.** In `TestDashboardOnlySameOriginAssets`, expect `/static/app.css?v=deployment-context-alignment-1`. Retain the same-origin and script assertions.
- [x] **Observe RED.** Set `YAMA_WEB_BINARY` to the baseline `yama-web-baseline.exe`, with the existing Playwright module and Chrome configured. Run `node --test --test-name-pattern 'gives Metrics source priority|centers the deployment divider' internal/web/server/testdata/source_history.cjs`. Expect layout assertions to fail. Run `go test ./internal/web/server -run '^TestDashboardOnlySameOriginAssets$' -count=1` before editing the template and verify it fails on the old URL.
- [x] **Implement and observe GREEN.** In `.deployment-context`, set `grid-template-columns: repeat(2, minmax(0, 1fr))`. Update the stylesheet revision in `dashboard.tmpl`. Rebuild the Windows dashboard with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o ../.tools/align-deployment-context-header/yama-web.exe ./cmd/yama-web` from WSL if Go is available there. Rerun both focused commands on the new binary and source. Expect all targeted checks to pass.
- [x] **Document and review.** Describe the aligned divider in the source context section of `README.md`. Review the diff against the spec and leave it in the working tree.

## Verification before handoff

- [x] Run `make lint test build` in the Go environment and run the complete `source_history.cjs` and `chart_tab.cjs` suites in Chrome against the rebuilt dashboard.
- [x] Compare renders of the baseline and updated dashboard at 1826 × 671 with the same fixture. Check the source position, header height, chart rectangles and the new divider against the card gap. Capture the updated dashboard and standalone chart. Exercise a long source hostname at phone width.
- [x] Run `openspec validate --all --strict --json` and check the Apply status.
