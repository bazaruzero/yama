## ADDED Requirements

### Requirement: Availability diagnostic privacy

Availability SHALL preserve parent incident grouping, safe SQLSTATE reporting, level and recovery policy. Recording an exclusion SHALL NOT create a job outcome or query incident. A failed standalone status write SHALL report `availability_write_failed` at ERROR under the configured parent, at most once per minute. A later complete status write or successful group SHALL report `availability_write_recovered` once at INFO. A shutdown cancellation SHALL open no such incident. These events SHALL remain independent of job outcome counters and ordinary collection incidents. Logs SHALL omit row values, untrusted reasons, SQL and credentials.

#### Scenario: Untrusted status
- **WHEN** a query returns an unknown status string
- **THEN** a safe validation failure identifies the configured job without the returned string
