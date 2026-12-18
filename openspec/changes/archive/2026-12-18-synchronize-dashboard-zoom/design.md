## Context

The browser already maps a mouse drag to two precise UTC instants. Go
resolves dashboard and panel choices and renders links before scripting.
The browser keeps those links current, issues same-origin requests and
can render verified original samples without a request. A category may
have cached results but no visible chart. A table may have no chart at all.

## Goals / Non-Goals

Compare all metrics in one agent dashboard at identical instants, including
after reopening sections or sharing the URL. Preserve independent tabs and
existing polling, source and data contracts. Exclude new modes, dependencies,
chart gestures and agent changes.

## Decisions

### One reversible selection

The maintainer chose one temporary window over rewriting and backing up
every panel. Use a validated, increasing RFC3339 pair `zoom.from` and
`zoom.to` with the normal duration limit. Ignore incomplete, duplicate,
conflicting or invalid selections. Keep the underlying `range` or
`from` and `to`, all `p.*` choices and unrelated fields intact.
Resolve the window ahead of valid panel and dashboard selections on
dashboard entry and fragment requests. Preserve base choices in the
controls' metadata for restoration. Do not infer them from rendered axes.

Project the effective range into ordinary per-panel fixed fields for a
standalone link, with the prior panel choice as its local Reset target.
Keep the underlying dashboard fields for inheritance. Serve and update
links consistently even before a panel loads. No dashboard zoom state
is carried into another tab.

### One transition per action

Compute both instants once on valid release. Write one history entry,
update links, header and every picker, then render displayed panels.
A nested drag replaces just the pair. Reset removes it in one entry.
Changing to a preset, even the underlying one, or submitting a valid
calendar period also clears it, restoring overrides while applying the
new base. Opening or invalidating a draft leaves zoom in force and retains
the calendar's existing pause behavior. A drag alone keeps polling cadence.
Keep an open calendar visible so the chart stays under the pointer.
Do not open a closed calendar on drag. Seed the form from the active pair.
Editing only one bound preserves the other's exact instant. Another drag
replaces that temporary draft. On Reset restore the original calendar state.
When switching to a preset, retain the visible draft. If the calendar
stayed closed, keep the draft from before the first drag.

### Use each panel's own data

Attempt existing verified local rendering for each displayed chart with
its own filter, scale and series. Request the precise bounds when coverage
is insufficient. Fetch table snapshots through the selected end, leaving
history on demand and frozen at opening. Keep the table's scroll position
until the replacement snapshot arrives. Abort superseded requests and
exclude obsolete results. Invalidate hidden results for changed windows
without loading them. Preserve matching cached selections on ordinary
collapse and reopen. Handle source replacement through existing invalidation.

### Group the agent endpoint and its status

Render **Agent status** before **Metrics source** in each group. Move
the header and row cells together in the HTML so screen readers, keyboard
users and pages without scripts share the same order. Keep the existing
sort keys, the wider source column, the trailing navigation indicator
and the phone layout with the badge beside the agent name. An UP result
still identifies a valid reply from the agent API.

## Risks / Trade-offs

- Multiple visible requests can overlap. Keep independent panel failures,
  freshness and existing per-agent timeouts, request cancellation and shutdown.
  A failed load must not present an old interval as the new one.
- Calendar inputs show seconds. Keep original precision on every untouched
  bound. Check non-UTC displays and both rolling and fixed reset targets.
- The extra header control must fit narrow screens without hiding other actions.
  Keep Reset reachable on individual charts, including no-data results.

Startup validation stays unchanged. Neither binary adds diagnostics.
Use existing runtime errors and safe request observations for agent failures.
Cancellations remain outside incidents.

## Migration Plan

Replace `yama-web` and reload. No configuration, data or agent migration is
needed. Older frontends ignore the new pair and use the saved base choices.
Reset before sharing with an older frontend if those choices are intended.

## Open Questions

None. The maintainer requested development through apply followed by review.
