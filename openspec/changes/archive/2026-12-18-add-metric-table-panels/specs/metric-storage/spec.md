## Purpose

Supply bounded historical scalar pages for the current source.

## ADDED Requirements

### Requirement: Bounded reverse scalar history

A history page SHALL cover one exact name and source. It SHALL return the latest stored readings through each inclusive endpoint, or absence at either endpoint, and at most 25 persisted readings after the start through the end in descending timestamp order. Repeated values, original types, strings and numeric values SHALL be preserved. For equal timestamps the later write SHALL come first. Pages SHALL resume after the last emitted record, including across ties, without rescanning earlier pages, counting the range or materializing its entire contents. Failed and cancelled reads SHALL return no usable partial result.

#### Scenario: Page across a type switch
- **WHEN** a string and a number for the same metric share a timestamp across a page boundary
- **THEN** both are available exactly once, newest write first, and state at that timestamp uses the later write

#### Scenario: Unchanged value before a window
- **WHEN** only an earlier value exists for the selected source and another source has newer readings
- **THEN** the two endpoints retain the earlier reading and the page has no records

#### Scenario: No recorded opening state
- **WHEN** the first known reading occurs after the start
- **THEN** the opening state is absent and later observations appear normally

#### Scenario: Failure while reading
- **WHEN** a stored record cannot be decoded or the request is cancelled
- **THEN** the lookup fails without publishing partial readings
