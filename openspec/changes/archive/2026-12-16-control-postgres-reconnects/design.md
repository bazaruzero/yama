## Context

A process monitors one configured source. pgxpool constructs sessions lazily
and can outlive a caller's acquisition deadline. pgx 5.11.0 can also try
another address or transport after SQLSTATE 28000. Checking the error in a
worker after Query returns would leave both paths open.

## Goals / Non-Goals

Protect a role on the first explicit login refusal, independently of the
connection ceiling. Recover from a reboot at startup or while collecting.
Keep Badger history and the HTTP API available during a transient outage.
Keep the existing metric contracts, statistics and dashboard diagnostics.
No polling for password changes, cross-process coordination or new service.

## Decisions

1. Use one guarded pgxpool per healthy collection period. Serialize session
   creation inside the driver hooks, including background construction,
   from before dialing through the authentication result. Mark the pool
   failed before admitting another constructor. Intercept server errors
   during login to block further dials including SSL and address fallback.
   Preserve pgx error handling, TLS negotiation when unsupported and
   concurrent queries on established sessions. A mutex on Query alone
   would serialize useful work and miss late login errors.
   Verify a new pool with one explicit ping before use. Disable the
   driver's implicit ping on acquisition. Otherwise a slow login can
   trigger a second ping and the pool can silently replace a dead idle
   session. The next traced query reports an idle disconnect to the
   same supervisor as any other connection loss.
2. Bound each attempt by postgres.connect_timeout (default 5s), covering
   DNS, transports, authentication and the startup ping. Control the actual
   constructor lifetime. A shorter query timeout still ends that job.
   Keep the terminal decision when cancellation and rejection overlap.
   Classify by phase and structured error type. Connection-time class 28
   and 42501 are access errors (77). Missing database, invalid configuration
   and failed certificate verification are configuration errors (78).
   Transport loss, unconfirmed timeouts and temporary server conditions
   (including 57P01–03 and 53300) retry. Do not parse localized messages.
   Treat unrecognized server login rejections conservatively as permanent
   (78). If 53300 prevents pool expansion, keep working sessions available
   and throttle new logins. Restarting a healthy first connection on each
   failed expansion would defeat backoff and starve later metrics.
3. Keep a single supervisor for initial and replacement pools. On outage,
   stop dispatch, discard queued work, cancel and drain the collection
   period and close its pool before another attempt. Use a single reporter
   for all periods. Keep the API, storage, log maintenance and independent
   statistics running. Resume with a fresh cycle and reset backoff. A
   metric-specific SQL failure, timeout or storage error stays isolated.
4. Use saturating doubling from 2s to 30s, sampling uniformly from half the
   current delay to the full delay when jitter is on. Validate optional
   durations and boolean settings at startup and identify file and field.
   Never run more than one retry timer. Interrupt waits and attempts on
   shutdown or output failure. Retain the ten-second HTTP shutdown bound.
5. Log safe structured decisions once per source with redacted cause and
   SQLSTATE, count failed jobs separately from probes and issue one recovery.
   Existing API and dashboard logging require no changes. Keep statuses 0
   for normal stop and 1 for operational failures. Use the agreed special
   statuses with systemd. A local lock file would need a separate reset
   policy and cannot protect other clients.
6. A minute reminder can arrive partway through a wait. Report the last
   completed failure and the absolute retry time scheduled from it in UTC
   with milliseconds. Use the same deadline for the actual wait. If the
   retry has started, that timestamp remains the last scheduled start until
   the outcome is known. Keep repeats scoped to the current window and
   cause. Preserve the failure count and elapsed outage across changes
   of cause. Keep retry_in_ms on immediate loss events only.
7. Emit the existing reconnecting event at INFO once per supervised
   retry, after the wait and cancellation check, just before the call
   to open the pool. Use the incident's failure count as the retry
   number. The first retry follows the first failure. Measure elapsed
   time from that failure with the monotonic clock, using the same
   starting point and sampled delay as the retry timer. Preserve the
   error aggregation policy and the single event at DEBUG. A separate
   log setting is unnecessary because ERROR remains available.

## Risks / Trade-offs

- Serialized logins may delay pool expansion. Existing sessions run in
  parallel. Test real protocol messages with multiple workers.
- A lost authentication reply can look like network failure. No guarantee
  spans undelivered errors, other processes or reboot.
- Stopping on an explicit denial can prevent an otherwise successful
  fallback. Configure the intended SSL mode and target explicitly.

## Migration Plan

Update systemd restart exclusions and configuration before deployment.
Check startup, maintenance recovery and a rejected login using a disposable
fixture. Restore the old unit and remove new keys before downgrade.
Existing history needs no conversion.

## Open Questions

None blocking apply. Operator validation remains required before archival.
