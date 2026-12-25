## Context

PostgreSQL numeric charts have separate renderers for named series,
families and stacks. The current typed fetch reads one named metric.
Rendering already has access to visible transformed frames, threshold
evidence and the existing automatic formatters.

## Goals / Non-Goals

Extend explicit automatic targets to existing PostgreSQL numeric charts.
Keep one scale per visible view. Preserve the byte and duration ladders,
typed validation, default charts and collection. Retain the rules for
unconverted plots, fixed conversions, ratios, tables and OS panels.

## Decisions

1. Validate existing chart and source fields first. Permit the new forms
   only for a valid automatic conversion. Reject an explicit unit, ratios,
   incompatible declared units or bad precision at startup and offline. Report the
   file, graph and field. All inputs share one declared source unit.
2. Read each visible named input with the existing verified numeric
   history API and input window. Retain order, hidden controls, colors
   and prefix labels. Bound work with the panel slot, shared timeout and
   existing per-input limits. Avoid new unbounded fan-out or background
   work. Honor cancellation on source changes, shutdown or timeout.
   Discard partial visible results on failure or incompatible stored
   input types at runtime. Reuse current panel states,
   incident grouping, safe logging and recovery. No new diagnostic events
   for either program.
3. Use the greatest visible magnitude for independent lines and adjacent
   columns. For stacks, keep the largest simultaneous total after valid
   calculations, selection, ranking and last-value resolution. Capture it
   before averaging. Also consider a larger plotted interval sum on dense
   delta stacks. Adding independent maxima would invent peaks. Keep the
   existing errors on negative or non-finite stacks.
4. Select once on render-local options. Apply that scale to the entire
   stack, summaries, values, both threshold kinds and any data used for
   area smoothing. Preserve precision, period, raw legend statistics and
   nonzero small readings. In tooltips and accessible text preserve raw
   and smoothed pairs, the missing marker for estimates and a single
   time basis on both initial load and resize. Keep source history and
   configuration unchanged.
   Use the existing verified range request path for typed charts on zoom,
   refresh, selection changes, Reset and standalone views.
5. Provide opt-in examples in configs/ and template/ using raw sources.
   Keep existing polls and histories unchanged. Use IEC for shipped
   byte charts. Explain the separate version floors.

## Risks / Trade-offs

- Different input units cannot be inferred from arbitrary SQL. Document
  the shared input contract and reject incompatible declarations.
- A hidden large series or a large threshold can swamp the plot. Exclude
  both from selection and retain the duration overflow fallback. Include
  overwritten readings in the fallback check when the legend retains
  their statistics.
- Extra named inputs consume the same timeout. Request only visible
  ones and verify partial failure, source changes and selection recovery.

## Migration Plan

Use yama-web and the yama template checker at 0.35.0 or later before
enabling the new combinations. A compatible serving agent can stay in place.
Use thresholds in the declared source units per result period. Restore
prior graph definitions before downgrading. No history rewrite is needed.

## Open Questions

None within this scope.
