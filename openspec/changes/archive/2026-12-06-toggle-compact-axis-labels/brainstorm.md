# UI-05: per-chart compact-label toggle

Status: operator approved this revised short design on 2026-12-06. The operator replaced the initial configuration-based approach and explicitly chose URL persistence. Continue through verified apply, then stop for operator testing before archive or commit.

UI-04 is archived in commit `284535364f88a43e358d444897eacb483cedd5c9`. Work remains on `ui-enhancements-p2`. UI-05 stops after verified apply for operator testing, with one final commit only after separate acceptance.

## Operator decisions

- Keep the current display as the default.
- Add a per-chart button, styled like the UI-04 control, with orange active styling when compact Y-axis labels are active. The operator explicitly replaced the original checkmark with this color state during review.
- Do not add `compact_y_axis`, `unit`, `units` or any other field to `graphs.yaml`. Do not add a unit caption or unit conversion.
- Persist each chart's choice in its URL, including reloads and opening the selected chart in a separate tab. This choice was explicitly confirmed by the operator.

These instructions replace the conflicting configuration and unit requirements in the attached UI-05 intent. The affected capability is now `web-dashboard`; strict graph configuration remains unchanged.

## Controls and state

Use a small square inward-arrow icon button (operator-selected option A) before the existing Reset/new-tab pair, preserving the UI-04 control order. The operator selected this symbol after inspecting the initial `1K` caption; numeric formatting itself is unchanged. Center the arrows and use the existing orange styling only when active, without a checkmark or reserved space for one. Provide an English tooltip and accessible toggle name, keyboard operation and `aria-pressed`. Clicking again restores the current full-label display. Each panel, including a standalone panel, owns its own toggle.

Propose the per-panel query key `p.<graph name>.compact=1`. Absence means Off. Invalid or repeated values fall back to Off. Turning Off removes the key. Preserve exact graph names and existing raw-query compatibility. Shared links include only the chosen panel's setting; URL/history restoration reinstates the corresponding button state. No local-storage or cross-tab synchronization is needed.

The alternative was a temporary toggle that resets on reload. The operator chose the URL approach because it preserves an investigation's selected presentation and carries it into a new chart tab.

## Display-only behavior

The toggle changes Y-axis tick captions without fetching metrics, pausing cadence, changing the range or selection, or altering samples, axis domains, hover readings or legend calculations. It works even for dense charts without reusable local samples. No-data or error panels retain the toggle choice for the next successful response.

Tooltips keep existing full decimal precision, for example `12000.00` rather than `12K`. Legends retain decimal current/min/max values and the existing whole-number mean over the full selected period before decimation. Off retains current responsive behavior, including the already accepted standalone fit fallback for unusually long labels.

## Compact formatting proposal

Use decimal powers of 1,000: K, M, B and T. Below 1,000 retain decimal notation, including fractions; display zero as `0` and retain negative signs. At 10^15 and above, use scientific notation rather than an unbounded suffix caption.

Start with at most two fractional digits after scaling, trim trailing zeroes and round halves away from zero. Promote a suffix when rounding reaches 1,000. Increase precision across neighboring ticks when necessary to keep distinct values distinguishable, with a round-trip numeric fallback at the precision limit. Go and browser output must agree.

Examples: `1000 → 1K`, `12000 → 12K`, `-12000 → -12K`, `1250000 → 1.25M`, and `0.25 → 0.25`. Neighboring values `1000000` and `1000001` must not both become `1M`; use sufficient precision, such as `1M` and `1.000001M`.

## Reuse and verification

Use the existing Go and local-zoom renderers with one matching formatting contract. Preserve raw tick-value metadata separately from captions so the standalone adapter never parses `12K` as a number. Apply the current URL's mode after local or fetched redraws, including a response that began before the toggle changed. Presentation state must not invalidate original-sample coverage.

TDD covers two identical panels with only one toggled; current defaults and unchanged YAML rejection rules; on/off pressed state; zero, fractions, negatives and thresholds; distinct large neighboring ticks; no toggle requests; exact hover/legend values; local/fetched redraws; narrow standalone resize and drag; pending responses; and reload, history and copied/new-tab state. Retain existing calendar, zoom and chart-tab regressions. Verify the square icon and its orange active styling with the existing interaction checks and a disposable visual probe.

Follow the full OpenSpec/Superpowers pipeline, with English code/documentation, independent reviews and no intermediate commit. Proposal, structured design, delta specifications and implementation plan follow approval of this short design.
