## ADDED Requirements

### Requirement: Template validation feedback

Each check SHALL report a safe result and a nonzero exit on failure without enabling file logging or continuous incidents. Distinguish offline validation from executed SQL. Make excluded work identifiable separately from checked jobs. Identify failures with safe file, field, graph or job context and available SQLSTATE for server errors. Never emit credentials, connection strings, SQL, driver text, row data or extension values, even when service SQL debug logging is enabled.

#### Scenario: Denied fixture query
- **WHEN** the selected statement is rejected by PostgreSQL
- **THEN** the diagnostic identifies the failed job safely with the available SQLSTATE while keeping the original message private
