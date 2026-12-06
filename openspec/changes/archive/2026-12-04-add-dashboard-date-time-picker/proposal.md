## Why

DBAs investigating an incident know its start and end in local calendar time. The dashboard currently offers rolling presets and fixed URL parameters but no calendar form, so selecting an exact incident period requires constructing a URL. An absolute date and time picker makes that investigation available directly in the dashboard while keeping shared links precise.

## What Changes

- Add **Custom period** immediately below **Last 24h** in **Dashboard range**. It opens a dashboard-wide form with native calendar and time controls, seconds, the browser timezone, and one Apply action.
- Set **Auto-refresh** to **Off** when the operator chooses **Custom period**, pausing polling while they edit and keeping **Refresh now** available.
- Validate both bounds without changing the applied period or URL on error.
- Reject nonexistent local times and require an explicit UTC-offset choice for repeated local times.
- Reuse fixed `from` and `to` URLs, inherited panel ranges, rolling presets, refresh behavior, and browser history.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard`: extend shareable time range selection with an absolute calendar form and observable timezone validation.

## Non-Goals

Panel-specific calendar forms, a timezone selector, new API parameters, agent changes, graph configuration changes, zoom sample reuse, separate chart tabs, and axis formatting are outside this change.

## Impact

The affected implementation is limited to the dashboard template, embedded browser assets, their tests, and the dashboard README. Existing server-side range parsing and agent request parameters are reused. There are no breaking API, YAML, CLI, or storage changes and no new runtime dependencies. The user reviews the completed apply phase before archive and the single UI-02 commit.
