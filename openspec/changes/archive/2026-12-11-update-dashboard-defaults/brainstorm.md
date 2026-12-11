# Dashboard startup defaults

The operator wants the dashboard to open on the most recent 15 minutes and update every 5 seconds. They approved the intent and asked to apply the change on the existing `main` checkout, then pause for operator testing.

Both options already exist. The server defaults an absent or invalid range to `1h`. Its panel URLs also omit `1h` because it is currently implicit. The WebUI config resolves an omitted polling interval to `10s`, and the browser schedules polling from the server-rendered effective value. The example and sandbox configs both specify `10s`.

Changing only the example or the selected options would leave other entry points at the old defaults. Adding a range configuration option would add another source of precedence for a fixed product default. Use the existing Go defaults, align the bundled YAML, and leave the browser's controls and scheduler in place.

Keep valid selections in the URL and in user configs effective. Include the initial page, panel requests, and standalone links in the tests so an explicit hour cannot quietly become 15 minutes on the next request. Keep PostgreSQL collection independent of the dashboard polling interval.
