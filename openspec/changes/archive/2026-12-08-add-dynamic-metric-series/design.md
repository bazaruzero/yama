## Context

The merged DATA-01 change binds each agent to one effective PostgreSQL source. `internal/store/scoped.go` already separates source histories and verifies exact metric names against its keys. `internal/api/api.go` and `internal/web/agent/agent.go` prove ownership on range reads. `internal/web/server/source_context.go` cancels and retries a whole view when a source changes. The current collector produces scalar or known-column points. An independent point per category would lose the evidence that a particular query returned no rows.

## Goals / Non-Goals

- Deliver one dynamic family per configured SQL query, with one declared base type per execution and a stable identity for each returned category.
- Preserve complete, ordered source-bound snapshots and render their membership faithfully through investigation controls.
- Keep the existing static Go binaries, embedded assets, existing metrics and UI layouts. DATA-05 does not add SQL classification rules, counter-rate conversion, multi-label series, or historical source selection.

## Decisions

### D1. Explicit query and graph shape

The dynamic metric fields extend `metrics.yaml`. The family name is the existing metric `name`.

```yaml
metrics:
  - name: wait_activity
    type: dynamic
    value_type: gauge
    key_column: wa
    value_column: sess_count
    query: |
      SELECT CASE WHEN wait_event IS NULL THEN 'CPU' ELSE wait_event_type END AS wa,
             count(*) AS sess_count
      FROM pg_stat_activity
      WHERE state <> 'idle' AND pid <> pg_backend_pid()
      GROUP BY 1
```

The example illustrates the operator's SQL classification. The layer values are sampled session counts.

Use the existing strict YAML loader, then the required name/query and type-dependent checks, then unchanged global/per-metric timing validation. Require `value_type` of `counter` or `gauge` and two nonblank, distinct, exact column aliases. Dynamic fields belong to dynamic definitions. The `columns` map remains the multi definition. Existing duplicate and derived-name validation still applies. Startup errors identify the file, metric and offending field.

```yaml
graphs:
  - name: Wait activity
    family: wait_activity
```

Graph validation accepts either a `metric` reference or one nonempty `family`. A graph may set the Boolean `column_chart` field, which defaults to `false`. A family uses stacked areas by default and a named-series graph uses lines. An explicit Boolean takes precedence over the earlier family-only `chart` preview setting. A mixed definition or a malformed option fails naming the graph and field. The frontend validates local shape at startup and resolves the family through history reads.

### D2. Validate the complete result in one scheduled job

Validate the result fields before reading rows, including when the query returns zero rows. Match exactly the two configured aliases in either SQL column order. Accepted key types are PostgreSQL `text`, `varchar`, `char(n)`, and `name`. Accepted value types are `smallint`, `integer`, `bigint`, `real`, `double precision`, and `numeric`. The SQL can cast other types explicitly. Use the finite `float64` representation shared with existing metrics. Reject NULL, invalid numeric conversions, NaN, and infinity. A returned key must be valid UTF-8, at most 256 bytes, contain no NUL, and have at least one non-whitespace character. Preserve its exact bytes and case. Reject duplicate exact keys and results with more than 256 rows.

A dynamic execution uses the existing scheduler job, one connection slot, the metric's effective query timeout, and its shared UTC cycle timestamp. Read the entire result, including the final cursor error, before passing it to storage. A query failure, cancellation before publication, malformed result, or storage error is reported with the family and reason through existing collection logging. Later jobs continue. Treat zero rows with valid result fields as success and write an empty snapshot.

### D3. Publish a snapshot atomically in the source namespace

Use distinct dynamic family-name and snapshot record kinds under DATA-01's existing source namespace. Keep its nonzero record-kind marker before the eight-byte suffix. Derive the fixed-width family prefix from exact name bytes and verify the name mapping on read and write. This allows punctuation and case in names, avoids ambiguity with ordinary series and other families, and detects conflicting digest mappings. The semantic series identity is the pair `(family, category key)` within the current source.

Use an ordered timestamp key and one bounded versioned record containing the base type and sorted observations. For the stored value, use a version, type, observation count and length-delimited UTF-8 keys followed by finite binary64 values. The timestamp is in the signed chronological key suffix. Put the name mapping and the complete record in one Badger transaction. Retain the existing Badger persistence model and verify a clean reopen. Identical normalized replays for the same source, family and timestamp succeed without changing the record. Different contents for that key fail. The snapshot's own type stays with it if the operator later changes the configured type. Range reads see complete records, including committed empty arrays, in one consistent read transaction. Corrupt records and mapping conflicts fail the range read.

