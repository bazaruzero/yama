## Purpose

Diagnose dashboard operation and upstream failures without polling for logs.

## ADDED Requirements

### Requirement: Structured dashboard diagnostics

The dashboard SHALL synchronously emit one text key-value line or JSON
object per record with UTC millisecond time, uppercase level, stable
snake_case event, component and instance. Both outputs SHALL receive
identical records. Include agent_id for agent-specific events. ERROR
SHALL report failures. INFO SHALL add startup, readiness, recovery and
shutdown. DEBUG SHALL add safe per-operation details with duration_ms.
Exclude raw request URLs, credentials, raw upstream errors, response
payloads and samples at every level. No statistics, access log or new
probes SHALL be produced.

#### Scenario: Healthy refresh

- **WHEN** a user refreshes a healthy graph at INFO
- **THEN** no record is generated for that refresh

#### Scenario: Investigate a failed query

- **WHEN** an upstream response contains private text during a debug run
- **THEN** the operator sees the agent, operation and safe cause without the text

### Requirement: Observed agent failures and recovery

The dashboard SHALL group observed connection failures per configured
agent across requests and tabs. An operation-specific failure including
an upstream timeout, invalid response or HTTP error SHALL remain specific
to that agent, operation and configured metric or family as applicable.
At INFO and ERROR the first failure and changed cause SHALL appear
immediately. Continuing identical failures SHALL yield at most one
repeat notice per minute with a repeat count. DEBUG SHALL show each
attempt. INFO and DEBUG SHALL report recovery with the failed attempt
count on the next relevant success started after the failure. Stale
completions MUST NOT reverse newer transitions. Cancellations, waiting
for a local check slot, expected range splitting and source changes MUST
NOT imply loss of contact. Existing UI behavior SHALL stay unchanged.

#### Scenario: Many tabs and a single unavailable agent

- **WHEN** several panels encounter connection refusal for the same agent
- **THEN** INFO records one initial error and groups repeats for that agent
- **AND** another agent's success does not close the incident

#### Scenario: Recovery

- **WHEN** a later request successfully contacts the affected agent
- **THEN** the dashboard reports observed contact recovery once at INFO
- **AND** makes no claim about PostgreSQL uptime or unobserved periods

#### Scenario: Closing a tab

- **WHEN** a browser cancels a history request
- **THEN** no outage or recovery is recorded for the cancellation

#### Scenario: Partial dynamic history

- **WHEN** one part of a split family request succeeds and another fails
- **THEN** the partial success cannot clear a family incident

### Requirement: Managed dashboard files

File output SHALL follow the agent's synchronous ownership, locking,
restart, rotation and archive semantics with the dashboard identity.
Use .yama-web-<identity>.yama-lock and .yama-web-<identity>.yama-start
independent of the mask. Keep the lock across rotation, lock the active
file and reject busy destinations before serving. Protect system and
graph inputs including per-agent files. With rotation enabled roll on
the first write of a new UTC date or when age or next size requires it.
Resume an eligible highest daily sequence, advance past compressed files
and apply retention, compression and total archive limits only to matching
closed files. With rotation disabled append across dates without archive
maintenance. Fatal output failures SHALL reach stderr and exit 1.
Archive maintenance errors SHALL be reported without stopping service.

#### Scenario: Two dashboards share a directory

- **WHEN** one dashboard holds the same identity with another mask
- **THEN** the second fails before serving and cannot modify the first log
- **AND** a distinct identity with disjoint filenames can run concurrently

#### Scenario: Rotation in a shared directory

- **WHEN** the next record would overflow a nonempty file
- **THEN** it is written intact to the next numbered file
- **AND** cleanup leaves other dashboards, collectors and graph inputs intact

#### Scenario: Log and graph collide

- **WHEN** a generated log path would overwrite a configured graph file
- **THEN** startup fails and the graph remains unchanged
