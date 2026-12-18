## Context

Both programs already resolve YAML defaults before binding. The dashboard
also resolves a server-side API destination for each agent. The same
destination appears in the directory and chart headers.

## Goals / Non-Goals

Keep those addresses consistent with the examples, including installations
using the legacy `agent` section or no section. Leave hosts, the PostgreSQL
port, duration defaults, HTTP behavior, storage and shutdown unchanged.

## Decisions

### Approaches

Changing templates alone leaves minimal configurations on the old ports.
The maintainer chose fixed defaults in the existing loaders. This keeps
both deployment paths consistent. Dynamic selection would require clients
to discover ports and complicate access rules.

### Resolve and bind once

Keep the existing validation order. After parsing agent settings, an
empty `api.listen` becomes `:19260`. The dashboard resolves omitted
agent ports to 19260 in either format and an empty `ui.listen` to
`:19269` before deriving the log identity. Explicit valid settings
win. A configured agent port outside 1–65535 still fails validation
with the file and field. No probing or fallback is needed.

Both programs keep their existing startup errors. A failed bind reports
`startup_failed` with the configuration file and `cannot bind api.listen`
or `cannot bind ui.listen`, then exits unsuccessfully. No changes to
events, fields, levels, grouping or recovery in either program.

## Risks / Trade-offs

- Mixed versions can disagree on omitted ports. Pin each endpoint during
  a rolling upgrade. Keep previous hosts and interface restrictions.
- A dashboard with blank `ui.name` uses a new log filename and marker
  when its port changes. Update log collection or retain its old port.
- Local services may occupy recommended ports. Operators can assign any
  valid alternative and point clients at it.

## Migration Plan

Keep existing installations working by explicitly setting previous ports
before upgrading. To adopt the defaults, coordinate the API, dashboard
destinations and listener with external clients and access rules.
Check a known metric and the directory. Restore previous settings on
both ends before reverting binaries. The sandbox pairs its two agent
listeners with the matching entries on 19260 and 19261.

## Open Questions

None.
