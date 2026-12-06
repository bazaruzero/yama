# UI-03 design discussion: reuse loaded samples on zoom

Status: operator approved the design with "lets go" on 2026-12-04. Continue the full OpenSpec and TDD workflow through apply, then stop for the requested operator review.

## Intent and confirmed behavior

An operator investigating an incident should be able to zoom into data already held by the browser without waiting for the same samples to be fetched again. The result must have the same observations, scale, summaries, and hover information as rendering a fresh response for those bounds.

The UI-03 intent supplies the requirements. Its instruction to prepare a proposal does not narrow the user's explicit request for the complete OpenSpec and Superpowers TDD workflow. Work stays on `ui-enhancements-p2`. UI-02 was completed in commit `838e576`; this is a separate enhancement with its own later final commit. After apply, stop for operator review. Main-spec sync, retrospective, archive, and the single UI-03 commit require that later authorization. All code and documentation are English.

The operator chose **fresh** for Reset: restoring the original range must use the existing fetch path. A rolling range is evaluated again at request time. Reset must not silently restore the old snapshot. Manual and automatic refresh also continue to fetch.

## What the repository does today

- `internal/web/server/server.go` resolves inclusive effective panel bounds, fetches every visible metric through the existing agent client, and renders a successful chart or the usual no-data state. Any visible-series fetch failure gives the existing error state.
- `internal/web/chart/chart.go` clips samples to the effective window. Scale and summaries use all clipped samples. Drawing and hover targets use `decimate`, whose current limit is 1,000 points per series. The browser therefore cannot assume that the SVG contains every original reading.
- `internal/web/server/assets/app.js` writes the selected panel bounds and `zoomBack` into the URL, pushes history, and always requests a replacement panel. Reset restores the saved range and requests it. The existing drag lifecycle cancels interrupted requests and prevents replacement during a gesture.
- Successful responses carry `data-updated-at`. The dashboard derives freshness from successful panel fetches. A local redraw must keep this timestamp rather than claiming another fetch.
- The agent already returns original samples for the requested bounds. Its JSON, endpoints, configuration, and storage do not need to change.

## Approaches and trade-offs

The discussed choices were a current-response snapshot with fresh Reset, or retaining previous ranges to restore older snapshots without fetching. The operator selected fresh Reset. The proposed implementation therefore keeps at most one source response per panel and does not build a multi-range cache.

For zooming itself, the conservative approach matches the intent: the web response explicitly identifies complete coverage and supplies exact original samples only for series that were not reduced. Local rendering is permitted only when every visible series has complete coverage of the requested sub-period. Otherwise use the existing request path. Inferring completeness from the first and last plotted sample is rejected: gaps, empty periods, and decimation make that inference unsound. Sending every dense series to the browser solely to enable local zoom is also outside this change; the existing drawing budget remains useful.

The following implementation details are controller proposals, not additional operator requirements.

## Coverage and payload

Each successful initial page or panel-fragment response will include inert, safely serialized metadata for that panel: the resolved UTC request bounds, configured series identities and palette positions, visible selection, and per-series completeness. Complete series include every original clipped sample with its original RFC 3339 timestamp and numeric value. An empty complete series is represented explicitly by an empty sample list.

Completeness means that a successful agent response was obtained for the entire declared inclusive interval and every original sample in that interval is available to the browser. It does not mean there must be a reading at either boundary or at every second. The requested interval is the coverage proof, not the extent of the returned points.

A series whose original clipped count exceeds the existing 1,000-point drawing limit is marked incomplete for local reuse; its full raw array is not added to the page. Eligibility must share the renderer's budget definition, not copy a separate magic threshold. Hidden series have no coverage claim unless their original data was actually fetched; no extra hidden-series fetch is introduced. An unsuccessful response has no reusable snapshot.

Malformed, absent, unsupported, or inconsistent metadata is an optimization miss. The browser falls back to fetching rather than guessing, showing a new warning, or failing the chart. Validate bounds, series identity and selection, sample timestamps and finite values, complete-array size, and containment before using a snapshot. Serialization must preserve safe HTML embedding and handle names containing markup as data.

## Snapshot lifecycle and local eligibility

Keep the latest successful source response associated with its panel. Initial HTML and successful server fragment replacement install that snapshot. A local zoom retains the same source snapshot, allowing repeated zooms within its proven coverage without progressively discarding the outer samples. A later fetched response replaces it; an error response clears local eligibility. There is no merging of intervals and no persistence across reload or history navigation.

