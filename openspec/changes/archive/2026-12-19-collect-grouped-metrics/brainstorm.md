# One observation for related metrics

Two Waits panels can disagree even with the same UTC timestamp. The scheduler stamps jobs before SQL starts. In the sandbox, six queries read pg_stat_activity, including separate totals and detail for wait events. A short lock can disappear between reads, even on one connection.

## What to share

A common MVCC snapshot only synchronizes visibility of ordinary rows. PostgreSQL can read current wait information again in the same transaction. Pinning every job to one session would also serialize unrelated work. Existing multi metrics cover a fixed set of numbers. Derived totals alone cannot recover user or state dimensions discarded in an event breakdown.

The maintainer selected the pgwatch-style shared SQL approach. Take one MATERIALIZED activity CTE and compute six columns from it. Keep SQL in the DBA's hands and transfer only aggregates. A group has one query and schedule. Each output name selects one column. Scalar numbers and text use their ordinary SQL types. Multi and dynamic values travel as JSONB objects, which allow fixed and changing keys in the same row.

## What operators see

Keep the normal series names, HTTP endpoints and storage encodings. Validate everything and save together or skip the failed observation. Keep changes_only local to each output. Leave other jobs concurrent. Use readable sandbox names for all abbreviated metrics and update both dashboards, including inherited wait colors. Document how operators can retain old names and explain the separate history after a rename. Include a configuration example in both agent and metric templates.

Check success with one query, aligned totals and detail, empty results, bad data, cancellation and storage failure. Preserve the existing filters and connection budget. A shared result cannot detect events between polls or ensure that independently averaged charts match at all zoom levels. No new dashboard arithmetic, database objects or dependencies are needed.
