## Context

Agents uses one bounded pass for entry, polling and manual checks.
The dashboard and single chart use separate requests for visible panels
and connectivity. Only inheriting panels load on a valid period Apply.

## Goals / Non-Goals

Keep the active button identifiable and the layout stable. Preserve the
existing request schedule, chart state, validation and diagnostics.

## Decisions

- Share the original 16 px arrow artwork and 1.05 s rotation. Overlay
  it at the center and keep the label in the layout and accessibility
  tree. Preserve the original icon and gap allowance on Agents. Use
  static arrows when reduced motion is requested.
- Distinguish the manual directory pass from entry and scheduled checks.
  Preserve exclusion of simultaneous passes and clear feedback on stop.
- Associate dashboard requests with the initiating control. Observe their
  lifetime through the existing htmx flow, including queued work. A page-wide
  request count would include category expansion and unrelated polling.
  Completion of one panel must not clear another panel's progress.

## Risks / Trade-offs

- Slow, superseded or failed requests could leave a stale icon. Exercise
  delayed, canceled and overlapping work in the browser. Keep the current
  request timeouts, abort paths, error displays and shutdown behavior.
- A fast response may complete between paints. Avoid artificial delays
  or extra requests. A submission that fetches nothing keeps its label.

## Migration Plan

Rebuild and restart `yama-web` with its embedded assets. Reload open tabs.
The previous build can be restored without configuration or data changes.

## Open Questions

None.
