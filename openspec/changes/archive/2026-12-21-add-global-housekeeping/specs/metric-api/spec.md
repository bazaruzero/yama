## ADDED Requirements

### Requirement: Housekeeping observations

When self-monitoring is enabled the live endpoint SHALL include an optional
housekeeping object reporting enabled state, last check, last cleanup,
reason, net bytes freed when measured, number of removed segments, cleanup
duration and latest safe operation error for this run. Earlier agents can
omit the object. The history endpoint SHALL preserve earlier series IDs
and append hk_check_ms, hk_rotation_ms, hk_freed_age, hk_freed_size,
hk_freed_both, hk_active, hk_closed, hk_pending, hk_retention_days,
hk_history_days, hk_limit and hk_target. Store sizes in MiB.

#### Scenario: Collect multiple events
- **WHEN** two checks and rotations complete between successful snapshots
- **THEN** the sample includes the maximum duration of each operation and sums net freed space by age, size or mixed reason, without double counting after a failed write
- **AND** an interval with no completed operation has no duration, while an unmeasurable cleanup leaves its reclaimed quantity unknown

#### Scenario: Earlier or disabled policy
- **WHEN** a reading predates the feature or a size or time limit is inactive
- **THEN** absent fields leave gaps and the history preserves the guides effective at each sample
- **AND** disabling self-monitoring does not stop the storage worker

### Requirement: Retained history and previous state

The API SHALL apply one consistent retention view per request across
numeric, text, paginated, dynamic, launch, outage and self series history.
Retain the existing source validation, JSON formats, inclusive range bounds,
ordering, request-wide limits, error handling and cache policy. Return
original samples without inserting state records, resampling or averaging.
The start of a history page remains exclusive for its records.

A request for scalar state at a retained instant SHALL use the last known
reading through that instant, including a surviving predecessor with its
original time and type. A state request at an expired or retired instant
SHALL return absence. The latest endpoint without a cutoff uses current
known state. A continuation that no longer identifies a retained record
SHALL fail as an invalid cursor.

#### Scenario: Shorter policy with a partially retained segment
- **WHEN** the age cutoff falls inside a segment and an inclusive query spans that cutoff
- **THEN** every range route excludes earlier points immediately, includes a point at the cutoff and preserves later points
- **AND** a range entirely before the cutoff returns an empty history

#### Scenario: Sparse server role
- **WHEN** a server role recorded before the visible window remains unchanged and its original segment has been removed
- **THEN** latest and history endpoints inside the retained period report the old value with its original timestamp
- **AND** raw ranges and page records contain no synthetic role change
- **AND** a latest lookup through an excluded time returns source-identified 404 and a page endpoint there is null

#### Scenario: Cross-segment history
- **WHEN** results span a rotation with equal timestamps, mixed types, an empty snapshot and a late arrival
- **THEN** each route preserves its ordering, type, tie and membership rules over the entire request
- **AND** following a page cursor neither repeats nor skips a retained record

#### Scenario: Cursor retired between pages
- **WHEN** a previously issued cursor names a reading that has since expired or been retired
- **THEN** the next request returns JSON 400 without a partial page

#### Scenario: Failure in a later segment
- **WHEN** a read fails after processing earlier segments of a numeric range
- **THEN** the response is a safe JSON 500 without a successful prefix or observations

#### Scenario: Slow read overlaps cleanup
- **WHEN** retirement begins during a valid read
- **THEN** the in-flight read retains its original view until completion or cancellation
- **AND** subsequent reads observe the retirement without reviving late data behind the retired boundary
