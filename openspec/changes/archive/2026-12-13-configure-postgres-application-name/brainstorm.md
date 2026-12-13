# Identify monitoring sessions in PostgreSQL (PG-06)

A DBA looking at several sessions from the same role needs to know which ones belong to YAMA. The current YAML loader rejects an unknown PostgreSQL field. The agent opens one pool, which can create more connections over time. pgx already reads `PGAPPNAME`, but a deployment with no such setting may show an empty name.

## Which name wins?

The operator selected option A. Use the configured application name first, preserve the environment override where the file supplies no name, and fall back to `yama monitoring`. Option B would always use the built-in name when the key is missing, replacing names set by existing deployments.

Treat blank input as absent so an empty deployment variable still produces a recognizable session. Keep spaces and punctuation in a supplied name. PostgreSQL controls the visible representation of long or non-ASCII names.

## Approaches

- Set the application name in the pool's connection parameters. pgx sends these when opening a connection, including replacements. This avoids an extra round trip and keeps the string separate from other connection fields.
- Append another quoted keyword to the connection string. This works with the existing quoting helper but makes the name go through another parsing step.
- Run a session command after connecting. This adds a query to each connection and delays identification of the session.

Use the first approach. Check the selected value and the actual connection attempt. Confirm the result in `pg_stat_activity` for multiple sessions and a replacement. Renaming the agent must leave source history and collection settings intact.
