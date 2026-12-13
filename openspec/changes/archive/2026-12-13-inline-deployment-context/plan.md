# Inline deployment panel implementation plan

> Use Superpowers subagent-driven development with test-driven development and independent review.

**Goal** Place the deployment panel between the logo and controls on the agent dashboard and the standalone chart. Fit Last updated below the database address inside the panel.

**Architecture** Use the shared stylesheet and the existing description list. Retain the narrower flex layout and all script and server behavior.

**Tech stack** Embedded HTML and CSS, Go, Node and Chrome with Playwright.

**Spec** [Header requirements](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

- Keep the existing main checkout. English only. No staging, commits, archive, publication or service changes by the implementer.
- No new dependencies. Keep the agent directory, endpoints, JavaScript and Go behavior unchanged. The controller owns OpenSpec, README.md, final builds and integration checks.
- Keep the original artwork, links, control order and endpoint values. Preserve the accessible description list, identity badge, full selection and wrapping. No clipping, shrink-to-fit text or duplicated content.
- Use the existing PowerShell workspace with Go in Debian WSL. Use a separate build at bin/yama-web-header-tests.exe for task 1 and bin/yama-web-clock-tests.exe for task 2. The baseline for red tests is bin/yama-web.exe. No shared preview changes.

## Review Focus

- Test layout as rendered by Chrome, including intermediate widths and a wide to narrow to wide resize. Check service rows, divider and surrounding gaps as distinct constraints.
- Ensure both control rows stay aligned with the logo, including compact charts. Avoid clipping when the calendar or interval error appears. Keep wrapped fallback stable.

### Task 1: Fit deployment details beside the logo and controls

**Files** Modify internal/web/server/assets/app.css, internal/web/server/templates/dashboard.tmpl, internal/web/server/testdata/chart_tab.cjs, internal/web/server/testdata/source_history.cjs and internal/web/server/server_test.go for the version expectation. No directory template or server logic changes.

- [x] Red. Extend existing geometry tests for both routes at 1280 and 1920 CSS pixels with regular refresh choices. Compare rectangles for left logo, deployment panel and right controls. Replace the unconditional below-header assumption. Verify a single panel between balanced gaps, normal alignment and the right edge of the controls. Keep assertions for the fallback layout at 540, 768 and 901 pixels. Compare the divider with the panel midpoint in both layouts and with the chart gutter when full width. Run the relevant Node tests on the previous binary and capture the expected failures.
- [x] Green. Use a wide layout in the existing CSS, for example `grid-template-columns: max-content minmax(0, 1fr) max-content`. At regular desktop sizes use both available gaps equally. Keep the inline panel visually aligned with the standard 68px control rows and allow long content to grow. Choose a responsive threshold that fits typical agent IDs, leaving the existing small-screen behavior intact. The custom period form spans the next row. An expanded custom refresh or its error may revert to the regular full-width arrangement when needed. Preserve the original controls, logo and DOM order. Bump the dashboard CSS URL and matching Go test. Check Go tests, build the development web binary and rerun the red cases.
- [x] Refactor and verify. Include long service and database values, unavailable sources, custom editor and feedback, short focused chart and resizing without navigation in coverage. Check the original phone and no-script behavior. Run `go test ./internal/web/server` and `node --test --test-concurrency=1 internal/web/server/testdata/chart_tab.cjs internal/web/server/testdata/source_history.cjs` against the new binary. Report exact red and green evidence in the assigned report.

### Task 2: Move Last updated into Metrics source

**Files** Modify internal/web/server/templates/dashboard.tmpl, internal/web/server/assets/app.css, internal/web/server/server_test.go and internal/web/server/testdata/source_history.cjs. Adjust internal/web/server/testdata/chart_tab.cjs or internal/web/server/source_context_test.go only as needed. Preserve the uncommitted task 1 layout and tests.

- [x] Red. In both views test a single Last updated line inside .deployment-source below and flush with #metrics-source. Check the normal 68px desktop row, a 12px header-to-content gap without a banner, and full timestamp visibility with a UTC offset. Exercise narrow and long-value layouts and keep checks for the three endpoints. Reproduce the placement failures on bin/yama-web.exe.
- [x] Green. Implement selected option A in the shared template. Use a sibling such as `<dd id="last-updated">Last updated <time>…</time></dd>` after the endpoint, retaining the original initial values, script targets and label spacing. Use muted 0.75rem regular UI text and tabular digits. Remove obsolete spacing rules, allow wrapping, keep normal and compact controls aligned and retain real banners. Bump the dashboard CSS URL and matching test. Rebuild the separate test binary and run the failing cases again.
- [x] Refactor and verify. Check placeholders when closed or waiting, full selectable time after a refresh, unavailable sources, changes in source, narrower layouts and no-script rendering. Keep the old endpoint assertions focused on their own values. Run `go test ./internal/web/server` and `node --test --test-concurrency=1 internal/web/server/testdata/source_history.cjs internal/web/server/testdata/graph_categories.cjs`. Record the red and green evidence. The controller runs the remaining chart and integration suites.

### Delivery checks

- [x] Document the new placement in README.md. Run make lint test build, the affected browser checks and strict OpenSpec validation. Review the working diff and preview both views at desktop and phone widths.
- [x] Return the change at Apply for operator review. Only after explicit acceptance complete verification, retrospective, sync, archive and one commit.
