## ADDED Requirements

### Requirement: Self-monitoring diagnostics
The agent SHALL keep normal statistics independent and report operational self failures with safe structured causes. Group repeats and use ERROR for failure and INFO for recovery. Exclude SQL, row data, credentials and raw errors.

#### Scenario: Persistent storage problem
- **WHEN** several self writes fail for the same reason within one minute and then succeed
- **THEN** one failure and a later recovery are observable at INFO with no per-tick flood

#### Scenario: Checkpoint operation fails
- **WHEN** a checkpoint, restore or incremental recovery operation fails
- **THEN** identify the operation safely, rate-limit repeated failures and report later successful recovery without requiring a retry during shutdown
