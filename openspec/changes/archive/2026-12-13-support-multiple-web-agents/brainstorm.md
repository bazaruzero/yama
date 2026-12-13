# One starting point for multiple database servers

A DBA currently needs to target a single agent from a frontend. The operator wants one directory for 30–100 agents and the existing dashboard after selection. The approved scale example had 60 agents in ten groups, including four unreachable agents.

## Decisions from the operator review

- The operator chose **B, grouped table**, over a flat table and grouped cards. A flat table makes cross-group sorting simple but requires scanning every agent. Cards use more space. Group summaries expose outages before a group opens. Retain the warm YAMA visual style, filters, search, sorting, responsive compact rows and disclosure actions. The operator subsequently swapped the Status and Environment columns, placing Environment second and Status last. Omit the prototype comparison toolbar. After testing, the operator requested a fully collapsed directory, hover feedback on the linked logo and a small recognizable tab icon.
- A plain visit to / opens the directory even for a single configured agent. Selecting an agent opens a distinct dashboard URL. Clicking the logo on a chart or dashboard returns to the list. Bookmarks retain their view parameters. Old links with several possible targets require explicit selection.
- The initial idea was an entirely static list. The operator revised it to require live agent availability and configured PostgreSQL metadata. Source discovery already supplies both without querying PostgreSQL. Checks run on entry, manual Refresh and a default 30-second cadence while the page is visible. No cadence picker on this page.
- A failed agent stays selectable. Retain its last known database and success time in frontend memory. Display Unavailable when no verified value exists. A fresh dashboard must still verify the source before using any readings.
- The operator chose one common graphs file with optional agent overrides. A single mandatory file would impose one monitoring profile on every database. Requiring separate copies for every agent would duplicate common configuration.
- Use agents keyed by name alongside continued support for the mutually exclusive legacy agent shape. Optional description, environment, group and graphs help identify deployments. Respect per-agent deadlines and separate the dashboard polling interval from the directory interval.
- Two agents can both describe localhost:5432/postgres and produce the same source ID. Route by agent first and use the existing source validation within that scope. An agent selection stored globally or in one browser cookie could direct another tab to a different server.

The operator approved implementation in the existing main checkout and requested a review pause after Apply. Keep all changes uncommitted through that checkpoint.
