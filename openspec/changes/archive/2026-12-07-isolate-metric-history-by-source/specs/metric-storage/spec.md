## MODIFIED Requirements

### Requirement: Time-range retrieval
The system SHALL retrieve data points for one specified source and metric name whose timestamps fall within an inclusive start/end time range. Results SHALL be ordered by ascending timestamp. Reads scoped to a known source SHALL exclude points attributed to other sources and all source-less records.

#### Scenario: Range query returns matching points
- **WHEN** data points for a source and metric exist at times both inside and outside the requested range
- **THEN** only matching points inside the range are returned in ascending timestamp order

#### Scenario: Unknown metric returns empty result
- **WHEN** the requested source has no stored points for the named metric in the range, even if other sources have points
- **THEN** the result is an empty collection

## ADDED Requirements

### Requirement: Durable source separation
Each source SHALL have a durable descriptor relating its ID to its effective host, port, and database. The agent SHALL register or validate the descriptor before collecting or serving scoped data. The logical identity of an attributed observation SHALL include the source, metric name, and timestamp. Existing source-less data SHALL remain preserved and unassigned through upgrade.

#### Scenario: Identical names and instants on two sources
- **WHEN** two sources store different values for the same metric name and timestamp
- **THEN** both points remain retrievable in their own histories

#### Scenario: Return to an earlier source
- **WHEN** the agent uses source A, then B, then A in separate runs against the same data directory
- **THEN** each run sees only its current source history and A reuses its original descriptor and records

#### Scenario: Upgrade preserves legacy observations
- **WHEN** an existing directory contains observations without source identity
- **THEN** the upgraded agent can collect attributed observations in the directory and preserves the old records outside scoped queries

#### Scenario: Descriptor registration fails
- **WHEN** the source descriptor cannot be durably registered or a stored descriptor conflicts with the current tuple for its ID
- **THEN** startup fails with an error identifying source registration before any metric collection or source-aware serving begins
