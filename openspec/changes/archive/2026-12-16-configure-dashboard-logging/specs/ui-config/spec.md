## Purpose

Let each dashboard configure its own logs while serving one or more agents.

## ADDED Requirements

### Requirement: Dashboard identity and logging settings

The dashboard SHALL accept an optional string ui.name and a strict log
mapping. Blank or absent names SHALL use the local hostname and the port
from ui.listen, with a hyphen for filenames and a colon for instance.
log.level SHALL accept error, info (default) or debug. A nonempty
YAMA_WEB_LOG_LEVEL SHALL override the configured level. Both values MUST be
valid. log.output SHALL accept stderr (default), file or both. log.format
SHALL accept text (default) or json. File and both SHALL require a nonblank
log.dir relative to the working directory or absolute. Unknown fields,
duplicate fields, nulls and incorrect types SHALL fail startup naming
the file and field. Collector statistics and SQL options MUST be rejected.

#### Scenario: Existing configuration

- **WHEN** the operator omits log and ui.name and sets no override
- **THEN** the dashboard runs with INFO text on stderr without creating files

#### Scenario: Independent debug override

- **WHEN** YAMA_WEB_LOG_LEVEL is debug and log.level is error
- **THEN** the dashboard enables debug without modifying the collector level

#### Scenario: Invalid dashboard setting

- **WHEN** log.stats, log.include_sql or log.slow_query_threshold_pct is supplied
- **THEN** startup fails with the dashboard config path and offending key

### Requirement: Dashboard log names and rotation settings

The dashboard SHALL default log.file_mask to
`yama-web-{ui.name}-{date}-{seq}.log`. A supplied mask SHALL be validated
even for stderr. Use {ui.name}, {date} and {seq} exactly once each in any
order. Apply the agent's portable filename, length, reserved name, suffix
and unambiguous sequence rules to the dashboard identity and mask.
log.rotation SHALL accept enabled (true), interval (24h), max_size
(100MB), retention (7d), max_total_size (1GB) and compress (true).
Require booleans, positive durations or integer seconds, optional whole
days for retention and positive whole decimal B, KB, MB or GB sizes.
Invalid or overflow values SHALL fail before opening output.

#### Scenario: Automatic identity

- **WHEN** ui.listen is :8089 on host lab with file output and no ui.name
- **THEN** the first filename on 2026-12-15 UTC is yama-web-lab-8089-2026-12-15-1.log

#### Scenario: Custom mask

- **WHEN** ui.name is ops and the mask is {date}_{ui.name}_{seq}.log
- **THEN** the first filename on 2026-12-15 UTC is 2026-12-15_ops_1.log

#### Scenario: Collector mask supplied

- **WHEN** the configured mask uses {agent.name} in place of {ui.name}
- **THEN** startup fails identifying log.file_mask and {ui.name}
