## ADDED Requirements

### Requirement: Managed local credential files
The agent SHALL isolate the hidden `.pg.k` (0400, 32 random bytes)
and `.pg.e` (0600, versioned authenticated ciphertext) in the
owner's private 0700 per-agent root beside the catalog. Require ownership
by the effective service user, regular files and one link. Bind encryption
to this installation's Linux machine identity and authenticate the exact
effective PostgreSQL host, port and user. Preserve history and exclude the
pair from segment deletion and size pressure. Retain store locking and
rejection of unrecognized objects. Bound local credential reads and
reject passwords over 16 MiB before writing either file.

#### Scenario: Restart, rotation and database change
- **WHEN** the agent reopens a store, retires history or changes only database
- **THEN** it can read the same credential and cleanup leaves both files intact

#### Scenario: Identity, corruption and links
- **WHEN** the machine, host, port or user differs, stored bytes are corrupt or a credential path has unsafe ownership, mode, type or links
- **THEN** the agent refuses reuse without trying a login or modifying unsafe objects

#### Scenario: Interrupted publication
- **WHEN** a write stops before the config replacement
- **THEN** the inline value still authorizes retry after restart and no unrelated file or history is removed
- **AND** the only reserved credential staging names are `.pg.k.tmp` and `.pg.e.tmp`

#### Scenario: Oversized credential
- **WHEN** a stored envelope exceeds the largest supported size
- **THEN** reuse fails without loading the entire file and a supported inline value can replace it on a safe path
