# project-documentation Specification

## Purpose
Help a PostgreSQL operator run YAMA for the first time and find the
settings and procedures needed to operate it.

## Requirements

### Requirement: First run from the repository home page

The root README SHALL display the YAMA logo, introduce the PostgreSQL agent
and optional web dashboard, provide a self-contained Quick Start and link to the full
documentation. Detailed reference material SHALL live in Markdown under
`docs/`. Describe one stable release in the README, topic guides
and example comments. Organize features by task and keep product release
announcements and historical version matrices out of these materials.

#### Scenario: Choose a starting point

- **WHEN** a DBA opens the 1.0.0 documentation
- **THEN** they can distinguish the single-query Quick Start from the PostgreSQL 12+ Workload example with two SQL jobs and four graphs
- **AND** they can find optional examples, external prerequisites and operational limits without tracing prior releases

#### Scenario: Identify the project

- **WHEN** a reader opens the repository home page
- **THEN** the compact YAMA logo serves as the page heading and the product description follows it directly
- **AND** the heading SHALL show the A5 chart, YAMA and the expansion Yet Another Monitoring Agent with colors suited to the reader’s light or dark theme
- **AND** the logo's alternative text gives the full project name when images are unavailable

#### Scenario: Check collection without the dashboard

- **WHEN** a reader with a fresh checkout and a reachable PostgreSQL database follows the Quick Start
- **THEN** they can identify prerequisites, build the programs, prepare the sample configuration, supply connection settings, start the agent, verify a stored sample and stop the process without starting the dashboard

#### Scenario: View the same metric in a browser

- **WHEN** the reader continues with the optional dashboard
- **THEN** the Quick Start explains how to run it alongside the agent and which agent, category and graph to open with the supplied examples

#### Scenario: The first request has no samples

- **WHEN** the example history request returns an empty array
- **THEN** the Quick Start explains how to retry and where to look if collection has failed

### Requirement: Navigable operating and development guides

The English documentation index SHALL link to topic guides covering the
agent, collection, HTTP API, dashboard, graph configuration, chart use and
development. Local documentation links SHALL resolve from their own pages.

#### Scenario: Configure a metric and a panel

- **WHEN** an operator follows the guides to add a SQL query and display its result
- **THEN** they can find the four example configuration files, relevant fields and defaults, supported result shapes, validation rules and restart instructions
- **AND** the guides show how a metric name maps to a graph and an API request

#### Scenario: Investigate unexpected readings

- **WHEN** a reader investigates missing, stale or unexpected values
- **THEN** the guides explain source selection and history, time windows, API responses and limits, refresh and visibility, and how to distinguish an empty result from a measured zero

#### Scenario: Set up a development checkout

- **WHEN** a contributor starts from the documentation index or the bridge setup link
- **THEN** they can reach the build, test, browser and OpenSpec setup instructions and locate the main project directories

### Requirement: Portable guidance for development agents

The repository SHALL provide a single English `AGENTS.md` at its root.
The development guide SHALL link to it for tools that need an explicit
instruction to read it.

#### Scenario: Find the code for a metric and a chart

- **WHEN** an assistant starts with only the checkout
- **THEN** it can trace the path from PostgreSQL to a dashboard panel and locate the relevant examples, specifications, tests and setup instructions

#### Scenario: Resume unfinished work

- **WHEN** a matching change and local edits already exist
- **THEN** the guide explains how to identify the branch, inspect pending work and continue the correct OpenSpec step while preserving other edits
- **AND** it requires English for all repository content and commit messages

#### Scenario: A required tool is missing

- **WHEN** an assistant lacks an integration or a required bridge capability
- **THEN** the guide distinguishes the portable command-line workflow from steps that need additional support and explains how to report the gap

#### Scenario: Prepare an isolated smoke test

- **WHEN** existing services, configuration or data may share the host
- **THEN** the guide identifies how to avoid interrupting those services, changing existing data or exposing credentials

#### Scenario: Await review and finish one change

