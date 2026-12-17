# Session settings for the monitoring role

Starting commit `c0fd8a6e09c5b27f59e7423bcc0cfc4ea43fbeaa` on main.

A DBA wants to keep monitoring queries from using parallel workers,
keep the application identifiable and adjust other settings without
rebuilding the agent. A typo such as `maxx_parallel_workers_per_gather`
must stop collection immediately and point to the offending setting.

## Decisions with the maintainer

- Put the open-ended mapping under `postgres.session_params`. Remove the
  former `postgres.application_name` key with no compatibility alias.
- Keep the first nonblank application name from the mapping, PGAPPNAME
  and `yama monitoring`. All other omissions inherit the session's
  normal settings, including when the entire mapping is absent.
- In the template and both sandboxes, enable `application_name: "yama monitoring"`,
  `max_parallel_workers_per_gather: 0` and `default_transaction_read_only: on`.
  The template also shows commented examples for work_mem (16MB),
  statement_timeout (30s), lock_timeout (2s), jit (off) and search_path
  (pg_catalog,public).
- Keep the outage policy. Validate locally before opening storage, then
  validate against the target on the first available session and each
  subsequent one. An explicit rejection ends the process, including on
  recovery. Never send metrics on an incompletely configured connection.

## Approaches

Sending every key at startup saves round trips but makes identifying
a rejected key unreliable and admits protocol options. Setting everything
with SQL after login would lose the application name during login.
Keep that name in the startup packet and bind each remaining name and
value to set_config at session scope. Check dotted names against
pg_settings first because PostgreSQL can accept unregistered placeholders.
This costs setup work only on new physical connections.

The maintainer authorized development through Apply. Keep the change
active for DBA testing before verification, archive and one approved commit.
