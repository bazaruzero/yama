## Context

Existing PostgreSQL byte lines select one scale per render from the
absolute peak of calculated, visible, unrounded values. Checkpoint SQL
already returns milliseconds. A fixed divisor cannot handle both a short
wait and a duration of several hours.

## Goals / Non-Goals

Reuse the verified line pipeline for numeric durations, including rate,
delta and signed change. Preserve all earlier settings and the existing
bounds on history and rendering. Exclude new chart shapes, timestamps,
unit inference and new polling.

## Decisions

1. Extend strict `convert` with `to: auto_duration` and one of
   `nanoseconds`, `microseconds`, `milliseconds` or `seconds` as `from`.
   No explicit unit, even blank. Check graph shape and incompatible
   transformations first, then the mapping, unit and precision. Keep
   file, panel and field errors at startup and the existing safe offline
   diagnostics. Without conversion the original behavior applies.
2. Reuse one request-local selection for bytes and durations. Compare in
   the declared units to avoid overflowing an intermediate nanosecond
   total. Select the largest applicable unit in ns, µs, ms, s, min, h, d
   at factors 1000, 1000, 1000, 60, 60 and 24. Keep the source unit for
   zero-only selections and clamp nonzero extremes at ns and d.
   Preserve the rate or change basis once. Use the same scale for small
   nonzero readings, summaries, plotted values and both threshold sources.
3. Retain all transformations and raw threshold inputs in the original
   units per result period. Hidden lines, rejected samples, excluded ranks
   and thresholds never select a scale. Never rescale shared configuration.
   No new reads, workers, shutdown logic, incidents, or diagnostics in
   either binary. Existing timeouts and history limits continue to apply.
4. Reuse the checkpoint counter in configs/ and provide an opt-in example
   in template/. Leave the default job set and existing histories intact.

## Risks / Trade-offs

SQL can supply a different unit than declared. Make the operator choose
one explicitly and include a checked example. Subsecond values can vanish
with fixed precision. Retain the automatic formatter's nonzero fallback.

Converting a very large finite threshold or a hidden legend statistic to
a finer unit can overflow. If the selected unit would overflow either,
keep the source unit for the entire view. Check the existing summaries
and thresholds without another history read.

## Migration Plan

Upgrade both programs to 0.34.0 before opting in. Omit the fixed label,
set the actual source unit and express thresholds in that unit per result
period. Restore the former graph configuration before downgrading.

## Open Questions

None for the requested scope.
