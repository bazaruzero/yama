## MODIFIED Requirements

### Requirement: Restricted dispatch and health

The agent SHALL discard obsolete queued work before SQL and ignore stale
role results. On the first SQLSTATE `55000` from restricted SQL in a cycle,
it SHALL keep the failure, pause further restricted dispatch and request
one fresh check, coalescing concurrent requests. Excluded and unknown-role
parents SHALL contribute once each to Suspended. A pause SHALL preserve
prior history and incidents and SHALL NOT count as an execution, skip,
success or failure.

#### Scenario: Role changes with queued work
- **WHEN** a newer role decision excludes a job that has not sent SQL
- **THEN** no SQL, zero, empty snapshot, measurement or job outcome is produced for that job, with only explicitly bound diagnostic state eligible for recording
- **AND** a suspended group counts once even during an outage

#### Scenario: Reuse of the session that checked the role
- **WHEN** a queued worker waits for the session used by a check that detects a change or fails
- **THEN** the worker cannot use that session to run SQL under the previous decision

#### Scenario: Concurrent recovery state errors
- **WHEN** several restricted statements from one cycle report `55000` while an earlier check is in progress
- **THEN** the failures remain visible, pre-error results cannot resume dispatch and a single fresh check releases only matching pending jobs
- **AND** failed jobs are never retried within their cycle

#### Scenario: State error unrelated to promotion
- **WHEN** a recheck confirms the same role
- **THEN** eligible pending jobs can proceed and only a later successful collection clears the failed parent's incident
- **AND** ordinary errors and unrestricted jobs do not request role rechecks

### Requirement: Select a query for the connected PostgreSQL major

For each verified connection period the agent SHALL choose the one variant
whose inclusive bounds contain the PostgreSQL major, then apply the parent
role. Jobs without variants SHALL retain their existing SQL. Missing major
information or no matching range SHALL suspend the versioned parent once
without sending its SQL or producing a measurement, job outcome or synthetic
recovery. Only explicitly bound availability metadata MAY record the reason. A different major SHALL require a fresh selection before SQL.
The agent SHALL detect a restarted source even when all jobs are excluded.

#### Scenario: Upgrade changes the SQL
- **WHEN** a job has ranges 12 through 16 and 17 onward and the server changes from 16 to 17
- **THEN** only the first SQL runs on 16 and only the second on 17 under the original parent name and result contract
- **AND** a role restriction applies to either variant

#### Scenario: Gap, unknown or no variant
- **WHEN** no variant matches or the server did not provide a usable major
- **THEN** independent jobs remain scheduled and the unmatched job is suspended without a role check for that job
- **AND** a later compatible connection resumes it on a fresh cycle with no catch-up

#### Scenario: Worker limit after a version change
- **WHEN** the number of enabled version-compatible jobs changes on reconnect
- **THEN** Self Monitoring reports the smaller of that count and the configured connection limit, including zero when no job is compatible

### Requirement: One result for a group
The agent SHALL run a due enabled and eligible group once in a single connection slot with one timeout and the cycle UTC timestamp. A queued or running group SHALL skip its next overlapping dispatch. Independent jobs retain their schedules. The result MUST have exactly one row, with each output name appearing once as an exact column alias in any order and no other aliases. Reject SQL NULLs, incompatible types, invalid values, cancellation, deadline, query and final cursor errors before publication. Retry on the existing job schedule.

Gauge and counter outputs SHALL accept finite numbers from native PostgreSQL smallint, integer, bigint, real, double precision and numeric columns. Text SHALL preserve valid UTF-8 strings of the standalone text types. Multi and dynamic outputs MUST be JSONB objects with finite numeric values. Multi keys SHALL exactly match columns. Dynamic keys SHALL satisfy the existing category and snapshot limits including a maximum of 256 keys and 256 UTF-8 bytes per key. An empty dynamic object is a successful empty snapshot. A paired status MAY distinguish a known lack of availability from a successful empty result. The agent SHALL publish the original output names and multi child names without a group prefix. The group name SHALL identify only the job.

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

## ADDED Requirements

### Requirement: Consistent availability evidence

A bound dynamic output SHALL require a known text code and the original one-row, exact-alias and type checks. Populated values including zero SHALL permit `ok` or `partial_privileges`. Only an empty object SHALL permit `empty`, `checksums_disabled`, `insufficient_privileges` or `unavailable`. Unknown, contradictory or null inputs SHALL fail the entire observation. The collector SHALL keep all valid peers in an explicitly unavailable result.

#### Scenario: Disabled checksums
- **WHEN** the group reports checksums_disabled with an empty family and valid transaction counters
- **THEN** the transaction counters, status and empty boundary are retained together

#### Scenario: Actual zero
- **WHEN** a checksummed database has zero failures
- **THEN** the database reading remains a measured zero

#### Scenario: Partial privileges
- **WHEN** a role can read the size of one database but lacks access to another
- **THEN** the group retains the readable database and identifies incomplete coverage

### Requirement: Availability on selection and poll failure

A bound status SHALL distinguish a confirmed unsupported version, unknown version, excluded role, unknown role, explicit insufficient privilege and failed poll. Record only observed causes and keep them separate from measurements. Do not create a measurement or successful group on failure. Scheduling, worker caps, cancellation and incident accounting SHALL remain intact. A successful poll SHALL supersede previous reasons without allowing a stale result to replace newer evidence.

#### Scenario: Version and role changes
- **WHEN** a supported version is followed by an excluded role and later a successful poll
- **THEN** the excluded state is distinguishable at its time and the later success clears it

#### Scenario: Failed poll
- **WHEN** a poll fails without evidence of a permission error
- **THEN** only a generic poll failure is recorded for the opted-in status
- **AND** a missed schedule or shutdown alone does not assert that failure
