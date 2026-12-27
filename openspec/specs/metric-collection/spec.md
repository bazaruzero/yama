## Purpose

Defines how the agent connects to the monitored PostgreSQL database and executes configured metric queries on independent schedules, producing typed, timestamped data points without ever crashing on query errors.

## Requirements

### Requirement: PostgreSQL connectivity
The system SHALL connect to the monitored PostgreSQL instance using the connection fields (host, port, database, user, password, sslmode) from the agent config at startup, and SHALL verify connectivity before starting collection. The agent SHALL send its effective `application_name` when establishing every PostgreSQL session, including additional and replacement connections. Changing the name alone SHALL preserve source identity, connection limits and collection behavior.

#### Scenario: Successful connection
- **WHEN** the agent starts with a reachable PostgreSQL and valid credentials
- **THEN** the agent establishes the connection and begins scheduled collection

#### Scenario: Unreachable database
- **WHEN** PostgreSQL is temporarily unreachable at startup
- **THEN** the agent keeps its history API available while waiting for connectivity and starts collection automatically on success

#### Scenario: Rejected login at startup
- **WHEN** PostgreSQL rejects authentication during startup
- **THEN** the agent exits with status 77 without any further login attempt

#### Scenario: All agent connections are identifiable
- **WHEN** two concurrent collections use separate sessions with the effective name `yama production`
- **THEN** both sessions show `yama production` in `pg_stat_activity.application_name` while collecting

#### Scenario: New connection after a disconnect
- **WHEN** the agent opens a replacement connection after losing a session
- **THEN** the replacement uses the same application name from connection startup

#### Scenario: Rename the agent on the same database
- **WHEN** the agent restarts with only its application name changed
- **THEN** new sessions use the new name and the same source history remains available

### Requirement: Scheduled collection
While connected, the system SHALL organize collection into cycles driven by the global collection interval: at each cycle wake at time X the agent SHALL determine every enabled metric that is due (time since the metric's last due cycle is at least its effective interval) and collect the eligible ones for that cycle. Disabled metrics SHALL NOT be executed. Within a cycle, collections SHALL be executed over at most `max_db_connections` (default 1) concurrent connections; with the default of 1, jobs run serially in configuration order within each ready batch. Unrestricted jobs SHALL be scheduled independently of a pending role check.

All data points produced in a single cycle SHALL carry the same timestamp: the cycle wake time X in UTC, not individual query completion times.

A metric whose effective interval is shorter than the global interval SHALL be collected more frequently than the global cadence: after each cycle the scheduler SHALL set its wake timer to the earliest next due time among all enabled metrics (its own last due time plus its effective interval), so every metric is collected at approximately its own effective interval — never delayed by a grid step or another metric's cadence. A metric whose effective interval is longer than the global interval SHALL only be collected when due — intermediate cycles MUST NOT collect it redundantly.

When a metric's collection from a previous cycle is still queued or executing at the next cycle in which it is due, the system SHALL NOT enqueue a duplicate collection; that metric resumes on its subsequent due cycles. The number of concurrent PostgreSQL connections SHALL NOT exceed `max_db_connections` at any point in time.

#### Scenario: Enabled metric collected on schedule
- **WHEN** a metric is enabled and eligible with an effective interval of 5 seconds
- **THEN** its query is executed approximately every 5 seconds while the agent runs

#### Scenario: Disabled metric never collected
- **WHEN** a metric is defined with the enabled flag set to false
- **THEN** its query is never executed

#### Scenario: Cycle collects all due metrics with a shared timestamp
- **WHEN** a cycle wakes at time X with 3 eligible metrics due and `max_db_connections` is 1
- **THEN** all 3 metrics are collected one by one within the cycle, and all 3 resulting data points carry the identical timestamp X

#### Scenario: Concurrent connections bounded by configuration
- **WHEN** 100 eligible metrics become due in the same cycle and `max_db_connections` is 2
- **THEN** all metrics are collected in that cycle using at most 2 concurrent PostgreSQL connections, and every metric produces a data point

#### Scenario: Default single connection
- **WHEN** `max_db_connections` is not set in the config and many metrics become due in the same cycle
- **THEN** all collections in the cycle are executed serially over at most 1 concurrent PostgreSQL connection

#### Scenario: Shorter per-metric interval collected more frequently
- **WHEN** the global interval is 500ms and a metric overrides its interval to 100ms
- **THEN** that metric is collected roughly every 100ms while metrics on the global interval are collected roughly every 500ms — the short-interval metric is neither skipped nor delayed to the global cadence

#### Scenario: Longer per-metric interval not redundantly collected
- **WHEN** the global interval is 50ms and a metric overrides its interval to 200ms
- **THEN** that metric is collected only about once every 200ms, not on every 50ms cycle

#### Scenario: No duplicate queueing under contention
- **WHEN** a metric's collection job is still queued or running and a later cycle in which it is due fires
- **THEN** no duplicate collection is enqueued for that metric, and its following collection occurs on a subsequent due cycle

#### Scenario: Restricted SQL is waiting for a role
- **WHEN** both unrestricted and restricted parents are due at the same wake
- **THEN** unrestricted jobs can run while role selection is pending subject to the connection ceiling
- **AND** eligible restricted jobs retain the original wake timestamp

### Requirement: Data point production
Diagnostics in these requirements SHALL follow the agent logging policy for repeated failures, source outages and normal shutdown cancellations.

Each successful scalar or multi query execution SHALL produce data point(s) containing: the metric name, the metric type, the value(s) returned by the query, and the collection timestamp in UTC.

A metric of type `counter` or `gauge` MUST return exactly one row with one numeric column to produce a data point, producing a single data point carrying the metric's name and type.

A metric of type `text` MUST return exactly one row with one non-null UTF-8 column of type `text`, `varchar`, `char(n)` or `name`. The agent SHALL preserve empty strings, case and whitespace. Query and final cursor failures SHALL publish no text and SHALL follow the existing failure and retry policy without logging results.

A metric of type `multi` MUST return exactly one row with one or more numeric columns. Each column SHALL produce one data point named `<metric-name>.<column-name>` carrying the column's declared type (from the metric's `columns` map), the column's value, and the collection timestamp in UTC. All data points produced by one multi-metric execution SHALL carry the same collection timestamp. The set of column names returned by the query MUST exactly match the set of column names declared in the metric's `columns` map: a query returning a column that is not declared, or omitting a declared column, SHALL be treated as a failed collection for that metric — logged with the metric name and the mismatch, no data points produced for that run, and future scheduled executions unaffected. A multi-metric execution is one scheduled collection job: one query per due cycle, bounded by the metric's effective query timeout, occupying one connection slot.

