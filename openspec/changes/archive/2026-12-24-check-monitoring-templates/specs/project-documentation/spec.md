## ADDED Requirements

### Requirement: Template iteration workflow

The documentation SHALL include runnable check commands, minimum versions, expected results, validation limits, permissions, excluded variants, side effects, safe diagnostics and steps to keep or restore a known working set of files. Explain the existing restart model and the limits of read-only execution.

#### Scenario: Deploy a revised graph
- **WHEN** an operator needs to verify new metric definitions and their graphs
- **THEN** the guide distinguishes offline declaration checks from testing real SQL with a least-privilege account on a disposable database
