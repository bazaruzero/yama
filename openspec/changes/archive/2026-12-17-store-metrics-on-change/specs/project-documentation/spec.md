## Purpose

Explain how DBAs collect and read infrequently changing values.

## ADDED Requirements

### Requirement: Sparse and text metric guidance
The agent guides SHALL document the minimum version, opt-in defaults, type and comparison rules, text examples, historical state, text ranges, latest reads, upgrade and rollback. They SHALL distinguish the stored timestamp from successful polling, explain sparse chart and rate implications and preserve the default numeric example.

#### Scenario: Monitor role changes
- **WHEN** a DBA follows the examples
- **THEN** they can configure a text query, enable change filtering, read its last value outside the chart window and interpret an unchanged timestamp

#### Scenario: Inspect an upgrade
- **WHEN** a DBA needs the server version for a historical window
- **THEN** the API guide shows how to read the last saved value through the end and list actual text samples, including when the range is empty
