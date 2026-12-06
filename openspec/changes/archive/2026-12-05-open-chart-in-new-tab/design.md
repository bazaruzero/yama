## Context

The existing server resolves global ranges, panel overrides and visible series before rendering. Its page template already supplies all investigation controls; its application script updates history at five state-changing paths. Panel headers persist while their bodies refresh, so a link generated only on initial render would become stale after local zoom or selection changes.

The operator approved the short design in `brainstorm.md`. UI-04 stays on `ui-enhancements-p2` and stops for review after apply.

## Goals / Non-Goals

**Goals:** Native new-tab and copied links, exact self-contained state, only one queried/rendered panel, larger responsive chart, independent tab controls and existing interactions.

**Non-Goals:** A second renderer or control implementation, cross-tab messaging, runtime dependencies, agent/API/config/storage changes, or unrelated refactoring.

## Decisions

### D1. Query-addressed focused view

Add `GET /chart?panel=<configured name>`. Query identity handles arbitrary configured names without path-segment normalization. Require exactly one nonempty identifier; reject missing or ambiguous identifiers with 400 and unknown names with 404 before agent I/O. Normal requests render one full page. HTMX requests return that panel's existing body fragment through the same endpoint, so focused-page refreshes also remain query-addressed.

Extract the current dashboard assembly into `renderDashboard(w, r, graphs, singleChart)` and reuse it for the root graph list and the selected one-element list. Reuse `fetchPanel`, `dashboardRange`, `visibleSeries`, cadence handling and the existing error/no-data states. In focused mode the body refresh URL uses `/chart` and the page's query, while root-page panels retain their current endpoint.

### D2. Self-contained links without another range parser

`chartViewURL(name, q)` keeps the panel identifier, global `range`/`from`/`to`/`refresh`, and that panel's `range`/`from`/`to`/`series`/`zoomBack` fields. Preserve repeated values and original timestamp strings so existing fallback and precision rules remain authoritative. Exclude unrelated panel state. Generate the initial anchor on the server.

JavaScript builds the same field projection from the current URL and panel identity. It discards pairs that Go ignores because of literal semicolons or invalid percent escapes, and copies accepted values in their raw form. History writes serialize the fields edited by the current control and retain the other accepted pairs as written. A private history-writing helper preserves the existing push-versus-replace semantics and updates all chart links after applied state changes. Unsubmitted calendar drafts do not update the range. No link update requires a request, and copied links are correct before activation.

### D3. Shared presentation and controls

Use the same page with a focused-view flag, a chart-specific browser title and a one-column grid. Each panel gets an icon-only native anchor immediately after Reset, with the same button chrome, an outward-arrow/new-tab SVG symbol, a descriptive accessible name and tooltip, `_blank` and `noopener`. Group Reset and the icon so wrapping does not separate them. No `window.open`, opener access or client storage is needed. Preserve current calendar, cadence, series, zoom, focus, history and Reset behavior. Recover the exact configured identity from the server-encoded anchor before state handling, avoiding HTML line-ending normalization.

### D4. Adapt plot geometry to the focused viewport

The operator's 2026-12-05 review replaces uniform 800-by-260 SVG scaling with viewport-aware presentation. A focused-page flex layout reserves space for headers, controls and the visible legend, then gives the plot the remaining area. Normal desktop views (including 1280x720 and 1920x900) show the complete chart and legend without page scrolling. Keep a usable minimum plot on unusually short screens or when expanded controls consume the viewport, allowing scrolling rather than clipping content.

Add an isolated embedded `chart-layout.js` adapter; do not change the Go or local-data renderer. In focused mode only, retain original plot coordinates under a transformed plot group, set the SVG canvas to its measured CSS-pixel dimensions, and place axis/coverage text independently at a stable 13px screen font size. Recompute label positions and thin overlapping time ticks when necessary. Grid, paths, areas, hit targets and crosshair share one affine transform; existing non-scaling strokes retain their weight. Reuse the same adapter for fetched and locally zoomed SVGs, including dense responses without reusable sample arrays.

Reserve usable plot width before assigning the numeric-label gutter. If full decimal ticks would consume that space, use compact scientific display text on the focused axis while preserving the original values for accessible descriptions and retaining the exact samples, hover readings and summaries. Restore ordinary full labels when they fit again. A narrow layout must not silently retain a stale canvas/transform or reduce its plot below a usable drag width; the 320px regression reserves at least 96 CSS pixels for the plot.

Pointer conversion and drag-selection placement use the plot group's screen matrix when present, falling back to the existing SVG matrix on the dashboard. Observe the persistent focused panel body for available-space changes; refresh layout after localization and panel replacement as well. Reflow makes no metric requests or URL/history changes. Cancel a pending drag if resizing changes its coordinate system, preserving the existing request-resumption rule. Retain one bounded observer per focused page and no retained old SVG nodes.

## Risks / Trade-offs

- [Risk] Links lag behind local state. → Update at every existing history-write path and test copying after local zoom without a fetch.
- [Risk] Query reconstruction changes precision or invalid fallback. → Copy raw supported values and use the existing server resolvers; test duplicate values and fractional bounds.
- [Risk] Shared page extraction affects the dashboard. → Preserve root behavior and run the existing calendar and zoom suites alongside focused-view tests.
- [Trade-off] Both existing range scopes remain visible in the focused view. → Preserve their familiar precedence rather than introducing a second control model.
- [Existing limitation] Numeric tick strings of 63 or more characters can exceed the unchanged renderers' fixed source canvas before adaptation. → The focused adapter requires valid original plot bounds; this cycle does not repair invalid source geometry. The reviewed tiny/large numeric regressions use valid source geometry. Record this boundary in verification for operator review.

## Migration Plan

No migration is required. Replace the embedded-asset web binary; rollback restores the preceding binary. Invalid direct links return request errors; agent failures retain existing degraded rendering. Existing request contexts and configured client timeouts bound all I/O. There are no new background workers or shutdown requirements.

## Open Questions

None. Template factoring and internal helper details remain implementation choices within the explicit interfaces in the plan.