#### Scenario: Successful collection
- **WHEN** a metric query executes successfully and returns one numeric value
- **THEN** a data point with the metric name, type, value, and current UTC timestamp is passed to storage

#### Scenario: Query failure does not stop collection
- **WHEN** a metric query fails with a statement error or query timeout
- **THEN** the failure is reported with a reason and metric name or as part of a confirmed source outage, no data point is produced for that run, and future scheduled executions of that and other metrics continue

#### Scenario: Unexpected result shape
- **WHEN** a gauge or counter query returns zero rows, multiple rows, or a non-numeric value
- **THEN** the run is treated as a query failure for that metric

#### Scenario: Successful multi-metric collection
- **WHEN** a multi metric's query returns one row with columns exactly matching its declared `columns` map
- **THEN** one data point per column is passed to storage, each named `<metric-name>.<column-name>`, typed per the column's declaration, and all carrying the identical collection timestamp

#### Scenario: Multi-metric with extra returned column fails the run
- **WHEN** a multi metric's query returns a column not present in the declared `columns` map
- **THEN** the run is treated as a failed collection: the mismatch is logged with the metric name and both column sets, no data points are produced for that run, and later runs of that and other metrics continue

#### Scenario: Multi-metric with missing declared column fails the run
- **WHEN** a multi metric's query omits a column declared in its `columns` map
- **THEN** the run is treated as a failed collection: the mismatch is logged with the metric name and both column sets, no data points are produced for that run, and later runs of that and other metrics continue

#### Scenario: Multi-metric with multiple rows fails the run
- **WHEN** a multi metric's query returns more than one row
- **THEN** the run is treated as a failed collection for that metric

#### Scenario: Multi-metric is one scheduled job
- **WHEN** a multi metric declaring three columns is due in a cycle
- **THEN** exactly one query is executed for it in that cycle, and the resulting three data points carry the cycle's shared UTC timestamp

#### Scenario: Exact text
- **WHEN** a text query returns an empty string or a string with surrounding spaces
- **THEN** the exact value is passed to storage at the shared cycle time

#### Scenario: Invalid text result
- **WHEN** a text query returns NULL, a non-text column, an unexpected row or column count, invalid UTF-8 or a final cursor error
- **THEN** the run fails, leaves stored history intact and future polls continue

### Requirement: Built-in connectivity test metric
The system SHALL provide a built-in test metric whose query is `SELECT 1`, so a fresh deployment can verify the full collection pipeline against any reachable PostgreSQL without authoring custom SQL.

#### Scenario: Default test metric collected
- **WHEN** the agent runs with the default test metric enabled
- **THEN** data points with value 1 are produced and stored at the configured interval

### Requirement: Graceful shutdown
On receiving SIGINT or SIGTERM the system SHALL stop scheduling new collections, allow in-flight queries a bounded time to finish, and then shut down cleanly.

#### Scenario: Signal received during idle period
- **WHEN** the agent receives SIGTERM while no query is in flight
- **THEN** it shuts down promptly with exit code 0