- **WHEN** apply is complete and the maintainer has yet to approve finalization
- **THEN** the guide calls for reporting the result and checks, leaving the work available for review and handling feedback within that change
- **AND** it reserves verification, retrospective, spec synchronization, archive and one local commit for explicit approval
- **AND** it distinguishes permission to commit from permission to publish

### Requirement: Project license and third-party notices

The root README SHALL identify the license for YAMA as GNU Affero General
Public License version 3 only (`AGPL-3.0-only`) and link to the unmodified
license text in `LICENSE` and the separate `THIRD_PARTY_NOTICES.md`.

#### Scenario: Check the version without network access

- **WHEN** a reader opens the README in an offline checkout
- **THEN** both links resolve locally and the license contains the full GNU AGPL v3 text
- **AND** the project grant unambiguously selects version 3 only, regardless of the example in the license appendix

#### Scenario: Distribute a binary or host a modified version

- **WHEN** an operator reads the license section
- **THEN** it points to the source obligations for binary distribution and the free source offer to remote users of modified versions
- **AND** it adds no commercial ban or requirement to contribute changes upstream

#### Scenario: Identify separately licensed components

- **WHEN** a reader follows the notices link
- **THEN** the bundled dashboard library and imported development schema have distinct credits and license texts
- **AND** the reader can identify the Go toolchain and third-party modules used by the standard builds, their versions, licenses and applicable notices without following external links

### Requirement: Branch selection for new work

The repository guidance and bridge workspace instructions SHALL direct
agents to work on `main` for new changes unless the user explicitly names
another branch in the prompt.

#### Scenario: Start a change without a branch request

- **WHEN** the user requests new work without specifying a target branch
- **THEN** the agent uses the checkout of `main` without creating a feature branch or a separate worktree by default

#### Scenario: Honor an explicit target

- **WHEN** the user names another branch for a new change
- **THEN** the agent uses that branch throughout the change, including apply

#### Scenario: Continue a change

- **WHEN** a user resumes an active change without requesting a branch switch
- **THEN** the agent continues in the matching workspace and preserves pending edits

### Requirement: License maintenance guidance

The contributor handoff SHALL explain when to review upstream terms,
preserve notices and update the inventory while keeping the project
license unchanged unless the maintainer explicitly approves a change.

#### Scenario: Change a dependency, bundled asset or tool

- **WHEN** an agent adds, updates or removes third-party material
- **THEN** the guide calls for checking applicable terms and updating the notices as needed
- **AND** it directs the agent to raise unresolved compatibility concerns before introducing a dependency

#### Scenario: Change Go inputs

- **WHEN** Go dependencies or the toolchain change
- **THEN** the guide explains how to compare both rebuilt binaries with the documented inventory

### Requirement: Operator and contributor version guidance

The operating guides SHALL explain how to inspect both binaries, interpret
review builds and determine which capabilities a deployment needs.
The stable release is the baseline for all included examples. The contributor handoff and
OpenSpec instructions SHALL require a version decision, an update where
applicable and a repeatable check before review and archival.

#### Scenario: Upgrade one dashboard

- **WHEN** a DBA plans to upgrade a dashboard that serves several agents
- **THEN** the guides explain the difference between product and API versions and how required capabilities affect independent upgrades

#### Scenario: Classify a change

- **WHEN** a contributor plans a feature, fix, incompatible change or work without a behavior change
- **THEN** the guidance covers impact, rationale, version arithmetic and the HTTP and JSON, YAML, CLI, storage and metric semantics compatibility boundaries
- **AND** incompatible changes require a warning and migration instructions

#### Scenario: Review and finalize

- **WHEN** an assistant applies a change or addresses feedback
- **THEN** the instructions keep one target through review, include it in the single approved commit and reserve the first stable release, tags and publication for explicit permission

### Requirement: Durable guidance for agent diagnostics

The operator guides SHALL cover defaults and example differences, failure
handling, log fields, rotation, exclusive ownership, limitations for
uncooperative writers, SQL disclosure, statistics and safe configuration changes.
The contributor handoff and OpenSpec instructions SHALL require future
changes to assess events, levels, safe fields, repeat policy and tests.
Guidance for operators and contributors SHALL describe the leading dot
convention for log support files and stable agent-based ownership. Guides
SHALL cover filename variables, finding the current log, daily numbering,
disabled rotation and how to select a directory and filename mask.

