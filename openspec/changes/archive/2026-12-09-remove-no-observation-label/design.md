## Context

The server and browser already distinguish absence from a finite latest reading. The server stores the formatted current reading as a string and uses an empty string for absence. The browser sets a current value only for observed categories and uses `undefined` for absence.

## Decisions

- Emit the current value only when present. Keep a single separator between the category name and the following statistic when the value is absent.
- Check presence explicitly in the browser so that numeric zero continues to display. On the server, a formatted zero is a nonempty string.
- Preserve the existing series metadata and snapshot selection. The embedded asset URL changes so that previously opened pages pick up the new local renderer on reload.

## Review

Verify a latest snapshot with CPU equal to zero and Lock absent. Then verify a selected range that ends on a successful empty snapshot. Range summaries remain based on all actual observations in the selected range in both cases.
