## Purpose

Defines the read-only HTTP REST API through which downstream consumers (initially the future dashboard frontend) retrieve collected metric data points for a metric over a time range.

## Requirements

### Requirement: Metric data retrieval endpoint
The system SHALL return stored points for a named metric from the current source, bounded by optional start and end time query parameters, as a JSON array ordered by ascending timestamp. Each point SHALL include its timestamp and value. The default start SHALL be three hours before the request time and the default end SHALL be the request time. Bounds SHALL be inclusive. A successful response SHALL carry exactly one `Yama-Source-ID` header identifying its source.

The optional `source` selector SHALL be a single ID containing exactly 64 lowercase hexadecimal characters. The API SHALL return `400 Bad Request` for an empty, malformed, or repeated selector. A valid ID different from the current source SHALL receive `409 Conflict` with the current ID in `Yama-Source-ID` and no observations. An omitted selector SHALL mean current source.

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
- **WHEN** a client requests a metric with no observations for the current source in the effective window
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
- **THEN** discovery returns its effective descriptor and scoped metric reads return an empty array

#### Scenario: Source metadata while the database is unavailable
- **WHEN** the running agent loses access to PostgreSQL but its API remains reachable
- **THEN** discovery continues to identify the configured source

#### Scenario: Non-read request to source discovery
- **WHEN** a client attempts to change the source by issuing a POST, PUT, PATCH, or DELETE to the discovery route
- **THEN** the API rejects the method