#### Scenario: Investigate a missing sample

- **WHEN** an operator follows the documentation
- **THEN** they can distinguish failures, skips and slow successes and enable detail safely

#### Scenario: Add another collector

- **WHEN** a contributor checks guidance for a feature unrelated to logging
- **THEN** it points to the logging contract and explains how to test new diagnostics

#### Scenario: Run the shared sandbox

- **WHEN** an operator uses the sandbox launcher
- **THEN** the example agent and HTTPS dashboard manage their own log files in the shared directory
- **AND** the development guide explains the shared process scope and where to look for startup failures

### Requirement: Dashboard logging guidance

Documentation and examples SHALL explain the dashboard's defaults,
opt-in files, identity, lock scope, rotation, safe migration, levels,
repeated failures, observed recoveries, stderr fallback and limitations.
The launcher SHALL leave managed dashboard files to the application.
Contributor guidance SHALL require safe fields and tests for future events.

#### Scenario: Switch an existing dashboard

- **WHEN** an operator follows the guide and sandbox example
- **THEN** they can locate the active file and diagnose a busy destination
- **AND** they can distinguish API observations from PostgreSQL connectivity

### Requirement: PostgreSQL outage and service operations

The agent guide SHALL explain retry options, manual and systemd use, safe
diagnostics, status codes, startup and runtime recovery, the scope of
protection against repeated login failures and upgrade and rollback steps.
It SHALL link to detailed operator guidance by scenario, covering the
effects on collection and history, log events, retry decisions, exit
status and operator action. Include numeric examples for the default
timing, jitter on and off, changed settings and invalid values.

#### Scenario: Unattended operation

- **WHEN** an operator deploys YAMA as a service
- **THEN** a complete example unit, installation and inspection steps show automatic restart for operational failure but exclude 77 and 78
- **AND** the guide explains how to correct credentials or server access and restart manually, including the effect of reboot

#### Scenario: Investigate missing measurements

- **WHEN** an operator sees a reachable agent during a database outage
- **THEN** the guide distinguishes readable history and dashboard availability from successful collection and explains retry and recovery logs

#### Scenario: Diagnose an observed failure

- **WHEN** an operator needs to predict behavior during startup, collection or recovery
- **THEN** the guide covers password rotation, parallel workers, access rules and transport fallback, statement versus login errors, TLS and configuration failures, limited slots with or without usable sessions, network and server downtime, recovery and shutdown
- **AND** the operator can distinguish the connection budget, the query deadline and the wait before each retry

#### Scenario: Read one minute reminder

- **WHEN** an operator sees connection_unavailable
- **THEN** the guide explains the per-window repeats, cumulative failure count, elapsed duration, absolute UTC times and the retry_in_ms field found only on connection_lost

#### Scenario: Check elapsed retry delays

- **WHEN** an operator wants to confirm that the agent waited between attempts
- **THEN** the guide shows how to read the retry number, planned wait and elapsed wait in the INFO reconnecting event and how it relates to failures, reminders, recovery and the selected log level

### Requirement: Session settings examples and migration

The agent template and the sandbox configuration SHALL set exactly
`application_name: "yama monitoring"`, `max_parallel_workers_per_gather: 0`
and `default_transaction_read_only: on` under postgres.session_params.
The template SHALL also show commented examples for work_mem,
statement_timeout, lock_timeout, jit and search_path. Operator guidance
SHALL explain inheritance, supported settings, effective timeouts,
application name precedence, session scope, errors and how to restore known-good settings.

#### Scenario: Use the provided settings
- **WHEN** a DBA copies the template or runs the Workload sandbox
- **THEN** all three active settings apply and the five optional examples remain inactive

#### Scenario: Upgrade an existing deployment
- **WHEN** a DBA investigates a configuration rejected at startup
- **THEN** the guide identifies the session parameter location, explains the diagnostic and describes safe recovery

