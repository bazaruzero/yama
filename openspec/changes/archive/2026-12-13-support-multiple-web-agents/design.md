## Context

The existing frontend reads one graph file, creates one HTTP client and tracks one connectivity state. PostgreSQL identity hashes the configured host, port and database. It can be identical across unrelated machines. Directory status means the agent returned a verified source, independently of its ability to collect samples.

## Goals / Non-Goals

Give a DBA one fast entry point, support independent investigations and retain the existing chart behavior. Keep all traffic to agents server-side. Preserve the two-binary deployment, local embedded assets and unchanged read-only API. Exclude fleet-wide metric queries, background monitoring without viewers and disk-backed health history.

## Decisions

### Configuration and graph ownership

Read the complete web configuration strictly before listening. Accept either legacy agent (including the existing omitted settings) as default or a nonempty agents map. Require a named agent to have a nonblank host. IDs are case-sensitive ASCII letters, digits, dots, underscores and hyphens, excluding empty, dot and double dot. They are stable URL segments. Reject conflicting sections, unknown or duplicate keys, invalid ports and nonpositive deadlines. Preserve existing host, port, timeout and refresh defaults for legacy installations. Default named ports to 8080 and timeouts to 5s. Validate optional metadata as text. A blank group uses the Default group. Display missing environments neutrally. Use 30s for refresh.agent_healthcheck_interval independently of refresh.interval.

Resolve relative graph overrides against the web config directory. Load every referenced graph file once, including the common --graphs path when used. A broken referenced file fails startup with the file and agent or field context. Share immutable graph definitions and keep validation and name uniqueness local to each file. A single shared definition cannot cover all deployments and requiring separate files would duplicate common settings.

### Explicit routing

Mount each configured dashboard at /agents/{id}/ with chart, banner and panels/{name} beneath that prefix. Allow only known IDs and keep /static/ global. Reuse the existing per-agent server with its own client, graph list, endpoint, connectivity and source checks. Keep the two concurrent dynamic history slots shared across the frontend. Scope server-rendered and browser-generated URLs including unusual graph names, recovery and Use current source. Make the agent ID visible beside its configured endpoint. Keep existing titles meaningful and link the logo to /.

A cookie or process-wide active selection breaks independent tabs. Use agent paths even for one agent. Redirect old query-bearing dashboard and chart bookmarks to the sole agent or present the directory with target-aware links for many agents. Preserve raw repeated and escaped query fields. Old fragment routes must never choose among multiple agents. No fallback for an unknown ID. The directory uses ordinary links and embedded JavaScript for local behavior. Reopening the directory does a new health pass.

### Shared branding

Give the existing logo a subtle color change on hover and keyboard focus without changing its size or moving controls. Keep the focus outline and honor reduced motion. A small SVG tab icon uses the Y and copper sun on a coffee-colored background. Embed both SVGs in yama-web and reference them from both templates. A dedicated icon keeps the mark legible at 16 pixels, where the full logo's lettering is too small to read.

### Health and load limits

Send the directory HTML before any upstream work. For visible pages check every configured agent through a same-origin GET /agents/{id}/status, using a small bounded browser queue and a shared frontend limit. Validate the existing source descriptor via the configured client and the per-agent timeout. No redirects, metric reads or database probes. Return only the agent state, verified display address and success time if available. Store the last success per ID in memory, synchronized across concurrent viewers. Avoid stale responses overwriting newer discoveries and prevent cancellation from poisoning state. Dashboard data always requires its own source check.

On initial load show Checking. Update individual results without waiting for the slowest. Use one pass at a time. Respect Refresh, independent automatic timing and hidden-tab suspension. Abort outstanding browser work on departure. Server requests honor cancellation and bounded deadlines including admission. No persistent check workers. Use the existing graceful shutdown. Retain Last known and time on failure or Unavailable without history. Permit selection in all states.

### Grouped directory

Use layout B with the revised column order — Agent, Environment, Agent endpoint, Metrics source, Status. Keep the status legible next to the name in compact phone rows. Keep the embedded YAMA logo, actual frontend hostname and bound port, a last check timestamp, a next check indication and Refresh. Sort by group then agent name initially. Start every group collapsed, including the first and any single group. Use native disclosure so rows start hidden before scripts load and remain reachable if scripting is disabled. Support group toggles, expand or collapse all, status counts, search, environment and group selectors, sortable columns and narrow row layouts. Reveal matching groups on filter edits and keep user choices through checks. Use links, keyboard controls and plain text for metadata. Exclude preview-only controls. A flat list hides group totals and cards reduce density.

## Risks / Trade-offs

- With 100 unreachable agents, bounded concurrency increases total check time. Render incrementally and avoid overlap.
- Browsers can retain old script URLs. Version changed dashboard assets and cover prefixed requests, reloads and independent tabs in Chrome.
- An endpoint can move behind an ID. Reload configuration by restarting the web process, which clears remembered addresses. Administrators should avoid reusing an ID for an unrelated deployment.
- The directory exposes configured addresses to viewers of this frontend. Only configure agents intended for that audience.

## Migration Plan

Back up webui.yaml. Upgrade yama-web and reload tabs. Existing single-agent configuration works under default. Convert to agents when needed. Remove new fields or restore the legacy file before downgrading. No agent or storage migration is necessary.

## Open Questions

None blocking Apply. Operator acceptance follows the working implementation.
