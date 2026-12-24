## Context

The existing template collects transactions_by_database as a counter and
database_stats_reset as a changes-only gauge in one PostgreSQL group.
Both carry the same quoted database keys. Unknown reset times are omitted.
The dynamic snapshots route already returns a type and source proof.
Named rates use original samples and the dashboard has separate Go and
browser family renderers.

## Goals / Non-Goals

Give the DBA independent rates on family lines, stacked columns and areas.
Retain observed zero, exact identities, panel limits, visibility and original
history. Keep the existing total, commits and rollbacks as separate lines.
Defer deltas, reused database names, aggregate repair and changes to SQL or
storage. Do not infer a reset from a role switch or from missing polling alone.

## Decisions

### Graph contract

Extend the strict Boolean rate option. An optional reset_family is a nonblank
YAML string naming a different dynamic gauge on a family rate graph only.
Reject other uses, tables and OS rates during local startup validation with
file, graph and field context. No agent lookup at startup. At read time,
explain a non-counter history or non-gauge companion in the panel. Preserve
existing mixed-type safeguards. Do not present invalid types as rates.

### Bound the two history reads together

Option B protects positive increases across statistics resets. A decrease-only
design would display false work. A new agent calculation would duplicate
existing history and make older data less useful. Instead, for a configured
companion, request both histories on the same verified source, in the same
inclusive window, under the existing panel slot, cancellation and deadline.
If a response is too large, divide the window into disjoint inclusive pieces
and process older pieces first. Keep a single accumulator across boundaries.
Retain at most a bounded response per side plus ongoing member state.
Fail the whole panel if either request fails. Invalidate the source on
conflict. Reuse family request diagnostics once per logical family with
the existing suppression, safe identifiers and recovery rules. There is no
new agent event or additional query to PostgreSQL.

### Pair calculation

Start with no baseline on every selection. For each pair of adjacent
successful counter frames at p and t, match exact keys. Accept finite
nonnegative increases over strictly positive elapsed seconds. Resolve
fractional seconds with the named-rate arithmetic. Update the baseline even
on a decrease or reset. A missing key ends its continuity, an empty frame
ends all continuity, a missed poll contributes no frame.

For a matching key, break the pair when a companion observation collected in
(p, t] reports a reset time later than p. A timestamp may be slightly ahead
of the cycle wake time because the query runs afterwards. No predecessor
lookup is needed for this Unix timestamp contract. Ignore other keys and old
timestamps repeated when another key changes. The companion must be sampled
together with the counter or report the reset by the affected observation.
Unknown timestamps, including an empty changes-only history, supply no reset
evidence. Use decrease detection regardless. Keep only relevant pending
markers since the last baseline.

### Projection and zoom

Feed valid rates at t into existing resolution, stacking and smoothing.
Distinguish missing rate frames from measured zero. Use each key's valid
pairs for min, max, mean and hover, and show Current only for a valid latest
pair. Use named-rate precision. Retain identities even for a baseline alone.
Keep gaps in lines including across neighboring display intervals.
Keep reset boundaries for area smoothing as well. Another member can keep
a frame occupied when a counter decreases or a matching reset is reported.
Preserve that distinction through interval reduction and local redraw so
the smoothing window cannot fill the reset or mix its two sides.

Retain the usual bounded original frames for zoom. Carry valid pair results
aligned with the original frames and exact keys. Missing pair results must
stay absent. Verify mode, membership, order, finite values, bounds and source
before reuse. Ignore every rate on the first frame inside a local selection.
All subsequent pairs are still adjacent in the selected window. This avoids
duplicating reset logic in JavaScript. Fall back to a verified fetch when
coverage is absent or invalid.

## Risks / Trade-offs

- Two reads increase request cost. Both use the existing dynamic budget
  and are only needed on a panel with a reset reference.
- Unreported resets and name reuse can still hide discontinuities. Explain
  both limitations. Never use zero as an unknown marker.
- A companion transport failure leaves the chart unavailable. Silent fallback
  to unguarded rates would misrepresent the configured behavior.

## Migration Plan

Install yama-web 0.20.0 or newer before opting in. Use an agent providing
the existing dynamic route. Enable the two outputs and add the new chart.
Remove reset_family and disable the family rate or remove the chart before
downgrading. No Badger migration or history rewrite is required.

## Open Questions

None for this scope. The local MET-01 template remains separate from the
reviewed feature commit.