### Requirement: Sparse and text metric guidance
The agent guides SHALL document opt-in defaults, type and comparison rules, text examples, historical state, text ranges, latest reads, upgrade and rollback. They SHALL distinguish the stored timestamp from successful polling, explain sparse chart and rate implications and preserve the default numeric example.

#### Scenario: Monitor role changes
- **WHEN** a DBA follows the examples
- **THEN** they can configure a text query, enable change filtering, read its last value outside the chart window and interpret an unchanged timestamp

#### Scenario: Inspect an upgrade
- **WHEN** a DBA needs the server version for a historical window
- **THEN** the API guide shows how to read the last saved value through the end and list actual text samples, including when the range is empty

### Requirement: Table panel guidance

The guides SHALL document agent and dashboard requirements, opt-in YAML examples, annotations, time semantics, a paged HTTP example, data limits, source safety and how to distinguish errors from empty states. They SHALL keep the default chart example working.

#### Scenario: Reconstruct an incident
- **WHEN** the operator follows the role and version examples
- **THEN** they can enable a table, select a historical period, inspect stored values in both directions and understand why a timestamp can predate the period
- **AND** they can distinguish a missing history route from a period with no records

#### Scenario: Place the server state above categories
- **WHEN** an operator follows the graph configuration and upgrade guides
- **THEN** they can distinguish Boolean `category: false` from a string label or Default, predict loading and bulk actions, and restore the default placement

### Requirement: Network ports and migration

The README SHALL include a Network ports table. The guides and supplied
configurations SHALL agree on TCP 19260 for the first agent, 19261–19268
as suggestions for additional agents and 19269 for the dashboard. The
guides SHALL explain how to select explicit ports outside this block,
upgrade one component at a time and roll back.

#### Scenario: First installation
- **WHEN** a reader follows the Quick Start with the example configurations
- **THEN** API requests and the dashboard's local agent use 19260 and the browser uses 19269

#### Scenario: Sandbox agent and HTTPS dashboard
- **WHEN** a contributor checks the sandbox settings against the guide
- **THEN** agent-example matches the API listener on 19260 and the dashboard serves HTTPS at 127.0.0.1:19269

#### Scenario: Two sandbox agents
- **WHEN** a contributor extends the sandbox with a second agent on the first suggested additional port
- **THEN** the directory entries match the API listeners on 19260 and 19261 and the dashboard listens on 19269

#### Scenario: Avoid a failed connection after an upgrade
- **WHEN** a DBA changes the agent or dashboard port
- **THEN** the guides show how to match listeners to clients and restore the original addresses if needed
- **AND** they cover access rules, proxies and the log identity of a dashboard with no explicit name

### Requirement: Grouped collection examples
The guides and configuration templates SHALL explain how to configure a group and provide a runnable example. Include a commented example in config.yaml.example showing the separate metrics file, compatible examples in metrics.yaml.example, result shapes, PostgreSQL version needs for the shared CTE, limits, filtering, failure and scheduling semantics, diagnostic scope, upgrade and rollback. The Workload graphs MUST reference the supplied outputs and wait color prefix. Document how names affect history.

#### Scenario: Follow the sandbox example
- **WHEN** a DBA checks the Workload configuration
- **THEN** the database job supplies total and per-database transaction rates
- **AND** one activity query reads pg_stat_activity once for wait types and events with matching colors

#### Scenario: Preserve historical access
- **WHEN** a DBA changes a query while retaining its units and meaning
- **THEN** the guide explains how to retain names, aliases and panel references without rewriting storage

### Requirement: Self-monitoring operator guide
The agent and dashboard documentation SHALL explain configuration, overhead, retention, mixed versions, limits of Linux measurement, units, error handling and access to the built-in charts.

#### Scenario: Diagnose unavailable data
- **WHEN** an operator sees unavailable IOPS
- **THEN** the guide explains how to distinguish cgroup attribution, throughput and system calls without changing system privileges

