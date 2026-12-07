## Context

The agent opens one PostgreSQL pool from effective startup configuration and writes ordinary points to Badger. The same data directory can be reused after a restart against a different target. The API currently selects a metric by name and time. The frontend loads series in parallel and later replaces panel bodies with HTMX or redraws them from local samples. Correct attribution requires a single source contract across these paths.

## Goals / Non-Goals

**Goals**

- Preserve independent histories for each configured PostgreSQL connection target and retain legacy data.
- Keep the chart label, all plotted values, and reusable samples in the same verified source context.
- Show the Web UI host, agent endpoint, and metrics source in an accessible header that fits dashboard and standalone layouts.

**Non-goals**

- Assign a source to legacy rows, identify physical clusters or aliases, or browse archived sources.
- Add dynamic metrics, counter-rate calculations, PostgreSQL availability probing, or runtime configuration reload.

## Decisions

### D1. Identity comes from the effective connection configuration

Resolve identity after defaults. Use the exact UTF-8 bytes of the effective host and database strings and the effective numeric port. Omitted port/database and explicit `5432`/`postgres` produce the same tuple. Case, DNS aliases, and different spellings of an IPv6 address remain distinct. The supported address forms are those accepted by the existing connection configuration. Format a literal IPv6 host with brackets when appending a port for display.

Use a version tag, a big-endian 32-bit length followed by the host bytes, a big-endian 32-bit port, and a big-endian 32-bit length followed by the database bytes. The tag for version 1 is the ASCII bytes `yama-source-v1` followed by NUL. The identifier is the lowercase hexadecimal SHA-256 digest of these bytes. A shared descriptor type contains the ID and immutable tuple fields. The API client verifies received descriptors with this same algorithm. Test explicit defaults, distinct fields, delimiters, Unicode, and IPv6.

Construct the descriptor once from the effective configuration used to open the pool. The agent lifetime has one source. Use the connection parser's existing escaping rules for structured fields so PostgreSQL receives the same values used to derive the descriptor. Report invalid connection configuration under existing startup validation. Credentials and the two process hosts are excluded from identity. A target behind a reused DNS name, proxy, or `localhost` can change while its configured tuple remains the same.

### D2. Add a Badger namespace and bind the store before collection

Persist or verify the descriptor in a Badger transaction before starting collection and the API. Compare a descriptor already stored under the ID with the exact tuple and fail startup with a source registration error if persistence or comparison fails. A restart after registration can safely reuse the same descriptor. Bind the production store to that verified source. The collector and API share the bound store. This keeps all gauge, counter, and multi child writes associated with the same connection context without a source lookup on each query.

Use an explicitly versioned key layout with separate record kinds for descriptors, metric names, and points. Point keys group by source ID and a fixed-size digest of the exact metric name, then retain ascending timestamp order and the existing value encoding. This preserves the usable name lengths of the legacy format. Register the exact name under its source and digest in the same transaction as its first point. Verify the mapping on writes and reads so a digest collision or conflicting mapping cannot merge series. Legacy keys always have a NUL byte nine bytes from the end. For every new record reserve a nonzero kind marker at that position. This keeps the layouts disjoint even for a legacy metric name containing delimiter bytes. Keep the version and prefix choices private to the store. Point-write failures follow existing collection error handling and subsequent scheduling.

The namespace lets the operator reuse one data directory and retain each source's history. A directory per source would move responsibility for isolation and history selection into deployment. Future dynamic families and snapshots can use the same source ID. Existing source-less keys remain intact and outside scoped query results.

### D3. Pin agent API requests while preserving the existing point array

| Operation | Successful response | Error or fallback |
| --- | --- | --- |
| `GET /api/v1/source` | JSON object with `source_id`, `host`, `port`, and `database`, even before the first sample | Reads the registered descriptor for this process. No SQL or credentials in the payload. |
| `GET /api/v1/metrics/{name}/data` | Current-source point array and one `Yama-Source-ID` response header | The absent `source` selector uses this process's current source. |
| Same metric endpoint with `source=<id>` | The same array and matching header when the ID equals the current source, including empty arrays | HTTP 400 for an empty, malformed, or repeated selector. HTTP 409 for a valid ID other than the current ID, accompanied by the current ID in `Yama-Source-ID`. |

An ID has exactly 64 lowercase hexadecimal characters. Count raw occurrences of the decoded selector name before accepting it, even if a value cannot be decoded. Preserve existing parsing rules for unrelated time parameters. A mismatch is detected before the store query. Read ranges stay inclusive with RFC3339Nano timestamps. Use `Cache-Control: no-store` on discovery and source-bound dynamic responses, including page and fragment responses, to avoid shared or browser HTTP cache reuse after a switch.

The frontend server validates the descriptor before loading metrics and requires the response header to match its explicit selector. The configured agent must serve verified requests directly. Following redirects could change the metric or time bounds while returning a matching source header. Each point must include a numeric value, including an explicit zero when measured. Missing or null values fail the scoped read. Older agents, invalid discovery responses, or missing/mismatched successful response headers enter a provenance error state. The web server continues serving pages in that state. Older point API clients can still decode the array, but coordinated dashboard source handling requires both upgraded binaries. No new client-to-PostgreSQL connection is necessary.

### D4. Render the three deployment roles

Render a compact row below the title and controls on both dashboard and standalone pages using the existing theme. Use text labels and wrap long values at narrow widths. Include the extra row in standalone viewport calculations.

