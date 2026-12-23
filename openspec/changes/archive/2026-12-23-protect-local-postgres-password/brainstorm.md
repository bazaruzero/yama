# Local PostgreSQL password protection

We started from d154f66b14b0541a37d773d8b12766c8543d459d on main. An operator wants
to enter the monitoring password once and let an unattended agent restart
without keeping it in the YAML that gets copied between servers.

The operator chose two threats. Keep ordinary local users out of the files
and stop a copied installation from automatically supplying its password
on a different machine. A full clone, root, an attacker acting as the agent,
or someone with both files and the original machine ID can recover the
secret. Hidden names help with everyday directory listings only. Treat
the whole directory and its backups as sensitive.

## Approaches discussed

- Peer authentication avoids passwords on a shared host. It needs a local
  socket and a matching server policy. Switching hosts changes history.
- A protected passfile, systemd credentials, client certificates or Vault can
  deliver secrets outside the application. They have different operational
  requirements. The operator wants a self-contained deployment.
- The selected approach keeps two hidden, owner-only files beside the
  segment catalog. This trades the stronger separation of an external key
  for simple backup, deployment and automatic restart.

## Decisions from the DBA

Use Linux machine identity and a random per-installation key. Network
interfaces, hostname and IP addresses can change. Bind the credential to
the exact configured PostgreSQL host, effective port and user. A role can
connect to several databases in a cluster, so changing database keeps
the password usable. History still uses host, port and database.

Choose automatic import at startup, including rotation by entering another
nonempty password. No administrative subcommand. Require a writable YAML
and parent directory for import. Verify saved data before removing the
password field without adding any setting or comment. Keep the key in
`.pg.k` and the encrypted password in `.pg.e`. Do this before the first login,
even during a database outage. Report errors explicitly and never try a
second password. A partial pair or a different machine requires explicit
re-entry. With both files absent, ordinary authentication applies. Keep
environment, driver and passwordless setups working without
creating local secrets. Limit automatic protection to Linux and retain
existing behavior elsewhere. Stop after implementation and checks for
maintainer review before verification, archive or commit.
