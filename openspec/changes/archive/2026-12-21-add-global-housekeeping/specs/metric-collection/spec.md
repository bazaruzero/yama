## ADDED Requirements

### Requirement: Low-impact housekeeping telemetry

The agent SHALL expose housekeeping observations independently of logging,
using the existing worker and sampling clock. Include the active, closed
and pending segment counts, configured retention and actual history depth.
Use no extra SQL, periodic disk scans or full history walks.

#### Scenario: Earliest visible reading
- **WHEN** a segment partly overlaps an age or permanent retirement cutoff
- **THEN** measure elapsed days since the oldest still visible raw record across the agent directory, including late writes and excluding predecessor state
- **AND** use catalog bounds and bounded index lookups or leave a gap when no reading can be determined

## MODIFIED Requirements

### Requirement: Allocated Badger disk usage

While self-monitoring is enabled on Linux, the agent SHALL measure allocated
space at startup and every 60 seconds independently of the self sampling
interval. The measurement SHALL include the active segment, closed segments,
pending removal and associated files in this agent's managed storage.
Housekeeping SHALL use the same definition even with sampling disabled.
Read file metadata only, without following symlinks or running external
tools. Count each regular file once even through multiple hard links.
Exclude siblings, the old flat database and unrelated subdirectories.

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