#### Scenario: Configure restartable storage accounting
- **WHEN** an operator checks the agent configuration example, sandbox settings and guide
- **THEN** they find the default-on nested switch, checkpoint_interval, lifecycle, recovery cost, fresh-directory requirement and continued internal accounting while disabled

### Requirement: Operating segmented agent storage

The operator guides and configuration examples SHALL describe the shared
parent, safe agent names, default identity, independent housekeeping and
self monitoring, sizing, disk accounting, diagnostics and backup procedures.
Explain how to compare on-disk usage with reported values and why a large
range can still hit an existing API limit. Warn about irreversible deletion,
fresh history, transient overshoot and extra space used by old directories.

#### Scenario: Upgrade or roll back a flat installation
- **WHEN** a DBA finds files directly under the configured storage parent
- **THEN** the guide explains that the agent uses its own child directory, how to preserve unrelated files and how to restore a matching binary, configuration and closed store

#### Scenario: Two agents on one host
- **WHEN** an operator adds another agent on the same host
- **THEN** the guide shows how to use a shared parent with distinct identities and independent budgets and locate the effective directories

#### Scenario: Adjust a policy
- **WHEN** an operator wants to disable one or both limits or change the retention window
- **THEN** the guide explains the switch, integer zero, default values, measurement availability, state lookups, effective history and the delay between filtering and physical reclamation
- **AND** it explains the consequences of disabling self-monitoring separately

### Requirement: Complete OS panels with contextual help

`configs/graphs.yaml.example` SHALL
provide OS as the first category after any ungrouped tables. Put Host Information
first, then 14 charts. Every panel SHALL have concise English help
describing the measurement, relevant units or calculation and a
practical interpretation or limitation. Distinguish these optional OS panels from the SQL-only Workload sandbox.

#### Scenario: Read host information
- **WHEN** the operator expands OS
- **THEN** the first panel is a table with FQDN, IP Addresses, Operating System, Kernel Version, System Boot Time, CPU and Memory in that order
- **AND** the help identifies the machine running YAMA and the meaning of the observation times

#### Scenario: Review CPU and memory
- **WHEN** a DBA inspects CPU Utilization and Load Average
- **THEN** CPU Utilization shows separate lines for Total and all seven non-idle modes and load shows 1, 5 and 15 minutes plus CPU Count
- **AND** Memory Utilization, Memory Usage, Memory Writeback, Swap Usage and Swap Activity explain available memory, overlapping values, pending writes and the difference between allocation and activity

#### Scenario: Review network and disk contention
- **WHEN** a DBA opens Network Interface Traffic, Network Interface Packets and Network Interface Errors/Drops
- **THEN** the help explains IN and OUT on a common scale and distinguishes interface traffic, packet counts, errors and drops
- **AND** IO Latency, IOPS, IO Traffic and IO Utilization explain per-device units, idle gaps, layered devices and the limits of busy time on parallel storage

### Requirement: OS setup and operations guide

The agent and dashboard examples and guides SHALL cover activation,
defaults, literal filters, platform and namespace limits, identity and
fallback, sampling cost, retention, access to host details, diagnostics,
mixed versions, API usage, upgrade and rollback. Explain how to pair the supplied OS graph examples with enabled groups.

#### Scenario: First use
- **WHEN** an operator follows the agent example and enables a single OS group
- **THEN** the guide explains its effective interval, where to find its panels and why unrelated groups stay disabled

#### Scenario: Change hosts or downgrade
- **WHEN** an operator changes the PostgreSQL port, copies the store or rolls back
- **THEN** the guide explains stable agent naming, host isolation, short-name collisions, the shared storage budget and safe recovery from a pre-enable copy

### Requirement: Compression operator guidance
The agent guide and configuration example SHALL describe the optional
setting, six choices, default and restart requirement. The guide SHALL
cover version compatibility, limits, diagnostics and reproducible
comparative measurements with their scope.

#### Scenario: Choose a compression method
- **WHEN** a DBA compares all six settings
- **THEN** the guide links to measured physical sizes, write and read costs, CPU and memory for the same workload and identifies its limitations
- **AND** it explains which files are affected and how to check actual allocation

