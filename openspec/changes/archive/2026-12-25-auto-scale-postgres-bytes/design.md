## Context

PostgreSQL line graphs already validate typed histories and convert bytes
to fixed decimal MB or GB. Self-monitoring and OS plots pick a common unit.
PostgreSQL families are folded incrementally, sometimes across many responses.
Replaying every snapshot to discover the scale would defeat those limits.

## Goals / Non-Goals

Support explicit SI and IEC byte presentation on one PostgreSQL numeric
line or a line family. Keep history, fixed settings, units on other charts,
source checks, deadlines, admission and recovery behavior unchanged.
Exclude arbitrary input units, durations, percentages, tables, multiple
named lines, columns, stacks, new endpoints and history backfill.

## Decisions

1. Extend the existing strict `convert` option. Accept `from: bytes` with
   `to: auto_iec` or `to: auto_si`. Reject an explicit `unit`, including
   blank, in auto mode. Keep the same file, panel and field diagnostics
   during startup and offline checks. Reuse period derivation with base B,
   including /s for rates, no suffix for deltas and the existing change.per
   suffix. A separate switch or unit inference could disagree with captions.
2. Use one request-local scale. Apply identity, gap, reset, lookback,
   counter and sum rules in original units. Select from valid visible
   results after ranking and filtering, before time reduction. Use the
   larger magnitude of each visible member's original minimum and maximum.
   Named lines use their clipped calculated points. Neither thresholds
   nor out-of-range baselines nor hidden lines choose the unit. At equality
   promote, cap at EiB or EB and keep B for zero or sub-byte peaks. Use
   binary KiB through EiB or decimal kB through EB.
3. Keep typed rendering server-side. Scale a bounded set of plot values,
   current and range summaries, and literal and sampled thresholds exactly
   once. Do not mutate shared settings, raw samples or upstream histories.
   Return the selected label to the panel so plots, tooltips, legends and
   threshold inspection agree. Reuse exact-bound reads on zoom and refresh.
   Keep metadata for missing, partial and invalid data. Avoid another read
   or an unbounded buffer. Preserve precision 0–6 when requested. If an
   automatic value would display as a false zero, retain significant digits
   using the scaled reading formatter. Use readable scaled formatting when
   precision is omitted. No display rounding feeds back into calculations.
4. Store sizes, per-database temporary bytes and the independent full
   temporary total in bytes. Ship `database_size_bytes`, `temp_bytes`
   and unchanged `temp_bytes_by_database`. Preserve limits, availability,
   member identities, cadence, thresholds unrelated to bytes and full
   totals. Choose IEC explicitly in the template and bundled graph examples.
   Retain fixed conversion examples in the guide. Keep the local config
   private and ignored, with a public password-free config.yaml.example.
5. No new background work or diagnostics in either binary. Use existing
   config errors, range failures and safe request logging. No new external
   dependencies, listeners, credentials, or access to live PostgreSQL.

## Risks / Trade-offs

- A small visible series can approach zero on a shared axis. Keep its
  numeric reading visible and let the operator isolate it in the legend.
- A large fixed threshold can stretch the axis. Preserve its physical
  value, with threshold input in bytes or bytes per result period. In
  fixed mode thresholds keep their existing display units.
- Operator-supplied SQL units cannot be proved from numeric types. Document
  the contract and check example SQL and typed template bindings together.
- A calculated rate near a boundary can switch units when a peak leaves the
  window. Deterministic scaling keeps the same selection reproducible.

## Migration Plan

Upgrade the dashboard and offline checker before using the new targets.
Back up deployment settings. Adopt each byte SQL alias and output together
under its new name, then select the matching graph. No extra database-size
poll. Convert old threshold settings to the base result units when opting
in. Restore previous graphs, metric definitions and SQL together to revert.
The old MB histories remain under their original names.

## Open Questions

None for this scope. The maintainer will inspect the result after apply.
