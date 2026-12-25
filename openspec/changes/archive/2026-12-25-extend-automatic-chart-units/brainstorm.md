# Unit selection for comparisons and stacks

Base `e91f33995946d5121933d2ec56d256ae307b8f96` on main. The maintainer
requested both remaining changes in sequence. The duration change is
archived. This is the last planned step for automatic units.

A DBA comparing two databases needs a common axis. Two independent
600 KiB lines should use KiB. If those same values occupy one stack,
the top is 1.171875 MiB. If they peak at separate times the stack can
still fit in KiB. The unit must follow the current range and selection.

## Options considered

1. A single maximum over all segments is simple but ignores stack height.
2. Summing each series maximum can promote an entire chart because of
   peaks that never occurred together.
3. Use the chart's actual aggregation. Independent readings select by
   magnitude. Stacks select by concurrent visible totals and account for
   interval sums of deltas. This matches what the operator can inspect.

Choose the third approach. Capture simultaneous totals when the existing
bounded renderer has each frame. Retain a maximum instead of storing a
second copy of history. Share the existing output path for IEC, SI and
durations. All inputs on one graph have one explicitly declared unit.

## Scope

Keep graph shapes, source verification, rates, changes, gaps, reset
handling, ranking, raw thresholds and precision intact. Only explicit
automatic conversions gain new chart forms. Keep optional examples in
both public configurations and leave default polling unchanged. No change
to the PostgreSQL agent, recorded values or public API is required.
