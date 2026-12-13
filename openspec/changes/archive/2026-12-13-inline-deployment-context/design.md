## Context

The two agent views share one header in `internal/web/server/templates/dashboard.tmpl`. The existing flex layout gives the deployment description list a full row. Its equal sections align with the two chart columns.

## Goals / Non-Goals

Reclaim that row for charts at desktop sizes. Keep the same fields, icon, focus order, copyable values, links and controls. Leave directory layout and all data paths untouched.

## Decisions

Use CSS Grid for the wide header. Size the outer tracks to the logo and actions and let the panel fill the middle track with consistent gaps. Keep its equal halves and center the divider inside the panel. Equal outer columns cost space where the controls are wider than the logo. Retain the full-width layout at narrower widths and keep the custom period form on its own row.

Use the existing elements so source changes and outages still update the same nodes. Keep the current narrow styles, including stacking the fields on phones. Account for the custom interval editor and feedback by allowing a full-width fallback when necessary. Version the affected stylesheet link.

Place the existing Last updated label and time in a second description under Metrics source. Keep it separate from the endpoint node because a source change replaces that node's text. Preserve the time element, its datetime attribute and the current update logic. Use a small muted line with tabular digits under the address. Allow wrapping when needed. Fit normal desktop values in the existing header height and leave a 12-pixel gap before the first category or chart when no banner is visible.

## Risks / Trade-offs

- The divider moves relative to the chart gutter on wide screens. Equal spacing beside the logo and controls makes room for the agent ID.
- Long names may increase row height. Use a smaller gap around the database icon from 75rem up to 85rem so a typical address fits at 1280px. Preserve wrapping and test unbroken names, IPv6, and service outages.
- An empty dashboard, a source change or a failed refresh can change the timestamp text. Check placeholders, a full local date with UTC offset, selection and updates after reopening panels.
- Extra form fields can crowd the main row. Test the open interval editor, its error, the calendar and the short desktop chart with a large legend.

## Migration Plan

Rebuild and deploy yama-web. The prior binary restores the previous layout. Startup validation, error reporting, request deadlines and shutdown stay unchanged.

## Open Questions

None.
