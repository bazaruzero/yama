# Named metric series colors implementation plan

**Goal** Let an operator assign a hexadecimal color to an individual named series within a graph.

**Architecture** The loader preserves the existing ordered series names and returns keyed color overrides. Go resolves a color per series and includes it in local zoom metadata for the browser.

**Spec** Read `design.md` and both delta specs in this change directory.

## Global constraints

- Use Go 1.27.1 and the existing YAML and embedded browser assets.
- Work on `ui-enhancements-p3`. Keep the change available for operator testing before committing or archiving.
- Keep repository text in English. Use red and green test runs for each behavior change.

## Task 1. Load colors

**Files** `internal/web/config/config.go` and `internal/web/config/config_test.go`.

**Output** `Graph.Metric` keeps its current type and order. `Graph.MetricColors map[string]string` contains only explicitly supplied overrides by exact series name.

- [x] Add a test that loads a scalar `active_sessions` with `"#3EA31C"` and a list with a colored `db_stats.commits` object and a plain `db_stats.rollbacks` string. Check order, lowercase hex, a one-object list, and an object with only a name.
- [x] Add invalid cases for null, non-string and malformed colors, a top-level color on `family` or any list, empty object names, unknown and duplicate object fields, and duplicate names across string and object forms. Check the file, graph, and affected field or entry.
- [x] Run `go test ./internal/web/config -run TestLoadGraphs` and confirm the new inputs fail against the old loader.
- [x] Extend graph loading and check exact overrides through `Graph.MetricColors`. Rerun `go test ./internal/web/config` and verify the full loader suite passes.

## Task 2. Use colors on server-rendered charts

**Files** `internal/web/server/zoom_test.go`, `internal/web/server/server.go`, `internal/web/chart/chart.go`, and `internal/web/chart/zoom.go`.

**Interface** `chart.Series.ColorHex string` contains the override or an empty string. The zoom payload adds the effective `color` string to each series.

- [x] Add a server test using real graph YAML. Check a line and its gradient, separate column fills, legend markers, and the JSON colors. Verify that a second series without an override retains `#3f72af` when the first series is overridden, hidden, or empty. Include different colors for the same series in two graphs and a focused chart response.
- [x] Run the new server test and observe the missing overrides. Resolve and apply the color across these outputs, then run `go test ./internal/web/chart ./internal/web/server`.

## Task 3. Preserve colors in the browser

**Files** `internal/web/server/assets/zoom.js`, `internal/web/server/templates/dashboard.tmpl`, and `internal/web/server/testdata/reuse_samples_on_zoom.cjs`.

- [x] Exercise a colored series and an uncolored neighbor in the zoom fixture. Assert against the plot, legend, and hovered tooltip after a local redraw and a fetched redraw. With malformed or omitted color metadata, assert that the zoom fetches the selected bounds.
- [x] Run the new Chromium checks against the Go changes before editing `zoom.js`. Confirm the redraw still uses the old browser palette.
- [x] Check the hex format during zoom data loading. Carry the effective color into the local series and use it in both chart modes and the legend. Remove the duplicate browser palette, refresh the asset URL, and rerun the Chromium suite.

## Task 4. Document and prepare review

- [x] Add scalar and mixed list examples to `README.md` and `configs/graphs.yaml.example`. Explain quoting, per-graph scope, palette fallback, and family graph validation.
- [x] Run `make lint`, `make test`, and `openspec validate --all --strict`. Compare the rendered example with the two delta specs and prepare a loopback preview for operator testing.
