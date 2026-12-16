## MODIFIED Requirements

### Requirement: Incident reporting

The agent SHALL report an initial failure and changed reason immediately.
At INFO and ERROR it SHALL aggregate identical failures into one-minute
repeat notices with repeat counts, independently of stats. DEBUG SHALL show
each occurrence. Confirmed source connection failures SHALL share one
incident across metrics with the number of affected metrics. Other failures
SHALL remain metric-specific. At INFO or DEBUG recovery SHALL give the
failed attempt count and elapsed outage time. Logging settings SHALL NOT affect scheduling. During source recovery only verified connectivity can resume scheduling.

#### Scenario: Shared outage

- **WHEN** many metrics lose connectivity to one source
- **THEN** the first loss is immediate and repeated source errors are grouped until connectivity returns
- **AND** the statistics still count every failed job

#### Scenario: Persistence outlasts the connection

- **WHEN** a query succeeds before a connection loss and finishes storing its result after the loss
- **THEN** that earlier query does not signal connection recovery

#### Scenario: Metric-specific causes

- **WHEN** a timeout is followed by a privilege error on the same metric
- **THEN** the second cause is reported immediately and a later success ends the incident
- **AND** the timeout diagnostic includes the effective query_timeout_ms at every level

#### Scenario: Authentication while reconnecting

- **WHEN** the driver confirms that the source rejected authentication during reconnect
- **THEN** one terminal source event is reported without credentials
- **AND** an ordinary query privilege failure remains specific to its metric

### Requirement: Logging failures

A failure to create, open, write or rotate the active file SHALL cause
a direct stderr diagnostic and controlled exit with status 1, including
in both mode. A confirmed terminal status of 77 or 78 SHALL take
precedence over a concurrent output error. Compression or archive cleanup
failures SHALL emit ERROR and allow continued operation.

#### Scenario: Runtime file failure

- **WHEN** the active file fails after startup without a terminal configuration or login error
- **THEN** the agent stops collection, releases resources and exits 1 without falling back to stderr operation

#### Scenario: Login refusal during a logging failure

- **WHEN** a login rejection and an active output failure coincide
- **THEN** the agent preserves status 77 so service supervision can prevent another login

#### Scenario: Compression error

- **WHEN** a closed file cannot be compressed and fits the retention limits
- **THEN** the original remains available, the error is reported and logging continues

#### Scenario: A reader temporarily prevents archive removal

- **WHEN** a reader prevents deletion of a closed log that fits retention limits during gzip compression
- **THEN** the original remains readable and the agent continues logging
- **AND** after the reader closes, the next maintenance pass can finish compression without replacing a preexisting archive or retaining duplicate copies

#### Scenario: Retention after a compression error

- **WHEN** an uncompressed archive and a newer compressed archive together exceed the byte limit
- **AND** the older archive cannot be compressed
- **THEN** the original counts toward the limit and is removed first, preserving the newer archive if it fits

#### Scenario: Shutdown during compression

- **WHEN** a normal shutdown interrupts an in-progress compression
- **THEN** the worker has a bounded opportunity to remove its own temporary file before exit
- **AND** the original remains recoverable unless the complete compressed archive was published

## ADDED Requirements

### Requirement: Connection decisions and safe recovery

The postgres component SHALL log ERROR for a terminal rejection with
safe cause, available SQLSTATE, retryable=false and exit status, and for
an immediate connection_lost event with the planned retry_in_ms. Terminal
authentication failures SHALL explicitly identify authentication or
authorization and suggest an appropriate check without claiming every
28000 is an HBA error. Repeated identical temporary failures SHALL
follow the incident policy. At INFO and DEBUG the agent SHALL emit one
INFO reconnecting event at the start of each supervised retry. It SHALL
include retry_attempt, planned_delay_ms after jitter and actual_delay_ms
measured from the previous failure to the retry, excluding login time.
ERROR SHALL filter this event. INFO SHALL
record successful recovery including outage duration and failure count.
No password, DSN, raw server text, query or row content SHALL be exposed.
Probes and suspended work SHALL NOT count as metric jobs or generate
extra final reports.

#### Scenario: Observe each retry
- **WHEN** PostgreSQL remains unavailable through repeated failures and a change of cause
- **THEN** the agent reports one reconnecting event per retry with consecutive retry_attempt values starting at 1 even when repeated failures are grouped
- **AND** the planned delay matches the timer and the actual delay reflects elapsed time with no new jitter sample
- **AND** the immediate first connection does not produce a retry event and confirmed recovery resets the number for the next outage

#### Scenario: Stop during a retry wait
- **WHEN** shutdown cancels the delay or a permanent refusal prevents another attempt
- **THEN** no reconnecting event is issued for an attempt that will not start

#### Scenario: Minute reminder during a PostgreSQL outage
- **WHEN** the agent reports connection_unavailable for repeated failures
- **THEN** the text or JSON record includes repeats for the current window, failed_attempts since the initial loss including that loss, and outage_ms through the reminder
- **AND** last_attempt_at records the latest completed failure and next_attempt_at is the actual scheduled retry time following that failure, both in UTC with millisecond precision
- **AND** retry_in_ms is absent while the cause, available SQLSTATE, retryable flag, connection timeout and affected metric count remain available

#### Scenario: Changed cause and pending retry
- **WHEN** an outage changes cause or spans multiple reminder windows
- **THEN** the cumulative totals continue until recovery, while repeats counts only new identical failures in its window
- **AND** a reminder during an in-flight attempt retains the previous failure and its scheduled retry time until the result is known
- **AND** the next outage after recovery starts with fresh counters and timestamps

#### Scenario: Fatal after transient
- **WHEN** a connection is refused for authorization while recovering
- **THEN** the terminal event appears immediately even during the one-minute repeat suppression window and no new retry is scheduled

#### Scenario: Statistics span the outage
- **WHEN** the agent waits through multiple report windows before a successful connection
- **THEN** enabled statistics continue, only real jobs count, and a single recovery is recorded at INFO or DEBUG

#### Scenario: Normal stop
- **WHEN** shutdown cancels an attempt
- **THEN** cancellation is excluded from failure counts and error messages
