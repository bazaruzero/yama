## ADDED Requirements

### Requirement: Dynamic rate operator guidance

The guides and graph example SHALL explain how to enable dynamic rates, including the minimum dashboard version, agent capability, a grouped per-database example with a sparse reset gauge, rollback and the limits of reset detection. They SHALL distinguish measured zero, gaps, missing reset evidence, failed history requests and wrong family types.

#### Scenario: Configure per-database rates
- **WHEN** a DBA uses the guide to plot `transactions_by_database`
- **THEN** the example uses a stacked area in tx/s with `database_stats_reset`, without adding the total to the stack or requesting another database poll

#### Scenario: Diagnose a gap
- **WHEN** a rate is absent after a statistics reset
- **THEN** the guide explains why the affected member needs another reading and which family history to inspect if the panel is unavailable
