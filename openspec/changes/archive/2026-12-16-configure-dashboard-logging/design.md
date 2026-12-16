## Context

Each dashboard process owns one output. Its directory serves many configured
agents and concurrent requests. Health checks and history requests are driven
by visible browsers. A queue timeout can show DOWN without contacting an
agent. An agent can answer successfully while PostgreSQL is unavailable.

## Goals / Non-Goals

Give operators the same output and retention choices as the collector.
Expose safe per-agent failure context while keeping INFO quiet. Preserve the
agent, HTTP UI and offline version behavior. Exclude statistics, SQL settings,
access logging, uptime measurements and new probes.

## Approaches

An external rotator requires a separate operational policy. A second Go
writer duplicates file safety rules. Share the tested writer and validation
instead. The maintainer chose an optional ui.name and its host-port fallback
over a fixed mask requiring manual edits when running two dashboards.

## Decisions

1. Parse webui.yaml with the existing strict node parser. Reuse the shared
   LogConfig, validation and defaults with an explicit dashboard field set.
   YAMA_WEB_LOG_LEVEL overrides a valid log.level without changing the agent.
   Use ui.name when nonblank, otherwise hostname:port for the event instance
   and hostname-port in files, using the configured listen port. Validate
   file identities and {ui.name} with the same portable rules as the agent.
   Keep the agent placeholder and all agent defaults unchanged.
2. Give the dashboard a stable web-<identity> key in the existing output
   layer, producing .yama-web-<identity>.yama-lock and .yama-web-<identity>.yama-start.
   This also contends with an agent using that exact default file identity.
   Document disjoint masks including reserved web names. Resolve effective
   graph paths once using the loader's rules. Protect the system config,
   CLI graphs and every per-agent graph path before creating logs and during
   archive maintenance. Use existing synchronous writes and the existing
   two-second bound on archive worker shutdown.
3. Parse flags first, then settings. On early errors use structured stderr
   with build identity and safe file and field context. Open logging before
   listening. Honor level and destination for identity and startup failures.
   Stop accepting HTTP on signals or fatal log failure, allow ten seconds
   for HTTP shutdown, then close output. Fatal log errors reach stderr and
   exit 1. Archive failures stay nonfatal. Keep offline --version untouched.
4. Observe existing source and history calls only. Group connection errors
   such as refused connections per agent. Keep request timeouts, invalid
   responses and HTTP errors specific to their operation and configured
   metric or family. Use safe categories, duration_ms and stable identifiers.
   Ignore cancellations, source switches and expected range splitting as
   incident triggers. Do not log raw errors or browser-controlled arguments.
   A confirmed success started after a failure can close the relevant
   incident. Count split history as one family request. Only a full success
   can clear its failure. Ignore stale completions for transitions. Synchronize bounded
   per-agent state and use a controllable clock. Log the first cause and
   changed causes, report repeats at most once per minute on further failure
   and emit recovery at INFO. At DEBUG trace each attempt. No idle timer.
5. Keep application and internal HTTP errors on the same structured path.
   Use one record per event, safe fields and UTC milliseconds. Leave
   implementation details and test fixture organization to the builders.

## Risks / Trade-offs

- Overlapping custom masks could target unrelated closed archives. Reserve
  distinct names and keep the identity and active-file locks across rotation.
- A slow filesystem can delay requests. Retain the synchronous contract and
  document stderr for external management.
- Separate browsers can complete requests out of order. Track observations
  independently of the UI and test concurrency and cancellation. Recovery
  means observed success, with no claim about outage duration.

## Migration Plan

Keep old configurations for INFO text on stderr. For managed logs set
log.output and log.dir, remove shell redirection to the managed file and
update event filters. Roll back by removing ui.name and log and restoring
the old redirection. Keep historical files separate. No data migration.

## Open Questions

None blocking. The operator will review the applied change before archival.
