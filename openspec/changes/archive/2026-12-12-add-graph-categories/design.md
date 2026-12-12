## Context

The root handler and standalone chart share source discovery, graph metadata and rendering. Today a successful discovery fetches all initial panels. The browser also walks every panel on each tick and range change. The deployment header, pinned links, per-graph settings and source verification must work before any history is loaded.

## Goals / Non-Goals

Render an ordered, accessible list with zero initial history reads. Use existing panel requests and preserve valid results in the loaded document. Leave collection, storage, API, chart algorithms and standalone loading intact. Avoid a second state store or persisted expansion.

## Decisions

### Configuration and order

After graph name validation, read an optional string node using the existing strict loader. Trim surrounding whitespace. An empty value expressed as a string or an omitted field selects the fallback. Reject non-string values including explicit null with the graph file, graph and field in the error. Compare normalized strings case-sensitively. Merge literal Default with the fallback. Group by first occurrence using a slice and index lookup, with Default first when populated. Preserve a unique original index for description IDs across groups.

### Page and accessibility

Separate per-graph metadata from history retrieval. Discover the source as before, retain validated chart links and range overrides and render empty dashboard bodies. Only standalone chart documents and requested fragments need history. Keep failures local and preserve source mismatch handling. A native closed `details.category` and `summary` for each group allow pointer, touch, keyboard and script-free access to the existing graph links. Without scripting the links lead to server-rendered charts with summaries. Use a shared chart template with one grid inside each category. Match approved A with full-width rounded rows, a left chevron, warm active tint and a slim left accent. Keep the narrow breakpoint. Bump embedded CSS and script URLs.

### On-demand work

Use the same htmx panel route and URL state as refresh. Reconcile native toggles, bulk actions and pending work without issuing two requests for one opening. The single bulk button reflects actual open states. Account for summaries opened while scripts were loading. Reuse a completed panel in place across collapse, including local interactions and its latest successful timestamp. A new effective selection invalidates that history. Keep per-panel overrides independent. If a request is interrupted before the first usable response, the next open can retry. Cancel or discard obsolete work, including hidden range changes. Release any active gestures and transient overlays. Keep the existing source checks on network responses, clear old source content on conflict and never cache across documents. Work remains governed by request cancellation and existing agent timeouts.

### Refresh and status

Compute refresh targets and the oldest successful time from currently open panels. No open category means no panel timestamp. A missing first result must not be represented as a successful update. The banner continues to probe the source at the selected cadence even if every category is closed. Off still stops all polling. A later reload starts closed including source and history navigation.

## Risks / Trade-offs

Retained panels use memory proportional to the graphs visited. The maximum remains comparable to showing all charts. Reopening may show older readings, by choice. Keep the timestamp honest until refresh. Long category names need wrapping. Rework eager-render assertions to check the shell and the real first fetch separately, including hidden, offline and interrupted cases.

## Migration Plan

Restart the upgraded web binary and reload tabs. Existing graphs appear under Default. Optional category fields can be added gradually. Remove those keys before rolling back to a web version whose strict parser predates them.

## Open Questions

None for Apply. Operator review precedes archive and the single commit.
