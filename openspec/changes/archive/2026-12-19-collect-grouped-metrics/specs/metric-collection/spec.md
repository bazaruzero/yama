## ADDED Requirements

### Requirement: One result for a group
The agent SHALL run a due enabled group once in a single connection slot with one timeout and the cycle UTC timestamp. A queued or running group SHALL skip its next overlapping dispatch. Independent jobs retain their schedules. The result MUST have exactly one row, with each output name appearing once as an exact column alias in any order and no other aliases. Reject SQL NULLs, incompatible types, invalid values, cancellation, deadline, query and final cursor errors before publication. Retry on the existing job schedule.

Gauge and counter outputs SHALL accept finite numbers from native PostgreSQL smallint, integer, bigint, real, double precision and numeric columns. Text SHALL preserve valid UTF-8 strings of the standalone text types. Multi and dynamic outputs MUST be JSONB objects with finite numeric values. Multi keys SHALL exactly match columns. Dynamic keys SHALL satisfy the existing category and snapshot limits including a maximum of 256 keys and 256 UTF-8 bytes per key. An empty dynamic object is a successful empty snapshot. The agent SHALL publish the original output names and multi child names without a group prefix. The group name SHALL identify only the job.

#### Scenario: Consistent observations
- **WHEN** a query returns a numeric column, text, event counts as a dynamic object and type totals as a multi object
- **THEN** all outputs come from that one row and share the source and UTC cycle timestamp even with multiple workers

#### Scenario: Quiet period
- **WHEN** the dynamic object is empty and a multi child is zero
- **THEN** the agent records a successful empty family and the numeric zero

#### Scenario: Invalid result
- **WHEN** a column is missing or duplicated, a second row arrives, a JSONB key has a string value, the cursor fails or the query times out
- **THEN** no output is published and a later poll can succeed

#### Scenario: Slow group
- **WHEN** a group is still running when due again
- **THEN** the scheduler skips that group once without dispatching individual outputs
