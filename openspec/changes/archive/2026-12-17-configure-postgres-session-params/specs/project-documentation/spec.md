## Purpose

Help operators configure and diagnose session settings.

## ADDED Requirements

### Requirement: Session settings examples and migration

The agent template and both sandbox configurations SHALL set exactly
`application_name: "yama monitoring"`, `max_parallel_workers_per_gather: 0`
and `default_transaction_read_only: on` under postgres.session_params.
The template SHALL also show commented examples for work_mem,
statement_timeout, lock_timeout, jit and search_path. Operator guidance
SHALL explain inheritance, supported settings, effective timeouts,
application name precedence, session scope, errors and upgrade and
rollback for the removed field.

#### Scenario: Use the provided settings
- **WHEN** a DBA copies the template or runs either sandbox
- **THEN** all three active settings apply and the five optional examples remain inactive

#### Scenario: Upgrade an existing deployment
- **WHEN** a DBA follows the migration instructions
- **THEN** they can relocate the old key, recognize a rejected setting and roll back the file