Compared with a point-per-category schema plus membership markers, a complete record uses one range iterator and one atomic publication per poll. It suits the initial one-family chart and leaves older record kinds readable.

### D4. Retrieve whole families with source proof and explicit limits

Use `GET /api/v1/dynamic/snapshots?family=<name>&from=<time>&to=<time>&source=<id>`. The decoded family selector is a single nonempty exact name. Query encoding permits separators and punctuation in names and avoids normalizing them as path segments. Reuse the ordinary metric endpoint's inclusive RFC3339 bounds, default window, and source selector rules. An omitted source selects the current descriptor. Malformed or duplicate selectors return 400. A different valid source returns 409 with the current `Yama-Source-ID` before any storage read.

A successful response carries one matching `Yama-Source-ID` and `Cache-Control: no-store`. This response contains an observed value, an empty snapshot, and a reported zero.

```json
{
  "family": "wait_activity",
  "snapshots": [
    {"timestamp": "2026-12-07T09:00:00Z", "value_type": "gauge", "observations": [{"key": "Lock", "value": 8}]},
    {"timestamp": "2026-12-07T09:00:10Z", "value_type": "gauge", "observations": []},
    {"timestamp": "2026-12-07T09:00:20Z", "value_type": "gauge", "observations": [{"key": "CPU", "value": 0}]}
  ]
}
```

Snapshots are strictly ascending and observations are sorted by exact key. An unknown family or a range with no records returns an empty snapshots array. A previously collected family is readable even after removal from the configuration. Historical categories are discovered from the requested range.

Limit a range to 100,000 snapshots, 500,000 observations, 512 distinct keys, and 32 MiB encoded response bytes. A 24-hour span at the default 10-second interval contains about 8,640 snapshots. The timestamp limit also leaves room for one-second sampling. Enforce structural budgets during cancellable iteration and the byte budget before writing a success response. Return a source-proven 422 with `code: "dynamic_range_too_large"` and an explanatory JSON error when a limit is exceeded. The client applies the existing agent timeout, reads bounded bodies, and checks source proof, exact family, canonical membership, base type, and finite value presence. It requires strictly ascending timestamps inside the requested inclusive bounds. Keep existing point and discovery endpoints.

Allow at most two admitted dynamic history requests per agent process. Check the source selector first. An excess valid request receives a source-proven 503 with `code: "dynamic_history_busy"`. Retain the slot through response emission, use request cancellation and a 30-second deadline for the admitted work and response write, and release the slot on every exit. The frontend processes at most two dynamic histories at a time across requests. Admission waits within the existing agent timeout, including the subsequent fetch and validation. Release the slot after rendering and before retaining only bounded panel output. History budgets do not consume PostgreSQL connection slots.

A dynamic panel fetches once for the effective window. It uses the existing source-bound page and fragment path. A verified conflict cancels sibling loads and discards any stale scalar, multi or dynamic results. The existing live-follow, source mismatch and paused refresh behavior apply to both renderers. Show a panel-specific state for a verified history limit, overload, or unsupported dynamic route on an otherwise reachable agent. For a size error, prompt the viewer to narrow the range. These states do not mark the entire backend unreachable. An invalid payload displays unavailable data without presenting any readings.

### D5. Render aligned stacked observations and bound detail

At each plotted snapshot, rank the present visible observations by descending value and accumulate them from the bottom of the stack. Break ties by exact UTF-8 category order. Derive hue, saturation, and lightness from the exact family and category identity, so colors identify categories as their positions change. Keep the legend in category key order. The stacked chart accepts non-negative measurements from a range with observed values of one base type. A range spanning both gauge and counter observations remains queryable through the API and displays a type-change message directing the viewer to narrower bounds. Empty snapshots contribute no type to that decision. Negative measurements remain stored and retrievable. If a visible observation is negative or its stack sum overflows, show a panel explanation and allow the operator to adjust selection or bounds. Cumulative counter readings keep their original values.

