# agent-logging Specification

## Purpose
Define how the YAMA agent reports collection progress, failures and recovery
while protecting sensitive data. Specify how agents sharing a directory
name, lock, rotate and retain their log files.

## Requirements

### Requirement: Synchronous structured records

The agent SHALL write records synchronously to the configured destinations,
with identical formatting in both mode. Each event SHALL occupy one line
of text with key=value attributes or one JSON object with UTC millisecond
time, uppercase level, instance, component and stable snake_case event.
Additional fields SHALL use snake_case, milliseconds for operation times
and bytes for sizes. Errors SHALL include a safe cause and SQLSTATE when
available. Startup errors before logging is available SHALL reach stderr.

#### Scenario: Parallel workers

- **WHEN** multiple workers log in both mode
- **THEN** destinations receive the same complete records without interleaved fragments

#### Scenario: Error filtering

- **WHEN** the agent runs at error
- **THEN** only errors and independently enabled INFO statistics are written

### Requirement: Levels and safe query diagnostics

INFO SHALL add lifecycle, configuration summaries, service state, recovery
and slow-query transitions to ERROR. DEBUG SHALL add cycle, skip and
per-job detail, timing and query source. Disabled definitions SHALL stay
out of routine per-metric INFO. The agent MUST exclude credentials, DSNs,
row values and SQL payloads from normal and failure diagnostics. Only
DEBUG with include_sql enabled SHALL disclose inline SQL once per enabled
metric at startup. File diagnostics SHALL use metadata only.

#### Scenario: File and inline diagnostics

- **WHEN** file-backed and inline definitions are enabled with DEBUG and include_sql
- **THEN** the file reference identifies the filename and original size without contents and inline text is escaped on one physical line
- **AND** collection never repeats the SQL text

#### Scenario: Sensitive error

- **WHEN** a driver, result or configuration failure contains private values
- **THEN** diagnostics retain useful location and cause without the values

### Requirement: Count once and report by window

Enabled statistics SHALL emit one INFO stats event per report interval
regardless of level, including empty windows. Each report SHALL provide
elapsed interval, enabled metric count, successful and failed completed
jobs, skipped in-flight dispatches, timeout and slow counts. Successful
jobs SHALL contribute client query average, maximum and slowest metric,
and average total collection time including storage. Undefined timings
SHALL be omitted. The next window SHALL start with cleared counters.

#### Scenario: Mixed results

- **WHEN** two successful jobs, one multi and one empty dynamic, a timeout, a failed write and a skip occur in a window
- **THEN** the report counts two successes, two failures, one timeout and one skip with timing from the successes only

#### Scenario: Normal shutdown

- **WHEN** a termination signal stops the agent
- **THEN** it drains workers, excludes shutdown cancellations from errors and emits one final partial report marked final=true if stats are enabled
- **AND** it closes resources and completes shutdown

#### Scenario: Independent switch

- **WHEN** stats are disabled
- **THEN** no periodic or final stats appear, while failures and repeats retain their normal policy

### Requirement: Incident reporting

The agent SHALL report an initial failure and changed reason immediately.
At INFO and ERROR it SHALL aggregate identical failures into one-minute
repeat notices with repeat counts, independently of stats. DEBUG SHALL show
each occurrence. Confirmed source connection failures SHALL share one
incident across metrics with the number of affected metrics. Other failures
SHALL remain metric-specific. At INFO or DEBUG recovery SHALL give the
failed attempt count and elapsed outage time. Scheduling SHALL be unaffected.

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
- **THEN** the failure is grouped by source and no connection credentials appear
- **AND** an ordinary query privilege failure remains specific to its metric

### Requirement: Slow successful queries

A successful collection whose query reaches the configured percentage of
its effective timeout SHALL count as slow unless the percentage is zero.
The agent SHALL report the first crossing at INFO, aggregate further slow
events once per minute, and report recovery on a faster success. DEBUG
SHALL show individual occurrences. Storage time SHALL be excluded.

#### Scenario: Different effective budgets

- **WHEN** successful queries take 800ms at 1s and 3s timeouts with threshold 80
- **THEN** only the first is slow and neither is a timeout

### Requirement: Built-in archive management

File output SHALL create missing directories. Active files SHALL use
the configured filename template from creation. The date is the UTC day
of opening. A positive decimal sequence starts at 1 per agent and day.
With rotation enabled the first write on a new UTC day, at the interval
or exceeding max_size SHALL open the next file without splitting a record.
A single oversized record SHALL stay intact. Closed files retain their
names with optional background gzip adding .gz. Restart SHALL preserve
age and size and resume the latest suitable file. Allocation SHALL account
for compressed and plain files without overwriting or filling earlier gaps.
Cleanup SHALL expire old archives, then remove oldest archives until the
per-agent byte budget is met. Only exact matches for this agent and mask
are eligible. Never include the active file, unrelated names or links.
Disabling rotation SHALL retain append-only operation across date changes
and restarts without age, size or cleanup actions.

