## Context

Chart headers persist across panel body replacements. Descriptions and
ranking rules are configuration. A dated family status applies at a
cutoff and an omission peak applies to the visible range. Data may arrive
after a collapsed category opens. Both views must tell the same story.

## Goals and non-goals

Reserve the space between title, plot and legend for the measurement.
Expose the reason and scope of attention without an extra row. Keep
data collection, selection, inspection, empty history indicators, API,
logs, tables and configuration contracts intact.

## Decisions

Reuse the title information button, existing popup and keyboard, touch,
hover and pin interactions. Reserve a single button slot on charts with
configured details even without a description. Show a neutral i by default,
an amber warning triangle for caution and a distinct red error symbol for
a failed poll. Give the trigger an accessible name with graph and severity.
Switch glyphs in place. Two separate controls would cost more header space.

Use the same verified status and omission reads. Determine severity from
typed evidence, independently of presentation strings. A failed poll wins
over warnings. Warn on confirmed positive omissions, partial or insufficient
access, unavailable features, missing extensions and unverified status or
coverage. Leave successful, empty, intentionally excluded role, unsupported
version and disabled checksum status informational. A late first known zero
stays neutral. Keep every reason in the popover. Show the status date in
browser time with offset and second precision. Retain the original instant.
Put the confirmed disabled checksum reason in the empty plot when there are
no readings. Preserve historical plots, errors and filter recovery.

Keep the static description, rank and aggregate caveat available without
a data response. Transmit dynamic details with the existing panel result
and update the persistent header only for the accepted panel body. Refresh
a pinned popup in place. Clear obsolete evidence on discard or replacement,
including errors. Keep the initial load and pending new selections neutral.
Put the reason before the timestamp and keep the peak beside its label.
No independent fetch, new listener per refresh, or log.
Use escaped content and the existing allowlist of status labels.

## Risks and trade-offs

A reused header can carry a stale timestamp or warning across ranges.
Check redraw, selection, replacement, stale response and recovery paths.
Incorrectly treating a recorded zero as known coverage can conceal missing
history. Keep both the peak and its qualification available. Hover alone
excludes touch and keyboard users. Reuse the existing interaction model.

## Migration

Deploy yama-web 0.32.0 and reload the page. Existing configs and agents
continue to work. Restore the previous binary and reload to revert.
