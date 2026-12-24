## Purpose

Defines the read-only HTTP REST API through which downstream consumers (initially the future dashboard frontend) retrieve collected metric data points for a metric over a time range.

## Requirements

### Requirement: Metric data retrieval endpoint
By default the system SHALL return stored numeric points for a named metric from the current source, bounded by optional start and end time query parameters, as a JSON array ordered by ascending timestamp. Each point SHALL include its timestamp and value. The default start SHALL be three hours before the request time and the default end SHALL be the request time. Bounds SHALL be inclusive. A successful response SHALL carry exactly one `Yama-Source-ID` header identifying its source.

The optional `source` selector SHALL be a single ID containing exactly 64 lowercase hexadecimal characters. The API SHALL return `400 Bad Request` for an empty, malformed, or repeated selector. A valid ID different from the current source SHALL receive `409 Conflict` with the current ID in `Yama-Source-ID` and no observations. An omitted selector SHALL mean current source.

With `type=text` the same route SHALL return only stored text samples as `{timestamp,value}` objects with UTC RFC3339Nano timestamps and exact JSON strings. Apply the same source, inclusive time bounds, defaults, cache policy and ordering. An invalid, empty or repeated type selector SHALL return JSON 400. If a text response exceeds 32 MiB, the API SHALL return a source-identified JSON 422. If text history preparation times out after 30 seconds, the API SHALL return JSON 408. A storage failure SHALL produce a safe JSON 500. Do not return partial history on failure.

#### Scenario: Retrieve points in range
- **WHEN** a client requests a metric with stored points for the current source inside the requested bounds
- **THEN** the response is `200 OK` with the current source ID and those points in ascending timestamp order

#### Scenario: Default window when parameters omitted
- **WHEN** a client requests data without start and end parameters
- **THEN** the response contains only current-source points from the last three hours up to now in ascending timestamp order

#### Scenario: Start-only request defaults end to now
- **WHEN** a client supplies a start parameter without an end parameter
- **THEN** the response contains current-source points from that start up to now in ascending timestamp order

#### Scenario: Metric with no data
- **WHEN** a client requests a numeric range with no numeric observations for the current source in the effective window
- **THEN** the response is `200 OK` with the current source ID and an empty JSON array

#### Scenario: Invalid time range
- **WHEN** a supplied time bound cannot be parsed
- **THEN** the response is `400 Bad Request` with a JSON error naming the invalid parameter

#### Scenario: Source switch between discovery and retrieval
- **WHEN** a client discovers A and the agent restarts on B before handling a request explicitly scoped to A
- **THEN** the response is `409 Conflict` with source B's ID and contains no points

#### Scenario: Invalid source selector
- **WHEN** a request supplies an empty, invalid, or repeated source selector, including a malformed value alongside a valid value
- **THEN** the request is rejected before data retrieval

#### Scenario: Text outside numeric history
- **WHEN** a client requests the numeric data range for a text-only series
- **THEN** it receives an empty JSON array and the current source header

#### Scenario: Text changes in a fixed range
- **WHEN** a client requests `/data?type=text` with stored text samples at both bounds and a numeric sample between them
- **THEN** it receives only the two original text samples in ascending order, including empty strings

#### Scenario: No text changes within a range
- **WHEN** the last text sample predates the start and the next sample follows the end
- **THEN** the text range is an empty JSON array with the current source ID

#### Scenario: Invalid text selection or incomplete history
- **WHEN** a request has an invalid type selector, preparation exceeds the time limit or a text range exceeds the response size limit
- **THEN** the respective status is 400, 408 or 422 with no partial series

### Requirement: Read-only API
The API SHALL expose only read operations for metric data. No endpoint SHALL create, modify, or delete stored data or configuration.

#### Scenario: Write attempt rejected
- **WHEN** a client sends a POST, PUT, PATCH, or DELETE request to the metric data endpoint
- **THEN** the response is `405 Method Not Allowed`

### Requirement: Configurable listen address
The API SHALL bind to the listen address from the agent config and SHALL serve requests concurrently with ongoing metric collection.

#### Scenario: API available while collecting
- **WHEN** the agent is running and collecting metrics on schedule
- **THEN** the API responds to requests on the configured address without waiting for collection runs

#### Scenario: Port already in use
- **WHEN** the configured listen address is already bound by another process at startup
- **THEN** the agent exits with a non-zero status and an error naming the address