#### Scenario: Signal received mid-query
- **WHEN** the agent receives SIGINT while a query is executing
- **THEN** the in-flight query is allowed to complete or is cancelled after a bounded timeout, and the agent exits cleanly

### Requirement: Per-metric query execution timeout
Each metric query execution SHALL be bounded by that metric's effective query timeout: the metric's own `query_timeout` when configured, otherwise the global `collector.query_timeout`. A query still running when its effective timeout elapses SHALL be cancelled and treated as a failed collection for that metric — logged with the metric name under the agent incident policy, no data point produced, future scheduled executions unaffected. Per-metric timeouts take effect in both directions: a metric MAY run longer or shorter than the global timeout. Connection attempts SHALL use the separate `postgres.connect_timeout` budget without extending a metric's deadline.

#### Scenario: Slow metric with raised per-metric timeout collects successfully
- **WHEN** a metric's query takes 5 seconds, the global `collector.query_timeout` is 3 seconds, and the metric sets `query_timeout: 10s`
- **THEN** its query completes and a data point is stored

#### Scenario: Heavy metric with tightened per-metric timeout is cut off
- **WHEN** a metric's query takes 5 seconds, the global `collector.query_timeout` is 3 seconds, and the metric sets `query_timeout: 1s`
- **THEN** its query is cancelled after 1 second, the failure is logged with the metric name, no data point is produced, and later runs of that and other metrics continue

#### Scenario: Per-metric timeout does not affect other metrics
- **WHEN** one metric sets `query_timeout: 30s` and other metrics omit it with the global timeout at 3 seconds
- **THEN** only the overriding metric is bounded by 30 seconds; the others remain bounded by 3 seconds

#### Scenario: Startup connectivity check uses the global timeout
- **WHEN** the agent uses a global postgres.connect_timeout of five seconds and query_timeout of one second
- **THEN** each startup or recovery attempt has five seconds and each metric retains its one-second deadline

### Requirement: Source attribution at collection time
Every new observation SHALL be bound to the source defined by the agent's PostgreSQL host, port and anchor database. This applies to scalar gauges, counters, text readings, each multi-metric child, and complete dynamic snapshots including successful empty results. Collection SHALL preserve existing names, values, types, cycle timestamps, schedules, timeouts, and connection limits. A failed source-bound write SHALL count as a collection failure and SHALL follow existing failure reporting and subsequent scheduling behavior.

#### Scenario: Multi and scalar measurements share a source
- **WHEN** an agent collects a scalar metric and a multi metric in one cycle
- **THEN** the scalar point and every child have the collecting source and the original shared UTC cycle timestamp

#### Scenario: Agent target changes on restart
- **WHEN** the agent is restarted with a different source tuple and the same data directory
- **THEN** subsequent observations are bound to the new source and prior observations retain their stored attribution

### Requirement: Dynamic snapshot collection
One scheduled execution of a dynamic family SHALL use one query, one existing connection slot, its effective interval and timeout, and the shared UTC cycle timestamp. Its result SHALL have exactly the two distinct configured aliases in either column order. Category types SHALL be `text`, `varchar`, `char(n)`, or `name`. Value types SHALL be `smallint`, `integer`, `bigint`, `real`, `double precision`, or `numeric`. Each accepted row SHALL carry one exact, nonblank, valid UTF-8 category key of at most 256 bytes and a finite numeric value. Keys SHALL be NUL-free and unique within a snapshot. The query MAY return up to 256 rows including a valid empty result.

All rows SHALL validate before publication. The snapshot SHALL record the execution's base type and only returned observations. A query, validation, cancellation before publication, or storage failure SHALL follow the agent logging policy for the family or verified source outage, excluding normal shutdown cancellations, and SHALL allow subsequent scheduled collections to continue.

#### Scenario: Variable membership and row order
- **WHEN** unfiltered consecutive successful queries change the set or order of returned categories
- **THEN** the snapshots preserve the exact membership and values of each execution with stable family/category identity

#### Scenario: Empty result and explicit zero
- **WHEN** a valid query returns no rows and a later query returns a category with value zero
- **THEN** one successful empty snapshot and one snapshot containing a numeric zero are passed for storage

#### Scenario: Invalid shape rejected before publication
- **WHEN** a result has a missing, duplicate or extra alias, or incompatible result types including on an empty result
- **THEN** the entire run fails without publishing a snapshot

#### Scenario: Invalid observation rejects the snapshot
- **WHEN** any returned row has a null value, an invalid or repeated category key, an invalid numeric value, or violates the row or key-size limits
- **THEN** none of that execution's rows are published and the reason is reported

#### Scenario: Dynamic and scalar jobs share the cycle
- **WHEN** the cycle runs an unfiltered dynamic job and an unfiltered scalar job
- **THEN** both use the existing connection budget and timeout rules and persist the same UTC cycle timestamp

#### Scenario: Final cursor or storage failure
- **WHEN** the cursor reports failure after yielding rows or the complete snapshot fails to store
- **THEN** the run reports failure rather than a successful empty or partial result, and future runs continue

