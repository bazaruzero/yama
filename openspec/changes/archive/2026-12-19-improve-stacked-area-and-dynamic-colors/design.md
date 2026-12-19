## Context

YAMA serves SVG from Go. Raw history coverage allows a second renderer in the browser to redraw the same panel. Family columns and lines currently share value ranking for layout or hit testing. Named stacks already compute rates, join exact instants and preserve the original legend. Reuse those paths without involving PostgreSQL or changing public protocols.

## Goals / Non-Goals

Make changing composition readable in both renderers. Preserve measurement identity, adaptive detail, source isolation, existing configuration compatibility and controls. Keep named column order and dynamic column ranking. Exclude collection, outage inference, family rate calculation and new dependencies.

## Decisions

### D1. Explicit mode and optional exact priorities

Validate the effective mode after the existing family column override. A named chart accepts only stacked_area as an explicit chart value and rejects either explicit column_chart value with it. Accept stack_order only on an effective family area. It is a sequence of distinct, nonblank case-sensitive strings, preserving exact spelling. An empty list is equivalent to omission. Reject malformed options at startup with file, graph and field context. Keep table and unknown field checks strict. An explicit mode avoids inferring a new chart type from dotted names.

### D2. A common stack and sparse geometry

Route named areas through the existing named stack and its rate transform. At equal instants use its last-value rule. Join the visible timestamp union without fabricating readings between asynchronous sources. Apply the existing invalid-stack checks to visible values. For dynamic areas without inherited groups, sort by priority and then exact UTF-8 key. D6 defines grouped order. Rank dynamic columns by value as before. Use the configured order for named stacks.

For each pair of adjacent frames merge their ordered positive layers. Accumulate both boundaries in the same order on both sides, contributing zero thickness for an absent endpoint. This permits linear tapers for new or removed layers without inventing values or allocating a time-by-category matrix. Join adjacent faces of a layer into closed paths to avoid per-frame seams. In the base geometry a missing key between two observations separates runs. Drop area zero circles and sample markers. A single timestamp retains inspection without extrapolating a duration. Use opaque fills by default and keep explicit opacity on the data. Draw thresholds after the stack.

For dense histories retain the original budgets and mean rules. Interpolate neighboring occupied interval centers and retain clipped outer coverage. Never connect through a wholly unobserved interval. Distinguish an actual empty successful family snapshot from no snapshot or visibility filtering. A raw successful empty result creates a time target for No observations without a fabricated series. Preserve the existing no-categories state when the entire range is empty. Only observed values count toward current and statistics. D7 permits labeled estimates in inspection.

### D3. Equivalent local redraws

Keep the existing source-bound coverage protocol private to the dashboard. Carry the named mode and effective family order safely into redraws. Treat malformed metadata as ineligible for local reuse. Preserve original exact series keys for filtering and the existing shortened labels for display. Use the same geometry, time positions, errors and visibility rules after local zoom as after a fetch. Test raw vectors against both renderers. Do not change zoom eligibility or store derived samples.

### D4. Stable dynamic colors

A hash alone cannot distinguish IO:WALSync and Lock:extend. Reassigning by position would change colors on every refresh. Allocate from contrasting candidates, scoring separation from actual neighboring series across the plotted frames and discouraging reuse. Reserve existing assignments first. Keep a bounded, synchronized, in-memory palette per agent, source and graph with capacity for at least a full normal family window, retaining recently absent entries. Never use unbounded user-provided request identifiers as cache partitions. Color the legend and plots from a single assignment and supply it with local coverage. Use the same base colors for tooltip markers. Lines have no separators. On a stacked chart draw a fine neutral divider only on a shared edge between two insufficiently distinct visible positive bands. Do not outline isolated bands or create hit targets. Respect opacity, including zero.

### D5. Adaptive area smoothing

Accept the optional nonnegative integer smoothing_px on effective areas only. Default to 11 and honor explicit zero. Configure both wait graphs in sandbox/graphs.yaml, preserving the maintainer's existing colors, opacity and CPU position at the bottom. D6 obtains this order from the named graph. No version change beyond the current minor target.

Keep the unsmoothed SVG as a no-script fallback. The browser measures the actual CSS distance between the two plot edges after layout. Use one projection for fetched SVG and local redraws, including displayed intervals without reusable raw history. Retain immutable, bounded base readings, positions, order, empty frames, resets and edges. Recalculate after resize without a fetch. Preserve the axis and thresholds and ensure taller stacks cannot clip or cause non-finite paint.

