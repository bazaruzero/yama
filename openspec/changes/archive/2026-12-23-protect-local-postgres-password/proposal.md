## Why

DBAs need unattended PostgreSQL monitoring without keeping a reusable
password in the Linux agent YAML after setup. They want to protect the
secret from other local accounts and avoid silently reusing copied settings
on a different installation or against a different role or server.

## What Changes

- **BREAKING** On Linux, import a nonempty inline password before login.
  Save and verify the secret, then atomically remove the YAML field.
  Add no setting or comment. Import needs a writable private
  config and writable containing directory. No administrative command.
- Keep owner-only `.pg.k` and `.pg.e` files in the selected directory. Bind to
  machine, PostgreSQL host, port and role. Refresh by re-entering a password.
- Stop on unsafe input, failed writes or incomplete or invalid local credentials.
  Keep environment, driver, passwordless and non-Linux legacy paths.
- Document service permissions, downgrade limits, re-entry and backup risks.

## Non-goals

No remote manager, TPM dependency, in-process reload, password validation
probe, history encryption, dashboard access to secrets or protection from
the service account, root, a full clone or disclosure of all key inputs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-config` modifies password precedence and adds automatic import.
- `metric-storage` adds managed private credential files and isolation.
- `metric-collection` adds startup and reconnect credential guarantees.
- `agent-logging` adds safe import and rejection diagnostics.
- `project-documentation` adds migration and operator guidance.

## Impact

Version impact: breaking

Move both binaries from 0.18.0 to 0.19.0. Existing Linux inline configurations
can fail until permissions are corrected. New agent-directory entries
prevent an in-place downgrade. Before upgrade, stop the service,
secure a full closed backup and choose a dedicated writable settings
directory or remove the inline password and use an existing external method.
Restore the compatible pair to roll back. HTTP routes, JSON, CLI flags,
metric semantics and Badger record encoding stay unchanged. The Go standard
library and existing dependencies suffice.
