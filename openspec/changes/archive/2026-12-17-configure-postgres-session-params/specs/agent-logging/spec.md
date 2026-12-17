## Purpose

Identify a rejected parameter without exposing private data.

## ADDED Requirements

### Requirement: Session configuration diagnostics

For a confirmed session setup rejection the postgres component SHALL emit
one ERROR in text or JSON at every log level with config_file, field,
safe cause, available SQLSTATE, retryable=false and exit_status=78.
The event SHALL be startup_failed on the first attempt and
connection_failed afterward. It SHALL exclude setting values, SQL,
credentials, DSNs and raw errors. Setup SHALL leave job statistics and
the existing temporary failure and recovery policy unchanged.

#### Scenario: Typo in configuration
- **WHEN** the server rejects maxx_parallel_workers_per_gather
- **THEN** startup_failed identifies `postgres.session_params.maxx_parallel_workers_per_gather` without printing its value

#### Scenario: Permission lost after login
- **WHEN** PostgreSQL denies a session setting with 42501 after reconnecting
- **THEN** one connection_failed event identifies the field and SQLSTATE with status 78 and no password advice
