## Why

DBAs opening a large YAMA dashboard wait for every configured history even when investigating only one part of the system. Recurring refresh repeats the cost for unrelated graphs.

## What Changes

- Add optional graph-level `category` for named and dynamic graphs, including an automatic first Default group for uncategorized graphs.
- Replace the flat grid with independently expandable rows in configuration order. The dashboard starts with all rows closed and reads history on demand. Preserve valid results across collapse.
- Limit polling, manual refresh and range-driven history reads to open categories. Keep source discovery independent. Rename Refresh now to Refresh and add a single Show All / Hide All control.
- Preserve direct, immediately loaded standalone charts and offer their native links without scripting.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ui-config` adds category parsing, validation and defaults to graph configuration.
- `web-dashboard` changes initial retrieval, panel grouping, refresh, data freshness and the script-free route to summaries.

## Impact

The web configuration, server, embedded template, styles, browser behavior, tests and examples change. Existing YAML remains valid. Old dashboards start with a closed Default group. Users who disable scripting use the native chart links for server-rendered summaries. No changes to the agent API, CLI, persistent data, PostgreSQL collection or dependencies.

## Non-goals

No category hierarchy, counts, new metric types, persistent expansion preference, shared cache or change to independent chart investigations.
