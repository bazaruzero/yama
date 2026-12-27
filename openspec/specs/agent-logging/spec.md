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
query at startup, including each inline version variant. File diagnostics SHALL use metadata only.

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

### Requirement: Session configuration diagnostics

For a confirmed session setup rejection the postgres component SHALL emit
one ERROR in text or JSON at every log level with config_file, field,
safe cause, available SQLSTATE, retryable=false and exit_status=78.
The event SHALL be startup_failed on the first attempt and
connection_failed afterward. It SHALL exclude setting values, SQL,
credentials, DSNs and raw errors. Setup SHALL leave job statistics and
the existing temporary failure and recovery policy unchanged.

#### Scenario: Typo in configuration
- **WHEN** the server rejects maxx_parallel_workers_per_gather
- **THEN** startup_failed identifies `postgres.session_params.maxx_parallel_workers_per_gather` without printing its value

#### Scenario: Permission lost after login
- **WHEN** PostgreSQL denies a session setting with 42501 after reconnecting
- **THEN** one connection_failed event identifies the field and SQLSTATE with status 78 and no password advice

### Requirement: Group diagnostics
Diagnostics and statistics SHALL treat a group as one job under the parent name. Apply existing collector levels, durations, safe causes, SQLSTATE, repeat, source outage and recovery rules. Preserve SQL privacy and exclude returned names, keys, values and raw driver errors from runtime events.

#### Scenario: One incident
- **WHEN** the same group returns invalid data repeatedly and a later complete collection succeeds
- **THEN** the collector counts one failure per failed job, groups reports under that group and reports recovery under existing level rules without revealing result data

#### Scenario: Successful collection
- **WHEN** six outputs are collected by one group
- **THEN** that query contributes one success and one timing observation

### Requirement: Self-monitoring diagnostics
The agent SHALL keep normal statistics independent and report operational self failures with safe structured causes. Group repeats and use ERROR for failure and INFO for recovery. Exclude SQL, row data, credentials and raw errors.

#### Scenario: Persistent storage problem
- **WHEN** several self writes fail for the same reason within one minute and then succeed
- **THEN** one failure and a later recovery are observable at INFO with no per-tick flood

#### Scenario: Checkpoint operation fails
- **WHEN** a checkpoint, restore or incremental recovery operation fails
- **THEN** identify the operation safely, rate-limit repeated failures and report later successful recovery without requiring a retry during shutdown

### Requirement: Housekeeping diagnostics

The agent SHALL identify the resolved agent directory in storage lifecycle
events and report housekeeping independently of self sampling and collector
statistics. Use the housekeeping component with ERROR housekeeping_failed,
INFO housekeeping_recovered, INFO housekeeping_cleaned and DEBUG
housekeeping_checked. Report the operation and a safe cause for failures.
Use milliseconds for elapsed time and bytes for disk allocation.
Hide raw errors, credentials, SQL, metric values and sample contents.

#### Scenario: Repeated inability to reclaim space
- **WHEN** the same operation fails repeatedly with the same cause
- **THEN** report the first failure immediately and repeats at most once per minute
- **AND** report a changed cause immediately and emit one recovery only on later success of that operation

#### Scenario: Routine check
- **WHEN** a check completes without removing a segment
- **THEN** DEBUG includes the measured bytes when available, configured limit in bytes, removed segment count and elapsed milliseconds
- **AND** no cleanup summary is emitted and collector statistics remain independent

#### Scenario: Cleanup summary
- **WHEN** a pass removes at least one closed segment
- **THEN** emit exactly one INFO housekeeping_cleaned event for the completed removals with reason age, size or age_and_size, removed_segments and elapsed_ms
- **AND** report allocated before_bytes and after_bytes for this agent and freed_bytes as the nonnegative net decrease, even if the size limit is disabled
- **AND** keep the DEBUG check and any separate failure or recovery events

#### Scenario: Delayed or incomplete cleanup
- **WHEN** a removal waits for a reader or fails
- **THEN** count only segments actually removed in that pass, retaining the original age or size reason when a pending segment is removed later
- **AND** do not report a second removal for a previously deleted directory

#### Scenario: Incomplete summary measurements
- **WHEN** a required size reading is unavailable
- **THEN** mark the summary with measurement=unavailable, omit unknown byte fields and omit freed_bytes
- **AND** do not let a diagnostic scan influence retirement decisions or suppress age cleanup

#### Scenario: Measurement unavailable
- **WHEN** the size policy cannot obtain allocated bytes from the platform or a scan is incomplete
- **THEN** report an unavailable measurement without claiming that the storage is within budget

#### Scenario: Intentional shutdown
- **WHEN** the agent cancels an outstanding check during shutdown
- **THEN** cancellation alone produces no failure or recovery event

### Requirement: Safe local observation diagnostics

The agent SHALL use component `os_metrics`. Emit INFO
`os_metrics_identity` for the initial kind and changes between host
identities, reporting only the kind fqdn or short as identity context.
Report operational failures at ERROR as `os_metrics_failed` with a safe
operation and cause. Report each changed cause immediately, limit
identical repeats per operation to once per minute and emit one INFO
`os_metrics_recovered` on complete later success. Preserve existing level
filtering, UTC timestamps, statistics independence and redaction for
both text and JSON.

#### Scenario: Short-name fallback
- **WHEN** no qualified name can be resolved locally
- **THEN** an INFO record identifies short-name mode without printing a hostname, address or hosts file contents
- **AND** unchanged fallback does not produce a notice on every sample

#### Scenario: Persistent read failure
- **WHEN** a network read fails repeatedly while CPU sampling succeeds and the network later recovers
- **THEN** only the affected operation reports its first failure, rate-limited repeats and a single recovery
- **AND** the logs exclude raw errors, sample data, interface and device names, IP addresses, credentials and SQL

