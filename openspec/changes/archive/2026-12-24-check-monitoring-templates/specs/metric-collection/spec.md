## ADDED Requirements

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
