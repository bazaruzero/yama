# PostgreSQL connections and recovery

[Run the agent](agent.md) · [Retry timing](#retry-timing) ·
[Exit decisions](#when-the-agent-stops) · [Logs](logging.md#follow-a-postgresql-outage) ·
[systemd](agent.md#run-as-a-systemd-service)

From **0.5.0**, every new connection must complete
[session setup](agent.md#postgresql-session-parameters) before collecting.
The agent waits through temporary outages and stops on the first
authentication rejection or anchor access denial at login. With
[per-job databases](metrics.md#choose-a-database-for-a-job) in 0.29.0+,
an alternate `CONNECT` denial affects just that job. Review the
[configuration migration and restart policy](agent.md#upgrade-and-rollback).

For both PostgreSQL Community and Postgres Pro, the agent classifies
server errors by the SQLSTATE it receives and the phase of the operation.
This decision is independent of message language and any server lockout
threshold.

## Check whether collection is running

1. Check the process and [connection events](logging.md#follow-a-postgresql-outage).
   A running service may still be waiting for PostgreSQL.
2. [Verify the target](api.md#verify-the-source) with `GET /api/v1/source`.
   The dashboard shows **UP** when it receives a valid source descriptor.
   The agent can answer from configuration while PostgreSQL is offline.
3. [Read a series](api.md#read-a-series) saved on every poll, such as the
   default `select_1`, and compare its latest UTC timestamp
   with that metric's interval. Check for a new timestamp on the next cycle.
   During a gap, the API can return older readings or `[]` for a window
   with no samples. A recorded zero is a measurement.

| Stage | Collection and API | What to expect |
| --- | --- | --- |
| Startup | After validating inputs and opening storage, the agent makes one connection attempt before binding the API. Collection waits. | Allow for the connection timeout. A permanent failure here prevents `ready`. |
| First attempt succeeds | The agent opens the API and starts the first cycle immediately. | Look for `connected` and `ready` at INFO, then check a sample. |
| First attempt fails temporarily | The agent opens the API and serves stored history while retrying. | `ready` and `connection_lost` can both appear. No metric queries run until setup and verification succeed. |
| Source lost during collection | The API stays up. The agent stops scheduling, drops queued work, cancels active work and closes the failed pool. | Completed samples remain. One retry schedule covers all metrics. |
| Verification succeeds after an outage | The API stays up. All enabled metrics start a fresh cycle with a new shared UTC timestamp. | Look for `connection_restored` at INFO. Delays reset and ordinary intervals resume without backfill. |
| A later login or session setup fails permanently | Collection stops and the API shuts down. | Look for `connection_failed` and [correct the cause](#when-the-agent-stops) before restarting. |

## Retry timing

The [example configuration](../configs/config.yaml.example) shows the
defaults. Omit any of the four timing settings to use its default. In
`config.yaml`, edit the existing `postgres` section and restart the agent.
For example, the following overrides use a shorter fixed starting delay
and disable jitter.

```yaml
postgres:
  host: localhost
  user: yama
  connect_timeout: 5
  reconnect:
    initial_delay: 250ms
    max_delay: 2s
    jitter: false
```

Use positive duration strings or positive integer seconds. `max_delay`
must be at least `initial_delay`. Use a YAML boolean for `jitter`.
Invalid, null, overflowing, duplicate or unknown settings fail validation
before login with exit 78. Examples include `connect_timeout: 0`,
`jitter: "false"` and `max_delay: 1s` with the default `initial_delay: 2s`.
Check the file and field in `startup_failed`.

The first attempt starts without a delay. **Each attempt** has one
`postgres.connect_timeout` budget (default `5s`) for DNS, TCP, TLS,
permitted fallback, authentication, session setup and the initial ping.
Each override after login adds a round trip. Dotted names also require a
lookup in `pg_catalog.pg_settings`. Only the first connection in a pool
gets the verification ping.

Each temporary failure adds a wait. The delay doubles from `initial_delay` up to
`max_delay`. Equal jitter picks a new wait uniformly between half and
all of that delay. The next doubling uses the full delay. Jitter spreads
out logins when many agents recover after a shared outage.

| Wait after failure | Defaults, jitter on | Defaults, jitter off | Example above |
| --- | --- | --- | --- |
| 1 | 1–2 s | 2 s | 250 ms |
| 2 | 2–4 s | 4 s | 500 ms |
| 3 | 4–8 s | 8 s | 1 s |
| 4 | 8–16 s | 16 s | 2 s |
| 5 and later | 15–30 s | 30 s | 2 s |

These waits exclude connection time. If the first attempt takes all five
seconds, the first retry starts roughly six to seven seconds after that
attempt began with the defaults. Temporary failures retry indefinitely,
one attempt at a time. After recovery the next outage starts at wait 1.

At the default INFO level, look for one [`reconnecting` event](logging.md#check-the-wait-before-a-retry)
per retry. For example, with the settings above, two successive retries
might look like this.

```text
time=2026-12-15T09:10:00.250Z level=INFO event=reconnecting instance=monitor:5432 component=postgres retry_attempt=1 planned_delay_ms=250 actual_delay_ms=250
time=2026-12-15T09:10:01.003Z level=INFO event=reconnecting instance=monitor:5432 component=postgres retry_attempt=2 planned_delay_ms=500 actual_delay_ms=503
```

The starts are 753 ms apart. For retry 2, the agent planned a 500 ms
wait and measured 503 ms since retry 1 failed. That leaves roughly
250 ms for the first retry to fail. Use `actual_delay_ms` to check the
pause and `planned_delay_ms` to see the selected wait after any jitter.
`retry_attempt` keeps increasing through repeated or changed failures.
After `connection_restored`, the next outage starts again at 1.

DEBUG shows the same retry starts and each temporary failure. ERROR
hides retry starts. Only `connection_lost` includes `retry_in_ms`.
At INFO or ERROR, a [minute reminder](logging.md#read-a-minute-reminder) shows
`repeats` for the current window and `failed_attempts` and `outage_ms` for
the whole outage. Compare `last_attempt_at` (last completed failure) with
`next_attempt_at` (scheduled retry after jitter). Both times are UTC and
stay unchanged while the retry runs.

The connection budget can exceed a metric's interval. Each metric keeps
its own [query timeout](agent.md#agent-settings), including time spent
waiting for a session. A one-second job can time out while a five-second
connection attempt continues. A later authentication rejection, anchor
access denial or session parameter rejection still stops the agent.

## When the agent keeps running

For each **retry** below, the API stays available after the first
attempt, collection pauses and `connection_lost` reports the planned
wait. The agent handles retries internally. Leave it running during
maintenance.

If PostgreSQL restarts between collection cycles, the agent may first
detect the lost connection when a query next uses the idle session.
The agent then logs `connection_lost` and follows the usual retry schedule,
even if PostgreSQL is already accepting connections again.

After reconnecting, the agent selects [SQL for the new major and role](metrics.md#select-sql-by-version-and-role)
before running restricted jobs. A failed role check with a working connection
pauses only restricted jobs. Check [selection events](logging.md#check-version-and-role-selection)
if a metric stays quiet after a switchover.

| Condition | Decision | Operator action |
| --- | --- | --- |
| DNS or network failure, refused TCP connection, lost connection or unanswered attempt | Retry. A timeout alone gives no proof of rejected access. | Check the configured host, port, name resolution and network path. A lost rejection reply can result in another attempt. |
| Server reports a connection error (`08000`, `08001`, `08003`, `08004`, `08006`) | Retry. | Check the target, server logs and network path at the reported time. |
| PostgreSQL stopping, recovering or starting (`57P01` on the anchor, `57P02`, `57P03`) | Retry. | Check service availability. Watch for recovery after maintenance. |
| Alternate database missing (`3D000`), denying `CONNECT` (`42501`), disallowing login (`55000`) or terminating its session (`57P01`, `57P04`) | Only that job fails. It tries the same database when next due. Other jobs continue. | [Check the parent metric](logging.md#check-a-database-job) and the role's access. The agent never substitutes the anchor for this query. |
| Server cancels a setup statement (`57014`) | Retry. The agent discards the incomplete session. | Check server cancellations. A very short `statement_timeout` can repeatedly interrupt setup of later settings. Raise it or put it last, then restart. |
| No usable session and no free connection slots (`53300`) | Retry. | Check server capacity and connection use by other clients. |
| An extra login hits `53300` while sessions remain usable | Existing sessions continue. Further expansion waits at least `initial_delay` after a refusal, without exponential backoff or jitter. | Individual jobs can fail or time out. Check `collection_failed` and the connection budget before raising concurrency. |
| Password rotates while sessions are open | Existing sessions can keep working. The next new login uses the credentials read at startup. | Update the protected credential and restart in coordination with the change. An authentication failure on any login stops the whole agent. |
| A metric query on an established session returns class `28` (including `28P01` or `28000`) or `42501` | Only that job fails. `collection_failed` names the metric. Scheduling continues. | Check the SQL and the role's privileges for the referenced objects. |
| Query timeout, other ordinary SQL error, invalid result or sample write failure | The failed job leaves a gap. The metric runs again when due. | Check `query_timeout_ms`, result shape and storage health. A metric timeout alone does not trigger reconnect. |

Only one login and its session setup can be in progress, including for
background and replacement connections. Even if several workers need a
session, the first authentication rejection, anchor denial or rejected parameter blocks
all waiting logins. Queries on established sessions can run in
parallel up to [`postgres.max_db_connections`](agent.md#how-collection-is-scheduled).

## When the agent stops

On Linux, [local password import](agent.md#local-postgresql-passwords)
finishes before login. A bad local file or binding stops startup with
`component=config` and exit 78, without contacting PostgreSQL. A successful
import can still be followed by `28P01` and exit 77. To correct it, add
`postgres.password` again and restart. Replacing
the files alone while the agent runs does not update open sessions.

For a permanent PostgreSQL error the agent logs `startup_failed` on the
first attempt or `connection_failed` on a later attempt. Check
`component=postgres`, `retryable=false`, `exit_status`, the safe cause and
any `sqlstate`. These errors stop further attempts even during recovery.
The API remains closed at startup or shuts down if already running.

For example, suppose all six sessions are open when the monitoring role's
password changes. They can keep collecting until they disconnect. Even
if all six workers need replacements, PostgreSQL sees just one rejected
login from this agent. On receiving `28P01`, the agent logs one
`connection_failed` and exits 77 without retrying, even if the requesting
job already timed out. Update the protected password, restart the agent
manually and verify a fresh sample.

| Condition | Exit | What to check before starting again |
| --- | --- | --- |
| Login rejected with `28P01` | 77 | Verify the selected role and password. Update the credential used by the actual service or foreground process. |
| Login rejected with `28000` or another class `28` code | 77 | Check the role's login rights and applicable `pg_hba.conf` rules for the client, database and SSL mode. A missing rule is one possible cause. |
| Anchor login rejected with `42501` | 77 | Check the role's permission to connect to `postgres.database`. |
| Unknown parameter (`42704`) or unregistered dotted name | 78 | Check the spelling in the [reported field](logging.md#diagnose-a-rejected-session-parameter). An extension setting must be visible to this session before setup. |
| Invalid value (`22023`) or parameter that cannot change in this session (`55P02`) | 78 | Check the units, allowed values and whether the setting can change after login. Remove startup-only settings. |
| Session setup denied with `42501` | 78 | Check the monitoring role's permission to set the named parameter. For a dotted name, also check `SELECT` on `pg_catalog.pg_settings`. The agent reads this view to verify registration before applying the setting. Remove the override if unnecessary. |
| Invalid connection settings or missing anchor (`3D000`) | 78 | Check the host, `postgres.database` and SSL configuration. |
| A published name conflicts with its stored database | 78 | Check the definition number in `startup_failed` and [preserve separate histories](agent.md#keep-history-across-restarts). |
| TLS certificate verification fails | 78 | Check trust roots, certificate validity and the server name. Keep verification enabled. |
| Unrecognized server error at login | 78 | Use the SQLSTATE and timestamp to investigate on the server before retrying. |
| Missing or invalid agent configuration, metric definitions or required SQL input | 78 | Check `startup_failed` with `component=config`, filenames, permissions and fields. No login occurs. |
| Operational failure such as storage open, API bind or active log failure | 1 | Check `startup_failed` or `logging_failed`, directory access, free space and port ownership. A confirmed terminal login status takes precedence. |
| Ctrl+C, SIGTERM or planned service stop | 0 on clean shutdown | The agent interrupts waits and attempts, drains work and closes the API and storage. Allow up to ten seconds for HTTP shutdown. A confirmed rejection still takes precedence. |

With `sslmode: prefer`, negotiation can fall back when TLS is unsupported.
An explicit authentication denial, including `28000`, stops the process
before it tries another transport or address. Select the intended target and SSL mode
in advance.

The protection covers one process and refusals it receives. It cannot
coordinate other clients using the same role. There is no persistent
lockout marker. Each [manual launch](agent.md#start-and-stop) starts over.
The [systemd example](agent.md#run-as-a-systemd-service) leaves exits 77
and 78 failed for operator action, but a manual start or boot with the
unit enabled can still trigger another login.
