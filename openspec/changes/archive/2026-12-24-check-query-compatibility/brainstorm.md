# Reuse versioned queries with optional PostgreSQL extensions

## Need and choice

The same SQL file may serve several database-local metrics on different
schedules. The existing parent already owns the output contract, role,
interval and PostgreSQL major variants. Add an optional list of required
extension names to that parent. An extension can be installed in just
one database or change between polls. A single startup check is
insufficient. Check the catalog on the same lease as the guarded SQL,
once per due eligible job with requirements.

## Alternatives

Running the statement and classifying undefined objects cannot prove
which extension is missing. Wrapping user statements changes result
contracts and query planning. A separate connection or a check per
output would exceed the budget or multiply work. Prefer a small bound
catalog query using exact values and the existing context and lease.
Leave variant SQL, result checking and grouped writes intact. Keep
extension versions and schema-specific SQL in operator-managed files.

## Acceptance

Protect a shared group on the selected database. Skip its SQL on a
confirmed missing prerequisite, report the unavailable feature through
safe parent diagnostics and its optional status, then resume automatically.
Keep permission failures distinct. Retain role and major precedence,
bounded sessions and cancellation. Verify installation, removal, a wrong
result alias and unaffected peer jobs with a single allowed connection.
No extra catalog check for ordinary jobs or graphs. Document minimum
versions and source-based SQL filenames.

Start from `beff731f84f3d19b997b90db2c1704ccbae5c202` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
