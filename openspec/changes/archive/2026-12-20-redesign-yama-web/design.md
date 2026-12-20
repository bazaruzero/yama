## Context

The maintainer approved this design on 19 December 2026, including
the shared Server State row highlight. Implement the two views as a
single change and stop after apply for review of the working UI.

The approved [visual decisions](brainstorm.md) cover Agents, the agent
dashboard and the existing focused chart and table tabs. A DBA managing
hundreds of agents should be able to locate one database, verify its
identity and inspect its readings with minimal vertical scrolling.
The pages are Go templates served by `internal/web/server`. Embedded
CSS, JavaScript and htmx enhance native navigation and replace panel
bodies. The prototype used synthetic data and is a visual reference.
Product routes, time handling, source verification and configured graphs
remain authoritative.

## Goals / Non-Goals

- Deliver Fleet in Copper, the simplified grouped directory, Inline
  context, Rows tables and the compact legend on one coherent surface.
- Preserve the distinction between API availability, database identity,
  display freshness, a table cutoff and each stored timestamp. Keep
  keyboard, touch, narrow layouts and native links usable.
- Exclude new endpoints, dependencies, theme controls, sidebars,
  collection changes, new diagnostics and changes to graph math or
  series colors. No comparison controls or sample data ship.

## Decisions

### 1. Share a compact heading and a small set of styles

Use the existing template set and `assets/app.css` for the common brand,
font, surfaces, focus and controls. Scope directory geometry to
`agents.css`. Use the approved A5 chart with a white upper band, copper
lower band and YAMA wordmark. The shared home link displays the embedded
101 × 26 SVG with the full project name as alternative text. Keep the
existing asset paths and refresh their version keys. The tab uses only
the chart on a graphite tile. Keep the neutral header actions distinct
from configured thresholds and series.

Use a centered picture in the repository heading with a dark-mode source
and a light fallback. Each version spells out Yet Another Monitoring
Agent beneath the name. Keep reusable exports under `logo/` and embed
only the two files served by the dashboard.

| Element | Reference at default desktop text size |
| --- | --- |
| Header | Graphite `#2b2725`, 54 px minimum, 32 px controls, light text |
| Body | White, `#272523` ink, `#493b30` links, `#c56d3a` chart accent |
| Groups and dividers | `#f3f2ef` flat rows, `#e6e4df` fine rules |
| Data row highlight | `#faf8f4` light gray from Server State |
| Type | System sans, 13 px data, 14 px panel titles, tabular digits, monospace addresses |
| Desktop spacing | 14–32 px outside gutter, at least 35 px per agent, about 30 px per scalar row |

Define the row highlight once in `assets/app.css` and reuse it in
`agents.css`. Apply it across the full row in Agents, scalar tables,
reading history and chart legends on hover or when a control in the row
has keyboard focus. Keep focus outlines, status icons and series colors.

Let rows grow for wrapping, browser zoom and touch. Keep an ordinary
desktop header visible during long scrolls. At short heights let it
scroll away before it can obscure the data. Avoid a second interface
framework or a new asset pipeline. Update asset version keys in both
page templates when their bytes change.

### 2. Keep one directory and one set of agent links

Render native grouped disclosures in `templates/agents.tmpl` for first
paint and script-free use. In `assets/agents.js`, enhance these into
one table with a shared sortable heading and an accessible disclosure
per row group. Move the original rows and links once so URL escaping,
legacy queries and focus have a single owner. Keep the native structure
usable until enhancement succeeds. A repeated header costs space for
each open group. A tree duplicates navigation.

Keep the order Agent, Environment, Agent endpoint, Agent status,
Metrics source. Let only the active sort display its arrow. The Agents
header holds search, environment and group selection, Web UI, Last check,
then icon buttons for expand or collapse and refresh. Keep the keyboard
search shortcut and distinct clear-search and clear-filters actions.
When headings no longer fit, label stacked fields and expose the sort
selector. Preserve group order, filtering, pre-filter disclosures, focus
and sort through incremental checks.

Remove the status preset state, counts and focus fallback that targets
the removed buttons. Show the matching row count in parentheses and
keep status sorting. Represent Checking by a dashed ring, UP by a green
circled check and DOWN by a red circled cross, with accessible names and
a text hint. A retained endpoint is muted with a history button for
the last successful verification time. Its hover, focus and activation
must not trigger row navigation. Support Escape, outside dismissal and
touch. Keep Unavailable for a failure without a remembered source.
Never use directory metadata to authorize panel requests.

### 3. Keep identity and time controls in one line when possible

In `templates/dashboard.tmpl` use YAMA, Agents, agent ID, a divider,
the verified database address without an icon, then an information
button. Keep the service endpoints and full source selectable in labeled
connection details. Support keyboard dismissal and focus return. Keep
the existing server-provided hostname, bound port, API endpoint and
source states. The home and Agents links go to the bare directory.
Switching agents happens only there. A focused tab retains access to
its own dashboard and uses its own applied investigation state.

For the Dashboard link from a focused panel, preserve the global range,
cadence, source pin and this panel's valid range, reset destination,
series, dynamic filter and compact setting. Remove the focused panel
selector. A focused zoom is already local in `chart_view.go` and
`chartLink`. Keep its exact bounds and `zoomBack` local on return.
Turning it into a dashboard zoom would change unrelated panels. Use the
same rule for tables. Build the initial native link from the validated
agent prefix and keep it current after browser changes. Apply existing
source blocking and raw query rules. Leave the original tab untouched.