### Requirement: Current source discovery
`GET /api/v1/source` SHALL return the configured current source as a JSON object with `source_id`, `host`, `port`, and `database`. Discovery SHALL operate without a PostgreSQL query and SHALL expose only those fields. Discovery and metric responses SHALL prevent HTTP cache reuse.

#### Scenario: Source without measurements
- **WHEN** the running agent has registered its configured source but has collected no points yet
- **THEN** discovery returns its effective descriptor, numeric range reads return an empty array and latest reads return a source-identified JSON 404

#### Scenario: Source metadata while the database is unavailable
- **WHEN** the running agent loses access to PostgreSQL but its API remains reachable
- **THEN** discovery continues to identify the configured source

#### Scenario: Non-read request to source discovery
- **WHEN** a client attempts to change the source by issuing a POST, PUT, PATCH, or DELETE to the discovery route
- **THEN** the API rejects the method

### Requirement: Source-bound dynamic family history
`GET /api/v1/dynamic/snapshots` SHALL take exactly one nonempty `family` selector and the existing inclusive time bounds and optional source selector. The response SHALL identify the requested family and return ascending snapshots with `timestamp`, `value_type` and an array of exact `key` and finite numeric `value` observations. The successful and source-conflict responses SHALL apply the same source verification and cache rules as point reads. A malformed selector SHALL fail with 400. A well-formed different source selector SHALL fail with 409 before a history query and include the current source ID. The endpoint SHALL be read-only.

The history request SHALL be limited to 100,000 snapshots, 500,000 observations, 512 distinct categories and 32 MiB of encoded JSON. If a limit is exceeded, it SHALL return 422 with a source header and `dynamic_range_too_large` error code instead of partial history. The ordinary point and source discovery route contracts SHALL remain compatible.

The agent SHALL admit at most two simultaneous dynamic history requests per process after source validation. A request beyond capacity SHALL get source-proven 503 with the code `dynamic_history_busy`. The API SHALL observe cancellation and apply a 30-second deadline to admitted work and response emission.

#### Scenario: Full historical membership
- **WHEN** a verified request covers old and new categories, an empty successful snapshot, and a reported zero
- **THEN** it returns complete, ordered snapshots including the empty array and the zero, even if the family or a category is no longer collected

#### Scenario: No stored snapshots
- **WHEN** a valid request identifies a family without snapshots in the requested source and range
- **THEN** it returns a successful response with an empty snapshots array and matching source proof

#### Scenario: Invalid family selector
- **WHEN** the family selector is missing, empty, malformed, or repeated
- **THEN** the request fails with 400 before reading family history

#### Scenario: Source changed before querying
- **WHEN** discovery identifies source A and the current agent reports B during a family request for A
- **THEN** the API returns 409 with B's source proof and no snapshot payload

#### Scenario: Over-budget range
- **WHEN** a requested range exceeds any family history limit
- **THEN** the API returns the explicit range error without observations and a shorter valid range remains retrievable

#### Scenario: History admission saturated
- **WHEN** two valid dynamic history reads are in progress and a third valid request arrives
- **THEN** the third receives the source-proven busy response without reading storage, while ordinary metric reads remain available
- **AND** completion or cancellation releases a slot for a later request

### Requirement: Latest stored scalar
The read-only endpoint `GET /api/v1/metrics/{name}/latest` SHALL return the newest stored scalar or multi child for the current source at or before an optional inclusive RFC3339 `to`. It SHALL ignore `from` and prefer the most recently saved reading on a timestamp tie. The response SHALL contain the original UTC RFC3339Nano `timestamp`, stored `type` and JSON `value` (number for gauge or counter, string for text).

The endpoint SHALL use the same optional source selector, conflict and cache policies as numeric history. Success and absence SHALL carry the current source ID. When no scalar exists the endpoint SHALL return 404 with a JSON error. A failed read or a stored numeric value that cannot be represented as a JSON number SHALL return a safe JSON 500.

Omitting `to` SHALL select the newest stored value without a time limit. An empty, malformed or repeated `to` SHALL return JSON 400. When no sample exists through the cutoff the endpoint SHALL return the same source-identified 404 as a name with no history.

#### Scenario: Old text sample
- **WHEN** a text value was saved a month ago and has remained unchanged
- **THEN** the client receives that exact string and its original timestamp even when the last reading precedes the selected period

