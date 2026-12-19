## ADDED Requirements

### Requirement: Group diagnostics
Diagnostics and statistics SHALL treat a group as one job under the parent name. Apply existing collector levels, durations, safe causes, SQLSTATE, repeat, source outage and recovery rules. Preserve SQL privacy and exclude returned names, keys, values and raw driver errors from runtime events.

#### Scenario: One incident
- **WHEN** the same group returns invalid data repeatedly and a later complete collection succeeds
- **THEN** the collector counts one failure per failed job, groups reports under that group and reports recovery under existing level rules without revealing result data

#### Scenario: Successful collection
- **WHEN** six outputs are collected by one group
- **THEN** that query contributes one success and one timing observation
