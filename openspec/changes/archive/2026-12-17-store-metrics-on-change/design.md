## Context

The agent registers one PostgreSQL source per store view. A scheduler
prevents overlapping runs of one metric and validation prevents child
name collisions. Existing numeric and snapshot histories are ordered by
timestamp within a source and name. Chart clients require JSON numbers.

## Goals / Non-Goals

Support the approved `changes_only` policy, scalar text history and a
typed latest sample as of an optional cutoff without changing the
dashboard, existing numeric range data or the number of queries per cycle.
Preserve source isolation, normal restarts, the existing Go toolchain
and static builds.

## Decisions

1. Decode `changes_only` as an optional YAML boolean after the metric name
   is known. Reject nulls, strings and numbers even on disabled entries
   with a file, metric and field diagnostic. Preserve query validation,
   type-specific fields and timing checks. Text follows scalar rules.
2. Execute one text query under the existing deadline and connection
   budget. Validate one non-null UTF-8 string with a textual PostgreSQL
   type, including the empty string. Check cursor errors before publishing.
   Compare exact strings. Compare numbers after existing float64 conversion.
   Both signs of zero compare equal. Treat a repeated scalar NaN as unchanged
   to prevent duplicate writes. A type change counts.
3. Keep numeric point bytes and family records intact. Place UTF-8 text
   in its own record kind under the same source and name registration.
   A reverse seek per candidate kind finds the greatest stored timestamp
   across text and numeric history. If timestamps tie across kinds, use
   the newer committed version. This avoids scanning all history,
   cache warmup and a second mutable index. The ordinary numeric range
   route always reads its original namespace.
4. Compare inside the source-bound write path only when requested. Use
   the same latest lookup for the HTTP read. On a match avoid any write.
   Rely on the scheduler's single writer per series and existing Badger
   transaction handling. Validate the complete multi result first, then
   process children independently. For dynamic, preserve atomic snapshot
   publication, normalized order, replay checks, cancellation and exact
   membership including empty results. Compare the base type as well.
5. Expose the latest scalar or child as UTC RFC3339Nano, stored type and
   native JSON value. Apply existing source selection and no-store rules.
   An optional RFC3339 `to` bounds each reverse seek inclusively. Ignore
   `from` so an older saved reading remains visible. Without `to`, use the
   newest durable state as before. Never use a later value when the
   requested time predates the first reading. Bound the seek to the
   representable time domain before encoding Unix nanoseconds.
   Return a source-identified JSON 404 for absence and a safe 500 for
   a non-finite number that JSON cannot represent.
   A dynamic family continues to use its existing snapshot API.
6. For `/data?type=text` visit only real text records in the inclusive
   window in chronological order. Use the existing range defaults. Bound
   encoded output to 32 MiB. Limit reading and encoding to 30 seconds
   and honor request cancellation. Return a JSON 408 on timeout before
   sending results. Bound temporary work when JSON escapes expand a
   large reading. A single sample that exceeds the response limit cannot
   be split. A client with its timestamp can read the scalar state at
   that instant with `/latest?to=...`. A lookup at the closing boundary
   includes all changes through that instant. No synthetic record is
   inserted at either boundary.
7. Keep the existing agent logging policy. An unchanged job completes
   successfully, can clear a prior incident and counts once in statistics.
   Storage lookup failures fail the job like failed writes. Reuse
   `collection_failed` with the existing collector grouping and recovery.
   Reuse the API's `metric_read_failed` ERROR with a safe cause and generic
   HTTP 500 per failed read. No SQL, results or raw errors enter new
   diagnostics. No dashboard requests, events or logging changes.
   No new workers or timers. Existing query timeouts, HTTP deadlines,
   cancellation and worker drain before closing Badger still apply.

## Risks / Trade-offs

- Sparse series can leave a chart window empty or alter counter rate
  interpretation. Document the opt-in and use the latest read for state.
- Last saved time alone cannot establish availability. Check collection
  reports and incidents for freshness.
- A lookup adds local reads on opted-in polls. Limit each lookup to the
  newest candidate and retain the normal write path when disabled.

## Migration Plan

Deploy agent 0.6.0 before adding the new fields. Reuse the data directory.
To roll back, remove `changes_only` entries and text definitions, and stop
using the new route and text range parameter. Older agents leave the
separate text records alone.

## Open Questions

None for DATA-06. Table presentation remains a separate change.
