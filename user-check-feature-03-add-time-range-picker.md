# Review chart time ranges

1. Open the dashboard without query parameters. Confirm one hour is selected. Choose three hours and check that the plots redraw immediately and the address contains `range=3h`.
2. Set one panel to fifteen minutes. Other panels should keep three hours. Copy the URL into a new tab, reload, and use Back and Forward. Confirm the controls and the plotted windows agree at each step.
3. Return the panel to the dashboard range, then select 24 hours. Check the date and time on the axis in your browser timezone. Hover to inspect representative samples. With a newly started collector, expect blank history before collection began.
4. Open `/?from=2026-10-20T18:00:00Z&to=2026-10-20T21:00:00Z` on your dashboard (substitute a period with readings). Wait through two polls. The fixed endpoints should stay in place. Switch back to a preset and check that the window advances again.
5. Try `/?range=wrong`. The dashboard should fall back to one hour and remain usable.

Fixed periods can be shared by URL. Drag selection and refresh controls belong to later features. The rendering budget applies to SVG and hover targets; yama-web still fetches the complete selected period to compute accurate statistics.

## Automated verification

Chrome switched the global range to fifteen minutes with a 24-hour panel override and verified both chart windows immediately. Tests also covered clearing the override, copying the URL, Back and Forward, localized day labels, a stationary fixed window during polling, and a sliding relative sibling. A day of 86,400 readings produced 1,000 hover targets and retained the spike. Repository lint, tests, dashboard build and OpenSpec validation passed.
