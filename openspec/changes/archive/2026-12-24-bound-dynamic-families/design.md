## Context

A dynamic family is limited to 256 members. The database statistics
query also computes cluster totals. Removing a row from the whole query
would undercount work. The existing group writer, gauge history with
a left boundary, and dashboard range budgets are reusable.

## Goals / Non-Goals

Make a deliberate bounded selection visible. Preserve full aggregate
inputs, required aliases and all safety limits. Do not infer the number
of excluded members from returned rows. Do not change standalone
validation, API pagination or per-member chart arithmetic.

## Decisions

- Pair `member_limit` (integer 1 through 256) and `omitted_metric` on
  a dynamic group output. The companion is a sibling gauge with
  `changes_only: true`. Share a count only for the same limit and the
  same selected key set. The agent checks these conditions, the limit
  and the count. Require a PostgreSQL integer type and a nonnegative
  value through 9007199254740991. A positive count requires a full
  selection. Preserve validation of the rest of the row and existing
  poll failure behavior.
- SQL owns candidate eligibility, order and exact omissions. Rank by
  immutable database OID in a deterministic order. Limit the JSON
  aggregates and count excluded candidates in the same statement.
  Use unfiltered eligible rows for totals. Restrict sparse reset keys
  to the same selected population, with no separate limit declaration
  on the optional subset. Rank non-null checksum candidates separately
  including shared objects where applicable. Rank readable databases
  for size, separately account for access and avoid measuring the sizes
  of omitted databases. Keep a distinct count for age and MXID.
- On PostgreSQL family graphs `omitted_metric` refers to that gauge.
  Use source-verified gauge history with the opening value and a shared
  page budget with sampled settings. Display peak confirmed omissions
  per snapshot in the visible interval, even after later zero. Mark
  incomplete opening evidence and unknown coverage distinctly. Keep
  privileges separate. Never include the count in chart values or
  rankings. Refetch on zoom and Reset. Protect measured data on optional
  failure and invalidate the panel on a source change. Use existing
  bounded diagnostics and cancellation without logging sample data.

## Risks / Trade-offs

The query can misstate its own excluded population. Use a counted,
fully ordered window so the DBA can test the selection separately.
History may still exceed the category or byte budget across snapshots.
The existing shorter-range message is appropriate. A sum of selected
per-member changes can exclude work and must carry the coverage notice.

## Migration Plan

Use 0.26.0 or later for the new fields. Convert standalone collection
to one grouped statement for an atomic count. Keep names, cadence and
scope of existing observations where semantics match. Attribute the
new gauge from its first recorded value. Reverse the YAML and query
change together before downgrading.
