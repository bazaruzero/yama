## ADDED Requirements

### Requirement: Local credential operations
The operator guides SHALL cover first import, writable settings, Linux
permissions, file-based detection, precedence, rotation, binding, re-entry,
non-Linux behavior, safe backup, upgrade and rollback. Explain the limits
of storing both files together and the risk from earlier copies of YAML.

#### Scenario: Upgrade a read-only service
- **WHEN** an operator upgrades an existing systemd installation
- **THEN** the guide describes a private writable settings location, external alternatives and verification of the new configuration

#### Scenario: Recovery and rollback
- **WHEN** a credential cannot be used or the operator needs an older binary
- **THEN** the guide distinguishes re-entry from restoring compatible YAML and a closed store and covers a rejected login