#### Scenario: Select a period before or after a server upgrade
- **WHEN** PostgreSQL 15 was saved before the first period and PostgreSQL 16 was saved between two periods
- **THEN** latest through the first end returns 15 and latest through the second end returns 16, each with its own original timestamp

#### Scenario: A transition at the cutoff
- **WHEN** a change occurs at the exact nanosecond supplied as `to`
- **THEN** the returned value includes that change and excludes any later change

#### Scenario: No reading by the selected time
- **WHEN** only later records exist
- **THEN** the source-identified response is 404 with no value

#### Scenario: Invalid cutoff
- **WHEN** a latest request supplies an empty, malformed or repeated cutoff
- **THEN** the request returns JSON 400 without revealing a later value

#### Scenario: Numeric child
- **WHEN** the requested name is a stored multi child
- **THEN** the response identifies the child's stored numeric type and value

#### Scenario: No current value
- **WHEN** a name is unknown, only exists on another source or has only dynamic snapshots
- **THEN** the response is a source-identified 404 with a JSON error

#### Scenario: Source selection and failure
- **WHEN** a client supplies a malformed or repeated selector, selects another valid source, or encounters a storage error
- **THEN** the respective response is 400, 409 with current source ID, or 500, with no sample or internal error details

### Requirement: Scalar history pages

`GET /api/v1/metrics/{name}/history` SHALL require one RFC3339 `from` and one later RFC3339 `to`, accept the existing optional `source` and one optional nonempty continuation `cursor`. Invalid, empty, malformed, repeated or out-of-window selectors SHALL yield JSON 400. A different valid source SHALL yield 409 and the current `Yama-Source-ID`. Success SHALL be uncached JSON with that header and fields `at_start`, `at_end`, `records` and `next`. An endpoint SHALL be null when unknown or otherwise have the same UTC RFC3339Nano timestamp, type and value as a latest read through that endpoint.

The array SHALL contain up to 25 such readings, newest first, for the interval (from, to]. It SHALL include repeated readings with their timestamps and use latest-write order for ties. `next` SHALL be a string for the next older page with the same bounds, empty at exhaustion. A page exceeding 32 MiB of encoded JSON SHALL yield 422 with the source header. Preparation SHALL honor cancellation and a 30-second deadline with 408. Storage failures or non-finite values SHALL return a safe 500 and use the established safe metric read error. Errors SHALL never return partial data.

#### Scenario: Exact boundaries and pagination
- **WHEN** the caller requests a window with a sample at each bound and 26 readings after the start
- **THEN** the start reading appears only as opening state and the latest 25 records include the exact end
- **AND** following the cursor returns one older record and an empty continuation with the same endpoint states

#### Scenario: Sparse, missing or repeated readings
- **WHEN** no values were recorded inside the window
- **THEN** records is an empty array and each endpoint independently reflects known state
- **AND** identical observations at different instants in a populated window remain separate

#### Scenario: Invalid or stale selectors
- **WHEN** a bound is missing, repeated or invalid, the interval is reversed, or a cursor is malformed
- **THEN** the response is a JSON 400
- **AND** an otherwise valid request naming a different source gets 409 without data

#### Scenario: Protect the reader
- **WHEN** the page exceeds the byte ceiling, times out, or fails during retrieval
- **THEN** the response has status 422, 408 or 500 respectively and contains no partial page or private cause

### Requirement: Agent self-monitoring discovery and reads
GET /api/v1/source SHALL advertise enabled or disabled via Yama-Self-Monitoring without changing its JSON. GET /api/v1/self-monitoring SHALL return safe live process, build, collection and retry information. GET /api/v1/self-monitoring/history SHALL serve requested self series over inclusive UTC from and to bounds in chronological order with launch and outage context. Bound resource use and reject invalid requests. Disallow mutations and cache reuse.

#### Scenario: Disabled monitoring
- **WHEN** self monitoring is off
- **THEN** the header says disabled and neither self endpoint exposes data

#### Scenario: Live and historical data
- **WHEN** a client requests self data while the database is offline
- **THEN** the running agent serves its own state independently of PostgreSQL

#### Scenario: Malformed history
- **WHEN** from or to is invalid or the window is reversed
- **THEN** a JSON client error is returned without samples

