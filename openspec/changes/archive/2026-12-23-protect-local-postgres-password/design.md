## Context

The static Go agent reads strict YAML, checks all enabled inputs, takes the
per-agent store lock, registers a source and opens a pgx pool. Recovery can
rebuild this pool. Existing storage rejects unknown files and checks the
same boundary before size retirement. The service example runs as yama
and initially grants only read access to the inputs.

## Goals / Non-Goals

Protect the Linux password at rest in ordinary configuration copies. Keep
unattended startup and one workflow for first use, updates and recovery.
Preserve existing connection limits, shutdown, retries, source selection,
read-only HTTP and yama-web behavior. No external key service, CLI changes,
live reload or new libraries. Never alter settings during config inspection.

## Decisions

1. **Detect local credentials from the files.** Distinguish a nonempty YAML
   value from `PG_PASSWORD` when parsing. On Linux a nonempty inline value
   takes precedence. Otherwise either `.pg.k` or `.pg.e` selects local
   storage. Reject incomplete or unsafe state, including interrupted writes
   without a usable pair. Without any credential files, preserve legacy
   authentication. Non-Linux builds keep their legacy path.
2. **Migrate once under the storage lock.** Validate YAML, queries and target
   first. A nonempty inline value authorizes import, including replacing a
   lost or unusable secret on a safe path. Prepare a sanitized replacement
   before changing credential files. Reject ambiguous YAML or references that
   could preserve the password, links and unwritable inputs. Keep unrelated
   settings and comments. Remove the password entry without adding a field
   or comment. Revalidate the result and check the source is
   unchanged before replacement. Do not leave a plaintext backup.
3. **Protect the local pair.** Use 32 cryptographically random bytes, HKDF
   with SHA-256 and a YAMA-specific purpose and validated Linux machine ID.
   Use standard Go AES-256-GCM with fresh random nonces and versioned data.
   Authenticate an unambiguous host, effective port and user tuple. Database,
   source ID, hostname, MAC and binary version are excluded. Use owner-only
   files beside the catalog. Reject unsafe modes, owners, types and multiple
   links. Reserve only the two final names and their `.tmp` staging names.
   Bound local passwords to 16 MiB and limit reads to avoid exhausting
   memory on a damaged or sparse file. Keep credentials outside segment
   rotation, logical usage and size pressure. Keep the store's rejection
   of foreign entries.
4. **Publish in order.** Use private, same-directory staged writes, synchronize
   before publication, rename and sync directories. Reopen and authenticate
   the saved pair and compare with the input before replacing YAML last.
   Until then the inline input remains authoritative and startup can retry
   after interruption. Keep a good key on ordinary rotation. Recover missing
   material only on explicit re-entry. Never replace unsafe objects.
5. **Connect.** Resolve once before source registration and first login.
   Supply the password in the pgx password field, keeping it out of the DSN.
   An explicit password wins over driver defaults. Preserve fallback behavior
   when no secret is selected. Reconnect reuses the resolved value. No extra
   login or worker. The server can reject an imported password with status 77.
6. **Diagnostics.** A local failure yields one ERROR `startup_failed` event
   from config with the settings path, field and safe cause, status 78 and
   no login. Publish one INFO `credential_imported` on a successful rewrite.
   No new repeat or recovery state. Keep DEBUG, statistics, dashboard logging
   and the existing terminal login policy unchanged.

## Risks / Trade-offs

- Losing both files leaves no evidence in the configuration. With no
  credential files the agent can use environment or driver defaults. Moving
  both private files outside the stopped store also provides a way to opt out.
- Both files travel with backups. Machine ID is an identifier, and this
  arrangement has no independent key boundary. Restrict archives as secrets.
- YAML replacement requires directory write access. Isolate the agent's
  settings from binaries, service units, metrics and SQL. Avoid concurrent
  edits. A failed import before replacement leaves the original secret there.
- Replacement can change formatting. Refuse ambiguous constructs rather than
  silently changing unrelated settings. Changing the default directory
  identity can require re-entry. Renaming the database changes history only.
- A failed database login can follow a successful import. Re-enter the
  corrected password. Waiting for a live server would leave plaintext during
  outages. An administrative command would add a second operator workflow.

## Migration Plan

Stop and preserve a secure, compatible copy of the old YAML and closed store.
On Linux, prepare a dedicated writable agent settings directory and private
config or choose external authentication. Start 0.19.0, check the sanitized YAML,
private files, new samples and restart. Restore the previous pair when
rolling back. Existing login methods without inline input require no migration.

## Open Questions

None for this scope.
