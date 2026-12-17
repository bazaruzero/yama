## Purpose

Read stored samples and resolve scalar state at a selected time.

## MODIFIED Requirements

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

## ADDED Requirements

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
