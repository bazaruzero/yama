## Context

The dashboard has verified scalar pages with types and verified family
snapshots. A graph can calculate over these histories without changing
the metrics stored by the agent. Display labels alone carry no type or
unit evidence. The graph must declare compatible input units.

## Goals / Non-Goals

Cover rollback and cache hit percentages, decimal MB and MB/s, and a
signed storage change with an optional time basis. Keep original values
available for other graphs. Do not add a formula language or growth panel.

## Decisions

1. Use a single named metric or a family line graph as the primary input.
   A ratio names the other counter of the same shape. The inputs declare
   equal base units. Support a total denominator and a sum of both operands.
   Exclude stacking of percentages and signed results. Use exact source,
   identity and interval matches including both endpoints. Compute each
   pair before matching. Keep optional member reset evidence. For a total,
   divide the compatible sums once, retaining partial coverage.
2. For each signed result at time t, find the last real gauge at or before
   t minus the lookback, at most the stated tolerance before that target.
   Default to exact matches. Read the needed lead-in and emit only selected
   endpoints. Never bridge disappearance or identity replacement. Divide
   by actual elapsed time in the requested basis if configured.
3. Convert bytes to decimal MB or GB once, after calculating. Precision
   controls display rounding only. Thresholds already use displayed units.
   Keep earlier free-text unit behavior outside explicit calculations.
4. Reuse typed scalar history, including the exact start only if measured
   there. Give derived reads a documented bounded page budget large enough
   for a three-hour window at five seconds. Keep source-bound family reads,
   admission, deadlines, cancellation and history budgets. Discard partial
   reads. Use exact requests for range changes, with no reuse of a computed
   series as raw zoom evidence. Reuse existing safe request diagnostics.
   No change to collection diagnostics.

## Risks / Trade-offs

A limited history may omit the baseline. Mismatched cadences can leave
no valid intervals. Explain these outcomes and keep the chart honest.
Check every subtraction, sum, ratio and conversion for representability.
Keep transformations on compatible line presentations with explicit
errors elsewhere. Do not guess units from a metric name.

## Migration Plan

Enable graph fields only on supported dashboards and point to original
byte values. Keep earlier MB inputs for old charts. To revert, restore
previous graph entries before removing any newly introduced byte output.
Keep all stored history and existing collection schedules.
