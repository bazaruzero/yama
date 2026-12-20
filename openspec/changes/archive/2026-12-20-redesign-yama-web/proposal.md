## Why

DBAs working with dozens or hundreds of PostgreSQL agents need to find
one instance, confirm its source and inspect a time window quickly.
Repeated headings, a large deployment block and prominent controls take
space from the readings. The collapsed chart legend gives little indication
of which series the plot contains.

## What Changes

- Use the approved Fleet layout and Copper palette across the directory,
  agent dashboard and focused panel. Keep the compact YAMA home link,
  graphite header, white work area and flat disclosure rows.
- Use the A5 chart and wordmark in the shared header and the chart alone
  in browser tabs. Show the full project name in the light and dark GitHub
  artwork and replace the old exports in `logo/`.
- Give Agents one sortable heading row. Put search, environment, group,
  expand or collapse and refresh in the header. Use status icons with
  accessible names and expose the verification time beside a remembered
  source. Remove the All, UP and DOWN presets and health subtotals in
  group headings at the maintainer's request. Each group keeps its count.
- Put the agent ID and verified database in the Inline header. Move service
  endpoints into connection details. Center short time choices, including
  Custom, and distinguish the two selectors by icon and accessible name.
- Link each focused chart or table back to its agent dashboard. Keep a
  panel's fixed interval local on return and leave the original tab intact.
- Use the Rows layout for every configured scalar table. Keep the cutoff,
  observation times and frozen history drawer distinct. Show a compact
  row of series keys and a chevron below each dashboard plot. Preserve
  the complete statistics table and standalone view.

## Non-Goals

No sidebar, theme picker, new polling, telemetry, chart calculations,
additional metrics, new routes or configuration switches. Keep all
existing investigation features and compatibility behavior. Mock data
and comparison controls stay outside the product.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-dashboard` covers the visual hierarchy, directory controls,
  dashboard and focused panel headers, table layout and chart legends.
  The shared heading and tab icon use the A5 chart design.
- `project-documentation` covers the full name and theme-aware logo in
  the repository heading.

## Impact

Version impact: minor

This operator-facing redesign targets 0.13.0 for both binaries from
0.12.0 on the starting commit. It changes presentation and directory
controls. HTTP routes, URL parameters, JSON, YAML, CLI flags, storage
and metric semantics stay compatible. There is no new agent capability
requirement. Operators who used status presets can sort by Agent status
within each group. No data or configuration migration is needed.

Changes are confined to embedded views, assets and related presentation
logic in `internal/web/server`, their tests, operator guidance and the
shared version file. Replace the artwork and exports in `logo/` while
keeping the embedded logo and tab icon paths.
There are no new dependencies, network destinations, log events or
diagnostic fields in either binary.
