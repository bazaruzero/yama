## Why

An operator investigating an incident needs more space for one chart and a direct link to share its selected period and series. The current dashboard only offers the multi-panel page. An independent chart tab can provide that view while preserving the original dashboard's selections.

## What Changes

- Add an icon-only native new-tab link immediately after Reset in each panel, kept current with applied range, zoom, visibility and cadence changes.
- Add a query-addressed single-chart page using the existing template, controls and rendering, fitted to the available viewport with readable axis text and stable line weights.
- Make its URL self-contained and fetch only the selected panel's visible metrics.
- Preserve existing rolling/fixed ranges, exact timestamps, override precedence, history and refresh behavior independently in each tab.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard`: add standalone chart navigation and direct sharing of a selected panel view.

## Non-Goals

No new renderer, browser fullscreen API, cross-tab synchronization, runtime dependency, configuration, CLI, storage, or agent API change. No unrelated allocation optimization.

## Impact

Changes are limited to frontend request handling, panel links, shared page presentation, URL updates, tests and README. The agent API JSON shape and all existing configuration and storage formats remain compatible. Deployment still replaces only `yama-web`.
