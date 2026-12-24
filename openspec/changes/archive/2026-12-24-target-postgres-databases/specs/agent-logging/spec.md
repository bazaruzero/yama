## ADDED Requirements

### Requirement: Safe database selection diagnostics

An isolated target failure SHALL use the affected parent collection incident with its safe cause, available SQLSTATE and existing repeat and recovery policy. Report invalid database settings and binding conflicts safely at startup. Never expose a target option value, original driver message, row data, credentials or SQL in these diagnostics.

#### Scenario: Target unavailable
- **WHEN** an alternate database refuses CONNECT repeatedly and later recovers
- **THEN** the incident stays scoped to that job and only a later complete success clears it