#### Scenario: Expected missing readings
- **WHEN** an operation has no baseline, an idle disk has no latency, a device disappears, a counter resets or collection is cancelled
- **THEN** those states do not create recurring failure events or alter SQL statistics

### Requirement: Effective compression at storage startup
The agent SHALL include the exact effective `compression_method` in the
single INFO `storage_opened` event for component `storage` alongside the
resolved `data_dir`. Preserve log filtering and redact invalid inputs.

#### Scenario: Open with default or explicit method
- **WHEN** the agent reports a successful storage open in text or JSON
- **THEN** the event contains snappy for omission or the exact selected token for an explicit choice

#### Scenario: Filtered startup
- **WHEN** the configured level excludes INFO
- **THEN** the agent emits no storage_opened event or separate method notice

#### Scenario: Configuration fails
- **WHEN** the compression setting is invalid
- **THEN** the existing ERROR startup_failed event identifies the configuration problem without exposing the rejected input or claiming a successful open

### Requirement: PostgreSQL role selection diagnostics

The agent SHALL report initial selection and role transitions at INFO
under `postgres` as `role_selected` with `role`, `eligible` and `excluded`
counts of version-compatible enabled parents. It SHALL report failed checks as one
`role_check_failed` ERROR incident with a safe cause and available SQLSTATE,
at most one reminder per minute and one `role_check_recovered` INFO on
successful checking. Normal source loss SHALL use existing outage reporting.
Checks, exclusions and shutdown cancellation SHALL produce no job statistics
or per-parent failures. Runtime events SHALL omit SQL, raw driver errors,
credentials and row data.

#### Scenario: Steady state and transitions
- **WHEN** the first check succeeds, further checks agree and a later check discovers promotion
- **THEN** INFO and DEBUG show two selections, counting a group once, with no repeated exclusion messages
- **AND** ERROR suppresses both selections

#### Scenario: One shared failure
- **WHEN** repeated checks fail for several jobs and then succeed
- **THEN** text and JSON logs respect the repeat interval, redact sensitive details and report recovery once at INFO or DEBUG
- **AND** only real metric jobs affect the independent statistics

### Requirement: PostgreSQL version selection diagnostics

When any enabled metric uses variants, the agent SHALL report the major
version and matching and excluded parent counts once per verified pool at
INFO under `postgres` as `version_selected`. Report unavailable version
metadata at ERROR as `version_unavailable` once per pool. Do not include
SQL or the raw version string in these events. Normal filtering SHALL apply.

#### Scenario: Upgrade or unknown major
- **WHEN** the agent connects, polls repeatedly and reconnects after an upgrade
- **THEN** each verified pool emits one version decision and no per-cycle mismatches
- **AND** missing metadata produces a safe error and leaves independent jobs usable

### Requirement: Private credential diagnostics
The agent SHALL report one INFO `credential_imported` with component `config`
after a successful rewrite and one ERROR `startup_failed` with component
`config` for a credential failure. Include file and field context on
failure and a safe reason. Never include passwords, key material, machine
IDs, credential payloads, raw errors or connection strings at any level.
Keep statistics, retry incidents and dashboard logs unchanged.

#### Scenario: Safe import and restart
- **WHEN** a password is imported, then reused on restart
- **THEN** INFO and DEBUG show one import only, ERROR hides it and neither output format reveals private values

#### Scenario: Corrupt credential
- **WHEN** credential loading fails
- **THEN** text and JSON show a single safe failure at each level without any login attempt

### Requirement: Availability diagnostic privacy

Availability SHALL preserve parent incident grouping, safe SQLSTATE reporting, level and recovery policy. Recording an exclusion SHALL NOT create a job outcome or query incident. A failed standalone status write SHALL report `availability_write_failed` at ERROR under the configured parent, at most once per minute. A later complete status write or successful group SHALL report `availability_write_recovered` once at INFO. A shutdown cancellation SHALL open no such incident. These events SHALL remain independent of job outcome counters and ordinary collection incidents. Logs SHALL omit row values, untrusted reasons, SQL and credentials.

#### Scenario: Untrusted status
- **WHEN** a query returns an unknown status string
- **THEN** a safe validation failure identifies the configured job without the returned string

### Requirement: Safe database selection diagnostics

An isolated target failure SHALL use the affected parent collection incident with its safe cause, available SQLSTATE and existing repeat and recovery policy. Report invalid database settings and binding conflicts safely at startup. Never expose a target option value, original driver message, row data, credentials or SQL in these diagnostics.

#### Scenario: Target unavailable
- **WHEN** an alternate database refuses CONNECT repeatedly and later recovers
- **THEN** the incident stays scoped to that job and only a later complete success clears it

### Requirement: Diagnostic for an absent required extension

Confirmed absence SHALL use the existing throttled parent collection failure with a safe, distinct cause. A later complete poll SHALL recover the parent. Preserve available SQLSTATE for real errors. Do not include SQL, row data, credentials or driver text.

#### Scenario: Still missing
- **WHEN** several polls cannot meet a prerequisite
- **THEN** the job has one ongoing incident and no source outage

### Requirement: Template validation feedback

Each check SHALL report a safe result and a nonzero exit on failure without enabling file logging or continuous incidents. Distinguish offline validation from executed SQL. Make excluded work identifiable separately from checked jobs. Identify failures with safe file, field, graph or job context and available SQLSTATE for server errors. Never emit credentials, connection strings, SQL, driver text, row data or extension values, even when service SQL debug logging is enabled.

#### Scenario: Denied fixture query
- **WHEN** the selected statement is rejected by PostgreSQL
- **THEN** the diagnostic identifies the failed job safely with the available SQLSTATE while keeping the original message private
