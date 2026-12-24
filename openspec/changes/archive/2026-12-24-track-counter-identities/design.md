## Context

A cumulative total has already lost the member baselines. One reset may
be hidden by other work. A database name can change or be reused.

## Goals / Non-Goals

Make identity independent of the label. Reuse the verified observation
and reset streams and existing admission budgets. Do not issue another
poll or assign a generation that the database cannot report.

## Decisions

1. Interpret `v1:id:generation:label` only on opted-in family graphs.
   Split at the first three colons. Match the two identity fields exactly
   within a source. Reserve the prefix, reject malformed structured keys
   and duplicate identities within a frame and keep older plain keys in
   a distinct namespace. Use the most recent label in the selection.
2. Normalize reset evidence through the same mapping before changing
   any baselines. Compute a member total only over the same two original
   snapshots. Keep a partial flag if the valid count differs from either
   membership count. When no pair qualifies, show no invented zero.
   Reduce valid totals with the normal rate mean or delta sum.
3. Retain bounded original coverage for local zoom and carry label and
   coverage information as needed. Never drop the verified source check.
   Surface an explicit warning for marked named totals. Existing collection
   and request diagnostics in both programs stay unchanged. Keep labels
   and raw keys out of diagnostics.

## Risks / Trade-offs

Keys still have a 256-byte budget. OIDs may eventually be recycled and
a plain legacy key can only preserve legacy continuity. A stored aggregate
does not reveal which database caused a discontinuity. Missing members
are unknown. Explain those limits and the choice of migration boundary.

## Migration Plan

Use the same key expression for each paired counter and reset output.
Keep old totals for existing consumers. Add a per-database deadlock counter
to the same group. Enable identity handling and member totals in the example.
To roll back, restore the original expressions and graph settings together.
No history rewrite or binary storage migration is necessary.
