# Verification

The baseline passed the UTC browser case and failed the three non-UTC cases. The updated production script passed in all four simultaneous Chrome viewers, including after a real htmx poll. Assertions cover UTC text, Moscow midnight, Kolkata's half-hour offset, New York spring and autumn transitions, exact fractional seconds, chart accessibility labels and stable machine-readable timestamp attributes. Browser fixture instructions are in internal/web/server/testdata/timezones.html.

The repository lint and Go test targets, the standalone web build and all seven OpenSpec validation items passed. The local web service was restarted using its existing config and served the updated embedded script on port 8081. The operator review precedes spec sync and archive.
