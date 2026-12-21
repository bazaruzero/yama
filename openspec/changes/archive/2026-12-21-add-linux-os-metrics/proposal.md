## Why

A DBA needs to compare PostgreSQL activity with contention on the Linux
machine running YAMA. Today the process dashboard explains YAMA's own
cost. It cannot show host pressure, competing device activity or what
changed on that machine around an incident.

## What Changes

- Add independent, opt-in Linux host information, CPU, memory, network
  and block IO collection. Use local, read-only interfaces under ordinary
  service permissions. Continue through temporary database outages.
- Keep history by normalized local FQDN with a separate short-name
  fallback. Reuse the agent's segmented store and housekeeping budget.
- Expose bounded read-only host histories and an explicit OS graph
  source. Leave the existing PostgreSQL metric namespace available.
- Put OS first among categories in both graph files. Include a seven-row
  Host Information table, 14 charts and short diagnostic help in each panel.
  Show CPU Utilization as individual lines with a non-idle Total.

## Capabilities

### New Capabilities

None. The existing capabilities cover this path from sampling to display.

### Modified Capabilities

- `agent-config` adds strict switches, interval inheritance and lists.
- `metric-collection` adds Linux identity, observations and rate semantics.
- `metric-storage` adds host isolation, sparse host state and accounting.
- `metric-api` adds host discovery and read-only, host-bound retrieval.
- `agent-logging` adds safe collection and fallback diagnostics.
- `ui-config` adds opt-in OS chart and table references.
- `web-dashboard` adds host-aware reads, rendering, OS logical size on
  the existing storage graph and request diagnostics.
- `project-documentation` adds examples, panel help and operator guidance.

## Impact

Version impact: minor

Both binaries advance from 0.15.0 to 0.16.0 for a compatible feature.
New YAML fields, HTTP v1 routes and response headers are additive. Existing
YAML, CLI flags, JSON bodies, SQL series, self observations and stored
records remain usable. New host records require a reader that understands
their key space. Preserve a pre-enable backup for downgrade. The dashboard
needs a 0.16.0 agent with the corresponding group enabled for OS data.
No extra service, permission, Go module or license change is required.
More writes within the existing budget can shorten retained history.
The optional table reveals system details and all local addresses to
readers with access to the agent or dashboard.

## Non-goals

No remote host discovery, DNS queries for identity, process enumeration,
per-core history, filesystem attribution, cross-agent aggregation,
configuration reload, changes to PostgreSQL probes, or automatic migration
between data directories. Keep the existing process metrics and SQL
query contracts intact.