### Requirement: First rejection stops further logins

Across all metrics the agent SHALL allow only one physical login at a
time while retaining concurrent work on established sessions. At any
explicit class 28 refusal or an anchor database 42501 refusal during login it SHALL prevent further
connections in this process, report the refusal once, shut down and exit
77. Invalid settings, a missing anchor database (3D000), certificate verification
failure and unrecognized permanent server login errors SHALL exit 78
without retries. A controlled signal stop SHALL exit 0 and ordinary
operational failures SHALL exit 1.

#### Scenario: Concurrent pool expansion after password rotation
- **WHEN** several metrics require new connections and PostgreSQL returns 28P01 to one login
- **THEN** the server sees one rejected login, including when the originating job already timed out
- **AND** waiting workers and background pool activity cannot log in again

#### Scenario: Transport or address fallback
- **WHEN** a server returns 28000 with additional addresses or SSL modes available
- **THEN** the agent stops after that response without trying another address or transport

#### Scenario: Permission at different phases
- **WHEN** a statement on an established connection raises 42501 or a class 28 error
- **THEN** the failure remains local to that metric

#### Scenario: Permanent settings
- **WHEN** the configured database does not exist or the TLS certificate fails verification
- **THEN** the agent reports a safe error and exits 78 without retry

### Requirement: Shared recovery from a temporary outage

The agent SHALL enforce one connection attempt budget including DNS,
TCP, TLS, authentication, transport alternatives and initial ping.
For a source outage including network loss, connection timeout, PostgreSQL restart (57P01,
57P02 or 57P03) or slot exhaustion at login (53300), one retry schedule
SHALL govern the source indefinitely. A failure confined to an optional database SHALL follow that job's schedule. Delay SHALL double after each
failure up to max_delay, starting at initial_delay. With jitter enabled
the actual wait SHALL lie between half the current delay and the full
delay. Confirmed recovery SHALL reset the delay and start a fresh cycle.
Collection SHALL suspend during the outage without backlog or backfill.
History SHALL remain readable. Shutdown SHALL interrupt delays and
connection attempts and release resources.

#### Scenario: Partial capacity
- **WHEN** another connection is refused with 53300 while established sessions remain usable
- **THEN** existing sessions can continue collecting and further expansion attempts are throttled

#### Scenario: Simultaneous disconnects
- **WHEN** active workers lose the source during a server restart
- **THEN** one recovery attempt runs at a time within the connection ceiling, regardless of the number of metrics
- **AND** new samples resume at normal intervals with fresh timestamps after successful verification

#### Scenario: Idle session lost between collections
- **WHEN** PostgreSQL restarts between cycles and the next query detects that its idle session was lost
- **THEN** the agent reports the outage and waits for the scheduled retry before opening a replacement connection
- **AND** successful verification starts a fresh cycle

#### Scenario: Slow successful login
- **WHEN** a new pool takes over a second to connect within its timeout
- **THEN** the agent verifies it with one initial ping before starting collection

#### Scenario: Extended maintenance
- **WHEN** attempts repeatedly time out with delays of 2s through 30s and jitter disabled
- **THEN** delays are 2s, 4s, 8s, 16s, 30s and then 30s until success
- **AND** the next outage begins again at 2s

#### Scenario: Interrupted startup
- **WHEN** the agent receives SIGTERM during an attempt or a retry delay
- **THEN** it cancels the wait promptly and exits cleanly

### Requirement: Session initialization before collection

The agent SHALL send the resolved application name at login and apply
the other configured session parameters in file order once per physical
connection, before any metric uses it. Each attempt SHALL use the existing
connection ceiling, serialized login guard and single connection deadline
including setup and initial verification. Settings SHALL only affect agent
sessions and SHALL leave source identity unchanged. A confirmed unknown
or unregistered setting, invalid value, immutable setting or missing SET
permission SHALL end the process with exit 78 without another login.
Login refusals remain distinct from session setup and metric failures.

#### Scenario: Extra and replacement connections
- **WHEN** parallel collection, replacement or recovery creates another session
- **THEN** it receives the same settings before use and subsequent jobs reuse that session without repeating setup

#### Scenario: Invalid setting at startup
- **WHEN** a new session rejects `maxx_parallel_workers_per_gather`, an invalid value, a startup-only parameter or an unauthorized change
- **THEN** the agent exits 78 before opening the API or collecting metrics

#### Scenario: Unregistered extension setting
- **WHEN** a dotted parameter is absent from the session's visible settings
- **THEN** setup fails even if PostgreSQL would accept a placeholder

#### Scenario: Temporary outage during setup
- **WHEN** the connection drops, the attempt times out or PostgreSQL cancels a setup statement with 57014 without a confirmed rejection
- **THEN** the agent follows normal recovery, serves history and waits for completed setup before resuming collection

