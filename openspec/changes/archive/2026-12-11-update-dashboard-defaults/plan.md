# Dashboard Defaults Implementation Plan

> **For agentic workers** — Use superpowers:subagent-driven-development and superpowers:test-driven-development in the existing `main` checkout.

**Goal** — Open the WebUI at **Last 15m** and poll every **5s** when the operator has supplied neither choice.

**Architecture** — The server resolves rolling ranges in `ranges.go` and the omitted interval in `config.go`. Retain the existing browser timer, URL state, and configuration precedence.

**Tech stack** — Go 1.27, HTML templates, existing Node.js and Playwright test fixtures.

**Spec** — `openspec/changes/update-dashboard-defaults/specs/{web-dashboard,ui-config}/spec.md` and `design.md` in the same change directory.

## Global Constraints

- Work in `main` and stage no files. One commit follows operator review and OpenSpec archive.
- Preserve valid URL selections, including `1h`, `10s`, and `off`. A valid positive YAML interval wins over the built-in default.
- Keep the change in `yama-web`. Use the existing dependencies and embedded assets.

## Review Focus

- A duplicate or malformed dashboard range must fall back to 15 minutes.
- A panel refresh URL must still request one hour when an explicit hour applies.
- A standalone link must preserve a valid one-hour window and cadence.
- A config-supplied cadence must still apply for an invalid URL cadence.
- The initial browser timer must use the resolved five-second cadence and advance rolling bounds.

## Task 1 — Initial dashboard settings

The same range and cadence apply in `renderDashboard` for dashboard and standalone pages. Panel fragments call `dashboardRange(q url.Values) timeRange` and inherit the effective dashboard range unless overridden.

- [x] **Write the Go tests.** In `internal/web/config/config_test.go`, make `TestLoadSystemDefaults` expect `5*time.Second` for an omitted interval. In `internal/web/server/ranges_test.go` and `range_controls_test.go`, assert an omitted or malformed global selection gives 15 minutes and the selected value is `15m`. Assert that a panel refresh URL carries `range=1h` for an explicit global or panel-specific hour, and that fetching the URL retrieves a full hour. Fixed-range tests retain their current expectations.
- [x] **Write the browser checks.** In `internal/web/server/testdata/source_history.cjs`, omit the explicit fixture interval and verify **Last 15m**, **5s**, and a 15-minute rolling request on initial load and at the next scheduled refresh. Use the existing Playwright page clock and check the new bounds advance. In `chart_tab.cjs`, keep the configured 10-second fixture and exercise invalid URL fallback plus an explicit one-hour URL through refresh, reload, and standalone navigation. Set explicit presets in existing tests that need a particular window for other behavior. Keep the no-data tests aligned with the effective window.
- [x] **Run RED.** Run `go test ./internal/web/config ./internal/web/server -run 'TestLoadSystemDefaults|TestPanelRequestBounds|TestDashboardRangeControls|Test.*Hour'` in WSL. Build a temporary `yama-web.exe` outside `bin` and run the focused browser tests against it. Expect the old hour and ten-second defaults to fail the new assertions.
- [x] **Implement the defaults.** Set `defaultRefreshInterval` to `5 * time.Second` in `internal/web/config/config.go`. In `internal/web/server/ranges.go` use a shared `defaultRangePreset = "15m"` in `dashboardRange` and `timeRange.panelURL`. Keep the existing duration parsing, explicit preset labels, and YAML validation.
- [x] **Run GREEN.** Run both Go web packages. Rebuild the temporary browser fixture executable and rerun the browser checks. Verify the exact rolling duration, refreshed bounds, and the original explicit selections.
- [x] **Align the docs and bundled configs.** Set both `configs/webui.yaml.example` and `sandbox/webui.yaml` to `5s`. Update the frontend defaults table, dashboard range and refresh descriptions in `README.md`. Explicit config values keep their precedence.
- [x] **Verify the Apply handoff.** Run `make lint`, `make test`, and the browser suites `source_history.cjs`, `chart_tab.cjs`, `date_time_picker.cjs`, and `reuse_samples_on_zoom.cjs` serially. Validate the OpenSpec change. Record evidence and hand off the working tree for operator review.
