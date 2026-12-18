## Purpose

Serve source-bound scalar pages without changing existing range and latest requests.

## ADDED Requirements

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
