## Context

The merge reader copies complete values before leaving each Badger transaction.
A stream already reuses its backing storage on the next page. During the first
page, growing the slice repeatedly copies data and keeps earlier allocations
reachable through previous rows. A self history page of 128 samples at 680 bytes
needs 85 KiB of payload. Scalar rows can be much smaller.

## Goals / Non-Goals

Reduce allocation at the common copy site. Preserve lifetime, cancellation,
ordering and record boundaries. No global pool, change in configuration,
hard RSS target or change to the writer.

## Decisions

- Wait for a short run of records before reserving additional capacity.
  Use measured widths and the reader's row limit. Avoid predicting a full page
  from a single large text value. Keep the reservation at or below 128 KiB
  using safe arithmetic. Never shrink an existing allocation.
- Keep normal growth for wider subsequent rows. The existing byte check happens
  before admitting another row. A single large row must still pass intact.
- Keep storage local to the current stream. A process pool would need eviction,
  synchronization and an independent budget. A self-only change would leave
  other history reads paying the same growth cost.
- Compare identical old and new agent processes on disposable storage. Measure
  external RSS, Go allocations and collection overhead separately. Evaluate
  runtime limits externally. Any possible future settings belong under `agent`.

## Risks / Trade-offs

Short and uneven pages can overestimate width. Delay speculative allocation
and test skewed input. Overlapping scans multiply memory use. Keep the reserve
bounded per stream and preserve existing read concurrency. RSS can remain high
after collection, so report the time window and GC activity.

## Migration Plan

Deploy or roll back the binary normally. No data or configuration migration.

## Open Questions

None for the reader. Process memory policy is a separate investigation.