#### Scenario: Late rejection
- **WHEN** setup is refused during recovery or pool expansion, even after a waiting job timed out
- **THEN** the agent stops further logins and exits 78, closing the API if already running

### Requirement: Successful unchanged polls
With `changes_only` enabled, the agent SHALL continue querying and validating every scheduled result with the existing timeout and connection budget. It SHALL request change filtering for a scalar, each validated multi child independently, or a whole dynamic snapshot. A run with no required writes SHALL count as one successful job, including for recovery and statistics. A failed comparison or required write SHALL count as a storage failure and allow future retries.

#### Scenario: Repeated value after an error
- **WHEN** a query recovers by returning the same value as the last durable sample
- **THEN** the job succeeds, follows normal recovery and leaves the sample timestamp unchanged

#### Scenario: Independent multi columns
- **WHEN** a three-column query has one change and filtering is enabled
- **THEN** one query runs, only the changed child is saved with the cycle timestamp and the other two timestamps stay intact

#### Scenario: Incomplete storage
- **WHEN** a required write fails and the next scheduled result repeats the unsaved reading
- **THEN** the failed job is reported and the agent attempts the required write again

### Requirement: One result for a group
The agent SHALL run a due enabled and eligible group once in a single connection slot with one timeout and the cycle UTC timestamp. A queued or running group SHALL skip its next overlapping dispatch. Independent jobs retain their schedules. The result MUST have exactly one row, with each output name appearing once as an exact column alias in any order and no other aliases. Reject SQL NULLs, incompatible types, invalid values, cancellation, deadline, query and final cursor errors before publication. Retry on the existing job schedule.

Gauge and counter outputs SHALL accept finite numbers from native PostgreSQL smallint, integer, bigint, real, double precision and numeric columns. Text SHALL preserve valid UTF-8 strings of the standalone text types. Multi and dynamic outputs MUST be JSONB objects with finite numeric values. A records output MUST be a JSONB array of objects matching its exact field declarations. Multi keys SHALL exactly match columns. Dynamic keys SHALL satisfy the existing category and snapshot limits including a maximum of 256 keys and 256 UTF-8 bytes per key. An empty dynamic object is a successful empty snapshot. A paired status MAY distinguish a known lack of availability from a successful empty result. The agent SHALL publish the original output names and multi child names without a group prefix. The group name SHALL identify only the job.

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

### Requirement: Independent agent observations
The agent SHALL sample without external programs, SQL, privileges or system configuration changes, independently of the collector, log reports and viewers. Use actual elapsed intervals for rates and omit unavailable readings. Stop background work before closing storage.

#### Scenario: CPU and I/O
- **WHEN** all threads use 1.5 CPU seconds during a second on a host with 16 logical CPUs
- **THEN** one-CPU and host usage are 150% and 9.375% and the two include separate user and system values

#### Scenario: Isolation and partial availability
- **WHEN** cgroup I/O is disabled, unreadable or ambiguous in auto mode
- **THEN** IOPS is unavailable and other readings continue
- **AND** enabled mode accepts the operator's isolation confirmation but still needs readable counters

#### Scenario: Counter reset
- **WHEN** a process starts or a counter decreases
- **THEN** no rate spans that boundary and valid gauges remain available

### Requirement: Allocated Badger disk usage

While self-monitoring is enabled on Linux, the agent SHALL measure allocated
space at startup and every 60 seconds independently of the self sampling
interval. The measurement SHALL include the active segment, closed segments,
pending removal and associated files in this agent's managed storage.
Housekeeping SHALL use the same definition even with sampling disabled.
Read file metadata only, without following symlinks or running external
tools. Count each regular file once even through multiple hard links.
Exclude siblings, the old flat database, unrelated subdirectories and the
reserved local password files in the agent root.

#### Scenario: Sparse files
- **WHEN** a value log has a logical length of nearly 2 GiB and occupies 4 KiB
- **THEN** it contributes 4 KiB to value log and total usage
- **AND** samples between scans reuse the last measurement

#### Scenario: Multiple segments in a shared parent
- **WHEN** two agents share a parent with a flat database, multiple segments and metadata
- **THEN** each agent measures only its own allocation across SST, value logs, memtable logs and other files
- **AND** closed files still awaiting removal count towards the total

#### Scenario: Missing measurement
- **WHEN** a complete scan cannot be obtained
- **THEN** disk usage and growth have gaps while unrelated metrics continue
- **AND** no partial or previous measurement triggers size-based retirement

#### Scenario: Password changes
- **WHEN** the agent saves or rotates its local credential
- **THEN** neither private file contributes to allocated Badger totals or size retirement

### Requirement: Job and connection accounting
The agent SHALL track successful jobs, collected values, stored values, failures, timeouts and skips independently of its reporting window. Track current health and safe failure details by parent, integrate worker and pending occupancy, preserve maxima, time successful queries and collection and observe queue waits, pool state and retries.