Center each stacked column on its recorded timestamp. Limit its width by the distance to neighboring retained snapshots and cap wide columns in sparse ranges. An empty snapshot leaves a gap. In the default area mode, interpolate between adjacent snapshots with the same ordered categories. Move the entire stack at their shared midpoint when membership or rank changes. Stop area fill at the first and last retained timestamps. Draw isolated observations as marks if their display width collapses and use an inspectable mark for a reported zero. A failed job supplies no sample. Within a column, align hover regions to the painted category bands and give zero-height marks their own targets above the stack. The hit under the pointer selects the exact timestamp and the pointed reading. Group the visible plotted readings at that timestamp in the shared chart tooltip. Keep legend order and highlight each matching legend entry and the selected column when present. The existing compact control formats axis captions. The legend includes all categories observed in the interval, shows **No observation** for a missing latest reading, and computes summaries from present observations before reduction. Use the existing no-data state for no snapshots, a **No categories observed** state for all-empty results, and a **No selected categories** state when filtering hides all observations. Each state identifies the time window.

The server and browser use the graph's configured mode during each render. A named-series column chart groups readings at the exact timestamp in configured series order and draws each from a common zero baseline. It uses the same range clipping, series colors, sample reduction, and legend as the line chart. Both graph forms round legend means to two decimal places at display time. The other summaries and observed readings retain their existing precision.

Apply a joint budget of 1,000 timestamps and 16,000 visible plotted observations. Preserve both sides of every visible membership or zero/nonzero transition, the range's end snapshots, isolated samples, and one earliest minimum and maximum for each visible category within each run of unchanged membership. Keep empty boundaries. Preserving category extrema keeps a composition spike visible even when the stack total is flat. Spend remaining capacity on visible stack extrema from buckets within those runs. Rank the retained snapshots after reduction so changes of rank within one membership run use the available plot budget. Compute the Y domain and summaries from the full in-range observations. If the mandatory snapshots exceed a render budget, explain that the range needs to be narrowed. Categories represented in the full data remain eligible for the legend.

### D6. Preserve investigation state

Use the familiar legend gestures. A plain click isolates a category and a second click on the solo category restores all. Ctrl/Cmd toggles membership. Starting from all creates an exclusion filter. Toggling within a solo selection changes the explicit inclusion list and an empty inclusion list restores all. New categories appear under all or exclusion. Explicit inclusion remains in effect when selected categories leave the window. Keep a **Show all series** action when an active filter leaves nothing visible.

Serialize a dynamic panel filter as one `p.<panel>.dynamic_series` field with `include` or `exclude`, unpadded base64url family bytes, and comma-separated unpadded base64url key tokens. Use a period between the three components. Exact decoded UTF-8 and canonical encoding make delimiters unambiguous. Repeated, invalid, oversized, or different-family values fall back to all. Limit an accepted filter value to 8 KiB. A legend edit that makes the serialized path and query exceed 8 KiB in either the current view or its native chart link retains the prior selection and displays **Selection is too large to share**. Restoring all remains available. Preserve absent selected or excluded keys across refresh, range changes, reload, Back/Forward and separate chart tabs. Use the existing raw query preservation and chart-link projection. Normal charts retain their current selection grammar.

Ship versioned local coverage only for complete original snapshots within the selected bounds, at most 1,000 timestamps and 16,000 original observations. Verify the source, panel, family, snapshots, and coverage before reuse. Locally clip the original snapshots and use the same membership, numeric and filter rules. Fetch exact bounds through the same source-bound fragment path if coverage is missing, incomplete, stale or too large. Keep Off, custom periods, Reset, chart link independence, narrow layouts, and compact captions. A source or history transition invalidates coverage and pending draws through the existing document guards.

## Risks / Trade-offs

- Highly variable membership can exceed the safe plot budget before the API limit. Keep the membership evidence and show a shorter-range state in that case.
- Very wide or high-frequency history can exceed the response budget. Fail the entire range explicitly so a partial family cannot look complete.
- Color palettes have finite colors. Deterministic assignment, labels and legend order keep each series identifiable across time.
- Collection records are sampled observations. Areas between recorded readings communicate trend and the tooltip identifies actual samples. This feature produces no wait-duration or utilization measurement.

## Migration Plan

Back up the inactive data directory using the existing deployment process. Upgrade the agent and frontend, then add the dynamic definition and graph. Existing point keys get no rewrite. Validate a range that crosses an absent category, an empty snapshot and an explicit zero. To roll back, remove the dynamic config entries and retain the upgraded data directory. Use a pre-upgrade copy for the earlier binaries according to the DATA-01 rollback procedure.

## Open Questions

The operator approved the configuration, range limits, stacking rule, and selection behavior on 2026-12-07 and authorized TDD planning and Apply.
