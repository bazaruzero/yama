## Context

`cmd/yama` loads its two configurations and validates effective timeouts before opening Badger and PostgreSQL. `internal/collect` receives a SQL string for each supported result type. The source and metric name determine which history a new result joins.

## Goals / Non-Goals

**Goals** are explicit file references, clear startup failures for required resources, and support for shared metric templates across hosts.

**Non-goals** are changes to query execution, result types, metric identity, scheduling, storage, API and dashboard behavior. Query discovery, scripting and live reloading are outside scope.

## Decisions

### Decode and validate before opening services

Keep `LoadAgent` and `LoadMetrics` as strict parsers. Use YAML nodes to distinguish an omitted `sql_dir` from null and to distinguish the old scalar `query` from a mapping with one `file` key. Keep the source filename private to configuration loading. The startup entry point `config.Load` parses agent settings, validates an explicitly configured directory, parses all metric definitions and validates effective durations, then resolves enabled file queries. `cmd/yama` calls it before opening Badger or PostgreSQL. Inline values have no filename inference. This keeps the existing collector boundary as SQL text.

### Confine startup reads to the configured directory

Open a Go `os.Root` for the directory and verify the running account can search it even if no file is needed. Use directory-relative metadata lookups and opening through that root. Check each path component when resolving links. Allow absolute link targets rooted under the configured or resolved directory and keep the remaining components in order when resolving them. Reject an escape as soon as it is encountered, including an escape followed by a link back inside. Recheck the opened handle type before reading. On Unix, open with nonblocking mode so a FIFO substituted between checks cannot stall startup. Reject special files, broken targets and link cycles. The configuration field still takes a single filename. Use the Go standard library.

### Read once and keep the same execution path

Cache each successful read by configured filename for the duration of loading, with its byte length for diagnostics. Limit reads to 1 MiB plus one byte for the oversize check. Count the original bytes, remove a leading UTF-8 BOM and validate the payload, preserving LF and CRLF and SQL text. Reject blank payloads. Each enabled metric receives its own query definition populated with the cached text. File reads finish and handles close before collection. All scheduled executions continue to use the existing timeouts, connection limit and result validation. Startup never runs these queries.

### Report the cause from the startup stage

Wrap directory errors with `config.yaml`, the `sql_dir` field and the path. Wrap required file errors with `metrics.yaml`, metric name, `query.file` and the path. On successful loading, record one structured INFO summary when `sql_dir` is set and one DEBUG record per enabled reference. Let operators opt in with `YAMA_LOG_LEVEL=debug` in the agent's environment. The normal startup level is INFO. Loading logs use metadata. SQL errors and result mismatches still follow the collector's runtime policy.

## Risks / Trade-offs

- A missing file for a disabled metric surfaces at the first startup after it is enabled. Document this so deploying and activating a metric are clear steps.
- Editing a file changes what the agent executes as its PostgreSQL role on restart. The operator should restrict write access to the query directory and files.
- Changing the meaning of a query while retaining the same metric name joins the existing series. Give a changed measurement a new name if the history must be separate.

## Migration Plan

Existing inline deployments can upgrade without configuration edits. To move an existing query, deploy the file, configure `sql_dir`, change `query` to the file mapping and restart the agent. Reverting to inline SQL restores the prior configuration form and preserves history on the same source.

## Open Questions

None after the intent review.
