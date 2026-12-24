## MODIFIED Requirements

### Requirement: Timestamped family availability

A bound family panel SHALL read verified status through the selected cutoff under bounded admission and deadlines. It SHALL display the last confirmed reason and timestamp on dashboard and standalone including empty ranges. Successful empty, zero, absent member, partial privileges, disabled checksums, unsupported version, excluded role, missing required PostgreSQL extension and failed poll SHALL be distinguishable when known. Never infer a cause from missing history or show arbitrary status text. Failed optional reads SHALL preserve verified observations. A source conflict SHALL invalidate the view. Zoom, Reset and refresh SHALL use the correct cutoff.

#### Scenario: Partial size reporting
- **WHEN** a successful size result contains a readable subset and partial_privileges
- **THEN** the readings remain visible with a dated partial-coverage explanation

#### Scenario: Earlier range
- **WHEN** a failed poll follows an earlier empty result
- **THEN** a range ending before the failure does not report the later failure

#### Scenario: Unconfirmed reason
- **WHEN** the status is absent, unknown or unreadable
- **THEN** the chart leaves the cause unknown and keeps valid observations
