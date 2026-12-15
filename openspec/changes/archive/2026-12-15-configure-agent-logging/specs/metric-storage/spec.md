## MODIFIED Requirements

### Requirement: Durable write path
Every data point produced by collection SHALL be written to the store. A collection run is only considered successful after its data point has been persisted.

#### Scenario: Collected point is stored
- **WHEN** the collection engine produces a data point
- **THEN** it is durably present in the store and retrievable by subsequent queries

#### Scenario: Storage failure surfaced
- **WHEN** a write to the store fails
- **THEN** the failure is logged with the metric name under the agent repeat policy and the agent continues collecting subsequent data points
