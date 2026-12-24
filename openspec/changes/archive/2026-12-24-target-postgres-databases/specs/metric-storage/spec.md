## ADDED Requirements

### Requirement: Database ownership of stored names

An enabled PostgreSQL series SHALL keep one target database under its configured source. Check individual published names including multi children, status and dynamic families before collection or serving. Durable bindings SHALL survive restart and segment rollover. Treat existing unbound history as belonging to the anchor, including sealed observations and retained change state. Reject conflicting assignments before use. A directory with alternate bindings SHALL reject a writer that cannot preserve them. Default-only directories SHALL stay compatible.

#### Scenario: Restart with a conflicting target
- **WHEN** a database-local name is assigned to a different database or to the default after restart
- **THEN** the agent rejects that configuration without joining histories

#### Scenario: Independent sources
- **WHEN** the same name belongs to a different source tuple
- **THEN** the bindings do not conflict and existing points remain in their original histories