#### Scenario: Collected versus persisted
- **WHEN** a successful query returns multiple columns and dynamic members with unchanged changes_only values
- **THEN** it contributes one job, counts each returned value, and counts only newly stored values for persistence

#### Scenario: Short burst
- **WHEN** four workers are active for 250ms during an otherwise idle five seconds
- **THEN** running average is 0.2 and maximum is four

#### Scenario: Failed group and recovery
- **WHEN** a group fails repeatedly and later recovers
- **THEN** one current incident records its count, first failure, last success and safe cause until success clears it

#### Scenario: Connection outage
- **WHEN** PostgreSQL becomes unavailable during retries
- **THEN** self sampling continues, paused jobs are suspended, reconnect attempts are counted and unscheduled jobs add no failures

### Requirement: Low-impact housekeeping telemetry

The agent SHALL expose housekeeping observations independently of logging,
using the existing worker and sampling clock. Include the active, closed
and pending segment counts, configured retention and actual history depth.
Use no extra SQL, periodic disk scans or full history walks.

#### Scenario: Earliest visible reading
- **WHEN** a segment partly overlaps an age or permanent retirement cutoff
- **THEN** measure elapsed days since the oldest still visible raw record across the agent directory, including late writes and excluding predecessor state
- **AND** use catalog bounds and bounded index lookups or leave a gap when no reading can be determined

### Requirement: Independent Linux host sampling

Only a Linux agent with an enabled group SHALL sample local OS metrics.
Use ordinary permissions and read-only local counters. Avoid additional
SQL, DNS queries, active network probes, subprocesses, scans of other
processes and system changes. Keep the work independent of SQL scheduling,
log windows, self-monitoring and UI requests. Use one UTC timestamp for
observations due together and elapsed time between valid measurements
for rates. Bound the work and serialize cycles. Finish before storage closes.

#### Scenario: Database outage
- **WHEN** the running agent is retrying PostgreSQL with self-monitoring off
- **THEN** enabled local sampling continues without consuming a database connection or changing SQL job statistics

#### Scenario: Unsupported platform
- **WHEN** a valid configuration enables OS groups on Windows or another non-Linux OS
- **THEN** the agent starts normally without OS readings, collection workers or recurring OS failures

#### Scenario: Partial loss or reset
- **WHEN** a counter is missing, decreases, changes identity or lacks a previous reading, or elapsed time is nonpositive
- **THEN** no rate crosses that boundary and unrelated valid measurements remain available
- **AND** a subsequent unchanged valid pair yields a measured zero

#### Scenario: Slow collection and shutdown
- **WHEN** another tick becomes due during sampling or the agent stops
- **THEN** unfinished work does not accumulate and shutdown drains OS activity before closing storage

### Requirement: Local host identity and information

The agent SHALL use its local FQDN when available, preferring a qualified
system hostname, then a unique qualified canonical entry matching the
short hostname in the local hosts file. Compare names case-insensitively
after removing a trailing root dot. Fall back to a distinct short-name
identity. Recheck local identity at startup, at least every minute and
on a detected system name change. The `host_info` group SHALL observe
the identity, assigned addresses, OS name and version, running kernel
release, OS boot time, logical CPU count and total usable RAM at startup,
on identity change and every 60 seconds.

#### Scenario: Ambiguous or missing name
- **WHEN** a short hostname has multiple distinct canonical names or none
- **THEN** the host uses its short name and reports the fallback
- **AND** if even the local name is unavailable the agent suspends only OS collection and retries identification

#### Scenario: Complete address list
- **WHEN** network traffic is disabled or filtered and host information is enabled
- **THEN** the table source includes all assigned local IPv4 and IPv6 addresses visible to the agent, including loopback
- **AND** a change in enumeration order alone produces no change in the stored value

#### Scenario: Agent restart
- **WHEN** the agent restarts without an operating system reboot
- **THEN** the reported boot time remains the OS boot instant

### Requirement: Host CPU and memory measurements

The CPU group SHALL report aggregate time shares for user, nice, system,
IOWait, IRQ, SoftIRQ and steal over all logical CPUs, plus the 1, 5 and
15 minute load averages and logical CPU count. Include idle time in the
denominator, count guest time once and omit per-core series. The memory
group SHALL report Total, Used, Available, Free, Cached, Buffers, Dirty
and Writeback in bytes, percent used, swap Total, Used and Free in bytes
and swap In and Out in bytes per second.

#### Scenario: Whole machine normalization
- **WHEN** one of four equivalent CPUs runs user work for the interval and the rest are idle
- **THEN** the user share is 25%, independently of the agent's own process usage

#### Scenario: Reclaimable memory
- **WHEN** total RAM is 16 GiB, available RAM is 6 GiB and free RAM is 1 GiB
- **THEN** Used is 10 GiB and Memory Utilization is 62.5%
- **AND** if available RAM becomes unknown both derived readings are absent while Free remains available

