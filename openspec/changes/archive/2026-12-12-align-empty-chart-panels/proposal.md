## Why

A DBA comparing neighboring panels loses the reference time axis when one graph has no readings. The short placeholder and missing single-series legend also shift the next row as results arrive. All states need predictable geometry without implying that a missing sample equals zero.

## What Changes

- Replace the dashed status box with a chart-sized grid, the effective time axis and a centered message for empty, loading and failed views. Leave Y values and data marks absent until observations support them.
- Show the known series of an empty named metric with missing statistics. Keep a noninteractive gap for a dashboard legend with no entries.
- Align the collapsed cards, plot areas and time labels within each dashboard row. Allow an expanded legend to increase only its own card height. Keep the narrow layout independent.
- Apply the same presentation to standalone views, local redraws and responses from the web server.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` updates the panel no-data state and independent legend disclosure requirements and adds a requirement for stable panel geometry.

## Impact

The web chart renderer, panel templates, embedded styles and browser scripts, tests and operator documentation change. Existing YAML, CLI flags, agent JSON, collection, storage and the dependency set remain compatible.

## Non-goals

No changes to data retrieval, interpolation, aggregation, series identities, category caching, point inspection or the scale of a populated chart. No forced synchronization of panel ranges or expanded legend heights.
