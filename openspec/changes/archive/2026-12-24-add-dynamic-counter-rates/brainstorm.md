# Per-database transaction rates

The DBA already collects commits plus rollbacks per database every five
seconds. Databases & Workload needs a stacked chart in tx/s alongside
the existing independent total, commit and rollback lines. A stored
counter by itself cannot answer how busy each database was. Reuse one
query, the existing family history and the same dashboard on demand.

We considered two ways to handle resets. A decrease-only first release
would mirror named rates and need one history. It would invent 6 tx/s
for a rise from 100 to 130 over five seconds when statistics were actually
reset two seconds into the interval. The DBA chose option B, using the
already sampled database_stats_reset in this change. Only that member
loses this pair. A subsequent rise from 130 to 140 over five seconds is
2 tx/s. Stable identifiers, membership-aware totals and deltas are separate
changes.

The existing read-only API already distinguishes a counter from a gauge,
an empty snapshot from a missed collection, and each exact key on a
verified source. Start a fresh baseline within each selection. Use the
time between actual adjacent successful snapshots. Divide before any
averaging, smoothing, selection-dependent stacking or rounding. Keep a
zero inspectable and the first point, a missing key and a reset unknown.

Implementation choices for this iteration:

- Accept rate on family charts and an optional reset_family naming a
  companion dynamic gauge of Unix reset seconds. Keep the feature generic
  for grouped and standalone counters. Read both histories under the same
  timeout, source and bounds. A sparse gauge can omit unchanged times or
  unknown keys. Suppress a pair on positive evidence of a reset since its
  baseline. An unavailable companion request must fail the panel.
- Derive rates on the dashboard server and retain bounded original
  membership and pair results for the browser. The first selected frame
  can never contribute a rate after local zoom. This keeps Go and the
  browser in agreement without another history request for every gesture.
- No extra polling or storage, no changes to credentials or launcher.
  Keep the local template edits for MET-01 separate from the feature
  commit. Document a self-contained example in tracked operator material.
  Stop after implementation and tests for DBA review.

Starting revision was ba4c2778f2f5a7a32fdcd4fe3364c30749cd5a8e on main.
