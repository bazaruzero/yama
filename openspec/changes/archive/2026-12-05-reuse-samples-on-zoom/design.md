## Context

The server fetches original observations for each panel's inclusive effective range, then renders SVG with at most 1,000 plotted points per series. Summaries use all observations. The browser currently receives geometry and formatted hover values rather than an explicit guarantee of original-sample coverage; every accepted drag therefore fetches again. UI-02's calendar, cadence, history, and override behavior must continue working.

The operator approved the design in `brainstorm.md` and selected fresh data on Reset. The full workflow is authorized through apply; the operator must review the implementation before its one final archive/commit cycle. Work stays on `ui-enhancements-p2`.

## Goals / Non-Goals

**Goals:** Local zoom with zero induced requests when every visible series is complete; equivalent chart readings, scale, summaries and hover; exact inclusive instants; safe fallback; unchanged URL/history and freshness semantics; fresh Reset and normal refresh.

**Non-Goals:** A multi-range or persistent cache, extra requests for hidden series, new UI controls, agent/API/config/storage/CLI changes, new runtime dependencies, or a chart redesign.

## Decisions

### D1. Explicit original-sample coverage in successful panel responses

Add `chart.ZoomSnapshot(series []Series, opts Options) ([]byte, error)` in `internal/web/chart/zoom.go`. Version 1 metadata contains `panel`, UTC `from`/`to`, `maxPoints`, and configured `series`. Each series retains its configured `index`, `name`, `hidden` state, `complete` flag, and original `points` when complete. Each point has `timestamp` and numeric `value`.

Use the existing clip logic and `maxPlottedPoints` constant. A visible series with at most that many original clipped samples is complete, including an empty list. Larger series and unfetched hidden series are incomplete and omit their raw arrays. Completeness covers the entire successful request interval, independently of the first/last returned observation. No interval is inferred or combined.

The server adds safely JSON-marshaled inert `script.zoom-data[type="application/json"]` metadata inside the successful panel root. Encoding escapes markup-sensitive content; no user-controlled text becomes executable code. Metadata serialization failure is logged with panel context and omits the optimization payload, preserving normal rendering. Existing fetch failures keep the error state and supply no reusable snapshot. No startup validation changes are needed.

### D2. One source response per panel

The browser validates metadata on initial HTML and server fragment replacement and stores a normalized snapshot in a WeakMap keyed by the panel body. A local redraw retains that source response. A later server response replaces it; an error or invalid response clears eligibility. This bounds retained data to one response per panel and at most the existing sample budget per complete series. It introduces no worker, timer, persistent storage, or shutdown work.

Validate version, panel identity, bounds, configured order and unique names, booleans, point budget, finite values, sample order and containment. A requested visible series must be covered and complete. Missing, malformed, partial, mismatched, or unsupported metadata falls back to the existing panel request. The server remains authoritative for configuration and coverage; the browser never infers completeness from SVG points.

### D3. Local SVG with server-renderer agreement checks

Add an embedded `assets/zoom.js` helper, loaded before `app.js`. Its narrow `window.YamaZoom` interface reads a panel snapshot and prepares a detached panel root for selected bounds and visible names. Pass the existing `epochNanos` parser to preserve exact timestamp arithmetic rather than maintaining a second URL parser. `app.js` owns cache lifecycle, URL changes, and the final swap.

Filter original observations inclusively. Reproduce current scale normalization, headroom, tick selection, paths, palette positions, raw-value summaries, compensated mean and rounding away from zero, accessible hit areas, and no-data rendering. Keep original timestamps, using nanosecond comparisons and relative differences for projection. The existing helpers localize ticks and display hover information after replacement. Prepare the result before replacing live content; an unsupported or failed local attempt returns to the existing fetch path.

Compare local output with server-rendered output for the same fixture observations and bounds. Require matching readings, summaries, ticks, geometry at the existing coordinate precision, and interactions; whitespace and attribute order are irrelevant. Reusing formatted hover strings or stretching existing SVG would lose original precision and is rejected. A new chart library or downloading every dense raw array would exceed scope.

### D4. Preserve range, refresh, and gesture contracts

Keep `applyZoom`'s URL bounds, `zoomBack`, fixed picker state, and single history entry. After updating that state, attempt a local redraw, otherwise call `redrawPanel`. Resolve visible names with the existing URL selection rules. Preserve other panels, selections, calendar drafts, cadence, and unrelated fields. Retain the current gesture threshold, cancellation and request-abort handling; stale responses must not overwrite local zooms.

Local replacement retains the source `data-updated-at` and existing last-success state, and does not synthesize a fetch event. Restore localization and hover using existing private helpers. Reset always requests the restored range, with rolling bounds recalculated at request time. Manual and scheduled refresh continue requesting the selected fixed bounds and install a new snapshot on success. Entering Custom period still pauses polling.

## Risks / Trade-offs

- [Risk] JavaScript rendering can diverge from Go numeric or geometry rules. → Test local/server agreement, including negative halves, large decimal readings, flat/extreme values, duplicate timestamps, and non-UTC display; use conservative fallback on unsupported input.
- [Risk] Decimated or empty observations can be mistaken for complete coverage. → Use explicit request bounds and per-series completeness; test 1,000/1,001 samples, mixed visible series, gaps and empty covered intervals.
- [Risk] An interrupted response can overwrite a newer local view. → Keep the existing abort/gesture lifecycle and test a delayed in-flight response through actual browser requests.
- [Trade-off] Successful eligible responses carry bounded original samples in addition to SVG. → Raw arrays are limited by the existing per-series drawing budget; dense responses do not duplicate full raw data.
- [Trade-off] Go and browser SVG rules have two implementations. → Keep the helper focused and enforce agreement at the response boundary rather than replacing the existing server renderer.

## Migration Plan

Replace the `yama-web` binary with its embedded assets. No configuration or data migration is required. New JavaScript falls back to normal fetch behavior when coverage metadata is absent. Rollback restores the preceding binary. Verify Go checks/builds, coverage serialization, both browser suites, OpenSpec validation, and independent review before the operator apply handoff.

## Open Questions

None. Helper-internal names, DOM construction details, and test fixture organization remain implementation choices within the interfaces and behavior above.
