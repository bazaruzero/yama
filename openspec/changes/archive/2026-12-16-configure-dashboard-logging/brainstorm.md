# Dashboard logging decision record

The DBA runs two collectors and one dashboard from the same directory. The
dashboard is already quiet. Its few agent failures are hidden behind an
inaccessible debug level, and the shell owns an unbounded log file. The
operator wants one way to run both binaries, including rotation, without
collector reports or a record for every browser refresh.

## Approaches

We considered leaving stderr alone, adding level and format only, and
reusing the agent's complete output and archive handling. The maintainer
chose the shared output approach. It removes the need for a second rotation
policy in the launcher. Sharing one implementation keeps the locking,
numbering and retention rules aligned. SQL options, collection statistics
and periodic agent probes are outside this work.

A dashboard can serve more than one configured agent. Its log belongs to
the running dashboard. The maintainer chose A, an optional ui.name with
hostname and listening port as the fallback, over B, a short mask without
an instance name requiring manual edits for every extra process. The
example selects file output in ./logs, yama-web-{ui.name}-{date}-{seq}.log,
INFO text and the agent rotation defaults. Existing deployments without
log keep INFO text on stderr. Distinguish agent-specific events by agent_id.

## Operational decisions

Keep successful traffic quiet. Group failures and report observed recovery
from real API requests. A failed history query is local to its operation.
Ignore cancellations and time spent waiting for a local status slot when
inferring agent connectivity. No check runs just to make a log entry. A
connection incident describes the dashboard's contact with an agent, never
PostgreSQL uptime. Preserve UI behavior and exclude request and response
contents even while debugging.

Use the existing Go toolchain, local filesystem and HTTP fixtures. Confirm
safe startup failures, per-instance isolation, rotation, redaction, traffic
volume and recovery with tests. Update the operator examples and sandbox.
Hold the whole change for review before verification, archival and one
commit. Baseline b540cc4d6695b9fa58198b2e1fa1d3c9be890da6 passed make test.
