## ADDED Requirements

### Requirement: Private credential diagnostics
The agent SHALL report one INFO `credential_imported` with component `config`
after a successful rewrite and one ERROR `startup_failed` with component
`config` for a credential failure. Include file and field context on
failure and a safe reason. Never include passwords, key material, machine
IDs, credential payloads, raw errors or connection strings at any level.
Keep statistics, retry incidents and dashboard logs unchanged.

#### Scenario: Safe import and restart
- **WHEN** a password is imported, then reused on restart
- **THEN** INFO and DEBUG show one import only, ERROR hides it and neither output format reveals private values

#### Scenario: Corrupt credential
- **WHEN** credential loading fails
- **THEN** text and JSON show a single safe failure at each level without any login attempt