#### Scenario: Logical storage history
- **WHEN** a client requests only series=storage_by_source
- **THEN** the response contains aligned MiB estimates for self-monitoring and the recorded sources with host, port and database for labels
- **AND** it exposes no historical metric values, queries or credentials and rejects mixing the selector with another series

#### Scenario: Storage history state
- **WHEN** the storage breakdown is disabled, initializing or missing trusted recovery data
- **THEN** identify the disabled, initializing or unavailable state without exposing invented measurements or source descriptors

### Requirement: Housekeeping observations

When self-monitoring is enabled the live endpoint SHALL include an optional
housekeeping object reporting enabled state, last check, last cleanup,
reason, net bytes freed when measured, number of removed segments, cleanup
duration and latest safe operation error for this run. Earlier agents can
omit the object. The history endpoint SHALL preserve earlier series IDs
and append hk_check_ms, hk_rotation_ms, hk_freed_age, hk_freed_size,
hk_freed_both, hk_active, hk_closed, hk_pending, hk_retention_days,
hk_history_days, hk_limit and hk_target. Store sizes in MiB.

#### Scenario: Collect multiple events
- **WHEN** two checks and rotations complete between successful snapshots
- **THEN** the sample includes the maximum duration of each operation and sums net freed space by age, size or mixed reason, without double counting after a failed write
- **AND** an interval with no completed operation has no duration, while an unmeasurable cleanup leaves its reclaimed quantity unknown

#### Scenario: Earlier or disabled policy
- **WHEN** a reading predates the feature or a size or time limit is inactive
- **THEN** absent fields leave gaps and the history preserves the guides effective at each sample
- **AND** disabling self-monitoring does not stop the storage worker

### Requirement: Retained history and previous state

The API SHALL apply one consistent retention view per request across
numeric, text, paginated, dynamic, launch, outage and self series history.
Retain the existing source validation, JSON formats, inclusive range bounds,
ordering, request-wide limits, error handling and cache policy. Return
original samples without inserting state records, resampling or averaging.
The start of a history page remains exclusive for its records.

A request for scalar state at a retained instant SHALL use the last known
reading through that instant, including a surviving predecessor with its
original time and type. A state request at an expired or retired instant
SHALL return absence. The latest endpoint without a cutoff uses current
known state. A continuation that no longer identifies a retained record
SHALL fail as an invalid cursor.

#### Scenario: Shorter policy with a partially retained segment
- **WHEN** the age cutoff falls inside a segment and an inclusive query spans that cutoff
- **THEN** every range route excludes earlier points immediately, includes a point at the cutoff and preserves later points
- **AND** a range entirely before the cutoff returns an empty history

#### Scenario: Sparse server role
- **WHEN** a server role recorded before the visible window remains unchanged and its original segment has been removed
- **THEN** latest and history endpoints inside the retained period report the old value with its original timestamp
- **AND** raw ranges and page records contain no synthetic role change
- **AND** a latest lookup through an excluded time returns source-identified 404 and a page endpoint there is null

#### Scenario: Cross-segment history
- **WHEN** results span a rotation with equal timestamps, mixed types, an empty snapshot and a late arrival
- **THEN** each route preserves its ordering, type, tie and membership rules over the entire request
- **AND** following a page cursor neither repeats nor skips a retained record

#### Scenario: Cursor retired between pages
- **WHEN** a previously issued cursor names a reading that has since expired or been retired
- **THEN** the next request returns JSON 400 without a partial page

#### Scenario: Failure in a later segment
- **WHEN** a read fails after processing earlier segments of a numeric range
- **THEN** the response is a safe JSON 500 without a successful prefix or observations

#### Scenario: Slow read overlaps cleanup
- **WHEN** retirement begins during a valid read
- **THEN** the in-flight read retains its original view until completion or cancellation
- **AND** subsequent reads observe the retirement without reviving late data behind the retired boundary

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

### Requirement: Versioned records in scalar history

Latest and history reads SHALL carry one records snapshot as a string in an ordinary text point. The JSON envelope SHALL include format yama.records.v1, the key field, ordered typed field declarations and rows with cells in the same field order. Keep the same source verification, cutoff, cursor, limits and read-only policy.

#### Scenario: Historical schema
- **WHEN** a newer snapshot has a different field order
- **THEN** each point remains readable under its own recorded schema