#### Scenario: Restart or downgrade
- **WHEN** the operator changes or removes the setting
- **THEN** the guide explains how to check the selected method, read old history and prepare the configuration for an older agent

### Requirement: Role-aware SQL operator guide

The operator guides and example SHALL describe the required PostgreSQL versions,
exact selector values and default, parent scope, startup file checks,
detection cadence, switchover limits, version bounds, diagnostic events
and preserved history.
The optional example graphs SHALL pair the role and version
examples with panels that respect their stored types and units.

#### Scenario: Configure and diagnose a role restriction
- **WHEN** a DBA follows the sample and investigates missing readings after a switchover
- **THEN** the guide explains how to restrict a query, how to recognize an exclusion or failed check, and when collection resumes
- **AND** it distinguishes live selection from optional stored role history

#### Scenario: Load the example and sandbox
- **WHEN** a DBA inspects the supplied configuration sets
- **THEN** the optional examples demonstrate parent roles, both metrics files use explicit PostgreSQL minima and both agent files explicitly select `zstd-1` compression
- **AND** storage settings appear only in agent configuration files

#### Scenario: Inspect the role and version examples
- **WHEN** a DBA enables the matching optional queries and panels in the example files
- **THEN** the dashboard offers a table for `current_wal_lsn`, a gauge chart for `wal_replay_pause_requested` and one rate chart for `checkpoint_write_time_ms` with automatic duration units per second across PostgreSQL versions
- **AND** the descriptions distinguish the last stored master LSN from a current role indication and explain the replica flag
- **AND** the unmodified template leaves all three optional panels disabled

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

### Requirement: Dynamic rate operator guidance

The guides and graph example SHALL explain how to enable dynamic rates, including the required agent capability, a grouped per-database example with a sparse reset gauge, rollback and the limits of reset detection. They SHALL distinguish measured zero, gaps, missing reset evidence, failed history requests and wrong family types.

#### Scenario: Configure per-database rates
- **WHEN** a DBA uses the guide to plot `transactions_by_database`
- **THEN** the example uses a stacked area in tx/s with `database_stats_reset`, without adding the total to the stack or requesting another database poll

#### Scenario: Diagnose a gap
- **WHEN** a rate is absent after a statistics reset
- **THEN** the guide explains why the affected member needs another reading and which family history to inspect if the panel is unavailable

### Requirement: Event count operator guidance

The dashboard guide and example SHALL show a Deadlocks column chart and explain observed intervals, zero, gaps, dense sums, partial coverage, minimum support and rollback.

#### Scenario: Observe one event
- **WHEN** the stored counter increases by one in five seconds
- **THEN** the example explains a single event regardless of the polling cadence

### Requirement: Stable identity and total guidance

Operator guidance SHALL explain matching key generation for counters and resets, source isolation, PostgreSQL OID reuse, partial coverage, aggregate uncertainty, minimum support, migration and rollback.

#### Scenario: Configure member totals
- **WHEN** the operator follows the example
- **THEN** the SQL supplies a stable identity and a display label with no additional poll

### Requirement: Historical settings guidance

The operator guide SHALL show an XID freeze reference, an optional effective failsafe and a separate theoretical wraparound level. It SHALL explain gauge units, sparse history, limits, prerequisites and safe configuration changes.

#### Scenario: Migrate the age chart
- **WHEN** a DBA follows the documented configuration
- **THEN** the settings are separate from the database family and earlier history is not backfilled

### Requirement: Derived calculations guidance

Operator guidance SHALL include the percentage, byte, duration and gauge change examples, input types and units, precision, zero and gap handling, time tolerance, history limits, prerequisites and safe configuration changes. It SHALL describe automatic scale selection on named comparisons and stacks, common input units, visibility and the existing rules for grouping columns.

#### Scenario: Choose a display
- **WHEN** one byte input supplies multiple charts
- **THEN** the guide explains one conversion per presentation and how to preserve old MB history

#### Scenario: Plot checkpoint time
- **WHEN** an operator enables the optional duration example
- **THEN** the guide identifies the millisecond source, the automatic ladder, result period, threshold units, prerequisites and rollback settings

