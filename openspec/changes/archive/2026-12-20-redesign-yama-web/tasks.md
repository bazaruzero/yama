## 1. Establish the version and shared frame

- [x] 1.1 Confirm `git show HEAD:VERSION` is 0.12.0 and the active proposal declares minor. Update `VERSION` once to 0.13.0 early in apply, before the first full suite. Verify with `make check-version`.
- [x] 1.2 Add table-driven page cases in `internal/web/server/server_test.go` and busy-state cases in `internal/web/server/refresh_test.go`. Verify they fail on the old heading and text Refresh action, covering the home link, asset routes, accessible names, independent loading and reduced motion.
- [x] 1.3 Implement the shared Copper heading, neutral actions and focus styles in `internal/web/server/templates/agents.tmpl`, `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/templates/load-button.tmpl` and `internal/web/server/assets/app.css`. Verify the cases in 1.2 pass and the embedded artwork and favicon remain available.

## 2. Make Agents readable at scale

- [x] 2.1 Extend table-driven tests in `internal/web/server/directory_render_test.go` and `internal/web/server/testdata/agent_directory.cjs` for a single heading row, simplified controls, counts and 100–500 agents. Verify failures on the old layout and retain default collapse, filtering, sorting, focus, mobile and script-free checks.
- [x] 2.2 Update `internal/web/server/templates/agents.tmpl`, `internal/web/server/assets/agents.css` and `internal/web/server/assets/agents.js` to render the compact header and enhance native groups. Remove status presets and subtotals. Verify 2.1 passes, including clear actions and keyboard navigation through refresh.
- [x] 2.3 Add table-driven status and remembered-source cases to `internal/web/server/directory_render_test.go` and browser interactions to `internal/web/server/testdata/agent_directory.cjs`. Verify the current markup fails the icon and time hint checks for Checking, UP, DOWN, recovery and restart.
- [x] 2.4 Implement labeled status icons and the verification time hint in `internal/web/server/templates/agents.tmpl`, `internal/web/server/assets/agents.js` and `internal/web/server/assets/agents.css`. Verify 2.3 passes using keyboard, pointer and touch, with no accidental navigation, extra checks or history reads.

## 3. Keep identity, time and navigation together

- [x] 3.1 Extend table-driven cases in `internal/web/server/source_context_test.go` and `internal/web/server/testdata/source_history.cjs` for Inline identity, selectable details, long and unavailable addresses, dismissal and focus. Verify the existing heading fails the new assertions while source pinning and blocking still work.
- [x] 3.2 Implement the responsive identity and connection details in `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/app.css` and `internal/web/server/assets/app.js`. Verify 3.1 passes, including IPv6, zoom, banner transitions and Last updated.
- [x] 3.3 Add table-driven cases in `internal/web/server/range_controls_test.go` and `internal/web/server/refresh_test.go` with browser coverage in `internal/web/server/testdata/date_time_picker.cjs`. Verify the old labels and spacing fail and retain checks for precision, draft handling, validation and polling.
- [x] 3.4 Compact the two selectors and panel ranges in `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/app.js` and `internal/web/server/assets/app.css`. Verify 3.3 passes, including distinct accessible names, centered Custom choices where supported and unchanged URLs.
- [x] 3.5 Add table-driven return-link tests in `internal/web/server/chart_view_test.go` and browser cases in `internal/web/server/testdata/chart_tab.cjs` and `internal/web/server/testdata/metric_table.cjs`. Verify failure for the missing link and cover native navigation, applied state, exact bounds, Reset and blocked sources.
- [x] 3.6 Implement the focused Dashboard link in `internal/web/server/chart_view.go`, `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.js`. Verify 3.5 passes after local and fetched changes, with panel overrides confined to the selected panel and the original tab unchanged.

## 4. Present the readings

