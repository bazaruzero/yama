## Context

The root page has separate areas for identification and refresh, filters, and the group action. Its browser script also refreshes a countdown every second. The agent dashboard already fits identity and controls in one compact header.

## Goals / Non-Goals

Keep all existing actions and the warm visual style. The first group should follow the header directly. Limit changes to the directory assets and their consumers.

## Decisions

Use one responsive header in `templates/agents.tmpl`. Keep the native logo link and place the title, Web UI endpoint and Last check in reading order. Use a flexible search field, compact selectors, counted status switch and aligned actions in the remaining width. Let long addresses wrap. At intermediate sizes use two short control rows beside the identity where possible. Keep a readable stacked layout with the sort selector on phones. Maintain keyboard order, focus visibility and both clearing actions. Leave a 12px gap before the results at the default font size.

Remove the aggregate summary and its obsolete counting work. Keep the values needed for the status switch, disclosure headings and empty results. Preserve a useful accessible empty state. Keep the existing busy signal on Refresh and the Checking status on pending agents. Last check starts as a dash and remains the last fully completed pass time until the next pass finishes.

Remove the countdown display and the one-second UI tick. Retain the deadline calculated from pass completion. Schedule a wake-up for the remaining time, respecting the browser timeout limit for long configured intervals. Recheck the deadline on wake or visibility change. Keep the existing worker cap, cancellation on hide or page exit, recovery on return, network deadlines and per-agent failure states.

## Risks / Trade-offs

Long hostnames, three-digit totals and the extra reset action can crowd controls. Test active filters, empty results, large counts, resizing and phone layouts. Version the directory stylesheet and script together to avoid loading stale selectors against the new template.

## Migration Plan

Rebuild yama-web. Reverting to the previous binary restores the former header. Startup validation, runtime logging, shutdown and all timeout configuration remain unchanged.

## Open Questions

None.
