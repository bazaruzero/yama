## MODIFIED Requirements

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

### Requirement: Source attribution at collection time
Every new observation SHALL be bound to the source defined by the agent's PostgreSQL host, port and anchor database. This applies to scalar gauges, counters, text readings, each multi-metric child, and complete dynamic snapshots including successful empty results. Collection SHALL preserve existing names, values, types, cycle timestamps, schedules, timeouts, and connection limits. A failed source-bound write SHALL count as a collection failure and SHALL follow existing failure reporting and subsequent scheduling behavior.

#### Scenario: Multi and scalar measurements share a source
- **WHEN** an agent collects a scalar metric and a multi metric in one cycle
- **THEN** the scalar point and every child have the collecting source and the original shared UTC cycle timestamp

#### Scenario: Agent target changes on restart
- **WHEN** the agent is restarted with a different source tuple and the same data directory
- **THEN** subsequent observations are bound to the new source and prior observations retain their stored attribution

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

## ADDED Requirements

### Requirement: Database-specific collection within the shared ceiling

A job SHALL use its selected database for the whole query, including any session role verification. Sessions SHALL use the configured application name, settings and major checks under the same serialized login and `max_db_connections` limit, even when switching databases. Preserve shared cycle times, atomic groups, existing deadlines and cancellation. A missing, disabled or CONNECT-denied alternate database or termination of its session SHALL prevent incorrect SQL and measurements for that job, without suspending peers or invalidating the source role. Keep ordinary status and retry-on-next-due behavior. Preserve source supervision for anchor failures, shared login rejections and source outages.

#### Scenario: One connection
- **WHEN** two database jobs and a default job are due with a ceiling of one
- **THEN** each uses the intended database in turn within the single connection limit

#### Scenario: Scoped refusal
- **WHEN** a secondary database stops accepting connections while role-restricted work is scheduled
- **THEN** the affected job reports a failure without switching to the default database
- **AND** other jobs continue and the affected job can collect at a later due time once access returns
