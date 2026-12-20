## ADDED Requirements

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
