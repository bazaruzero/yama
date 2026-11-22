# Review refresh controls

1. Reload the dashboard and choose 30s. The URL should contain `refresh=30s`, with no page reload. Observe one chart update per interval. Choosing a different cadence should replace the URL without adding a Back entry.
2. Choose Off. Wait longer than the configured default and confirm chart endpoints stay still. The last-updated timestamp should continue increasing. Click Refresh now and check that all panels update once.
3. Enter 15m, then 2h. Copy the URL into a new tab and confirm the cadence. Invalid values such as 1s, 0m and 25h should fall back to the configured default.
4. Use a relative five-minute range and refresh manually. Its endpoints should advance. Open a fixed-period URL and refresh again. Its bounds should stay identical.
5. Pause, inspect a sample and wait. The tooltip should stay available. Check that the last-updated time matches your local clock. On connectivity failure it should retain its previous successful time.

The connectivity banner follows the selected cadence, including Off. Custom intervals accept whole minutes or hours from one minute to 24 hours.
