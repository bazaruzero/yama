## Purpose

Describe dashboard diagnostics in the operating and development guides.

## ADDED Requirements

### Requirement: Dashboard logging guidance

Documentation and examples SHALL explain the dashboard's defaults,
opt-in files, identity, lock scope, rotation, safe migration, levels,
repeated failures, observed recoveries, stderr fallback and limitations.
The launcher SHALL leave managed dashboard files to the application.
Contributor guidance SHALL require safe fields and tests for future events.

#### Scenario: Switch an existing dashboard

- **WHEN** an operator follows the guide and sandbox example
- **THEN** they can locate the active file and diagnose a busy destination
- **AND** they can distinguish API observations from PostgreSQL connectivity

## MODIFIED Requirements

### Requirement: Durable guidance for agent diagnostics

The operator guides SHALL cover defaults and example differences, failure
handling, log fields, rotation, exclusive ownership, limitations for
uncooperative writers, SQL disclosure, statistics and migration.
The contributor handoff and OpenSpec instructions SHALL require future
changes to assess events, levels, safe fields, repeat policy and tests.
Guidance for operators and contributors SHALL describe the leading dot
convention for log support files and stable agent-based ownership. Guides
SHALL cover filename variables, finding the current log, daily numbering,
disabled rotation and replacing the development-only log.file key.

#### Scenario: Investigate a missing sample

- **WHEN** an operator follows the documentation
- **THEN** they can distinguish failures, skips and slow successes and enable detail safely

#### Scenario: Add another collector

- **WHEN** a contributor checks guidance for a feature unrelated to logging
- **THEN** it points to the logging contract and explains how to test new diagnostics

#### Scenario: Run the shared sandbox

- **WHEN** an operator uses the sandbox launcher
- **THEN** both agents and the dashboard manage their own log files in the shared directory
- **AND** the development guide explains the shared process scope and where to look for startup failures