Choose a convenient full window near effective seconds times smoothing_px divided by plot width in CSS pixels. Round to the nearest of 5, 10, 15, 20, 30, 45 seconds, 1, 1.5, 2, 3, 5 minutes and similar shorter or longer durations. Prefer smaller on ties. Estimate cadence from positive timestamp spacings or the base interval width. Bypass for zero width setting, unresolved cadence or windows no wider than cadence.

Apply one independent centered pass to each continuous series run after rate conversion and adaptive resolution. Weight each reading within half the window by window + cadence - 2 × absolute time distance. At five-second cadence over 30 seconds this yields 1, 3, 5, 7, 5, 3, 1. Renormalize at edges and never filter previous smoothed results. Preserve the interval mean as the base value at dense resolution. By default a missing member ends its run. D7 permits a shared window for dynamic families. A reset cut, empty frame, missing interval or all-zero visible timestamp separates runs. Pin all-zero frames to zero. Individual measured zeros in a nonempty stack participate in the mean. Preserve tapers, singletons, relative order and real hit identities.

Keep base values and legend summaries. Append the filtered value in parentheses when enabled and effective, with matching accessible detail and units. The newest half-window can change as data arrives. Keep thresholds, transparency, visibility and stable colors. No new requests, public fields, dependencies or logging.

### D6. Family grouping and source colors

For an effective family area accept an optional stack_groups mapping with inherit_from and metric_prefix as required nonblank strings, an optional nonblank separator (default colon), and optional shades (default and supported value contrast). Resolve after all graphs load, including forward references, in the same graph file. Use a named non-table chart. Keep each matching metric's configured position and optional explicit color so the renderer can also inherit its actual fallback palette color. Reject unresolved, self, family or table sources, no matches, empty or ambiguous category names, malformed fields or unknown options with safe diagnostics. No additional source requests.

Match the exact case-sensitive part before the first literal separator, or the entire key if unseparated. CPU belongs to CPU and IO:DataFileRead belongs to IO. IOOther must not match IO. Each group occupies one band of consecutive layers in parent order. Use UTF-8 byte order within each group and for unmatched groups at the top. When stack_groups is enabled, an explicit stack_order lists leading category names. Without it the existing exact-key behavior is unchanged. Missing categories take no space. Use the resolved order for both grouped legend and plot, local and server rendering. Preserve complete key identities. Keep group overrides independent of the parent panel's current visibility and data.

Anchor the first assigned shade to the category base, including CPU. Generate lighter and darker contrasting shades of that hue, reuse bounded source-specific assignments and keep thin dividers for near matches. Maintain automatic colors for unknown groups. No palette index or shade depends on changing counts. The private zoom data already carries the order and exact assigned colors. Keep selection and legend indexes consistent when changing display order.

### D7. Optional shared smoothing window

Only effective family areas accept smoothing_missing, either break (default D5 behavior) or zero. Use the existing duration, cadence, weights and edge normalization in both modes. Within each uninterrupted run of nonempty positive visible totals use the same timestamps and weight denominator for every visible member in zero mode. Absence contributes only to this denominator. The sum of projected layers must equal the weighted mean of the base frame totals. Keep measured zeros distinct. Do not extrapolate across empty or all-zero visible frames, entirely hidden frames, reset cuts or unobserved intervals. No inferred observations between timestamps. Dense data uses the existing observed interval means, then one pass over occupied intervals.

Make a positive projected layer without a base reading inspectable as an em dash with its projected value in parentheses, including in accessible readings. Keep the original measurements, legend statistics, source coverage and payloads unchanged. Discard temporary display targets on bypass or redraw. Bound the output by 48,000 visible values and 3,000 times. Do not allocate a dense time-by-key grid. If an expanded display would exceed the budget, use the original unsmoothed area and single readings for the entire projection. Preserve the no-script view and existing overflow fallback.

## Risks / Trade-offs

- Sparse data can reflect filtering or a failure. Only successful empty snapshots establish an empty result. Do not infer missing collection from time.
- Limited palettes cannot guarantee unique colors for every identity. Preserve stability with local dividers and bounded retention. A restart or cache eviction can reset an assignment.
- Rendering implementations can diverge. Exercise sparse and dense modes, empty results, partial visibility, transparency, hover, rate resets and local versus fetched zoom.
- Keep diagnostics for both programs unchanged. No new requests, logs or sensitive context. Preserve the existing request timeout, cancellation and concurrency limits.

## Migration Plan

Deploy yama-web 0.10.0 and restart it before using new fields. Existing agents, stored data and files remain compatible. To roll back remove stack_groups, smoothing_missing, smoothing_px, stack_order and named chart: stacked_area. Specify transparency explicitly to retain a previous opacity.

## Open Questions

None blocking. Maintainer review of the uncommitted implementation precedes verification and archive.
