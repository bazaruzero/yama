## Context

The dashboard and standalone chart render the same header in `internal/web/server/templates/dashboard.tmpl`. Normal panel requests and browser-local redraws update the chart body. The header can keep the description and its open state across those updates.

## Decisions

- Render a native button immediately after the graph heading. Treat empty or whitespace-only values as absent when deciding whether to render it. Pass the original string to Go's HTML template so it remains plain text and retains its line breaks. Use a unique association between the trigger and its popup on each page.
- Use one active popup per page with preview and pinned states. Preview responds to entry by pointer or focus and closes when both have left. Click, tap, or native keyboard activation pins an existing preview or opens a pinned popup. Dismissal stays effective until a new entry or activation. Escape keeps focus on the trigger when it was there and returns focus there from a scrollable popup.
- Use a small embedded browser controller and existing theme tokens. Position the popup over the page below the trigger in the usual case, constrain it to the visible viewport, and use the space above when it provides a better fit. Suspend a pinned popup while its trigger is outside the viewport and restore it when the trigger returns. Keep a continuous pointer path from the trigger to the content. Wrap long lines and let tall content scroll with the keyboard, mouse, or touch.
- Associate visible state and content with the button using `aria-expanded` and `aria-controls`. The description is available for both hover and keyboard focus and can be dismissed independently. [W3C disclosure pattern](https://www.w3.org/WAI/ARIA/apg/patterns/disclosure/) · [W3C content on hover or focus](https://www.w3.org/WAI/WCAG22/Understanding/content-on-hover-or-focus.html)

## Compatibility and risks

The same `description` string supplies the popup and the existing graph parser owns validation. The default is empty and normal configuration loading reports errors as before. The description works even if a panel shows no data or the agent is unavailable. Layout checks cover a narrow viewport, long text, title placement, and unchanged chart position. The controller reads server-rendered content and runs inside the dashboard's locally served assets.