#### Scenario: Inspect a stack
- **WHEN** an operator wants to compare PostgreSQL series and then stack them
- **THEN** the guides explain supported settings, concurrent totals and threshold units
- **AND** the optional examples demonstrate automatic units on additional chart forms without adding default collection

### Requirement: Availability operator guidance

The guides SHALL explain paired outputs, exact state rules, the difference between a successful empty result and absence, marker scope, retained observations, prerequisites, migration and rollback. Include checksum and partial size examples.

#### Scenario: Inspect last-known state
- **WHEN** a DBA reads the example
- **THEN** the observed state has an explicit timestamp and does not claim to explain the entire selection

### Requirement: Bounded database collection guide

The operator guides SHALL document prerequisites, migration, candidate order, full totals, separate privilege checks, aligned reset membership, range interpretation and unchanged history budgets. Provide an executable bounded example.

#### Scenario: Large installation
- **WHEN** a DBA adapts the example to a 257th database
- **THEN** the guide shows how to select, count and check coverage in one job

### Requirement: Ranked dashboard guidance

The guides SHALL describe prerequisites, collection versus presentation selection, scoring, gaps, bounds, zoom and stable keys for relations and queries without storing SQL text. Include a loadable reusable example.

#### Scenario: Table activity
- **WHEN** a DBA enables a ranked table example
- **THEN** the guide explains how to keep identity across renames and how coverage affects eligibility

### Requirement: PostgreSQL records guidance

The operator guides SHALL provide a loadable progress query and dashboard example. Document PostgreSQL prerequisites, fields, timing, limits, change filtering, exact key policy, text API, retention, precision, disclosure and removal procedure.

#### Scenario: Progress inspection
- **WHEN** an operator configures a progress view
- **THEN** the guide explains how to inspect the last known state and prior snapshots safely

### Requirement: Per-database monitoring guide

The operator guide SHALL show how to reuse a SQL file for distinct database jobs. Explain the prerequisites, source identity and history protection, least privileges, shared limit and switch cost, recovery, upgrade and rollback.

#### Scenario: A new local view
- **WHEN** the DBA needs a second database using the same view
- **THEN** the example shows distinct names and one shared connection budget

### Requirement: Reusable queries with extension requirements

The guide SHALL document the prerequisites, per-poll catalog cost, database-specific scope, privilege checks, status, retry and removal procedure. The example SHALL retain source-based SQL naming, an independent cadence, and one stable result declaration across version and role selection.

#### Scenario: Optional statistics
- **WHEN** a DBA configures an extension query
- **THEN** the guide explains when the query runs and what an unsatisfied prerequisite means

### Requirement: Template iteration workflow

The documentation SHALL include runnable check commands, prerequisites, expected results, validation limits, permissions, excluded variants, side effects, safe diagnostics and steps to keep or restore a known working set of files. Explain the existing restart model and the limits of read-only execution.

#### Scenario: Deploy a revised graph
- **WHEN** an operator needs to verify new metric definitions and their graphs
- **THEN** the guide distinguishes offline declaration checks from testing real SQL with a least-privilege account on a disposable database

### Requirement: Chart diagnostic guidance

Operator guides SHALL explain how to open title details, interpret warning and error states, distinguish recorded zero from incomplete evidence and read the aggregate caveat. Cover disabled checksums, dates, prerequisites and rollback.

#### Scenario: Investigate a panel
- **WHEN** a DBA sees an attention symbol beside a title
- **THEN** the guide explains how to inspect its cause, report time and selected range without changing configuration

### Requirement: Portable byte monitoring template and guidance

The project SHALL ship a password-free example agent configuration, dashboard, graphs, metrics and matching SQL in `configs/`. Templates and optional examples SHALL use numeric byte inputs and select IEC for automatic size and throughput graphs. Operator documentation SHALL cover SI and IEC, threshold units, precision, visibility, prerequisites, offline checking, migration and rollback.

