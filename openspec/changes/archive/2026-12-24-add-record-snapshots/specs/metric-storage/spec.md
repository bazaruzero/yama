## MODIFIED Requirements

### Requirement: Atomic grouped observations
The store SHALL publish all retained outputs from one group together under the current source using the ordinary point and family histories. Apply changes_only independently per output, per child for multi, per complete records snapshot and per complete dynamic snapshot, using the same rules as standalone observations. A write failure or cancellation before publication MUST leave all records and name registrations for that observation unpublished. Retries MUST preserve atomicity.

#### Scenario: Late failure
- **WHEN** an earlier point could be stored but a later snapshot conflicts with existing history
- **THEN** no new part of the group becomes visible and previous history remains intact

#### Scenario: Changes across a restart
- **WHEN** a filtered group repeats one child and a complete family from a previous run while a sibling changes and an unfiltered value repeats
- **THEN** only the changed child and the unfiltered value gain timestamps at the new cycle time

## ADDED Requirements

### Requirement: Canonical records storage

Each records snapshot SHALL use one text point in ordinary source history with the group timestamp, complete schema and rows ordered by exact UTF-8 key. The changes_only comparison SHALL ignore input row order and retain changes to fields, display order, values or membership, including transitions to empty.

#### Scenario: Reordered result
- **WHEN** the same rows arrive in a different order with changes_only enabled
- **THEN** no additional point is required for the records output

#### Scenario: Empty boundary
- **WHEN** the last active operation disappears
- **THEN** a new complete snapshot supersedes the previous set for that source
