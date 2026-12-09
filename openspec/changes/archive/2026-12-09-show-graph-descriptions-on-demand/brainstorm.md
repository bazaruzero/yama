# Show graph descriptions on demand

The operator wants to keep the chart header compact and read its explanation when needed. The **Commits / Rollbacks** example has the description “two series from one multi-metric query in one panel” directly below the title.

The operator compared two mockups and chose **variant A**, the circled **i** directly after the graph title. The alternate toolbar placement associated the control less directly with the text it explains. Both showed the description by the control while the plot stays in place.

The optional `description` field supplies the popover text. A graph with omitted, empty, or whitespace-only text has just its ordinary header. The same placement applies to the dashboard and standalone chart because both render the shared panel header.

The approved intent calls for a temporary preview on hover or keyboard focus. Click, tap, Enter, or Space keeps it open. Repeat activation, Escape, or a click elsewhere dismisses it. The cursor can move from the button onto the content. Selecting another graph switches to its description.

For implementation, use a native button, accessible expanded state, and a locally styled overlay with plain text. The overlay will open below the button in the normal layout. It can open above a button close to the lower viewport edge to keep the text readable. This is a placement safeguard within the selected title layout.
