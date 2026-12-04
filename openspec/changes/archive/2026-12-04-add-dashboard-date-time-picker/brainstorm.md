# UI-02 decision record

An operator needs to inspect an incident whose beginning and end are known in local calendar time. The dashboard already supports rolling presets, fixed RFC 3339 URL bounds, panel overrides, history, and browser-local chart labels. The missing capability is an accessible way to enter both fixed bounds together.

The user requested the full OpenSpec and Superpowers TDD pipeline for four enhancements in numerical order. UI-02 is the first enhancement. All work stays on `ui-enhancements-p2`. Each enhancement is delivered after apply for operator review; archiving and its single final commit happen only after the user authorizes them. These instructions override workflow defaults that require intermediate commits, a new worktree branch, a planning-only stop, or automatic archive. The attached intents provide requirements; their requests to prepare proposals do not replace the user's implementation request.

## Approach and operator choice

Native browser date/time controls keep the calendar familiar, support seconds, and fit the existing embedded-assets dashboard without a new dependency. A custom calendar offers more styling control but adds substantial keyboard and accessibility behavior. Automatically selecting the earlier of two repeated local times is simpler but can hide an hour's difference during an incident investigation.

The user selected the recommended approach on 2026-12-03: native date/time inputs; reject nonexistent local times; require an explicit choice between clearly labeled UTC offsets when a local time occurs twice.

## Design decisions

- Keep the rolling preset selector and add an expandable absolute-period form beside it. Its two labeled `datetime-local` controls support seconds and share one Apply action. Display the browser's IANA timezone beside the controls. A fixed URL opens and populates the form in the viewing browser's local time.
- Editing the draft changes no chart or URL. Apply validates both fields together, resolves each local time in the browser's timezone, and requires the end instant to be later than the start instant. Validation messages appear beside the form, with invalid controls identified accessibly.
- A local time with no matching instant is invalid. A local time with multiple matching instants requires a per-bound occurrence selector, showing each occurrence's UTC offset and UTC instant. No occurrence is silently selected. Existing URL bounds identify their occurrence on reload.
- An unchanged fixed bound keeps its original instant and fractional precision from the URL, even though the input edits whole seconds. An edited bound has one-second precision. This preserves shared and zoomed periods when opening the form in another timezone.
- Apply writes the existing `from` and `to` URL parameters, removes only the dashboard's `range`, creates one history entry, and immediately redraws only inheriting panels. Panel overrides, series selections, zoom reset state, refresh cadence, and unrelated query parameters remain intact.
- The existing server range parser and request path remain authoritative. Automatic and manual refresh reuse the fixed URL bounds; selecting a relative preset removes the global fixed bounds and restores rolling behavior. Back uses the existing reload-based history restoration.
- Use Go HTTP integration tests for template controls and agent request bounds, plus an executable browser regression test against the real dashboard and a local agent fixture. Exercise Moscow, UTC, Kolkata, New York daylight saving gaps and overlaps, reload, Back, polling, and panel overrides. Browser tooling is development-only.

Implementation details such as helper names and responsive spacing remain the implementer's responsibility. No agent, API, configuration, storage, or chart-rendering behavior changes are needed.

## Operator review revision on 2026-12-04

> These paragraphs record review decisions in order. Later visibility and refresh refinements supersede earlier entry-point details. In the current behavior, opening selects Custom period as the editing mode while preserving the applied time range. If polling was enabled, only the cadence becomes `refresh=off` in the current history entry; if already Off, the URL remains unchanged.

The operator accepted the calendar behavior and asked to move its entry point. **Custom period** belongs in **Dashboard range** immediately below **Last 24h**. Choosing it opens the existing form while keeping the applied picker value, charts, URL, and history. **Apply** continues to apply the chosen bounds. The panel range menus keep their existing choices.

The operator also asked that switching to a standard dashboard preset, such as **Last 1m**, hide the calendar. Choosing **Custom period** again reopens the same draft. The menu shows **Custom period** while editing so the operator can choose the already applied preset to dismiss the calendar without a chart redraw.

The operator asked that choosing **Custom period** set **Auto-refresh** to **Off** and stop polling. That menu action updates the cadence in the current history entry while preserving the chart range. Apply and standard presets leave the cadence as selected. **Refresh now** and explicit cadence choices remain available. Fixed links still use their existing cadence on load.
