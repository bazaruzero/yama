# Review browser-local chart times

1. Open the dashboard with data and inspect a point. Compare its tooltip with the time in your timezone. In browser developer tools, inspect the selected SVG hit rectangle. Its `data-time` is the original UTC instant, including fractional seconds.
2. In Chrome DevTools, open **Sensors**, select a location with timezone **Europe/Moscow**, and reload the page. Add three hours to a tick's UTC `data-time` and compare the displayed hour and minute. A sample at 21:00 UTC belongs to the next local date at 00:00. The tooltip should include that local date.
3. Open the same URL in a second browser window set to **UTC**. Its axes should show UTC, while the Moscow window continues to show local time. Try **Asia/Kolkata** to check a five-hour, thirty-minute offset.
4. Hold the pointer over the chart through a poll. Compare the new axis and hover reading with their UTC attributes again. Both should still use the selected timezone without a reload.

## Scope

Server-rendered axis text is UTC until the shared script runs. The browser's timezone setting determines display. Range selection and a last-updated indicator belong to later features.

## Automated verification

Lint, Go tests, the dashboard build, and all seven OpenSpec validation items passed. Four simultaneous Chrome viewers exercised UTC, Moscow, Kolkata and New York on initial display and after an htmx poll. The fixture checks midnight rollover, the spring-forward gap, the repeated autumn hour with two different offsets, and all nine fractional digits in the inspected reading.
