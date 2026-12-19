## Why

DBAs need to see when PostgreSQL waits exchange load, even when the total stays flat. Current family areas move every band at a shared step on membership changes. Nearly identical colors hide transitions. Named series cannot currently share an area chart.

## What Changes

- Allow a named stacked area with optional rates. Retain existing chart defaults and column precedence.
- Order areas by YAML or by family priority followed by exact key. Connect cumulative boundaries linearly and taper to successful empty results.
- Give areas full default opacity and use contrasting, stable family colors for all three dynamic modes. Separate conflicting stacked neighbors at their shared boundary.
- Add a centered, width-aware moving mean for areas with configurable smoothing_px. Display both readings and configure both sandbox wait panels.
- Allow family areas to inherit named category order and contrasting shades and to average missing members as display-only zeros in a common window.
- Update the operator guide, configuration examples and coverage of server and local zoom.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` extends the existing chart rules with named areas, family priorities, inherited groups and optional smoothing settings.
- `web-dashboard` changes area rendering and inspection, extends named series support and adds family color continuity, inherited shades and common-window inspection.

## Impact

Version impact: minor

The shared version moves from 0.9.0 to 0.10.0. Existing files remain valid. Areas use an 11 CSS pixel smoothing target by default. Rendered colors and default area geometry change. Set smoothing_px to zero on an area to keep the unsmoothed profile. HTTP routes, public JSON, CLI, storage, metric semantics and existing agent requirements are unchanged. No dependency or new service is required. Both binaries retain their logging behavior, levels, safe context, grouping and recovery. Errors use existing startup and panel handling.

## Non-goals

No collection, storage, agent API, failure inference, family rate, threshold semantics or column order changes. No automatic recoloring of named series.
