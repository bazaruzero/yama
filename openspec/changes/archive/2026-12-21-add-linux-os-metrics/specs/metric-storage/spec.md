## Purpose

Keep Linux observations in the agent's managed directory while preserving
the boundaries between hosts, PostgreSQL sources and the agent process.

## ADDED Requirements

### Requirement: Host-specific OS history

OS history SHALL follow the normalized local identity in the resolved
agent directory. Each host identity SHALL have separate observation
history and comparison state. The agent SHALL commit due readings
together at their observation time, preserve real zeros, keep unavailable
measurements distinguishable and retain complete device membership for
each sample. Host records SHALL have no effect on SQL name resolution.

#### Scenario: Change PostgreSQL source
- **WHEN** the database changes or the agent restarts on the same host in the same data directory
- **THEN** previously retained host measurements remain available and SQL source histories stay separate

#### Scenario: Move and return
- **WHEN** the directory is used on a new FQDN or with a short fallback name
- **THEN** readings from the former identity cannot appear in the new view or suppress new observations
- **AND** returning to the original identity resumes its retained history

#### Scenario: Failed publication
- **WHEN** saving the due groups fails
- **THEN** no partial batch is visible and a failed information update cannot suppress its next successful write

### Requirement: Retained OS state and usage

The agent SHALL apply global age and size limits to OS observations,
including while collection is disabled. Account for OS logical bytes
separately from self-monitoring and SQL sources during collection,
recovery, rotation and retirement. Persist the first observation of each
host information field and subsequent changes only. Retain the necessary
state at the history boundary. Continue to read pre-feature history.

#### Scenario: Unchanged values across retirement
- **WHEN** an unchanged total memory value precedes a retired segment boundary
- **THEN** a retained as-of request can still return the value and original observation time
- **AND** no synthetic raw point appears inside the retained period or on the next unchanged poll

#### Scenario: Recovery and size accounting
- **WHEN** collection spans a rotation, a process interruption and a size-based retirement
- **THEN** each surviving measurement remains readable once and each retained OS contribution is counted once
- **AND** registration, checkpoint recovery and ordinary appends avoid full history scans and additional disk syncs per sample

#### Scenario: Disabled or re-enabled
- **WHEN** an operator disables a group, runs cleanup and re-enables it on the same host
- **THEN** collection resumes with the surviving history and fresh rate baselines
