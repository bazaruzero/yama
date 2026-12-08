## Why

A DBA investigating PostgreSQL activity needs to compare sampled session counts across wait categories. The categories in a group-by result can change on every poll. YAMA's existing scalar and multi metrics work with a known set of series and cannot recover an empty collection or explain when a particular category was absent. Preserving the complete result of each dynamic query makes that history useful in a stacked activity chart.

## What Changes

- Add `dynamic` metrics with one `value_type` and two named SQL result columns. Collect a variable set of category/value rows in one scheduled job.
- Persist each successful snapshot in the collecting PostgreSQL source's history. Preserve membership, successful empty collections, and returned zero values.
- Add source-bound family history retrieval for a selected range. Discover categories from the historical snapshots.
- Add a stacked graph for one dynamic family, ranking each sample by value. Retain category identity, accurate latest readings, and the source-aware chart controls.
- Add an opt-in `column_chart` field to graph definitions and display chart legend means to two decimal places.
- Keep the feature additive for existing metric definitions, point endpoints, graphs, and stored histories.

## Capabilities

### New Capabilities

None. The change extends existing capabilities.

### Modified Capabilities

- `agent-config` updates metrics configuration for dynamic type and column declarations.
- `metric-collection` adds variable-row execution and source attribution for complete snapshots.
- `metric-storage` adds atomic source-scoped dynamic snapshot persistence and bounded retrieval.
- `metric-api` adds a family history endpoint carrying snapshot membership.
- `ui-config` adds the family reference and the `column_chart` setting to graphs.
- `web-dashboard` adds dynamic retrieval, gap-aware rendering and source-bound investigation controls.

## Non-Goals

Additional label dimensions, predefined wait categories, grouped Other series, rate calculation, cumulative-counter correction, exact wait durations, archived-source navigation, and a general chart configuration redesign are outside DATA-05.

## Impact

The change spans `yama` configuration, PostgreSQL result validation, collection, Badger, and the read-only API, plus `yama-web` graph configuration, rendering, and browser interactions. It adds a storage record kind and a read-only route. Existing configurations and stored point histories remain supported without migration. Dynamic definitions and graphs require the upgraded binaries.
