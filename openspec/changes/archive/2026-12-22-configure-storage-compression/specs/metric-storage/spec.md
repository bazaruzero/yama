## Purpose

Control space use while keeping history readable after a change of method.

## ADDED Requirements

### Requirement: Reversible compression of sorted tables
The agent SHALL use the selected compression for newly built sorted
tables in the active segment and its successors. The method MUST map to
no block compression, Snappy, or Zstandard at the selected level. Changes
MUST preserve the format of metric values, logical accounting, rotation
and retention rules. Selection SHALL NOT trigger a history rewrite.

#### Scenario: Reopen and rotate
- **WHEN** an operator restarts with a different method and a writer later rotates
- **THEN** newly built tables in the reopened and successor segments use the new method
- **AND** existing tables remain readable with their original methods

#### Scenario: Return to the original setting
- **WHEN** history spans Snappy, Zstandard and uncompressed tables and the setting is removed
- **THEN** reads across active and closed segments return the original values, types and timestamps
- **AND** subsequent tables use Snappy and unchanged readings still obey changes_only

#### Scenario: Large values
- **WHEN** the agent writes values at or above 32 KiB
- **THEN** their payloads still go to the value log and neither the value log nor the memtable WAL gains table compression
