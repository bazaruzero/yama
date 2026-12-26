## Purpose

Explain how to export and read paired periods.

## MODIFIED Requirements

### Requirement: Offline dashboard guide

The guides SHALL explain export availability, selection, file naming,
the included PostgreSQL endpoint and database, contents, limits,
privacy, supported offline actions, build and browser verification.
They SHALL describe comparison defaults, automatic end trimming, paired
axes, synchronized dashed crosshairs, the shared comparison grid,
elapsed-time zoom, independent histories and the shared
resource limits.

#### Scenario: Share an incident
- **WHEN** a DBA follows the guide with no prior report setup
- **THEN** they can export one agent, identify sensitive content including hidden series and table history, narrow an oversized request and inspect the file without services

#### Scenario: Build and test the reader
- **WHEN** a contributor follows the documented build and browser check
- **THEN** they can produce a dashboard with a matching embedded reader and verify an offline download

#### Scenario: Compare two incidents
- **WHEN** the DBA follows the comparison instructions with unequal ranges
- **THEN** they can predict both saved ranges, identify the two timelines and inspect matching elapsed times and differences offline
