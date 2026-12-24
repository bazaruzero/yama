## MODIFIED Requirements

### Requirement: Availability on selection and poll failure

A bound status SHALL distinguish a confirmed unsupported version, unknown version, excluded role, unknown role, explicit insufficient privilege, a confirmed missing extension and failed poll. Record only observed causes and keep them separate from measurements. Do not create a measurement or successful group on failure. Scheduling, worker caps, cancellation and incident accounting SHALL remain intact. A successful poll SHALL supersede previous reasons without allowing a stale result to replace newer evidence.

#### Scenario: Version and role changes
- **WHEN** a supported version is followed by an excluded role and later a successful poll
- **THEN** the excluded state is distinguishable at its time and the later success clears it

#### Scenario: Failed poll
- **WHEN** a poll fails without evidence of a permission error or missing required extension
- **THEN** only a generic poll failure is recorded for the opted-in status
- **AND** a missed schedule or shutdown alone does not assert that failure

## ADDED Requirements

### Requirement: Database-local extension guard

For each eligible job declaring extensions the agent SHALL verify that all exact extension names are installed in the selected database once per scheduled attempt before executing the metric SQL. Use the same session, query deadline, connection slot and role and major decisions. Omitted requirements or excluded jobs SHALL cause no such query. A confirmed absence SHALL fail that parent without sending its SQL or publishing measurements. Only bound availability metadata MAY record `missing_extension`. A catalog error SHALL use ordinary poll diagnostics and status. On a match the selected SQL SHALL use the usual result contract and atomicity. Preserve cancellation, source supervision and independent file-based schedules.

#### Scenario: Feature returns
- **WHEN** one required extension is absent and then becomes installed
- **THEN** no measurement is produced until a later eligible poll confirms all requirements and the SQL returns the declared result

#### Scenario: File reuse
- **WHEN** jobs read the same source file in different databases at different intervals
- **THEN** a missing prerequisite on one database cannot suspend its peer or change its cadence

#### Scenario: Catalog read refused
- **WHEN** the server denies access to extension information
- **THEN** the parent reports a permission failure without inferring absence or executing its SQL
