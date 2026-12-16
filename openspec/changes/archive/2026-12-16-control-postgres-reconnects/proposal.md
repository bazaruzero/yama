## Why

A single expired credential can make concurrent collectors exhaust a role's
login budget. A temporary database restart at agent launch instead leaves
monitoring down until an operator acts. Both outcomes make unattended
monitoring unreliable.

## What Changes

- Stop at the first confirmed rejection across all login paths. Return 77
  for access failures and 78 for invalid settings or a missing database.
- **BREAKING** A temporary startup outage keeps the agent alive serving
  history. At runtime suspend collection and use the same bounded, jittered
  connection attempts until the source returns. Exit codes change for
  permanent failures. An authorization denial also ends transport fallback.
- Add optional connection timeout and retry settings, safe state events and
  a systemd operating procedure.
- Show cumulative outage totals and absolute attempt times in minute
  reminders. Keep retry_in_ms on immediate loss events only. Report each
  retry at INFO with its number, planned delay and measured delay.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` defines the optional PostgreSQL timing controls.
- `metric-collection` defines login, retries, suspension and exit behavior.
- `agent-logging` distinguishes attempts, fatal decisions and recovery.
- `project-documentation` covers manual operation and systemd recovery.

## Impact

Version impact: breaking

The baseline is 0.3.0 at `e398f91bf62835e6a9b618f8dad92ab71b373f50`.
Both binaries advance to 0.4.0 under the pre-1.0 version policy. Existing
YAML stays valid, HTTP routes and JSON, CLI flags, storage, source identity,
metric values and query budgets remain unchanged. Startup behavior, failure
statuses and scheduling during a source outage change. Operators must
review service restart policies, stop treating API reachability as evidence
of collection and select the intended SSL mode before upgrading. Remove the
new YAML keys and restore the old service policy for rollback.

The agent entry point, PostgreSQL wrapper, collector, config, tests and
operator guides change. No new dependencies. Dashboard diagnostics and
protocols stay unchanged.

## Non-goals

No persistent lockout marker, credential reload, dashboard status change,
per-metric retry policy, historical backfill or coordination among processes.
