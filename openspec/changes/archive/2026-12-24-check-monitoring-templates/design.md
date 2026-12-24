## Context

Editing a group can silently leave a chart referring to the wrong
history. The dashboard and agent are normally deployed independently.
Provide an explicit joint check for a single agent and graph file.

## Goals and non-goals

Give the operator a fast offline check and a separate live fixture
check. Preserve normal startup, the version command, the two binaries,
source boundaries, the API and all existing configuration formats.
Do not infer arbitrary SQL semantics, activate new settings, manage
passwords, reload processes or build a separate SQL parser.

## Decisions

Add mutually exclusive boolean --check-template and --check-fixture
flags to yama, with --graphs defaulting to graphs.yaml in check modes.
Reuse --config and --metrics. Reject --graphs in service mode and
ambiguous checks before startup. Never fall through to the scheduler.
Use the normal agent, metrics, enabled SQL and graph loaders with
service logging suppressed. Do not resolve stored credentials or open
Badger. The live mode uses only the selected fixture connection settings.
Complete all file and declaration checks before any PostgreSQL activity.

Create a transient index of enabled PostgreSQL outputs. Expand multi
children, distinguish numeric and text scalars from dynamic gauges,
dynamic counters and records, and validate status and omission links
against their declared family. Graph inputs must exist and meet the
renderer contract including transformations, sampled references, ratio
denominators and resets. Use current unit checks for ratios, conversions,
time bases and supported options. Leave arbitrary literal units to the
operator. OS graphs use their separate configuration validation.

For fixture checks, open the existing supervised connection with the
configured timeout and a single worker. Do not run background retries.
Apply major selection, acquire the proper target and use an explicit
read-only transaction. Verify any required role on that actual session
and reuse it for extension checks and query execution. Reuse the same
decoders and group validation as the collector with a discard-only
destination. Run a single statement per eligible job under its effective
deadline. Do not enable multi-statement simple protocol. Roll back with a
bounded cleanup context and release the session on all paths. Respect
shutdown. A failed required check returns nonzero. Excluded jobs are
reported separately. No metric writes or invented samples.

Give one-shot CLI feedback with mode, totals and actionable safe context
such as job and graph indices, field, config file, variant selection and
SQLSTATE. Use stable safe causes. Avoid raw errors from the driver or
returned column names. Never log SQL, settings, credential values, data,
connection strings or YAML snippets. No service log destination,
repeated incidents or recovery events for these commands. No change in
yama-web diagnostics or API behavior.

## Risks and trade-offs

Read-only transactions prevent ordinary persistent DML. They do not
sandbox arbitrary functions. Use trusted queries on an isolated
fixture with a least-privilege account and realistic budgets. Run on
each relevant server major, role and database. Offline mode validates
declared units and shapes, while only an executed variant proves its
actual aliases and result types. The agent does not check retained
history or service startup resources in this mode.

## Migration

Both flags need yama 0.31.0 or newer. No file migration. Keep a known
working set of YAML and SQL inputs and a suitable data backup. Replace
files and restart affected processes only after validation. Restore and
restart to roll back. A safe live reload would require coordinated
replacement of both schedules and graph readers and is left out here.
