## ADDED Requirements

### Requirement: Housekeeping diagnostics

The agent SHALL identify the resolved agent directory in storage lifecycle
events and report housekeeping independently of self sampling and collector
statistics. Use the housekeeping component with ERROR housekeeping_failed,
INFO housekeeping_recovered, INFO housekeeping_cleaned and DEBUG
housekeeping_checked. Report the operation and a safe cause for failures.
Use milliseconds for elapsed time and bytes for disk allocation.
Hide raw errors, credentials, SQL, metric values and sample contents.

#### Scenario: Repeated inability to reclaim space
- **WHEN** the same operation fails repeatedly with the same cause
- **THEN** report the first failure immediately and repeats at most once per minute
- **AND** report a changed cause immediately and emit one recovery only on later success of that operation

#### Scenario: Routine check
- **WHEN** a check completes without removing a segment
- **THEN** DEBUG includes the measured bytes when available, configured limit in bytes, removed segment count and elapsed milliseconds
- **AND** no cleanup summary is emitted and collector statistics remain independent

#### Scenario: Cleanup summary
- **WHEN** a pass removes at least one closed segment
- **THEN** emit exactly one INFO housekeeping_cleaned event for the completed removals with reason age, size or age_and_size, removed_segments and elapsed_ms
- **AND** report allocated before_bytes and after_bytes for this agent and freed_bytes as the nonnegative net decrease, even if the size limit is disabled
- **AND** keep the DEBUG check and any separate failure or recovery events

#### Scenario: Delayed or incomplete cleanup
- **WHEN** a removal waits for a reader or fails
- **THEN** count only segments actually removed in that pass, retaining the original age or size reason when a pending segment is removed later
- **AND** do not report a second removal for a previously deleted directory

#### Scenario: Incomplete summary measurements
- **WHEN** a required size reading is unavailable
- **THEN** mark the summary with measurement=unavailable, omit unknown byte fields and omit freed_bytes
- **AND** do not let a diagnostic scan influence retirement decisions or suppress age cleanup

#### Scenario: Measurement unavailable
- **WHEN** the size policy cannot obtain allocated bytes from the platform or a scan is incomplete
- **THEN** report an unavailable measurement without claiming that the storage is within budget

#### Scenario: Intentional shutdown
- **WHEN** the agent cancels an outstanding check during shutdown
- **THEN** cancellation alone produces no failure or recovery event