#### Scenario: Dynamic active filename

- **WHEN** a new agent prod writes twice on the same UTC day with a size rotation between records
- **THEN** the two files end in -1.log and -2.log with no extra archival timestamp
- **AND** the first record on the next UTC day goes to its own -1.log if available

#### Scenario: Restart after a gap

- **WHEN** the highest sequence today is 10, older sequences are missing and the agent restarts
- **THEN** it resumes a suitable uncompressed file 10 or allocates 11 if 10 has been compressed
- **AND** earlier sequences stay closed

#### Scenario: Independent retention

- **WHEN** two agents share a directory and one exceeds its archive budget
- **THEN** only closed archives of that agent are eligible for deletion, with sequence 2 preceding 10 on the same day

#### Scenario: Combined retention

- **WHEN** archives exceed the age and total byte limits
- **THEN** expired archives and then the oldest surplus archives are removed, preserving unrelated files and the active log

#### Scenario: Restart and rotate

- **WHEN** the agent restarts with a nonempty file at the size or age threshold
- **THEN** it preserves existing data and rotates on the next write without overwriting existing archives

#### Scenario: Interrupted age initialization

- **WHEN** the process is terminated while recording the initial age of a new or adopted log
- **THEN** the next process can open the log without repairing an incomplete age marker
- **AND** previously written records remain available

#### Scenario: Invalid startup marker

- **WHEN** rotation is enabled and an existing age marker is malformed
- **THEN** startup fails before allocating a log file and leaves the marker intact

#### Scenario: Successful compression

- **WHEN** an archive fits the retention limits and compression completes successfully
- **THEN** only the complete gzip archive remains and its decompressed contents match the original records

#### Scenario: Actual log directory

- **WHEN** log.dir passes through a symbolic link followed by a parent directory step
- **THEN** the active file, age marker, rotation and maintenance use the same actual directory
- **AND** similarly named files in a different directory remain untouched

### Requirement: Log support file names

The agent SHALL prefix the filenames of its logging support files with
a dot on every platform. The lock and rotation age marker SHALL sit
beside the log and use a stable yama- prefix and the filename-safe
agent identity, independent of date, sequence and mask.

#### Scenario: Rotating log in a subdirectory

- **WHEN** sandbox writes to `logs/` with rotation enabled
- **THEN** it uses `logs/.yama-sandbox.yama-lock` and `logs/.yama-sandbox.yama-start`
- **AND** it leaves unprefixed companion names untouched across restart and rotation

#### Scenario: Append-only log

- **WHEN** uat writes to `logs/` with rotation disabled
- **THEN** it uses `logs/.yama-uat.yama-lock` and creates no age marker

### Requirement: Exclusive ownership of a regular log

For file and both output the agent SHALL claim its regular log destination
with nonblocking OS locks before the first record, marker change or
archive maintenance. A second agent MUST NOT share the path or active
file even through another name. Ownership SHALL cover the entire period
of use, including rotation and append-only mode. If it cannot acquire
ownership, the agent SHALL fail startup before storage, PostgreSQL and
the API, reporting one ERROR logging_failed on stderr with log.dir,
the conflicting destination and a safe reason. It SHALL exit with status 1.
Ordinary readers SHALL remain supported. Stderr-only logging and
--version SHALL skip log file setup entirely.

#### Scenario: Competing writers

- **WHEN** two agents use the same directory and agent identity, even with different masks, storage and listeners
- **THEN** only one acquires the destination and the other exits promptly without writing to the shared log, marker or archives
- **AND** the first agent can continue writing and rotating and the contender cannot take a different sequence

#### Scenario: Ownership survives file replacement

- **WHEN** the owner rotates its log and a second agent requests the path during or after rotation
- **THEN** the second agent cannot claim it even while the active file is closed

#### Scenario: Release and restart

- **WHEN** the owner exits normally, fails during setup or is terminated abruptly
- **THEN** the next agent can append without waiting for a stale timeout or deleting a file

#### Scenario: External writers and readers

- **WHEN** another process holds a conflicting OS lock or a supported Linux read lease probe detects an existing writer
- **THEN** the agent reports a busy log and exits
- **AND** a normal read-only follower alone does not block startup

### Requirement: Logging failures

A failure to create, open, write or rotate the active file SHALL cause
a direct stderr diagnostic and controlled exit with status 1, including
in both mode. Compression or archive cleanup failures SHALL emit ERROR
and allow continued operation.

#### Scenario: Runtime file failure

- **WHEN** the active file fails after startup
- **THEN** the agent stops collection, releases resources and exits 1 without falling back to stderr operation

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