#### Scenario: Swap and writeback
- **WHEN** swap total exceeds swap free and two 4096-byte pages move out in four seconds
- **THEN** used swap equals total minus free and Swap Out is 2048 bytes per second
- **AND** Dirty and Writeback remain separate instantaneous byte counts

### Requirement: Interface and block device measurements

The network group SHALL provide received and transmitted bytes, packets,
errors and drops per second per selected interface. By default omit
the exact name lo, the prefixes docker, veth, cni and flannel, and
Docker bridges named br- followed by twelve hex digits. Keep ordinary
bonds, VLANs, bridges and tunnels. The IO group SHALL include whole
disks, virtual disks, device mapper and software RAID by default and
exclude partitions, loop, RAM, zram and optical drives. Explicit lists
SHALL override exclusions. Keep devices separate and never sum storage
layers. Match mapper and kernel names without double counting.

#### Scenario: Explicit exceptions and hotplug
- **WHEN** the configured interfaces include lo and a returning interface or a disk list selects a partition
- **THEN** only selected devices contribute and each new or returning member establishes its own baseline

#### Scenario: Positive network counters
- **WHEN** an interface sends 4096 bytes and drops four outgoing packets in two seconds
- **THEN** the recorded outgoing rates are positive 2048 bytes/s and 2 drops/s independently of display direction

#### Scenario: Read and write metrics
- **WHEN** a disk completes 20 reads over two seconds, spends 30 ms on them including queue time, reads 80 standard sectors, has 500 ms of busy time and completes no writes
- **THEN** it reports 10 read operations/s, 1.5 ms mean read latency, 20480 read bytes/s and 25% busy time
- **AND** write IOPS and write throughput are zero and write latency is absent

#### Scenario: Mapper identity
- **WHEN** the list includes both vg_pg-data and dm-0 for one mapping
- **THEN** the device occurs once with the friendly and kernel names when available
- **AND** a newly observed mapping cannot inherit a former mapping's counter baseline

### Requirement: Live selection by PostgreSQL recovery state

The agent SHALL determine eligibility with `pg_catalog.pg_is_in_recovery()`
on the monitored instance. False permits `master`, true permits `replica`
and either permits `any`. Unknown role SHALL prevent restricted SQL. Each
cycle with version-compatible restricted jobs due SHALL start or join a single outstanding
cycle check, including when all were previously excluded. A cycle without
due restrictions SHALL require no routine check. Check activity SHALL
respect the same connection ceiling and shutdown as metric SQL.

#### Scenario: A promotion keeps sessions open
- **WHEN** recovery ends between due cycles without reconnecting
- **THEN** the next relevant check permits master jobs and excludes replica jobs, even if only master jobs are configured

#### Scenario: New pool or replacement session
- **WHEN** a host restarts as a replica or a new physical session replaces an old one
- **THEN** the agent confirms the role before restricted SQL on that session and never relies on a previous session alone
- **AND** reconnect starts a fresh schedule without catch-up

#### Scenario: No selector in use
- **WHEN** only unrestricted jobs are enabled
- **THEN** the agent sends no role detection SQL

#### Scenario: Overlapping due cycles
- **WHEN** more restricted work becomes due while a check is running
- **THEN** the agent retains only the first pending wake per parent and shares the result without occupying a worker for each waiting parent
- **AND** no duplicate work or backlog of missed checks is created

#### Scenario: Check failure or cancellation
- **WHEN** a check fails or exceeds `collector.query_timeout` including its connection wait
- **THEN** the role becomes unknown and pending restricted work is discarded until next due while unrestricted work continues
- **AND** connection loss uses normal source recovery and shutdown cancels outstanding checks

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

### Requirement: Resolved startup credential
The agent SHALL use the password selected at startup for the initial pool,
replacement sessions and reconstructed pools, without placing the supplied
password in a connection string or making additional authentication probes.
Retain the connection ceiling, SQL selection, source registration, retry
timing and terminal login rules.

#### Scenario: New login during recovery
- **WHEN** an outage requires recreating the pool with a local password
- **THEN** login uses the resolved startup password even if the environment changes

#### Scenario: Wrong imported password
- **WHEN** the server rejects the imported password with 28P01
- **THEN** one rejected login stops the agent with 77 and the password stays absent from YAML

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

A bound status SHALL distinguish a confirmed unsupported version, unknown version, excluded role, unknown role, explicit insufficient privilege, a confirmed missing extension and failed poll. Record only observed causes and keep them separate from measurements. Do not create a measurement or successful group on failure. Scheduling, worker caps, cancellation and incident accounting SHALL remain intact. A successful poll SHALL supersede previous reasons without allowing a stale result to replace newer evidence.

#### Scenario: Version and role changes
- **WHEN** a supported version is followed by an excluded role and later a successful poll
- **THEN** the excluded state is distinguishable at its time and the later success clears it