The right side holds Reset when applicable, range, cadence, Last updated,
category disclosure when applicable and manual refresh. Use the oldest
visible successful update, including cached results, with the existing
placeholder rules. Show service details on demand instead of reserving
another permanent row. Fit the source and ID using available width,
from 14 to 12 px and 15 to 13 px respectively at normal scale. Allow
natural wrapping, then a full source row. Preserve the literal text
when copying long, punctuated or IPv6 addresses. Respect browser zoom.

Keep the native selects and distinct accessible names. Use equal side
insets, a clock or repeat icon and a dropdown arrow. Center each value
and all menu items, including Custom in both menus. Use a styleable
native picker when supported. Leave native interaction intact on
systems that control menu drawing. Display bare rolling durations, Off,
the active interval and Fixed period in their existing states. Show
inheritance as Dashboard · 15m or the corresponding effective period.
Preserve option values, editor behavior, URL encoding, calendar precision,
timezone changes and the distinction between editing and applying.
Opening the range editor pauses automatic refresh. The cadence editor
retains its own validation. Editors and alerts have space below the bar.

Use the existing manual request tracking. Refresh has a static icon at
rest and rotating arrows while busy. Apply retains its text at rest.
Keep the accessible name, busy state, button size, independent loading
lifetimes and a perceivable static busy difference under reduced motion.

### 4. Keep panels driven by configuration

Use a full-width ungrouped grid followed by flat disclosure bars with
the existing category order and closed defaults. The examples with
Activity open illustrate spacing. Retain native disclosure, cached data,
lazy loading and bulk controls. Use two equal chart columns with fine
dividers, switching to one near 750 px or earlier when content needs it.
Keep title, information button, period, compact axis,
Reset and separate-tab link in reading order where applicable. Keep all
current Reset cases, including a panel-local fixed selection. Use a
neutral pressed treatment for compact captions. Preserve the description
and all useful controls in empty, pending and failed states.

Use Details on every table, including standalone and zoomed views. The
single circled i beside its title opens the existing popover. Its first
line starts with bold `As of` followed by the snapshot's upper bound in
local time with its UTC offset. Retain the exact instant in the time
element and its hint. Show the configured description below when present.
Leave the header free of a separate clock or timestamp. A table without
description text still has details when it has a snapshot. Hide the
control if neither is available. When a snapshot is cleared, remove its
time from any open popover. When the body changes, use its own cutoff.
Reuse the description controls for pointer, keyboard and touch and keep
the cutoff accessible without scripting for server-rendered snapshots.

Use Rows for every scalar table. Pairs made long versions harder to read,
and Summary hid observation times. Keep 27/50/23 percent desktop columns,
a sticky header, bounded row scrolling and a full-width value area. At
narrow sizes allow the time column enough room for a date above a time.
Keep the name and history glyph together. The right-hand history drawer
keeps the metric identifier hint, exact selected bounds, stored times at
both ends and 25-reading pages. Closing restores focus. Retain the
existing source invalidation, request cancellation and scrolling logic
in `assets/table.js`.

### 5. Make the existing legend discoverable

Extend `prepareLegend` in `assets/app.js` to build a compact row of
colored keys from the displayed series in legend order. Use the same
labels and colors as the detailed legend. Fit whole keys and reserve
space for +N and a right-aligned chevron, including when no key fits.
Measure again on resize and both local and fetched redraws. Use the
existing disclosure button and lifecycle. Keep the keys decorative
inside it and the accessible name specific to the panel. Do not nest
series actions in the button.

The full row toggles statistics. Series isolation and multi-selection
stay in the full table. Preserve independent disclosure, focus, inspection
and Show all series. Keep the area reserved with no focus target when
there are no entries. A focused chart always shows the full table and
omits the summary row. Keep the server-rendered summaries available
without JavaScript. This exposes plotted identities without opening a
large statistics table or displacing neighboring plots.

## Risks / Trade-offs

- **Dense layouts can hide controls.** Exercise phone widths, short
  windows, enlarged text, long names, a long PostgreSQL version and
  100–500 agent fixtures. Check chart coordinates and standalone fit
  after every layout change. Disconnect measurements for replaced nodes.
- **The old tests encode presentation.** Replace assertions about
  removed labels and geometry with contract checks. Retain assertions
  for routing, validation, focus, load counts and source identity.
- **Stale or missing data can look current.** Retain all banners, blocked
  links, follow and pinned transitions, retry paths and outage behavior.
  An unknown source never permits unscoped history. Do not translate
  missing values, failures or empty text into zero.
- **Process behavior stays unchanged.** Existing validation still fails
  at startup with the file and field. Runtime failures keep the existing
  bounded requests, per-agent timeouts, incident logging and recovery.
  Reuse existing visibility and shutdown cancellation. Add no polling,
  workers, sensitive log fields or new events to either program.

## Migration Plan

Test against the existing Go server and browser fixtures. Ship the
templates and assets together in the rebuilt binary. Document status
sorting, the history affordance and the new time controls. No YAML,
stored data, API or agent upgrade is required. Roll back by restoring
the previous frontend binary and reloading open pages.

## Open Questions

No visual choice is outstanding. The implementer can tune responsive
breakpoints, exact wrapping and icon geometry within these constraints.
The maintainer will inspect the working UI after apply and before
archival or commit.
