# Metric SQL files

Long PostgreSQL monitoring queries are easier to edit and test in a SQL editor. The same metrics template can serve several hosts, with a host carrying only the files its enabled metrics need.

We considered interpreting names ending in `.sql`, adding a separate `query_file` field and adding a file mapping to the existing `query` field. The mapping preserves one query field and makes the operator's choice explicit. Keep scalar and multiline SQL as they are. Use `query: {file: we.sql}` for a file and set the root in the top-level `sql_dir` setting.

Load files during startup and keep their text in memory. Restart the agent to adopt edits. Keep the current PostgreSQL execution and result contracts for all four metric types, along with the existing source and metric identity used by stored history.

The DBA initially considered requiring every referenced file. Review of agent practices led to a distinction between configuration and the resources needed for collection. Validate every YAML definition, including disabled metrics. Check and load only the file dependencies of enabled metrics. This lets an operator set `enabled: false` for a missing file and restore the rest of the collection. An explicitly configured `sql_dir` remains subject to startup validation.

The DBA approved links confined to `sql_dir`, including targets in nested directories. The configuration itself names a single `.sql` entry in the root. Use UTF-8 with optional BOM and LF or CRLF. Enforce a fixed 1 MiB limit per file and report loading at startup through an INFO summary and DEBUG details. Keep the SQL text out of loading diagnostics.

The requested review takes place after Apply. Complete the remaining OpenSpec steps and create the repository commit after the DBA reviews the implementation.
