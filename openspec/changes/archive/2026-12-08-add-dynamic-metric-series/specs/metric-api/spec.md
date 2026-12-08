## ADDED Requirements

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