A local zoom is eligible only when the selected instants are increasing and contained in every currently visible series' complete interval, and the snapshot belongs to the panel and the relevant selection. Missing coverage for even one visible series causes the whole panel to fetch. Do not mix old and new responses or combine locally rendered series with fetched series. A selection change that cannot be verified against the snapshot uses the existing fetch path.

The retained raw-data bound is one response per panel, with at most the existing drawing limit of original points per complete series. Dense series contribute no new raw arrays. Replacing responses releases the previous snapshot; there is no timer, worker, or unbounded cache to shut down.

## Local rendering contract

For eligible zooms, filter original samples by the selected inclusive instants and rebuild the affected panel's SVG and legend locally. Recompute the vertical scale, peak headroom, time ticks, curves, gradients, configured colors, accessible sample targets, and summaries using the existing rendering rules. Preserve configured series identity and hidden controls. A fully covered sub-period with no readings shows the same no-data state as a server response.

The client renderer must use raw values, not the formatted hover strings or existing screen coordinates. Preserve exact timestamps and nanosecond boundary comparisons; do not round bounds to JavaScript milliseconds. Preserve the existing decimal presentation, mean rounding away from zero, compensated mean calculation, stable scale handling, and browser-local display of UTC sample instants. Hover remains tied to original observations rather than interpolated values.

The implementation will need a small browser rendering helper for the existing SVG format. Its behavioral agreement with the Go renderer must be checked against server-rendered results for identical fixture data and bounds. The builder may choose helper names and file organization; avoid unrelated chart redesign or a new chart library. Exact whitespace and attribute ordering are not an acceptance criterion; readings, summaries, tick values, projection, styling, and interaction are.

If a local renderer cannot safely handle a payload or value, treat that attempt as ineligible and fetch the panel. Prepare a valid detached result before replacing the live panel so a failed local attempt cannot leave a partial chart. Rendering has bounded input and synchronous work only; it adds no runtime network endpoint or service.

## URL, refresh, and gestures

Both local and fetched zooms keep the existing panel-only URL bounds, one history entry, fixed selection, and original `zoomBack` behavior. Other panels, series selection, dashboard range, calendar drafts, refresh cadence, and unrelated query fields stay intact. Reload and Back continue using the existing URL-driven restoration path.

Local redraws issue no requests and leave the last successful panel and dashboard fetch indicators unchanged. They must still localize ticks, restore hover safely, and support subsequent gestures. Reset always follows the existing request path using the original range selection. Manual and automatic refresh continue fetching the currently selected fixed bounds; successful fetched responses replace the snapshot and advance freshness normally. Entering Custom period still pauses polling as delivered in UI-02.

Retain the eight-pixel threshold, outside-plot cancellation, pointer cancellation, Escape, blur, and in-progress-request handling. Abort or supersede old requests using the existing lifecycle so a stale response cannot overwrite a successful local zoom. Polling remains skipped for the panel during its gesture. There must be no additional immediate request after a successful local redraw; later explicitly requested or scheduled refresh is still allowed.

## Scope and verification

Only `yama-web` and its tests and documentation change. Modify the existing `web-dashboard` capability, particularly Panel-local drag zoom; preserve all existing scenarios with the new local-versus-fetch behavior. No agent API, YAML, CLI, storage format, runtime dependency, external asset, or new user-facing control is required. No cache for unrelated ranges or cross-panel data is included.

TDD will cover coverage metadata in table-driven Go tests and observable behavior in real-browser tests against the web binary and a loopback agent fixture. Important cases are a five-minute selection from a complete hour with zero requests; scale, min/max/current/mean and original hover parity; empty covered periods; repeated local zoom; dense, partial, missing and malformed coverage fallback; mixed complete/incomplete visible series; exact boundary inclusion and timestamp precision; preserved URL/history and other panels; fresh Reset; manual/automatic refresh; and interrupted gestures and requests.

No-request checks must register observers before the gesture and use a fresh observation window. Compare local results against a separately fetched rendering only after the zero-request assertion has completed. Include large decimal values, negative half rounding, flat series, duplicate sample times, and non-UTC display in renderer agreement checks. Keep UI-02's existing browser suite passing.

Before the apply handoff, run Go lint/tests/builds, the Windows browser-test build, both relevant browser suites, OpenSpec validation, whitespace checks including new files, and independent review. Do not archive or commit UI-03 until the operator reviews the result and authorizes its final commit.

## Builder check

An independent read-only builder review on 2026-12-04 returned: "nothing important left". The operator subsequently approved the design. That review is a design check, not implementation verification; implementation, tests, and the apply review gate still follow.
