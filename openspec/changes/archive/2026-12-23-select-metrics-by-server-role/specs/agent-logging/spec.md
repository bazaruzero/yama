## Purpose

Explain skipped SQL by role without per-job log noise.

## MODIFIED Requirements

### Requirement: Levels and safe query diagnostics

INFO SHALL add lifecycle, configuration summaries, service state, recovery
and slow-query transitions to ERROR. DEBUG SHALL add cycle, skip and
per-job detail, timing and query source. Disabled definitions SHALL stay
out of routine per-metric INFO. The agent MUST exclude credentials, DSNs,
row values and SQL payloads from normal and failure diagnostics. Only
DEBUG with include_sql enabled SHALL disclose inline SQL once per enabled
query at startup, including each inline version variant. File diagnostics SHALL use metadata only.

#### Scenario: File and inline diagnostics

- **WHEN** file-backed and inline definitions are enabled with DEBUG and include_sql
- **THEN** the file reference identifies the filename and original size without contents and inline text is escaped on one physical line
- **AND** collection never repeats the SQL text

#### Scenario: Sensitive error

- **WHEN** a driver, result or configuration failure contains private values
- **THEN** diagnostics retain useful location and cause without the values

## ADDED Requirements

### Requirement: PostgreSQL role selection diagnostics

The agent SHALL report initial selection and role transitions at INFO
under `postgres` as `role_selected` with `role`, `eligible` and `excluded`
counts of version-compatible enabled parents. It SHALL report failed checks as one
`role_check_failed` ERROR incident with a safe cause and available SQLSTATE,
at most one reminder per minute and one `role_check_recovered` INFO on
successful checking. Normal source loss SHALL use existing outage reporting.
Checks, exclusions and shutdown cancellation SHALL produce no job statistics
or per-parent failures. Runtime events SHALL omit SQL, raw driver errors,
credentials and row data.

#### Scenario: Steady state and transitions
- **WHEN** the first check succeeds, further checks agree and a later check discovers promotion
- **THEN** INFO and DEBUG show two selections, counting a group once, with no repeated exclusion messages
- **AND** ERROR suppresses both selections

#### Scenario: One shared failure
- **WHEN** repeated checks fail for several jobs and then succeed
- **THEN** text and JSON logs respect the repeat interval, redact sensitive details and report recovery once at INFO or DEBUG
- **AND** only real metric jobs affect the independent statistics

### Requirement: PostgreSQL version selection diagnostics

When any enabled metric uses variants, the agent SHALL report the major
version and matching and excluded parent counts once per verified pool at
INFO under `postgres` as `version_selected`. Report unavailable version
metadata at ERROR as `version_unavailable` once per pool. Do not include
SQL or the raw version string in these events. Normal filtering SHALL apply.

#### Scenario: Upgrade or unknown major
- **WHEN** the agent connects, polls repeatedly and reconnects after an upgrade
- **THEN** each verified pool emits one version decision and no per-cycle mismatches
- **AND** missing metadata produces a safe error and leaves independent jobs usable
