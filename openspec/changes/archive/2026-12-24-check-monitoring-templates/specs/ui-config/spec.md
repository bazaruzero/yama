## ADDED Requirements

### Requirement: Cross-check PostgreSQL graph inputs offline

Template checking SHALL resolve all PostgreSQL graph inputs against enabled published names, including group outputs and multi children. Distinguish numeric, text, records and dynamic inputs. Require counters for rates, deltas and both ratio inputs, gauges for signed changes, numeric gauge references for sampled thresholds, and a gauge family for resets. Check that bound status and omission references match their family's declarations. Apply the dashboard's supported option, transformation, unit and format validation. Preserve separate OS graph validation and normal dashboard loading.

#### Scenario: Wrong type
- **WHEN** a family graph requests a counter rate for a dynamic gauge or a ratio references a text denominator
- **THEN** the check rejects the incompatible input

#### Scenario: No matching history declaration
- **WHEN** a chart names a disabled output or a group-only label
- **THEN** the check fails with graph and field context

#### Scenario: Incompatible units
- **WHEN** a declared ratio has incompatible units or a byte conversion specifies the wrong display unit
- **THEN** the check reports the failed unit contract

#### Scenario: Valid siblings
- **WHEN** a records panel, a scalar table and a rate chart use compatible outputs from one group
- **THEN** all three pass without any stored observations
