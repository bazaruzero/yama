## ADDED Requirements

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
While monitoring is enabled on Linux, the agent SHALL measure allocated space in the data directory on startup and every 60 seconds independently of the self sampling interval. It SHALL read only metadata of direct regular files, without following symlinks or running external tools.

#### Scenario: Sparse files
- **WHEN** a value log has a logical length of nearly 2 GiB and occupies 4 KiB
- **THEN** it contributes 4 KiB to value log and total usage
- **AND** samples between scans reuse the last measurement

#### Scenario: Missing measurement
- **WHEN** a complete scan cannot be obtained
- **THEN** disk usage and growth have gaps while unrelated metrics continue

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