| Label | Example | Authority |
| --- | --- | --- |
| **Web UI** | `web01.example.com` | Process hostname from `os.Hostname`, resolved at startup. Use **Unknown** if unavailable. |
| **Agent** | `server01.example.com:8080` | Effective `agent.host` and `agent.port` from `webui.yaml`. |
| **Metrics source** | `db01.example.com:5432/postgres` | The verified descriptor for the displayed source. |

Display the full host, port, and database as escaped text. Allow wrapping within long unbroken values and preserve copying and screen-reader access. The process hostname may be a container hostname. The browser origin and a wildcard bind address are different deployment facts. The design needs no new YAML field.

If discovery fails, the two local roles remain visible and the metrics source shows **Unavailable**. If a request fails after a source has been established, retain the known source label for any retained measurements, show the agent error or last-known state, and preserve their last successful load time. Discovery reports the configured target independently of whether PostgreSQL is currently reachable.

### D5. Treat one rendering and refresh context as belonging to one source

On a full page request, discover the source once before launching panel and series requests. Pass that ID to every agent data request. A pinned URL is validated against the descriptor before requests are issued. If any request sees a verified source conflict during page assembly, discard the assembled results and rediscover once. Retry assembly once if the URL is unpinned or the rediscovered ID matches the requested ID. If a pinned ID differs, show the mismatch view. A failed rediscovery or a second conflict shows unavailable data and requests no further series during that page load.

On established pages, pass the same expected source to every fragment request and verify response ownership before any swap. A success must identify the document's source. The refresh cycle checks metadata once through the existing banner refresh path so a view with no panels can recover or detect a switch. Range, fetched zoom, and series updates also detect conflicts through their pinned point requests. When the page has yet to establish a source, the next applicable network action checks discovery and asks for a fresh document once it succeeds. Use the existing agent timeout and request cancellation. Do not add an interval alongside the existing cadence.

A validated different descriptor, or an agent 409 with exactly one syntactically valid differing current ID in `Yama-Source-ID`, confirms a conflict. The 409 is sufficient to freeze the prior context immediately. Only subsequent discovery can establish the destination and its human-readable label. The web server forwards a source conflict to the browser with the same status and header. A malformed conflict response is an ordinary provenance error.

On conflict, clear or hide all old chart bodies, legends, tooltips, and freshness information together. Invalidate local snapshots and cancel gestures and old requests. A document-level transition guard blocks late fragments even if abort loses the race. Local zoom snapshots carry and check the source ID as well as panel and coverage. A full document navigation establishes the new context. If discovery fails, show the unavailable state. If the agent has returned to A by then, render A only from newly verified responses. Ordinary refresh stays in place.

### D6. Carry verified identity in links and handle source switches explicitly

The URL selector is `source=<id>`. On a successful unpinned page, write the verified source to the displayed URL without adding a history entry. Record live-follow behavior only in the running document. Native chart links include the verified source and existing view parameters before scripts run. History edits preserve the selector. Reloading, opening a copied link, or moving Back or Forward with a source-bound URL opens a pinned view. A document restored from the browser's back/forward cache reloads against its current URL and follows the same pinned behavior. Each of these cases validates the explicit source before fetching observations.

- A live document follows a verified switch automatically on its next network action. Replace the page URL, removing the old selector for one fresh discovery. Use a one-time notice flag to show **Metrics source changed** after loading the replacement. The flag conveys no provenance and is removed from subsequent shareable URLs.
- An explicitly opened source-bound page shows a mismatch message and a **Use current source** link. It fetches no measurements under the incorrect binding. The action removes the selector and preserves the range, series selection, cadence, and compact preference. Subsequent discovery determines the source. A link to an older source does not open archived history.
- A malformed or repeated selector yields an explicit invalid view and the same recovery link. A source-less entry from before the feature discovers the current source.

Paused views perform no periodic source discovery. A browser can still zoom locally using its verified displayed source while paused. The next network interaction revalidates it. A mismatch suspends old data requests and local chart operations while the handoff is in progress. Source-bound pages opened in another tab establish their context independently.

## Risks / Trade-offs

- The configured tuple can refer to a different machine after failover or DNS changes. This version identifies the configured target and documents that boundary.
- Point arrays remain compatible while their scope narrows. Empty results for another source or unassigned legacy data are expected.
- A second source change can race the first reload. Every new document resolves and pins a source before requesting data. Tests hold and release conflicting responses across transitions.
- Source context adds a small discovery request. Share initial discovery across panels, reuse existing refresh cadence, and keep requests bounded.

## Migration Plan

1. Stop the old processes and back up the data directory using the deployment's normal backup procedure.
2. Start the new agent on the existing directory. It registers the current source and writes to the new namespace. Legacy keys require no rewrite. A failure before registration completes prevents collection and API startup.
3. Start the new Web UI against the upgraded agent. Verify the header and inspect a period that includes data from a previous source. Only attributed observations from the selected current source should appear.
4. For rollback to the prior pair, restore the pre-upgrade backup into a separate data directory and keep the upgraded directory for recovery. The prior API provides no source guarantees or access to the new history. A new Web UI paired with a prior agent visibly lacks verified provenance.

## Open Questions

The operator authorized Apply with the live following policy, explicit switch for saved links, and three header labels described above. Deployment testing remains the operator review step.
