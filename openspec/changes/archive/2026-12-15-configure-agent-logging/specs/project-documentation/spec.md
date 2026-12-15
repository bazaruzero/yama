## ADDED Requirements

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
- **THEN** each agent manages its own log and only the dashboard uses shell redirection to a log file
- **AND** the development guide explains the shared process scope and where to look for startup failures
