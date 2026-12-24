## Context

Group outputs already share one query and one atomic write. Latest
and paged scalar endpoints include a source check, historical cutoff
and observation timestamp. Full-width tables and a history drawer
already implement navigation and on-demand reads.

## Goals / Non-Goals

Keep a row's text and numbers together and show a complete observation
at a time. Preserve the identity and timing of each source. A completed
operation disappears on the next successful snapshot that omits it.
Do not combine fields across snapshots or claim completion on silence.

## Decisions

- Only group outputs can use `type: records`. Declare `record_key` and
  `fields: {operation: text, phase: text, done: number}`. Accept one to
  32 unique, nonblank field names up to 256 UTF-8 bytes. Use declaration
  order as display order and part of the schema. The key is a named text
  field. Reject fields on other kinds. Use standard changes_only rules.
- SQL returns a non-null JSONB array of 0 through 256 objects with the
  exact fields. Keys are unique, valid nonblank text up to 256 bytes.
  Require valid UTF-8 text and finite float64 numbers. IDs requiring
  precision are text. No arrays, JSON nulls, missing or extra cells.
  Limit the raw records column to 256 KiB before JSON decoding and the
  complete canonical snapshot to 64 KiB. Retain group failure semantics.
- Store a deterministic JSON envelope in one ordinary text point.
  Use format `yama.records.v1`, key, an ordered list of field names
  and types, and a rows array in ascending exact UTF-8 key order with
  cells in declaration order. Include schema for empty arrays. Validate
  the complete envelope including shape, bounds and version on read.
  Row reordering alone is unchanged. A field order or type change is
  observable. Keep the stored point and sibling writes atomic.
- A PostgreSQL graph with `format: records` uses a single scalar metric
  name. Keep name, category and description, full-width table layout,
  source verification, refresh and cutoff behavior. Show column headings,
  latest recorded time, actual rows, explicit empty, absent and unavailable
  states. Always offer history, including for an empty result. Distinguish
  zero, empty string and a missing point. Treat all values as inert text.
  Reuse table navigation and restrict scrolling to the panel or drawer.
- Confirm every envelope in each page including both endpoints before
  reporting success. Render each historical snapshot with its own schema.
  Avoid eagerly creating every cell of a complete page. Use a bounded
  expansion or one selected snapshot at a time. Keep the existing source
  transition, page limits, cancellation and error policies. No new events.
  The agent reports only its normal sanitized group failure. The UI
  uses existing latest and history operations. Keep cell contents, raw
  payloads, SQL, DSNs and driver errors out of both logs.

## Risks / Trade-offs

Every retained field is readable through the existing HTTP API. Include
only safe monitoring data in queries. Stored text can outlive active
work. A failed poll leaves the last observed set and its timestamp
unchanged. Whole snapshots can cost more than scalar readings. Use
appropriate cadence, narrow columns and change filtering.

## Migration Plan

Deploy both binaries at 0.28.0 or newer. Use new names for records,
including when replacing unrelated text. The reusable PostgreSQL
progress query returns a typed empty set when idle. Disable the group
output, its query column and its panel together before a downgrade.
Retained points stay readable through the text endpoints.
