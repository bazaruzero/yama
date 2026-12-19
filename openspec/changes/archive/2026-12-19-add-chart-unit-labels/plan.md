# Chart Units Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development with TDD and independent reviews. Track progress in [tasks.md](tasks.md).

**Goal** Let operators describe a chart's Y axis with a single optional label such as `%` or `calls/second`.

**Architecture** Validate graph metadata locally. Present the unit beside the existing plot on server renders and local redraws. Use the same visual rules without coupling the caption to series data or number formatting.

**Tech stack** Go, YAML, HTML templates, CSS, JavaScript, SVG, Node and Playwright.

**Spec** [Configuration delta](specs/ui-config/spec.md), [dashboard delta](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

Use the existing main checkout. Keep all repository content in English and changes unstaged. The maintainer reserves the single commit for approval after apply. No new dependencies or runtime requests. Keep logging for both binaries unchanged and use safe errors. Use loopback fixtures and temporary copies of configuration files. Never launch the shared sandbox.

## Review Focus

1. Omitted and blank units must leave the existing layout unchanged.
2. No label may be interpreted as markup or echoed in diagnostics.
3. Keep one caption outside the ticks on both chart views, including local zoom, refresh and family redraw.
4. Retain adjacent plot alignment, readable labels, usable hover and edge selection at actual screen sizes.
5. Keep the unit separate from compact numbers, legend values, rate suffixes and thresholds.

---

## Task 1. Accept an optional unit in a chart definition

**Files** `VERSION`, `internal/web/config/config.go`, `internal/web/config/config_test.go`, `internal/web/config/table_test.go`.

**Interfaces** The loader should expose `Graph.Unit` as a trimmed string. Retain the existing strict YAML and diagnostic helpers.

- [x] The controller updates `VERSION` once to 0.12.0. Verify `make check-version` during apply.
- [x] Preserve the general unknown-field test with `units: q`. Add table-driven loading tests for `unit: "%"`, `unit: "  calls/second  "`, free text, missing and blank strings. Test both metric and family charts. Verify valid input currently fails with `go test ./internal/web/config -run 'TestLoadGraphs.*Unit'` before referencing the new field in assertions.
- [x] Assert the resulting strings and add cases for null, wrong types, invalid placements and tables, including a blank table unit. Verify the diagnostics include file, graph or index and field while omitting unsafe values. Retain existing metric and threshold entry rejections.
- [x] Add a `yaml.Node` to the strict definition and a string on `Graph`. Check table incompatibility before parsing the optional string with `graphString` and `strings.TrimSpace`. Run `go build ./internal/web/config && go test ./internal/web/config` and expect a pass. Request task review.

## Task 2. Show the unit left of the Y-axis numbers

**Files** `internal/web/server/templates/{dashboard.tmpl,panelbody.tmpl}`, `internal/web/server/assets/{app.css,app.js}`, `internal/web/server/{server_test.go,zoom_test.go}`, `internal/web/server/testdata/chart_units.cjs`, `README.md`, `docs/{graphs.md,charts.md}`, `configs/graphs.yaml.example`, `sandbox/graphs.yaml`.

**Interfaces** Use `Graph.Unit` from Task 1. Reuse the panel render and local replacement paths, including `replaceLocalPanel(body, root)`. The data contract and original plot coordinates stay intact.

- [x] Add Go cases for escaped labels on charts and omission on empty and unlabeled views. Require fresh asset revisions. Run `go test ./internal/web/server -run 'Unit|Asset|ChartScriptOrder'` and confirm red.
- [x] Add browser cases using the existing local fixture. Compare unit and tick bounds in dashboard and standalone charts. Exercise normal and compact ticks, named and family charts, zoom, refresh, a narrow viewport, long text and absence. Verify missing labels using `node --test internal/web/server/testdata/chart_units.cjs` with the binary from Task 1.
- [x] Render a bounded vertical text column beside each labeled plot only. Use escaped template text and clone the same label for local redraws. Preserve chart heights, legend widths and the focused layout. Refresh the changed asset URLs. Rebuild yama-web and rerun the browser cases and `go test ./internal/web/server`. Expect green.
- [x] Explain YAML, blank labels, display-only behavior and version support in guides and examples. In `sandbox/graphs.yaml`, use the title Connection Utilization with `unit: "%"` and set `unit: "tx/sec"` on Transaction Rate. Verify startup with temporary copies and obtain independent task review.

## Integrated acceptance

- [x] Run `make build`, `make check-version`, `make lint`, `make test` and all [browser checks](../../../docs/development.md#dashboard-browser-checks) on rebuilt assets. Expect green.
- [x] Validate the bridge schema and all OpenSpec changes strictly. Check English text and Git whitespace including new files. Review the entire diff independently and resolve findings.
- [x] Hand off the active change unstaged. Reserve verification, retrospective, spec sync, archive and the single local commit for explicit approval. Repeat `make check-version` after feedback and before archival.
