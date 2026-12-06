## Context

`internal/web/server/ranges.go` already validates fixed RFC 3339 pairs and rolling presets. `app.js` updates query parameters and browser history, then refreshes only panels affected by a range change. Panel requests read the current dashboard URL, and Back restores state by reloading. Browser-local axis and tooltip formatting is already present. UI-02 adds calendar entry without a new request path.

## Goals / Non-Goals

**Goals:** Select two local dates and times to the second; show the browser timezone; apply atomically; make daylight saving gaps and repeated times explicit; preserve URL, history, refresh, panel overrides, and shared instants.

**Non-Goals:** Changing the agent, API, YAML, storage, chart rendering, panel-specific calendars, timezone selection, or the other three UI enhancements.

## Decisions

### Native date and time inputs

Put an enabled **Custom period** option immediately after **Last 24h** in **Dashboard range**. Selecting it opens the form and leaves **Custom period** selected while editing. It preserves the applied range and issues no request. The option stays available after applying a fixed period or choosing a rolling preset. Panel selectors keep their existing options.

Choosing **Custom period** also uses the existing Off cadence path. It cancels scheduled panel and banner polling and replaces the current history entry with `refresh=off`, preserving the range and all other URL parameters. Opening while already Off leaves that state in place. Apply and standard presets retain the current cadence. The operator can use **Refresh now** while paused or explicitly choose another cadence. Loading a fixed link still uses its URL-selected or configured cadence.

The **Custom period** form uses labeled `datetime-local` inputs with `step="1"`, an Apply button, browser timezone text, and nearby live validation feedback. Open and populate it when a valid fixed dashboard URL is loaded. Use the existing CSS tokens and responsive wrapping. Without JavaScript, existing server-rendered fixed links and preset fallback remain usable. Local time strings cannot be submitted as UTC.

The user selected native inputs over a custom calendar. Native controls avoid another dependency and retain familiar keyboard and calendar interaction. A permanently expanded form would take substantial header space; expansion keeps the existing dashboard compact.

### Resolve local calendar times before applying

Validate actual calendar fields instead of accepting JavaScript Date normalization. Find instants that round-trip to each local input in the browser timezone. Zero matching instants produces an inline error naming the bound and timezone. More than one requires an explicit occurrence selector beside that bound, listing the UTC offset and UTC instant; do not preselect an occurrence. Changing the bound clears a previous occurrence choice. This must also handle non-hour transitions and non-whole-hour offsets.

For example, New York `2026-03-08 02:30:00` is invalid. New York `2026-11-01 01:30:00` offers `UTC-04:00` (`05:30:00Z`) and `UTC-05:00` (`06:30:00Z`). Their UTC ordering determines start/end validation. The user explicitly selected rejection of gaps and explicit occurrence choice over silently choosing the earlier instant.

Keep the draft tied to the browser's IANA timezone at page load. Check it before updating or reusing either bound's candidates and before applying the form. If the timezone changes, show the current timezone and ask the operator to reload and review both times. Preserve the applied period and keep Apply blocked until reload, including when the original timezone returns. Comparing IANA zone identifiers lets normal daylight saving offset changes remain part of a valid period.

When loading a valid fixed URL, pass the server's parsed UTC bounds to the form and identify each occurrence from the instant. If the displayed local fields and occurrence remain unchanged, reuse that bound, including fractional seconds. Editing produces a whole-second bound. This avoids losing precision when opening and reapplying a shared or zoomed range. Check the existing UTC timestamp and duration limits before applying so the server can use the resulting bounds directly.

### One atomic URL transition

After both instants resolve and `to > from`, remove the dashboard's `range`, set global `from` and `to` as RFC 3339 UTC instants, update the dashboard selector to its fixed-period state, push one history entry, and redraw inheriting panels using the existing range-change path. Preserve all panel-prefixed parameters, series selections, refresh settings, and unrelated fields. An invalid draft performs none of these actions and issues no request.

Use the existing `redrawPanel` and gesture cancellation behavior so an in-flight inherited-panel drag cannot commit a stale range after Apply. Panels with overrides keep their selections and content. Selecting a rolling preset clears global fixed bounds, restores rolling refresh, and hides the calendar. If the preset is already applied, close the form without adding history or redrawing. Reopen **Custom period** to continue editing the same draft. The URL always describes the applied selection.

### Verification at real boundaries

Use table-driven Go HTTP tests in `internal/web/server` to check rendered form semantics and actual server-to-agent bounds. Add an executable browser regression under `internal/web/server/testdata/` that runs the real `yama-web` binary with a local agent fixture and records its requests. Assert submitted bounds, absence of invalid-draft requests, fixed polling, relative reversion, panel overrides, preserved series, shared-link timezone conversion, reload, Back, and daylight saving resolution. Exercise timezone changes on the same page and verify that reloading allows both bounds to resolve in the new timezone. Browser tooling is only needed for development. The shipped dashboard runs from the static Go binary with embedded assets.

## Risks / Trade-offs

- [Risk] Native controls differ visually between browsers. Mitigation: use semantic labels, explicit seconds, existing tokens, and responsive visual checks.
- [Risk] Date construction silently shifts nonexistent times or chooses an overlap occurrence. Mitigation: round-trip validation and explicit candidate selection, covered by gap, one-hour overlap, and half-hour overlap tests.
- [Risk] Form state diverges from applied URL state. Mitigation: keep drafts separate and synchronize the applied picker only on successful changes or reload.
- [Risk] Editing whole seconds truncates a shared subsecond range. Mitigation: retain unchanged original instants and test nanosecond URL bounds.
- [Trade-off] Occurrence selection adds one action during an overlap. This is deliberate so an operator sees which instant is chosen.

## Migration Plan

Rebuild and deploy `yama-web` with the embedded assets. No configuration or agent migration is required. Rollback restores the previous binary; existing fixed links remain compatible. Deliver the uncommitted apply result for operator review. After explicit authorization, finish verification and retrospective, sync and archive the change, and include the complete UI-02 cycle in one commit on `ui-enhancements-p2`.

## Open Questions

None blocking. Native controls and the daylight saving policy were selected by the user. Minor layout and helper organization remain implementation choices within this design.
