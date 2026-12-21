## Purpose

Expose only the current local host's enabled measurements through bounded
read-only requests while keeping PostgreSQL discovery compatible.

## ADDED Requirements

### Requirement: Host discovery and request identity

GET /api/v1/source SHALL preserve its PostgreSQL JSON and add
`Yama-OS-Metrics` with enabled, disabled, unsupported or unavailable.
When identified and enabled, supply the opaque `Yama-OS-Host-ID`.
The new OS routes SHALL use the current `source` and `host_id` selectors,
return both identity headers for identified reads and prevent caching.
Scope every read to the current host and verify both selectors before
reading and before returning data. Only expose a readable OS hostname
through enabled host information.

#### Scenario: Separate host and database identities
- **WHEN** the PostgreSQL target changes on an unchanged OS host
- **THEN** the source ID changes, the OS host ID remains stable and a newly verified request can access the retained host history

#### Scenario: Stale host or source
- **WHEN** a valid selector refers to another host or database or either identity changes before delivery
- **THEN** the request returns 409 with the current available identity proof and no observations for either identity

#### Scenario: Invalid or unavailable request
- **WHEN** a required selector is missing, malformed or repeated
- **THEN** return 400 without reading history
- **AND** reject mutations with 405, disabled or unsupported OS reads with 404 and a temporarily missing identity with 503

### Requirement: Bounded host observations

GET /api/v1/os/history SHALL accept ordered inclusive RFC3339 `from`
and `to` and either distinct `series` selectors from one performance group
or one `family`. Return UTC snapshots in ascending order with the
requested finite values, omitting unavailable members. Preserve empty
samples and measured zero. Keep network directions nonnegative.
Reject unknown fields, groups, mixed selectors and invalid bounds with
400. Disabled groups SHALL expose no history.

#### Scenario: Non-idle CPU total
- **WHEN** a request includes `cpu.total` alone or alongside CPU modes
- **THEN** history SHALL give the sum of the seven mode percentages, including IOWait and Steal, regardless of requested components
- **AND** complete idle intervals return zero, incomplete samples omit Total and existing stored frames support the same result

#### Scenario: Interface appears or disappears
- **WHEN** a window includes samples before, during and after the interface exists
- **THEN** only observed members occur at each timestamp and the caller can distinguish missing members from zero activity

#### Scenario: Large request or cancellation
- **WHEN** a read would exceed 100000 samples, 500000 values, 512 dynamic keys or 32 MiB of encoded JSON
- **THEN** return 422 with no partial results
- **AND** allow at most two concurrent heavy OS history reads, use 503 for capacity refusal, 408 for a 30-second timeout and 500 for a storage failure
- **AND** promptly release resources on cancellation and shutdown

### Requirement: Historical host information

GET /api/v1/os/info SHALL accept an inclusive `to` cutoff and return
the available host fields with their original UTC observation times and
typed values. GET /api/v1/os/info/{name}/history SHALL support the same
increasing `from`, `to`, optional cursor, boundary states, reverse pages
of 25 records and limits as scalar history. Bind each cursor to the host,
field and range. Apply the same identity and availability rules to both
requests.

#### Scenario: Inspect a previous boot
- **WHEN** a table cutoff precedes the latest reboot
- **THEN** the boot field represents the earlier OS boot when observed and opening its history returns only changes in the selected interval with the appropriate endpoint states

#### Scenario: Invalid field or cursor
- **WHEN** a requested field is unknown or a cursor belongs to another host, field or interval
- **THEN** reject the request with 400 and return no page

#### Scenario: Host information off
- **WHEN** other OS groups are enabled but host_info is off
- **THEN** both information routes return 404 and the host name and address list remain unavailable from OS reads