- [x] 4.1 Extend table-driven rendering cases in `internal/web/server/server_test.go` and `internal/web/server/compact_test.go` plus `internal/web/server/testdata/graph_categories.cjs` and `internal/web/server/testdata/compact_axis_toggle.cjs`. Verify failures for the old category rows and controls, keeping lazy loads, shortcuts, axis state and Reset behavior covered.
- [x] 4.2 Apply flat category rows and responsive chart spacing in `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.css`. Verify 4.1 passes and one- and two-column charts retain descriptions, linked tabs, hover and zoom coordinates.
- [x] 4.3 Extend table-driven cases in `internal/web/server/table_test.go` and `internal/web/server/testdata/metric_table.cjs` for Rows, wrapped versions, cutoff, timestamps, status cells, sticky headings and the history drawer. Verify layout failures against the old table and keep history paging and cancellation checks.
- [x] 4.4 Apply Rows to scalar tables in `internal/web/server/templates/table.tmpl`, `internal/web/server/templates/dashboard.tmpl` and `internal/web/server/assets/app.css`. Verify 4.3 passes for short and scrolling tables, narrow screens and standalone tabs, including exact history bounds, scroll position and focus restoration.
- [x] 4.5 Add table-driven legend cases in `internal/web/server/series_test.go` and browser checks in `internal/web/server/testdata/graph_categories.cjs`, `internal/web/server/testdata/dynamic_history.cjs` and `internal/web/server/testdata/empty_chart_panels.cjs`. Verify failures for absent series keys and overflow counts while preserving selection, disclosure and standalone behavior.
- [x] 4.6 Implement the keyboard-accessible summary row and whole-key fitting in `internal/web/server/assets/app.js` and `internal/web/server/assets/app.css`. Verify 4.5 passes across redraws, resize, empty states and series changes without extra requests or focus loss.
- [x] 4.7 Add browser cases in `internal/web/server/testdata/agent_directory.cjs`, `internal/web/server/testdata/metric_table.cjs` and `internal/web/server/testdata/graph_categories.cjs` for row hover, focus and exit. Verify the cases fail if any data row uses a different highlight from Server State.
- [x] 4.8 Share the Server State highlight between `internal/web/server/assets/app.css` and `internal/web/server/assets/agents.css`. Verify 4.7 passes at wide and narrow widths, including both agent statuses, history and chart legends, without changing indicator colors.

## 5. Verify and hand off

- [x] 5.1 Update `README.md` and `docs/dashboard.md` for the operator workflow. Check `configs/webui.yaml.example` and `configs/graphs.yaml.example` for affected guidance and update it if needed. Verify examples, links, control names and unchanged configuration behavior.
- [x] 5.2 Refresh changed asset version keys in `internal/web/server/templates/agents.tmpl` and `internal/web/server/templates/dashboard.tmpl`. Run `make build` and the dashboard browser checks from `docs/development.md`. Verify the rebuilt binary against the approved layouts, including a large directory, narrow and short windows, zoom, keyboard, touch and script-free navigation.
- [x] 5.3 Run `make check-version`, `make lint`, `make test`, `openspec schema validate superpowers-bridge` and `openspec validate --all --strict`. Verify clean results, scoped whitespace checks, independent task and full-diff reviews, and unchanged diagnostics for both binaries.
- [x] 5.4 Report results, review findings and any limitations for `openspec/changes/redesign-yama-web`. Verify the change remains active, unstaged and uncommitted for maintainer review. Repeat affected checks after feedback and repeat `make check-version` before archival while the proposal is active. Wait for explicit approval before finalization.

## 6. Apply review feedback on table details

- [x] 6.1 Add failing rendering and browser cases in `internal/web/server/table_test.go` and `internal/web/server/testdata/metric_table.cjs` for a single details button, with and without description text, local cutoff precision, standalone views and snapshot changes. Confirm failures against the inline cutoff.
- [x] 6.2 Move the cutoff into the panel information popover in `internal/web/server/templates/dashboard.tmpl` and the server assets. Preserve chart descriptions, refresh, source and range behavior. Update relevant asset keys and operator guidance. Rebuild and pass the affected Go and browser suites.
- [x] 6.3 Repeat independent task and full-change review, version, build, lint, test, browser and OpenSpec checks. Leave apply open for maintainer inspection without staging, committing or archiving.

## 7. Integrate the approved A5 chart artwork

- [x] 7.1 Cover the shared heading, icon, cache keys, repository heading and exports. Check the new expectations fail on the old artwork.
- [x] 7.2 Replace the embedded logo and tab icon. Use the same accessible home link and image on the directory, dashboard and standalone views. Refresh affected cache keys. Pass the rendering and interaction tests.
- [x] 7.3 Replace old exports in `logo/`, update both README files and operator guidance, and verify the theme-specific artwork and full project name on light and dark backgrounds.
- [x] 7.4 Repeat build, version, lint, test, browser, whitespace, OpenSpec and independent task and whole-change reviews. Keep the change active, unstaged and uncommitted in main.
