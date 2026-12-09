# Graph Thresholds Implementation Plan

> Use Superpowers subagent-driven development, test-driven development and independent review. The closing commit follows operator review.

**Goal** Add optional horizontal threshold lines with on-demand details on any `yama-web` chart.

**Architecture** Parse the graph's threshold list at startup and pass it to both SVG render paths. Use the same Y axis for measurements and reference lines. The chart tooltip can show a threshold alongside the current sample readings.

**Tech stack** Go 1.27, yaml.v3, Go templates, embedded JavaScript and CSS, SVG and Chromium.

**Spec** See [design](design.md), [ui-config](specs/ui-config/spec.md), and [web-dashboard](specs/web-dashboard/spec.md).

## Global Constraints

- Work in `ui-enhancements-p3` and write repository content in English.
- Read thresholds from `graphs.yaml` for either `metric` or `family`. Each value is a finite YAML number in the plotted units.
- Keep validation local to startup and render with embedded assets. The feature is scoped to `yama-web`.
- Use the full plot width and show threshold captions only on inspection. Respect the plot's existing navigation and the measurement-only summaries.
- Leave archive and commit actions for after the operator has tested the build.

## Review Focus

- The validator rejects explicit null and numeric strings while keeping zero, negative values, fractions and YAML aliases.
- Quiet or zero-only intervals keep the configured lines and avoid counting thresholds in summary statistics.
- Named and dynamic stacks compare aggregate heights and continue applying data opacity independently.
- Coincident threshold and sample inspection stays usable and drag zoom still responds at the line.
- Focus and label placement survive narrow or resized chart views and live panel replacements.

### Task 1. Parse per-graph thresholds

**Files** `internal/web/config/config.go`, `internal/web/config/thresholds.go`, `internal/web/config/thresholds_test.go`.

**Produces** `config.Graph.Thresholds []config.Threshold`. Each `Threshold` has `Value float64`, `Label string`, `ColorHex string` and `LineStyle string`, with snake_case YAML and JSON tags. A successful parse fills the default color `#6B7280` and style `dashed`. Trim surrounding label whitespace to recognize blank labels.

- [x] In `TestLoadGraphThresholds`, load two thresholds at 80 and 95, a separate family with minimal negative, zero and fractional levels, and panels with no or empty lists. Assert individual entries, defaults and alias resolution.
- [x] In `TestLoadGraphThresholdErrors`, exercise null, wrong list and entry kinds or tags, missing value, string and Boolean values, NaN and infinities, malformed color or style, unexpected and duplicate entry fields, and thresholds inside a metric entry. Assert file, graph, entry index and field in diagnostics where applicable.
- [x] Run `go test ./internal/web/config -run 'TestLoadGraphThreshold' -count=1` against the original parser and observe its rejection of valid settings. Implement strict YAML node validation using the existing color checker and the preceding graph's error context.
- [x] Run `go test ./internal/web/config -count=1` and inspect the configuration diff.

### Task 2. Render thresholds in each plot

**Files** `internal/web/chart/chart.go`, `internal/web/chart/axes.go`, `internal/web/chart/stacked_svg.go`, a focused chart test file, `internal/web/server/server.go`, `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/{app,zoom,stacked}.js`, and `internal/web/server/testdata/graph_thresholds.cjs`.

**Consumes** `config.Graph.Thresholds`. **Produces** `chart.Options.Thresholds []config.Threshold`, a `g.threshold-lines` group of horizontal `line.threshold-line` elements with `data-threshold-caption`, and a stable `script.graph-thresholds[type="application/json"]` in each configured panel. Each line provides an accessible name and a keyboard focus target. The lines leave pointer hit testing to the chart. The dash pattern uses seven-pixel dashes and five-pixel gaps.

- [x] Before implementation, test the plotted span, common-scale placement, rounded data bounds, and measurement-only statistics using one threshold above the range and one negative fractional value. Include zero-only data and a chart with an empty range. Run the focused Go tests and observe the missing chart behavior.
- [x] Extend chart options and centralize including threshold extrema before fitting the axis. Use the existing fit for very long tick labels. Emit the threshold SVG group and use that geometry in line, column and stacked renders.
- [x] In the threshold browser suite, use the existing loopback agent fixture to assert that an 80 and a 95 line remain at their values over a quiet zoom, a negative threshold stays below zero on columns, and a dynamic stack redraw preserves levels and colors at zero data opacity. Check both dashboard and standalone, including fetched output and client geometry. Observe the browser test failing before connecting the graph config to all renderers.
- [x] Pass the validated list through server chart options and via escaped panel JSON to local renderers. Include the group within the existing standalone plot transform. Keep the ordinary axis, legend and no-data paths for panels without thresholds. Run the focused Go packages and browser tests.

### Task 3. Inspect threshold details on demand

**Files** `internal/web/server/assets/app.js`, `internal/web/server/assets/app.css`, `internal/web/server/templates/dashboard.tmpl`, browser tests from Task 2 and existing asset-version assertions.

**Consumes** The threshold SVG group. **Produces** `.threshold-details` inside the panel's existing tooltip. At rest it is hidden. Show plain text such as `Warning · 80` or `-0.25`.

- [x] Write Chromium checks for a dashed gap and a line that intersects a sample. Exercise hover near the right edge, unlabeled values, pointer departure, focus and Escape, touch and outside dismissal, and a drag that begins on the line. Check that threshold captions are absent from the resting layout. Run against Task 2's binary and observe the missing inspection behavior.
- [x] Identify the closest threshold within a small vertical tolerance in screen pixels, using the active plot transform. Show coincident entries together. Reuse tooltip positioning and handle pointer, focus, touch and refresh so sample inspection and drag remain available. Keep text inside the viewport at the narrow layout width.
- [x] Rebuild and rerun the threshold suite and the existing chart browser checks. Verify the template advertises updated asset versions.

### Task 4. Document and prepare operator review

**Files** `README.md`, `configs/graphs.yaml.example`, and this change's verification artifacts. Put review binaries, loopback configuration and synthetic data outside the repository.

- [x] Add a graph-field reference and examples using existing optional metrics. Verify the example with the built config loader.
- [x] Run `make lint`, uncached `make test`, a static `yama-web` build, relevant Chromium checks and `openspec validate --all --strict`. Check the integrated diff against both deltas and record the runs.
- [x] Provide an actual `yama-web` preview using synthetic connection utilization and a build for testing against the operator's WSL setup.
