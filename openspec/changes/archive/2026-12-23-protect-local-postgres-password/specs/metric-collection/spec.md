## ADDED Requirements

### Requirement: Resolved startup credential
The agent SHALL use the password selected at startup for the initial pool,
replacement sessions and reconstructed pools, without placing the supplied
password in a connection string or making additional authentication probes.
Retain the connection ceiling, SQL selection, source registration, retry
timing and terminal login rules.

#### Scenario: New login during recovery
- **WHEN** an outage requires recreating the pool with a local password
- **THEN** login uses the resolved startup password even if the environment changes

#### Scenario: Wrong imported password
- **WHEN** the server rejects the imported password with 28P01
- **THEN** one rejected login stops the agent with 77 and the password stays absent from YAML

## MODIFIED Requirements

### Requirement: Allocated Badger disk usage

While self-monitoring is enabled on Linux, the agent SHALL measure allocated
space at startup and every 60 seconds independently of the self sampling
interval. The measurement SHALL include the active segment, closed segments,
pending removal and associated files in this agent's managed storage.
Housekeeping SHALL use the same definition even with sampling disabled.
Read file metadata only, without following symlinks or running external
tools. Count each regular file once even through multiple hard links.
Exclude siblings, the old flat database, unrelated subdirectories and the
reserved local password files in the agent root.

#### Scenario: Sparse files
- **WHEN** a value log has a logical length of nearly 2 GiB and occupies 4 KiB
- **THEN** it contributes 4 KiB to value log and total usage
- **AND** samples between scans reuse the last measurement

#### Scenario: Multiple segments in a shared parent
- **WHEN** two agents share a parent with a flat database, multiple segments and metadata
- **THEN** each agent measures only its own allocation across SST, value logs, memtable logs and other files
- **AND** closed files still awaiting removal count towards the total

#### Scenario: Missing measurement
- **WHEN** a complete scan cannot be obtained
- **THEN** disk usage and growth have gaps while unrelated metrics continue
- **AND** no partial or previous measurement triggers size-based retirement

#### Scenario: Password changes
- **WHEN** the agent saves or rotates its local credential
- **THEN** neither private file contributes to allocated Badger totals or size retirement
