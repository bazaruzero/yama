# Validate PostgreSQL monitoring templates before deploying them

## Goal

Shorten the editing loop for a DBA who maintains metrics, source-based
SQL files and dashboard graphs together. Operators need actionable
feedback without touching a running agent, credentials or stored history.

## Decision

Add explicit check modes to the existing yama binary. Use the production
agent, metrics, SQL file and graph loaders for a single agent's template.
Build the list of declared outputs in memory, including group shapes,
multi children, records and family companions. Cross-check graph references,
counter and gauge expectations and supported unit rules offline. Literal
unit labels cannot prove a SQL expression's physical dimension.

Keep execution separate and explicit. A fixture run checks the same
inputs first and uses the given test database and credentials with a
least-privilege role. Run each selected job once in a bounded read-only
transaction and roll it back. Preserve variant selection, role, target,
extension guards and production row validation. Report what actually ran,
what was excluded and why. Reject malformed results without showing SQL,
row data, secrets or raw server errors. No scheduling, listeners, storage
or password import in either mode.

## Trade-offs

A general SQL parser cannot determine the runtime result of arbitrary
views, casts and installed extensions. A server check must remain opt-in
and its output must not imply that excluded variants ran. A validated
hot reload would also need coordinated replacement of schedules, active
leases, stored name bindings, graph state and in-flight history views.
Keep the existing restart workflow with documented preflight and rollback
to the last working files for this change.

## Acceptance

Exercise the actual template offline with an unreachable endpoint.
Introduce broken references and units, wrong shapes, missing files and
unsupported fields. On disposable PostgreSQL instances test real queries,
invalid aliases and types, missing prerequisites, timeouts, read-only
enforcement, selected and excluded work and redaction. Verify that neither
mode creates service state and that ordinary startup still works.

Start from `4cd3bdc68851111138b5116c57ecdd27425a8fe8` in the existing main checkout. The
maintainer authorized this change to continue through verification, archive
and one local commit without a separate approval pause. Keep the working
PostgreSQL template separate from tracked files.
