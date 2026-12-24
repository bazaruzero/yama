## Context

YAMA can already follow stable family identities, compute independent
changes and filter a series by its exact key. An early SQL top list loses
the previous observations of a member that becomes busy. A chart also
needs a stable comparison during hover, legend selection and inspection.

## Goals / Non-Goals

Display an ordered set for the entire verified window. Keep all existing
chart types for PostgreSQL families, their signed and missing semantics,
and the existing collection coverage notice. Preserve layer ordering and
avoid additional SQL. This change has no effect on named or OS graphs,
tables of values and combined member totals.

## Decisions

- Use `rank: {limit: 5, by: max}` with an optional `contains` literal.
  Require an integer 1 through 256, `max` or `mean`, and a nonblank
  case-sensitive substring when supplied. Match the last nonempty
  unescaped display label in the period or its key fallback. Errors
  are offline configuration errors. Reject ranking with sum_members.
- Score by the highest value or compensated arithmetic sample mean of
  valid per-member results before rounding, smoothing, stacking and
  resolution reduction. Use the canonical identity for ties. Do not use
  the display name to link samples. No valid readings means no score.
  Keep zeros and signed line values. Expose rank order in the legend
  or by explicit positions, with an indication of the rule and limit.
  Keep established geometry and order of areas and columns. Apply
  interactive visibility only after selection. A hidden winner retains
  its place and color. No implicit promotion or new rank-slot identity.
- Process verified histories once, including range splits, then locally
  replay bounded calculated frames into the standard plot accumulator.
  Include gaps, true empties and per-key reset information. Finalize
  selection before testing for selected readings, including thresholds.
  Bound the full ranked input to 100000 primary frames, 500000 primary
  observations and 48000 candidate identities. Count empty frames and
  unusable pairs. Preserve existing auxiliary history limits, deadlines,
  two-panel admission, per-response API budgets and drawing reduction.
  On exhaustion show a shorter-range notice without recursive splitting,
  silent truncation, additional incidents or incomplete rankings.
- Suppress local zoom snapshots on ranked charts. Refetch exact ranges
  from the verified source. Source conflict, cancellation, mixed types
  and malformed identity remain authoritative. Do not disclose labels,
  samples, literal filters, query text or credentials in diagnostics.
  No new events for the agent or ordinary dashboard requests.

## Risks / Trade-offs

Ranking uses the retained population. A member omitted by collection
cannot be ranked. Means weight each valid observation once. Changing
the range or receiving new readings may change the winners. ID reuse
requires a generation if available. Use database-scoped relation IDs or
a database, user and query ID tuple. Keep SQL text out of series keys.

## Migration Plan

Use yama-web 0.27.0 or later and an existing compatible agent. Document
the agent minimum for the bounded example. Remove rank to return to the
full graph without changing the recorded data.
