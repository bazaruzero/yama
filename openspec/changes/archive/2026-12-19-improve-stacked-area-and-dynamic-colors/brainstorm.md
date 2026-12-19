# Stacked areas and dynamic colors

Starting revision 1aa4618cc1ac9f5752de9427411ba243475dea80 on main.

The DBA wants to follow the composition of PostgreSQL activity as waits come and go. The reference shows opaque, continuous bands with straight edges. Constant re-ranking and steps make a changing workload look fragmented. The maintainer reviewed the alternatives, selected the following behavior and authorized implementation as one change. Hold after apply for their review.

## Which data can be stacked?

Both exact numeric series and dynamic families. Named layers follow YAML order from the bottom, even across different parents. Honor named color overrides. For counter charts, compute individual per-second changes first, then stack commits and rollbacks. A separate total would double count them. Keep family rates unsupported.

## How should layers be ordered?

The current largest-first ranking moves a wait when its value overtakes another. Ranking by mean or total for the whole period would still shift layers on refresh and zoom. Use a stable alphabetical family order instead, with optional stack_order priorities at the bottom. Unlisted keys follow, absent priorities reserve no space. Toggling or restoring categories preserves relative order. Keep column ordering unchanged.

## What does a missing key look like?

The DBA chose adjacent samples over half intervals. Taper to zero thickness at the neighboring observation. One report at second 10 between missing keys at 5 and 15 forms a triangle spanning ten seconds. A lower band's disappearance moves the bands above without changing their thickness. The first apply omitted smoothing, midpoint steps and point decorations. Later feedback adds smoothing only inside continuous runs.

## What about an empty result?

The DBA chose tapering over a break or a marked baseline. With successful empty snapshots at 10, 15 and 20 seconds, reach zero at 10 and rise from 20. Offer No observations. Missing keys do not invent readings, change summaries or replace missing current values. Measured zeros remain real. Do not infer an outage from elapsed time. Unchanged results can be suppressed independently of collection failures.

## How to distinguish colors?

For family we, IO:WALSync and Lock:extend receive nearly identical purples today. Choose contrasting colors using actual neighbors across the range and preserve assignments during refresh, zoom and selection. Prefer a fine separator at unavoidable conflicting contacts over repainting known categories. Apply the palette to dynamic areas, columns and lines. Separators only belong to stacked marks.

## Compatibility and checks

Use full opacity by default on areas only. Keep explicit transparency. Allow chart stacked_area on named metrics but reject any simultaneous column_chart. Keep all historical family precedence rules. Preserve source checks, inspection, summaries, thresholds, dense histories and both zoom paths. Existing API and storage are sufficient. Use Go tests and local browser fixtures, including dense histories, to verify these choices. Changes to collection, storage, API and outage detection remain outside this work.

## Maintainer feedback after first apply

A 30-minute plot at five-second cadence has roughly two pixels between measurements on a 770-pixel plot. On the DBA's Wait Event Types graph this produced narrow spikes. The maintainer compared interval means, a centered weighted mean, peak snapshots and mean with a peak overlay using the same reconstructed graph. They chose the centered weighted mean with an 11-pixel target and configurable smoothing_px. Preserve actual and smoothed readings, original statistics, independent runs, zero barriers, rate resets and existing detail limits. Accept changes to the latest half-window as measurements arrive. Include both sandbox wait panels in this change and stop again after apply.

## Maintainer feedback on sparse Wait Events

The fixed wait counts already look good. A dynamic query omits keys that have no matching sessions, so independent averages end whenever a key disappears. In the visual comparison the DBA chose one common window with absent members contributing zero only to the display calculation. Show a dash for the missing observation and the plotted estimate in parentheses. A fully empty or zero frame remains a barrier.

The DBA chose the third color preview and automatic grouping. Derive the order and base hues from the named Wait Event Types chart. Keep related events contiguous with contrasting shades of their category color. The sandbox uses wet.* and we, whereas the optional examples use we.* and wait_activity. Keep both sets internally consistent. Hold for a new inspection after apply.