#### Scenario: Failed poll
- **WHEN** a poll fails without evidence of a permission error or missing required extension
- **THEN** only a generic poll failure is recorded for the opted-in status
- **AND** a missed schedule or shutdown alone does not assert that failure

### Requirement: Atomic bounded family selection

A bounded group output SHALL fit its declared limit. Its omission gauge SHALL have an integer PostgreSQL type and a value from zero through 9007199254740991 inclusive. A positive count SHALL require a full selection. Outputs sharing a count SHALL have identical selected keys. Fail any violation before publishing measurements. Preserve aggregate outputs from the same row and all existing limits, status and atomic storage rules.

#### Scenario: Extra database
- **WHEN** SQL selects the first 256 of 257 eligible databases and returns an unfiltered total with one omission
- **THEN** the agent retains 256 observations, a count of one and the total for all 257 in one group

#### Scenario: Unexpected overflow
- **WHEN** the result exceeds its declared selection or has an invalid count
- **THEN** the entire measurement is rejected without truncating any values

### Requirement: Complete operation snapshots

The agent SHALL accept up to 256 rows with exact, non-null finite numbers and UTF-8 text. Require unique nonblank text keys of at most 256 bytes. Reject nested cells and malformed records, raw records columns over 256 KiB before decoding and canonical envelopes over 64 KiB. Any invalid row SHALL reject all measurements in the group, preserving cancellation, scheduling and sanitized diagnostics.

#### Scenario: Completed operation
- **WHEN** one operation ends and a successful query returns an empty array
- **THEN** the observation records an explicit empty set

#### Scenario: Broken peer
- **WHEN** a later object has an extra field, null, duplicate key or wrong type
- **THEN** the group publishes no measurements from that poll and remains eligible to retry

### Requirement: Database-specific collection within the shared ceiling

A job SHALL use its selected database for the whole query, including any session role verification. Sessions SHALL use the configured application name, settings and major checks under the same serialized login and `max_db_connections` limit, even when switching databases. Preserve shared cycle times, atomic groups, existing deadlines and cancellation. A missing, disabled or CONNECT-denied alternate database or termination of its session SHALL prevent incorrect SQL and measurements for that job, without suspending peers or invalidating the source role. Keep ordinary status and retry-on-next-due behavior. Preserve source supervision for anchor failures, shared login rejections and source outages.

#### Scenario: One connection
- **WHEN** two database jobs and a default job are due with a ceiling of one
- **THEN** each uses the intended database in turn within the single connection limit

#### Scenario: Scoped refusal
- **WHEN** a secondary database stops accepting connections while role-restricted work is scheduled
- **THEN** the affected job reports a failure without switching to the default database
- **AND** other jobs continue and the affected job can collect at a later due time once access returns

### Requirement: Database-local extension guard

For each eligible job declaring extensions the agent SHALL verify that all exact extension names are installed in the selected database once per scheduled attempt before executing the metric SQL. Use the same session, query deadline, connection slot and role and major decisions. Omitted requirements or excluded jobs SHALL cause no such query. A confirmed absence SHALL fail that parent without sending its SQL or publishing measurements. Only bound availability metadata MAY record `missing_extension`. A catalog error SHALL use ordinary poll diagnostics and status. On a match the selected SQL SHALL use the usual result contract and atomicity. Preserve cancellation, source supervision and independent file-based schedules.

#### Scenario: Feature returns
- **WHEN** one required extension is absent and then becomes installed
- **THEN** no measurement is produced until a later eligible poll confirms all requirements and the SQL returns the declared result

#### Scenario: File reuse
- **WHEN** jobs read the same source file in different databases at different intervals
- **THEN** a missing prerequisite on one database cannot suspend its peer or change its cadence

#### Scenario: Catalog read refused
- **WHEN** the server denies access to extension information
- **THEN** the parent reports a permission failure without inferring absence or executing its SQL

### Requirement: Read-only PostgreSQL fixture validation

Only explicit fixture mode SHALL execute configured SQL during a template check. Validate eligible jobs once each on their selected database with the configured account, settings, connection ceiling, version selection, role verification and extension checks. Use bounded read-only transactions, end each with rollback, and release all sessions on error, cancellation or completion. Apply the normal result alias, count, shape and value validators for the selected variant without publishing measurements or status. A missing required extension, failed selected SQL, invalid result, failed role check or timeout SHALL fail the check. Skip disabled, version-incompatible and excluded-role jobs without executing their SQL or claiming coverage.

#### Scenario: Several outputs
- **WHEN** a fixture job declares multiple group outputs and two PostgreSQL variants
- **THEN** only the matching variant runs once under the selected database and no observation is saved

#### Scenario: Bad column
- **WHEN** a selected group returns an unexpected alias or text where a number is required
- **THEN** the check fails before reporting success and neither credentials nor samples are disclosed

#### Scenario: Attempted write
- **WHEN** trusted test input accidentally issues a persistent UPDATE with RETURNING
- **THEN** the fixture transaction prevents the update and the check fails
