## Purpose

Ensure all monitoring sessions use the configured defaults.

## ADDED Requirements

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