#### Scenario: Start from the template
- **WHEN** an operator follows the documented setup in a fresh checkout
- **THEN** the definitions and SQL pass the offline check without private settings or a live database
- **AND** size and temporary volume inputs use raw bytes with their original polling and coverage rules

#### Scenario: Preserve old histories
- **WHEN** an operator replaces decimal megabyte inputs
- **THEN** the guide gives distinct names for byte inputs and explains how to keep old histories and revert

### Requirement: Dashboard HTTPS deployment guidance

The README, web configuration example and guides SHALL explain how to
enable HTTPS, supply the server chain and key, use the optional CA check,
verify trust and names, diagnose failures, renew certificates and roll
back. The sandbox guide SHALL explain the launcher scope, certificate-only
mode, public CA distribution, private key protection and listener defaults.

#### Scenario: Deploy on a server
- **WHEN** a DBA follows the guide
- **THEN** the DBA can verify the HTTPS URL without bypassing certificate checks and distinguish browser trust from server configuration and agent transport

#### Scenario: Try the sandbox
- **WHEN** a contributor follows the certificate-only instructions
- **THEN** they can identify the public CA, verify the signed certificate and find the matching dashboard configuration without stopping any process

### Requirement: Offline dashboard guide

The guides SHALL explain export availability, selection, file naming,
the included PostgreSQL endpoint and database, contents, limits,
privacy, supported offline actions, build and browser verification.
They SHALL describe comparison defaults, automatic end trimming, paired
axes, synchronized dashed crosshairs, the shared comparison grid,
elapsed-time zoom, independent histories and the shared
resource limits. Explain lossless long exports, configurable file size and preparation time, temporary storage and cleanup, downstream timeouts, browser capacity and failure remedies.

#### Scenario: Share an incident
- **WHEN** a DBA follows the guide with no prior report setup
- **THEN** they can export one agent, identify sensitive content including hidden series and table history, narrow an oversized request and inspect the file without services

#### Scenario: Build and test the reader
- **WHEN** a contributor follows the documented build and browser check
- **THEN** they can produce a dashboard with a matching embedded reader and verify an offline download

#### Scenario: Compare two incidents
- **WHEN** the DBA follows the comparison instructions with unequal ranges
- **THEN** they can predict both saved ranges, identify the two timelines and inspect matching elapsed times and differences offline

#### Scenario: Plan a large download
- **WHEN** a DBA needs an entire retained incident in one file
- **THEN** the guide explains which resources to provision, which settings to adjust and how to distinguish server, agent and viewer limits

### Requirement: Standalone release sources

The project SHALL support a Git source archive containing the build
inputs, tests, operator guides, configuration examples, artwork, license
and notices, contributor guidance, current specifications and workflow
schema. Keep change records in the development repository and exclude
them from the export. The development guide SHALL describe this boundary.

#### Scenario: Start with an exported tree

- **WHEN** a maintainer exports the approved revision with Git
- **THEN** the archive omits OpenSpec change records and includes the current specifications and schema
- **AND** both programs can build and report the product version without Git metadata
- **AND** local documentation links work without the development archive

#### Scenario: Use a fresh sandbox

- **WHEN** a DBA inspects the shipped Workload agent settings
- **THEN** the supplied sandbox retains its example connection settings, including the inline password
- **AND** the guide describes how to check the example offline, configure private authentication and avoid rewriting the tracked file on Linux

#### Scenario: Run project checks in a fresh repository

- **WHEN** a contributor opens the exported sources
- **THEN** the root Go package contains the shared build identity and its unit test beside `VERSION`
- **AND** the repository-wide checks for the version policy and configuration examples run from `tests/` using the commands in the development guide
- **AND** the uncached version check and full suite work without the original repository or its change records

#### Scenario: Avoid exporting the wrong revision

- **WHEN** a contributor has uncommitted changes
- **THEN** the guide makes clear that a Git archive of HEAD contains only the committed revision

#### Scenario: Continue development from the release

- **WHEN** a contributor reads the supplied OpenSpec artifact templates
- **THEN** the instructions, examples and report fields are in English
- **AND** the same planning, implementation, verification and retrospective steps remain available
