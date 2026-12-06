## Context

The operator approved the revised UI-05 short design on 2026-12-06: a default-off per-panel compact-label button with URL persistence. During manual review, the operator chose inward arrows, requested a square button and replaced the checkmark with the existing orange active styling. The earlier configuration/unit intent is superseded. Both Go and browser local zoom generate ticks; the focused adapter currently derives numeric meaning from label text. Existing range, series, cadence and new-tab state already travel in frontend URLs.

## Goals / Non-Goals

**Goals:** Instant independent toggles, reproducible URL state, readable/distinct compact ticks, exact underlying values, and correct fetched/local/focused behavior.

**Non-Goals:** YAML changes, unit captions/conversions, agent/API/storage/CLI changes, a new chart library, shared browser storage, new runtime dependencies or changing coverage/summary arithmetic.

## Decisions

### D1. Panel view state and native controls

Add a square inward-arrow icon toggle before the existing Reset/new-tab pair. The operator chose option A from the visual comparison to replace the initially proposed `1K` caption. Preserve Reset/new-tab adjacency. Center the icon and use the existing orange active styling when pressed; do not include a checkmark or reserve space for one. Keep inactive hover visually distinct from the active state. Retain an English name/tooltip, accessible pressed state, visible focus and keyboard operation. Keep it outside the swapped body and available for error/no-data panels.

Enable only for exactly one `p.<name>.compact=1` value; missing, invalid or duplicate values mean Off. Turning Off removes the key. Use the existing history-writing helper with a push for the user action and preserve every other field. Server/client link projection includes the selected panel's compact key. New URLs remain Off; reload, history and new chart tabs restore their URL's choice without cross-tab synchronization. The operator chose this over tab-only transient state.

### D2. One formatting contract for Go and JavaScript

Format captions only. Magnitudes below 1000 use existing full decimals; zero is `0`, and negatives keep their sign. Use K/M/B/T at powers 10^3/10^6/10^9/10^12. At 10^15 and above use round-trip scientific text with lowercase `e`, no positive exponent sign or redundant exponent zeroes.

Begin with two fractional digits after scaling, round magnitude halves away from zero, restore the sign, trim trailing zeroes and promote when rounding reaches 1000. Increase common precision across a tick set through fifteen fractional digits until distinct numeric ticks have distinct captions. If needed, fall back to round-trip full decimals below 10^15 and canonical scientific text above it. Keep duplicate numeric ticks duplicate rather than manufacturing differences. Examples include 1125 → 1.13K, -1125 → -1.13K, 999995 → 1M at initial precision, and neighboring 1000000/1000001 → 1M/1.000001M.

A pure Go helper and one embedded browser helper use shared test vectors. Existing full-mode strings, tooltip precision, legends, mean rounding, decimation, domains and original sample coordinates remain unchanged. Compute the original SVG gutter from the existing full labels in both modes, so a toggle does not require reconstructing data paths. The focused adapter may reflow its presentation as it already does.

### D3. Separate numbers from captions

Emit `data-value` on numeric tick text with its original full decimal value and `data-compact` on the SVG. Render the initial server response for the URL's mode. The browser formatter updates captions from raw metadata and exposes exact values to accessibility when abbreviating. The focused layout reads raw metadata and regenerates the preferred caption for the SVG's current mode before measuring; its existing scientific fit fallback still operates on original numbers. A resize must not restore the wrong mode or parse `12K` numerically.

### D4. Redraw and response ownership

Toggle the current SVG without any metric request, then reflow and restore hover. Cancel a held drag before changing its coordinate frame, preserving the existing interrupted-request recovery rule. Preserve focus on the persistent button. Do not change cadence, range, series, paths, sample metadata or legend values.

After every initial, fetched or local rendering, apply the mode from the current page URL before localization/layout/hover restoration. This also handles a response started before a toggle. Pass current mode to the local renderer as an optional argument; keep source snapshot format, completeness and lifetime unchanged. Dense charts need no reusable raw arrays for caption updates. Error recovery uses the retained URL state.

## Risks / Trade-offs

- [Risk] Go/JavaScript rounding or suffix boundaries differ. → Shared exact vectors, direct renderer assertions and real browser comparisons.
- [Risk] Captions become the data source. → Explicit raw tick metadata, unchanged geometry and exact tooltip/legend checks.
- [Risk] Pending responses or resize undo the choice. → Reapply current URL state at one restoration hook; exercise both request timings and local/fetched redraws.
- [Risk] Tiny/large labels consume the focused plot. → Retain UI-04's width budget, scientific fallback and raw accessibility semantics in both modes.
- [Trade-off] Full-mode extremely long original labels retain the existing renderer limitations. → No unrelated renderer repair is included; the new state does not change the numeric domain.

## Migration Plan

No configuration or storage migration. Replace the embedded `yama-web` binary; rollback restores the previous binary. Old URLs default Off. Unknown query parameters were already ignored by the previous binary. All I/O, timeouts and shutdown behavior remain unchanged; formatting introduces no new requests or workers.

## Open Questions

None. The approved design and chosen URL persistence authorize apply through the existing full workflow, with operator testing before archive/commit.
