# Deployment Header Implementation Plan

> Use superpowers:subagent-driven-development to execute the tasks and superpowers:test-driven-development for the behavior changes.

**Goal** Give the verified PostgreSQL endpoint first place in both headers and show the port accepted by the Web UI process.

**Architecture** Read the bound port from the HTTP request's local TCP address. Use the existing header description list and embedded stylesheet for both views.

**Tech stack** Go 1.27.1, HTML templates, CSS Grid, and the existing Playwright fixtures.

**Spec** [Deployment context requirement](specs/web-dashboard/spec.md) and [technical design](design.md).

## Global Constraints

- Implement directly on `main`. There is one final commit after operator review and archival.
- Keep the existing configuration schema, agent API, and source verification flow. Serve embedded assets and use existing dependencies.
- Write all project text in English. Use the checked-in stylesheet and the existing warm palette.

## Review Focus

- Proxy-facing host and port can differ from the local TCP address. Cover this and an OS-assigned port in the Go HTTP test.
- An agent discovery outage must show `Unavailable` in the primary position. Test initial discovery failure followed by recovery.
- A long address may wrap onto multiple lines. Check the whole selectable address and page width at 320 CSS pixels.
- Extra header height competes with the standalone legend. Reuse the existing desktop viewport cases.

## Task 1. Render the bound Web UI endpoint

**Files** `internal/web/server/source_context_test.go`, `internal/web/server/server.go`, `internal/web/server/templates/dashboard.tmpl`.

- [x] Strengthen `TestSourceHeaderRoles` using the existing loopback HTTP fixture. Expect the exact process hostname joined to the port of the real test listener in both routes. Give the standalone request a proxy Host and forwarded port `443`. Keep the configured agent and escaped IPv6 source checks.
- [x] Run `go test ./internal/web/server -run '^TestSourceHeaderRoles$' -count=1`. Confirm that the Web UI destination lacks its port in both responses.
- [x] Update `renderDashboard` to format the observed `*net.TCPAddr` port with `agent.FormatEndpoint`. Pass the result as `dashboardView.WebEndpoint` and render it in the shared template. Reuse the process hostname when a direct handler invocation has no TCP address.
- [x] Repeat the focused Go test, then run `go test ./internal/web/server` and build `./cmd/yama-web`.

## Task 2. Render variant 3

**Files** `internal/web/server/testdata/source_history.cjs`, `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/app.css`, `internal/web/server/source_context_test.go`, and `internal/web/server/server_test.go`.

- [x] In `source_history.cjs`, verify both views show Metrics source first and left of the aligned Web UI and Agent rows at desktop width. Strengthen the 320 px native link fixture to verify stacked order and selectable wrapped IPv6 text. Check the primary `Unavailable` state and recovery of the verified address.
- [x] Run the modified browser tests against the baseline `yama-web` binary. Confirm that the old layout lacks source priority.
- [x] Render the source first in the description list with its decorative icon and `#metrics-source` value. Style the source as the wider tinted section and the two service addresses as aligned rows. Stack the three groups at 640 px and below with compact padding and wrap long values. Fit the timezone beside the date inputs for the existing short-desktop dense-legend case. Update the stylesheet version in the template and the same-origin asset test. Bind the Go assertions to the text in each labeled row.
- [x] Rebuild `yama-web`. Run the focused Go header test and `node --test internal/web/server/testdata/source_history.cjs internal/web/server/testdata/chart_tab.cjs` against that binary. Inspect wide and narrow screenshots from the running build.

## Task 3. Document and verify Apply

**Files** `README.md`, `configs/webui.yaml.example`, and this change's task and plan checklists.

- [x] Document where the endpoints appear and show which Web UI port the panel reports through a reverse proxy. Describe `ui.listen` as the address bound by `yama-web` in the example.
- [x] Run `make lint`, `make test`, `make build`, `openspec validate --all --strict`, and `git diff --check`. Confirm all Apply tasks are checked and hand the working changes to the operator for review.
