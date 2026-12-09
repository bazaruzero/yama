# Graph Transparency Implementation Plan

> Use Superpowers subagent-driven-development, test-driven development and independent review. Steps use checkboxes for tracking. The operator will review the working change before the closing commit.

**Goal** Add a graph-level percentage for the opacity of plotted colors in `yama-web`.

**Architecture** Validate the setting at startup and attach it to the stable panel section. The existing SVG marks inherit the configured paint through CSS in both server and browser renderings.

**Tech stack** Go 1.27.1, yaml.v3, Go templates, embedded CSS and SVG, Chromium.

**Spec** See [design](design.md), [ui-config](specs/ui-config/spec.md), and [web-dashboard](specs/web-dashboard/spec.md).

## Global Constraints

- Keep the work in `ui-enhancements-p3` and use English throughout the repository. Use the current local checkouts and toolchain.
- `transparency` is optional and accepts YAML integers 0 through 100 inclusive on named or family graphs.
- Plot opacity covers line strokes, gradient fills, solid fills and sample marks. At 100, line gradient peaks are 18% for one visible series and 9% for several. Axes and inspection retain their normal presentation.
- Existing graph files continue to load. The example and docs ship with the frontend change.

## Review Focus

- Explicit zero and omission use different rendering behavior on both routes.
- Type coercion and misplaced fields produce useful startup errors.
- Inspection respects the configured bar paint and preserves current hover paint on ordinary columns.
- Dynamic sample markers and named stack layers inherit the setting after local redraw.
- The gradient changes proportionally when a line is hidden and remains light at full color.

### Task 1. Parse the optional percentage

**Files** `internal/web/config/config_test.go` and `internal/web/config/config.go`.

**Produces** `config.Graph.Transparency *int`. A nil pointer means omission.

- [x] In `TestLoadGraphsTransparency`, load a scalar named graph with omitted opacity or explicit 0, a metric list with opacity 50, and a family graph with opacity 100. Verify different graphs store independent values. Test a YAML integer alias in line with `column_chart`.
- [x] In `TestLoadGraphsTransparencyRejections`, require the file, graph and field in errors for a negative number, 101, a very large integer, a fractional scalar, a quoted integer, a Boolean, null, a collection, and a metric entry containing `transparency`.
- [x] Run the new cases against the original loader and observe its rejection of valid values. Assertions can inspect the loaded graph after a successful parse.
- [x] Decode the new YAML node in `graphDefinition.graph()` using a presence check, scalar integer tag check, and inclusive bounds. Follow the neighboring alias and error handling.
- [x] Run `go test ./internal/web/config -count=1` and review the config diff.

### Task 2. Render the panel-level setting

**Files** `internal/web/server/templates/dashboard.tmpl`, `internal/web/server/assets/app.css`, `internal/web/server/server_test.go`, `internal/web/server/testdata/dynamic_fixture.cjs`, and `internal/web/server/testdata/graph_transparency.cjs`.

**Consumes** `config.Graph.Transparency *int` on the current panel.

- [x] Extend the existing loopback fixture to allow test-supplied graph YAML. Exercise default and 100% adjacent columns with a palette color and a `color_hex` override. Verify the omission case is 70% at rest and 100% while inspected. Verify the explicit case is 100% in both states. Check a 50% named stack through local zoom and verify its paint stays at 50% on hover.
- [x] In the same browser suite, exercise dynamic area layers, dynamic column segments and sample marks, using fixture snapshots with positive readings and a recorded zero. At zero, verify the marks' effective opacity, crosshair and tooltip values. Check 50% on a second dynamic area. Exercise dynamic selection through the local renderer.
- [x] Cover two named lines at 50% and one remaining visible line after a selection change. Verify the stroke opacity and gradient peaks of 4.5% and 9% respectively. Check the selected line after local zoom. Check a 100% line uses a light gradient. Open the standalone panel and refresh its body to check persistent opacity.
- [x] Build `yama-web` with Task 1 in place and run `node --test internal/web/server/testdata/graph_transparency.cjs`. Verify the server starts and the new opacity assertions fail against the existing paint.
- [x] In the shared panel section, use `with .Graph.Transparency` to emit a presence attribute and a CSS custom property `--plot-opacity` with the number divided by 100. Scope CSS to the painted series classes and update the inspected column rule to use the property with a fallback of 1. Version the CSS reference and update the existing asset assertion.
- [x] Rebuild and rerun the browser cases. Run `go test ./internal/web/server -count=1` and review the integration diff.

### Task 3. Finish documentation and prepare operator review

**Files** `README.md`, `configs/graphs.yaml.example`, and this change's OpenSpec artifacts.

**Consumes** The startup and rendering behavior from Tasks 1 and 2.

- [x] Extend the graph field table and example comments to describe panel scope, integer range, omitted appearance, color, dynamic families, and the light line gradient. Keep the first runnable panel usable with the example metrics.
- [x] Run `make lint`, `make test`, build `yama-web`, run the Chromium regression suite, and run `openspec validate --all --strict`. Check the integrated diff against both deltas.
- [x] Start a separate loopback preview with synthetic readings and provide the configuration and URL for operator review. Track results in `tasks.md`.
