# YAMA Web Redesign Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development to implement this plan task-by-task. Track the steps below and the [OpenSpec checklist](tasks.md).

**Goal:** Make a large fleet, its PostgreSQL sources and the readings on a chosen agent easy to scan in the approved Copper layout.

**Architecture:** Keep the existing Go templates, native navigation and embedded assets. Enhance the directory after first paint. Reuse the existing source, request, panel, range and history lifecycles for all new presentation.

**Tech Stack:** Go 1.27.1, html/template, CSS, JavaScript, existing htmx, Go tests and the Node/Chromium fixtures.

**Spec:** [Approved design](design.md), [web-dashboard delta](specs/web-dashboard/spec.md), [documentation delta](specs/project-documentation/spec.md), [visual decisions](brainstorm.md) and [unchanged behavior](../../../specs/web-dashboard/spec.md).

## Global Constraints

- English only. Keep the existing main checkout. No staging, commits, tags, archive or publish during apply. The maintainer approved the design and requested implementation through apply, then a stop for review.
- No new runtime dependencies, external assets, endpoint, API, configuration, storage, diagnostic or metric changes. Existing YAML supplies the panels, groups, names and colors.
- Keep native links, first-load collapse, source isolation, literal endpoints, URL precision, load counts, keyboard and touch access. Retain the existing graph math, full standalone legend and investigation behavior.
- Use a 54 px minimum graphite header (#2b2725), light A5 mark with a #c56d3a chart band, 32 px actions, white pages, #272523 ink, #493b30 links, #f3f2ef groups, #e6e4df rules and #faf8f4 data row highlight on hover or focus within. Use the shared CSS variable --row-highlight. Retain visible focus and status colors.
- Follow design.md for the rest of the visual details. Use the local approved mockup only as a reference. Ship no sample logic. Increment each changed asset key from its previous value. Avoid leaving superseded styles or test expectations.
- Paths below use the repo root. In file lists and commands S means internal/web/server. Set S=internal/web/server in the shell. Use the browser environment in docs/development.md, rebuilding the binary before each browser run. On Windows point YAMA_WEB_BINARY at the Windows cross-build, CHROME_PATH at installed Chrome and PLAYWRIGHT_MODULE at local Playwright.
- Each numbered task is a review unit. Run its red and green steps in order, keeping behavior assertions in the existing fixtures. Run gofmt on changed Go files. End each unit with independent specification and quality review of the unstaged diff. The controller records evidence and marks completed steps. One commit is reserved for later explicit approval.

## Review Focus

1. A check finishes during search or sort. Keep the focused agent if it still matches and move focus to a visible control if it disappears.
2. An agent goes down after verification. A tap on its verification time must leave the address bar and history requests unchanged.
3. A long literal IPv6 source, expanded time editor and narrow viewport must leave every endpoint selectable with no page overflow.
4. A panel opened from a shared zoom and changed locally must keep its exact own range and Reset target on return without changing adjacent charts.
5. One series label exceeds a whole panel. Count it among hidden keys and keep the chevron, focus, disclosure and data through resize and redraw.

---

## Task 1: Shared frame and Agents

**Scope** 1.1–1.3, 2.1–2.4, directory part of 4.7–4.8, 5.1–5.2.

**Files** VERSION, S/templates/{agents,dashboard,load-button}.tmpl, S/assets/{app.css,agents.css,agents.js}, S/{server,refresh,directory_render}_test.go, S/testdata/agent_directory.cjs, README.md and docs/dashboard.md (directory workflow). Shared template definitions may live together in S/templates/load-button.tmpl or a new S/templates/heading.tmpl. Update other assertions only where they depend on this UI contract.

**Interfaces** Keep .agent-row[data-id], .agent-link, #search, #env, #group, #expand and #refresh. Provide a shared {{template "brand" .}} home heading, .load-button with a static Refresh icon and text Apply, and the shared row color. Keep dashboard header geometry for Task 2 except shared markup and busy feedback.

- [x] **Step 1.** Verify git show HEAD:VERSION and the proposal. Run make check-version and expect the minor version mismatch. Change VERSION once from 0.12.0 to 0.13.0. Repeat make check-version and expect PASS.
- [x] **Step 2.** Extend TestSharedLogo and refresh cases across directory, agent and chart views. Verify the shared home link, accessible identity and distinct rest/busy styles. For the browser cases retain size, manual request lifetime and reduced motion checks.

```js
assert.equal(await page.locator('h1 a').getAttribute('href'), '/');
assert.equal(await refresh.locator('svg').isVisible(), true);
assert.equal(await refresh.getAttribute('aria-busy'), busy ? 'true' : null);
```

- [x] **Step 3.** Run go test ./internal/web/server -run 'SharedLogo|Refresh|LoadButton' and the affected agent_directory.cjs cases. Observe old heading or Refresh failures. Implement the shared heading and controls and rerun to green. Preserve /static/yama.svg and favicon serving.
- [x] **Step 4.** Extend TestDirectoryInitialTables and the directory fixture for native closed groups, one enhanced heading, accessible check states, missing data and large lists. Exercise clear, restore, sorting, focus, failure, restart, keyboard and mobile paths including Review Focus 1 and 2. Check row color before, during and after hover.

```js
assert.equal(await page.locator('#results thead:visible').count(), 1);
assert.equal(await page.locator('[data-state], .tallies').count(), 0);
assert.equal(await page.locator('.agent-row:visible').count(), 500);
assert.equal(await page.locator('.agent-row:visible').first().evaluate(
  el => getComputedStyle(el).backgroundColor), 'rgb(250, 248, 244)');
```

- [x] **Step 5.** Run go test ./internal/web/server -run 'Directory|SharedLogo' and node --test internal/web/server/testdata/agent_directory.cjs. Observe the old presets, repeated heading or missing glyph fail.
- [x] **Step 6.** In agents.tmpl retain native disclosures and links. In agents.js build one enhanced table with one group disclosure per tbody, moving the real rows. Replace preset state and health totals with matching counts, a single active arrow and a mobile sort control. Align the five approved fields. Keep the native table usable without scripts.
- [x] **Step 7.** In the same components use labeled Checking, UP and DOWN icons, muted retained source with separate time hint and Unavailable otherwise. Support hover, focus, touch, Escape and outside dismissal. Keep full-row navigation separate from hint actions. Style sticky headings, dense 35 px rows and narrow stacks in agents.css.
- [x] **Step 8.** Rebuild and rerun steps 3 and 5 to green, including 100 and 500 agents. Document the directory changes, check guidance in configs/webui.yaml.example and leave a reviewable diff.

## Task 2: Inline dashboard and focused navigation

**Scope** 3.1–3.6, header part of 5.1–5.2.

**Files** S/templates/dashboard.tmpl, S/server.go, S/chart_view.go, S/assets/{app.css,app.js}, S/{server,source_context,refresh,range_controls,date_time_picker,dashboard_zoom,chart_view}_test.go, S/testdata/{source_history,date_time_picker,chart_tab,metric_table,agent_directory}.cjs and docs/dashboard.md. Migrate dependent UI assertions in the affected fixtures.

**Interfaces** Consume Task 1's brand, actions and tokens. Preserve #metrics-source, #last-updated time, #dashboard-range, #refresh-cadence, #toggle-categories, #refresh-now, .panel-range and updateChartLinks(). Provide #connection-details, its trigger and #dashboard-link on the focused page. Refactor existing link builders to share the validated panel query where needed.

- [x] **Step 1.** Extend Go rendering cases and source_history.cjs for connection details. Update chart_tab.cjs for Inline at 1280 and 1920, Review Focus 3, selectable literal values, simple dismissal, focus restoration, source changes and shutdown. Retain all network checks.

```js
assert.equal(await page.locator('#metrics-source svg').count(), 0);
assert.equal(await page.locator('#connection-details').isVisible(), false);
assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
```

- [x] **Step 2.** Run go test ./internal/web/server -run 'Source|Deployment|Header' and the affected browser tests, expecting a missing details control or old geometry. Implement the shared one-line heading, selectable details, source updates, labeled endpoints, Last updated and responsive fit. Use 14→12 px for the address, 15→13 px for the agent, then wrap. Keep form and banner space. Rebuild and repeat to green.
- [x] **Step 3.** Add or adapt table-driven range and refresh tests and the date_time_picker.cjs interactions. Check both selectors, centered text with equal side insets, effective panel choice, zoom, draft versus applied state and pause rules. Verify native access and category icon name/state.

```js
for (const id of ['dashboard-range', 'refresh-cadence']) {
  assert.equal(await page.locator('#' + id + ' option[value=custom]').textContent(), 'Custom');
}
assert.equal(await page.locator('#dashboard-range option:checked').textContent(), '15m');
assert.equal(await page.locator('.panel-range option:checked').first().textContent(), 'Dashboard · 15m');
```

- [x] **Step 4.** Run go test ./internal/web/server -run 'Range|Refresh|Picker|Zoom' and node --test internal/web/server/testdata/date_time_picker.cjs. Confirm failures on previous labels. In dashboard.tmpl and app.js keep option values, update inherited labels after applied changes, use clock and repeat icons, bare durations, Off, Custom and Fixed period. Use centered native options with supported picker styling. Keep Show All and Hide All accessible and the bulk action immediately before Refresh. Rebuild and repeat to green.
- [x] **Step 5.** Add native and enhanced tests in chart_view_test.go, chart_tab.cjs and metric_table.cjs. Cover Review Focus 4, nontrivial names, pinned, follow and blocked sources, precision, cadence, compact, dynamic filter, series and drafts.

```js
const back = new URL(await page.locator('#dashboard-link').getAttribute('href'), page.url());
assert.equal(back.searchParams.has('panel'), false);
assert.equal(back.searchParams.get('p.' + name + '.from'), from);
assert.equal(back.searchParams.get('p.' + name + '.to'), to);
```

- [x] **Step 6.** Run go test ./internal/web/server -run 'Chart|DashboardZoom' and the two fixtures to expose the missing link. Build the native href from the validated agent prefix and existing chart selection without panel. In updateChartLinks() use the same rule for the raw client fields, retaining zoomBack as a local reset destination. Preserve source gating, the original tab and bare Agents navigation.
- [x] **Step 7.** Run go test ./internal/web/server, rebuild and run node --test internal/web/server/testdata/{source_history,date_time_picker,chart_tab,metric_table,agent_directory}.cjs. Expect green for changed behavior. Check focused fit, history, validation and loading. Update docs/dashboard.md for Inline, time controls and dashboard return. Leave the diff for review.

## Task 3: Panel grid, Rows and chart legends

**Scope** 4.1–4.8 and remaining 5.1–5.2. Reuse Task 1's directory hover tests. The controller completes 5.3–5.4 after review.

**Files** S/templates/{dashboard,table,panelbody}.tmpl, S/assets/{app.css,app.js,table.js,chart-layout.js} as needed, S/{server,compact,table,series}_test.go, S/testdata/{graph_categories,compact_axis_toggle,metric_table,dynamic_history,empty_chart_panels,chart_tab}.cjs, docs/dashboard.md and README.md. Review configs/graphs.yaml.example and related fixture assertions.

**Interfaces** Keep .category, .panel, .panel-body, .table-scroll, .metric-table, #metric-history and .legend. Use prepareLegend(panel, body) and existing .legend-toggle, retaining the detailed series controls and per-panel disclosure. Share --row-highlight and the header measurements.

- [x] **Step 1.** Extend TestDashboardCategories, compact cases, graph_categories.cjs and compact_axis_toggle.cjs for flat category bars, one- and two-column widths, active icon without checkmark, retained keyboard focus, no extra loads and correct inspection after resizing. Run go test ./internal/web/server -run 'Categor|Compact' and these browser tests. Observe the previous treatment fail.
- [x] **Step 2.** In dashboard.tmpl and app.css implement the white grid, flat full-width category toggles, neutral panel controls, readable titles and dividers. Use two equal chart columns where they fit, one near 750 px. Keep earlier breakpoints when needed for readable plots. Keep plot geometry in sync. Rebuild and repeat to green.
- [x] **Step 3.** Extend table_test.go and metric_table.cjs for Rows, accessible history glyphs, stored timestamps, missing versus blank values, narrow wrapping, cutoff, draw area, bounded scrolling, history and #faf8f4 hover/focus/exit. Keep drawer paging, focus restoration and stale-source cancellation.

```js
assert.deepEqual(await page.locator('.metric-table thead th').first().locator('..').locator('th').allTextContents(),
  ['Metric', 'Value', 'Last updated']);
assert.equal(await page.locator('.metric-table tbody tr').first().evaluate(
  el => getComputedStyle(el).backgroundColor), 'rgb(250, 248, 244)');
```

- [x] **Step 4.** Run go test ./internal/web/server -run Table and node --test internal/web/server/testdata/metric_table.cjs. Observe the previous labels or highlight. In table.tmpl and app.css use 27/50/23 desktop proportions, 30 px minimum rows, black values, sticky headings and a matching history drawer. Preserve the chart-height limit and short-table behavior. Rebuild and repeat to green.
- [x] **Step 5.** Add rendering and browser cases covering legend order and color, filtered and empty panels, full statistics in standalone charts, Review Focus 5, hover/focus/exit, keyboard and touch. Use graph_categories.cjs, dynamic_history.cjs, empty_chart_panels.cjs and the existing legend interaction fixtures. Expect the old control to fail before adding keys.

```js
assert.equal(await toggle.getAttribute('aria-expanded'), 'false');
assert.equal(await toggle.innerText(), '+1'); // One oversized series, no whole key fits.
assert.equal(await toggle.getByRole('button').count(), 0);
```

- [x] **Step 6.** In app.js and app.css derive decorative keys from plotted entries and fit whole names, count and chevron inside the existing button. Refit on redraw and resize. Avoid orphan observers on replaced nodes. Keep statistics, isolation, Show all series, focus, no-script and no-data behavior. Use the same row highlight for statistics and the summary control.
- [x] **Step 7.** Rebuild. Run go test ./internal/web/server and node --test internal/web/server/testdata/{graph_categories,compact_axis_toggle,metric_table,dynamic_history,empty_chart_panels,chart_tab}.cjs. Expect green including no new network activity. Check guidance and changed asset keys. Leave the diff for review.

## Task 4: Table details

**Scope** 6.1–6.2. The controller completes 6.3 after review. Keep VERSION at 0.13.0.

**Files** S/templates/{dashboard,agents}.tmpl, S/assets/{app.css,table.js,app.js,panel-description.js} as needed, S/table_test.go, S/testdata/metric_table.cjs, affected asset and description assertions, docs/{dashboard,charts}.md and directly affected guidance.

**Interfaces** Reuse .panel-description-button, .panel-description-popup and .table-cutoff time. Use the displayed .table-window data-to as the source of truth. Retain existing header controls and row history.

- [x] **Step 1.** Add failing table-driven Go and browser assertions for one circled i with or without configured text, dashboard and standalone, local time and exact instant, keyboard or touch, a pending replacement and the new cutoff. Run go test ./internal/web/server -run Table and focused node --test cases in S/testdata/metric_table.cjs against the previous binary. Confirm they expose the old header.

```js
assert.equal(await table.locator('.table-cutoff:visible').count(), 0);
await table.locator('.panel-description-button').focus();
const popup = table.locator('.panel-description-popup');
assert.equal(await popup.locator('.table-cutoff time').getAttribute('datetime'),
  await table.locator('.table-window').getAttribute('data-to'));
```

- [x] **Step 2.** Implement Details per design.md. Replace the inline clock and timestamp with the first line of the existing information popover for all table ranges. Keep only a bold As of label and normal local cutoff with UTC offset on that line. Preserve precise title and datetime, plain multiline text below, accessibility, focus, pinning and narrow layout. Keep a server-rendered cutoff accessible without scripting. When a snapshot clears, suppress its stale time immediately and any empty popup. Preserve chart behavior and source isolation.
- [x] **Step 3.** Update cache keys for changed assets in both templates where shared. Update operator guidance and only affected assertions. Rebuild and run go test ./internal/web/server plus node --test on S/testdata/metric_table.cjs and affected description fixtures. Confirm no additional requests or regressions and leave changes unstaged for independent review.

## Task 5: Integrate the approved A5 chart artwork

- [x] **Step 1.** Update shared heading, icon, cache and interaction tests in S/server_test.go, S/directory_render_test.go and the affected browser fixtures in S/testdata. Run the focused Go and browser tests against the previous build. Confirm the old artwork and markup fail. Check the repository heading and export set against the approved files.
- [x] **Step 2.** Replace logo/yama.svg and logo/favicon.svg. Use one native image in S/templates/load-button.tmpl. Update the icon key in S/assets.go and both page templates, refresh changed stylesheet keys and size the image in S/assets/app.css and S/assets/agents.css. Keep the home link, full accessible name, focus, hover, titles and narrow layout. Rebuild and verify the tests pass.
- [x] **Step 3.** Update README.md, docs/dashboard.md, logo/README.md and logo/embed.go. Use the approved light and dark repository SVGs and replace obsolete exports in logo/ and logo/png/. Confirm both themes select the expected source at 256 px, file references resolve, and the new exports match the approved assets.
- [x] **Step 4.** Inspect the rebuilt directory, dashboard, standalone chart and table at desktop and phone sizes. Repeat apply checks and independent task and full-change reviews. Keep the work active in main for maintainer inspection.

## Apply completion

- [x] **Check the built product.** Run make build, make check-version, make lint and make test, then the complete browser list in docs/development.md. Inspect the two approved pages and standalone states against the reference. Resolve regressions and record any gaps.
- [x] **Check the change.** Run openspec schema validate superpowers-bridge and openspec validate --all --strict. Check scoped tracked, cached and new-file whitespace. Require clean results and independent full-diff review before handoff.
- [x] **Hand off.** Keep the change active, unstaged and uncommitted. Report checks and limitations. Stop for manual review after apply. Repeat affected checks after edits and make check-version before any later authorized archive.
