## Why

A DBA can assign useful colors to named series, but each chart type currently uses a fixed opacity. A panel-level setting lets the operator tune the intensity of the plotted data while keeping each series recognizable by its existing color.

## What Changes

- Add optional graph-level `transparency` to `graphs.yaml`. Accept a YAML integer from `0` for fully transparent to `100` for full color.
- Apply the setting to named and dynamic charts. Scale the light fill under a named line along with its stroke. At `0`, the panel still exposes its readings in the legend and tooltip.
- Continue to use the current appearance for configurations that omit the field. Document the scale and its interaction with `color_hex` and `column_chart`.

## Capabilities

### Modified Capabilities

- `ui-config` extends **Graphs configuration file** with the optional field and startup validation.
- `web-dashboard` extends **Chart presentation and inspection** with per-graph opacity in the dashboard and standalone view.

## Impact

The change affects the `yama-web` graph loader, panel styles, tests, README and example graph configuration. Existing YAML files load as written.

## Non-goals

A browser opacity control or a per-series opacity setting would require a separate change.
