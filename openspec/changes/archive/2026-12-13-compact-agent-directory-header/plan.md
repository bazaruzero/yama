# Compact directory header implementation plan

> Use Superpowers subagent-driven development with test-driven development and independent reviews.

**Goal** Put all normal desktop directory controls in a single horizontal row beside the YAMA identity. Remove the next-check countdown and the separate agent and group total. Keep Last check under Web UI.

**Architecture** Update the existing embedded directory template, CSS and JavaScript. Use one responsive header and retain the existing native controls and disclosure behavior.

**Tech stack** Go templates, browser CSS and JavaScript, Node, Playwright and Chrome.

**Spec** [Directory requirements](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

- Work in the existing main checkout by explicit operator request. English only. No staging, commits, archive, dependencies, publication, preview or service changes by the implementer. The controller owns README.md, all OpenSpec files and the preview.
- Only the root directory changes. Leave the dashboard and charts, shared styles, database access, configuration and backend behavior untouched. Keep all remaining controls and their accessible names, including search clear and Clear filters. Preserve the independent manual and scheduled checks, same-origin URLs, six browser workers, hidden-page and navigation behavior.
- The baseline for red tests is bin/yama-web.exe. Build a separate bin/yama-web-directory-tests.exe with Go in Debian WSL. Run Chrome and Node tests in PowerShell.

## Review Focus

- At the operator's desktop size (1500 CSS pixels with 125% display scaling) and 1920px, keep the logo at 68px tall. Put the Agents title, Web UI address and Last check in one compact column immediately beside the logo. Follow with a flexible search, Environment, Group, All / UP / DOWN with counts, Expand all and Refresh on one centerline. Retain the current artwork, warm theme, readable labels, icons, focus cues and clear spacing. Keep the first group 12px after the header.
- Keep regular controls within the logo's vertical band where feasible at 1280px, using two compact rows beside the logo when necessary. Wrap gracefully on tablets and phones. Verify readable Web UI, narrow sorting, long names, busy states and up to 100 agents. Avoid clipping the default choices, search hint or action labels.

### Task 1: Consolidate the directory controls and remove the countdown

**Files** Modify internal/web/server/templates/agents.tmpl, internal/web/server/assets/agents.css, internal/web/server/assets/agents.js and internal/web/server/testdata/agent_directory.cjs. Include internal/web/server/directory_render_test.go only for focused server-rendering checks if helpful.

- [x] Red. Add deterministic Chrome checks on the previous build for a wide single-row toolbar, Last check below the Web UI address, adjacent results and no countdown or total. Replace the old countdown wait with observable completion. Use a controlled typical hostname for geometry to avoid dependence on the test machine. Verify the expected failures with `node --test --test-concurrency=1 --test-name-pattern='directory header|fast result' internal/web/server/testdata/agent_directory.cjs` or the matching new names.
- [x] Green. Reuse the controls in a single header and style the regular and responsive layouts. Remove the timer graphic, next-check text, obsolete total and related work. Maintain per-group and status counts, both filter reset actions and the empty state. Use the existing deadline and schedule the remaining time without one-second ticks, e.g. `setTimeout(schedule, Math.min(remaining, 2147483647))`. Keep the completion timestamp stable during a pass. Version the directory CSS and JS together. Build with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o bin/yama-web-directory-tests.exe ./cmd/yama-web` and rerun the failing tests.
- [x] Refactor and verify. Include narrow and wide layout, active filters, disclosure and refresh cases. Run `go test ./internal/web/server` and `node --test --test-concurrency=1 internal/web/server/testdata/agent_directory.cjs`. Report red and green evidence, including any unexpected results.

### Delivery checks

- [x] Update README.md, run make lint test build, exercise the simulated directory on desktop and phone and check the adjacent agent pages.
- [x] Complete task and final reviews. Validate OpenSpec strictly and show the review build. Pause at Apply until the operator explicitly authorizes archive and one commit.
