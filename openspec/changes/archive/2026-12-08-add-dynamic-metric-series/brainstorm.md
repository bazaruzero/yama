# DATA-05 dynamic metric families

The operator wants to investigate cluster-wide PostgreSQL activity by wait category. Their SQL returns one row per category, such as `Lock = 8`, `CPU = 1`, and `IO = 1`. Which categories appear depends on the cluster at that sample time. The configured SQL owns those labels and the dashboard shows the sampled counts. `intent-dynamic-metrics.md` records the request and the acceptance examples.

The operator chose a fourth metric type, `dynamic`, with one required `value_type` for the entire family. A missing category has no observation. An explicit zero is a real observation, and an empty successful query records a snapshot. The wait-category family uses `gauge`. Counter families retain the returned cumulative values. These choices were agreed before this draft. The configuration spelling, limits, and chart behavior below are proposed for review.

On `feature/dynamic-metrics` at `a2eac41`, scalar and multi queries produce points using the cycle timestamp. Multi queries know their columns from configuration. DATA-01 already binds Badger reads and writes to one configured PostgreSQL source, and the web server verifies every metric response against that source. Ordinary charts fetch by series and can redraw locally from complete sample coverage. Those points alone cannot recover which rows were returned together, especially when a successful query returned none.

## Approaches considered

- Store one complete snapshot per family, source, and collection timestamp. The same bounded record describes its type, observations, and membership. A range read discovers the categories from the records it returns. This is the proposed approach.
- Store one point per category and a separate snapshot membership record in the same transaction. This would support direct category scans. Family reads would still need to reconcile membership and point keys, and the initial chart always needs the full snapshot.
- Pivot categories into fixed columns for `multi`. This uses the existing point path and depends on an enumerated category set. Variable categories and empty successful snapshots require dynamic history.

## Proposed contract

Use `key_column` and `value_column` in `metrics.yaml`. A dynamic query returns exactly those two distinct columns in either order, with a text key and a finite numeric value. Validate aliases and result types even when no rows arrive. Keep accepted keys byte-for-byte, reject null, blank, invalid, and duplicate keys, and accept up to 256 rows and 256 UTF-8 bytes per key. One bad row fails the execution. The same scheduler, timeout, and cycle timestamp apply to all metric types.

Write the name mapping and one versioned snapshot atomically inside DATA-01's scoped Badger layout. Use distinct record kinds with exact name verification and ordered timestamps. Keep a snapshot's original `value_type` when a later configuration changes it. A repeated write with the same normalized content is idempotent, and a different result for the same snapshot key fails. An empty array is valid stored content. Failure or cancellation before publication creates no snapshot.

Add `GET /api/v1/dynamic/snapshots?family=...` with inclusive bounds and the same `source` validation, conflict, and response proof as ordinary metric reads. Return the family and ordered snapshots containing `timestamp`, `value_type`, and an array of `{key, value}` observations. The API returns complete requested history within its limits. Return a range error if it exceeds 100,000 snapshots, 500,000 observations, 512 distinct categories, or 32 MiB encoded JSON. Those bounds accommodate a day of ordinary wait counts at the default sampling cadence, and the timestamp ceiling accommodates a day sampled once per second. Dense or unusually wide families may need a shorter window.

Use `family: wait_activity` in `graphs.yaml`. A dynamic panel requests its family's snapshots once per load. An old agent can serve ordinary graphs while the dynamic panel explains that its data is unavailable. A source conflict invalidates both graph types through the shared source handling.

The stacked chart supports non-negative observations from either `value_type`. Signed measurements are still stored and queryable. If a visible series contains a negative observation, the panel explains the non-negative stack requirement. A finite cumulative counter can be rendered as its raw total. For a sampled time, sum the visible observations actually present. Show an isolated reading as a mark at its timestamp. Missing membership breaks a layer and a successful empty snapshot breaks every layer. Display the category's own measured value, and compute historical summaries from present observations before reducing the plot. A category absent from the newest snapshot displays **No observation** as its latest value. Row order and time-window changes preserve the relative order and colors of categories.

Keep the current click-to-isolate and Ctrl/Cmd multi-select gestures. Explicit inclusion stays pinned to those categories even when they leave the interval. With an exclusion filter, newly observed categories appear automatically. Store the filter in the panel URL with an exact family scope and unambiguous category encoding. A restore-all action is available when an active filter excludes every observed category. The URL carries the filter into history restoration and native chart links.

Drop chart detail on a shared set of snapshot indices only after preserving membership and explicit-zero boundaries. Preserve both sides of a change, isolated observations, and genuine gaps. Choose the remaining snapshots jointly to represent the range with 1,000 timestamps and 16,000 plotted observations at most. If the boundaries alone exceed the budget, explain how to narrow the range. A source-bound local zoom uses complete original snapshots within those budgets and uses a fetched zoom when that coverage is unavailable.

## Acceptance example

| Snapshot | CPU | Lock | IO | Visible total with all categories |
| --- | ---: | ---: | ---: | ---: |
| T1 | 1 | 8 | 1 | 10 |
| T2 | 2 | absent | 1 | 3 |
| T3 | 1 | 4 | 1 | 6 |
| T4, successful empty | absent | absent | absent | gap |
| T5 | 0 | absent | absent | 0, observed |

The `Lock` layer breaks at T2, T4 remains a successful empty result through restart, and the explicit zero at T5 is inspectable. CPU, Lock, and IO remain available as legend categories across this interval.

The builder check identified five decisions worth making explicit. The design now bounds concurrent history reads in both processes and bounds shareable filters. Plot reduction retains category extrema even when the total stays flat. Mixed observed base types produce an explicit chart state while retaining queryable history. Verified range and overload errors belong to the affected panel, so they do not look like an agent outage. These refinements are proposal decisions for the operator to review before TDD planning and Apply.

## Operator review adjustment

The operator requested descending value order within each observed sample. A stack with Lock 10, IO 5, and CPU 3 places Lock at the bottom, IO next, and CPU at the top. Use exact category order for ties. The latest review makes columns opt-in through `column_chart: true` in each graph definition. The default remains the stacked area for a family or the line chart for named metrics. Named metrics in a column chart render side by side at their exact timestamps. The legend shows means with two decimal places.
