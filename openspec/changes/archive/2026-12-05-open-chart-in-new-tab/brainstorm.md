# UI-04: open a chart in a separate tab

Status: operator approved this short design with "go" on 2026-12-05. Continue through verified apply, then stop for operator review before archive or commit.

## Goal and existing context

An operator needs a larger view of one chart, continued investigation in an independent tab, and a link a colleague can open without the source dashboard. The UI-04 intent requires the panel's effective rolling or fixed range and selected series to survive opening, sharing, reload and refresh.

The existing frontend already resolves dashboard ranges, panel overrides and series selections, renders individual panel fragments, and supports calendars, cadence, zoom and Reset. UI-02 and UI-03 are committed as `838e576` and `6a38060`. This enhancement stays on `ui-enhancements-p2` and gets its own single final commit only after apply and operator review.

## Approach

Reuse the existing page template, panel renderer and JavaScript with a single selected panel and a one-column layout. A separate renderer or independent set of controls would duplicate the existing range, precision and interaction behavior. On 2026-12-05 the operator requested an icon beside Reset and viewport-aware chart sizing after inspecting the initial implementation. These concrete presentation requirements replace uniform scaling of the existing SVG.

Use a focused-view layout adapter for the existing SVG: fit the plot to the available width and height, position its axis labels separately at a stable screen font size, and retain non-scaling strokes. This preserves the rendered paths, samples and hit targets without another renderer or requests on resize. Uniform SVG scaling caused the reported oversized labels and page overflow; shrinking the entire chart would also shrink its text and waste the available width. The adapter is an implementation choice made to satisfy the operator's requested result.

Use a self-contained frontend URL such as `/chart?panel=<name>&...`. A query identifier safely represents configured names containing spaces, Unicode or path punctuation. The page and its panel refreshes remain addressable without relying on the source tab. The new endpoint uses the existing range/series resolvers and panel-body renderer and fetches only the selected graph's visible series. Missing or ambiguous identifiers return a client error; an unknown panel returns 404 without agent queries. Existing backend-unreachable and no-data states remain available.

This is a small focused extension. Helper names, template factoring and exact CSS selectors remain implementation choices within these decisions.

## User-visible behavior

- Each panel has an icon-only native link immediately to the right of Reset, styled like the adjacent button. Use a recognizable outward-arrow/new-tab symbol, an accessible name and tooltip indicating the panel and new tab, `target="_blank"` and `rel="noopener"`. Retain keyboard activation, normal browser context menus and copying the link.
- Opening renders only that chart in the remaining viewport width and height, including the visible legend without vertical scrolling on ordinary desktop screens. Axis text remains readable rather than scaling with chart width. The browser tab title identifies the chart. Retain the existing Dashboard range and Panel range controls and their precedence, along with the calendar, cadence, manual refresh, legend, zoom and Reset. When an unusually short viewport or expanded controls cannot accommodate a usable plot, allow accessible page scrolling rather than clipping controls or labels. No new chart renderer or browser fullscreen mode is needed.
- The link carries the dashboard range context, that panel's override, visible series, refresh cadence and zoom-reset state. Omit unrelated panels' parameters. A dashboard 3h selection with a panel 15m override therefore opens a rolling 15m view; an inheriting panel opens rolling 3h. Existing invalid-selection fallback rules apply unchanged.
- Preserve fixed RFC 3339 bounds exactly, including fractions, without converting them through JavaScript dates. A zoomed single-series link reproduces those instants and that series after reload; refresh retains the fixed bounds. Rolling presets stay rolling and are evaluated when the new page requests data.
- Update link addresses after every applied range, zoom, Reset, visibility or cadence change, including local zooms with no fetch. Editing an unapplied calendar draft does not change its applied range link. Copying the link must work without first clicking it. The initial server-rendered link must also be usable before JavaScript runs.
- The standalone page changes only its own URL and controls. The original tab retains its panels and selections, with its own existing polling cadence. There is no opener manipulation, shared client state or cross-tab synchronization.

## Scope and verification

Scope is `yama-web`, the existing `web-dashboard` capability, tests and README. Keep the current agent API, configuration, CLI, storage and embedded-asset policy. No new runtime dependency or unrelated performance refactor is included.

Use one coherent implementation task with TDD and the required independent reviews. Table-driven HTTP tests cover the focused page/fragment, state links, exact effective request bounds, selected-series-only queries, encoded names, invalid identifiers and error states. Real-browser checks cover a genuine new tab, copied links before activation, link updates after local zoom/selection, reload and fixed refresh, full-width layout, range changes and original-tab isolation. Run relevant existing calendar and local-zoom regressions where the shared code changes. Stop after verified apply for operator review; archive and commit await later authorization.
