# How should YAMA reconnect to PostgreSQL?

The operator runs one agent per monitored source on PostgreSQL Community and
Postgres Pro. Account policies vary. Even a low retry count can lock out a
monitoring role. Today startup exits on every failed ping, while a running
scheduler can ask the pool to log in once per metric. Suppressing repeated
log messages does nothing to suppress those attempts.

## What happens after a rejected login?

Stop on the first confirmed authentication or authorization rejection, including
a missing pg_hba.conf entry. The operator explicitly requires this with more
than one connection. Serialize new logins, retain concurrency for established
sessions, and count actual server-side attempts. A changed password is usually
discovered when opening a new session. Do not poll credentials to discover it
sooner. A query's own permission failure belongs to that metric.

The operator chose a distinct exit status and a systemd example over saving a
persistent lockout marker. Production uses automatic restart. Manual runs must
work without systemd. Document how to prevent the restart loop, diagnose the
failure and start again after correcting the underlying problem. A new launch
including a reboot is a new attempt. This cannot coordinate other clients of a
shared role or detect a rejection whose reply never arrived.

## What happens during maintenance?

Use one retry schedule at startup and after a disconnect. Wait indefinitely
through temporary failures, including server restart, network loss and full
connection slots. Exponential delays with equal jitter spread out retries
without delays near zero. Proposed defaults are 2s initially, a 30s cap and
jitter enabled. Keep history readable while waiting. Resume ordinary intervals
without replaying missed samples. Dashboard UP describes the API only.

The operator requested a separate connection timeout around five seconds.
Use a single 5s default budget per attempt, including name resolution, TLS,
authentication and the initial check. Preserve each metric's own deadline.
An unanswered attempt is inconclusive. Only an actual authentication failure
can trigger the stop rule. Avoid credentials and driver messages in logs.

## Scope agreed for delivery

One change in main, with an English operator guide, optional YAML settings,
safe diagnostics and tests. Use the bridge and TDD. Hold the active change
after apply for operator checks and any corrections before verification,
archive and a single separately authorized commit.
