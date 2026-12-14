# Identifying the two YAMA binaries

Starting commit `a076fec8e6c28fdbfc84855f963fbe96fb965e42` on `main`.

A DBA may upgrade a dashboard once and leave many agents in place until
their next maintenance window. Today the two programs build together
and have no product version. Operators need to identify a copied binary
even when the host has no configuration, running database or checkout.

## Approaches

The maintainer chose a single product version for both binaries. It
identifies the source they share. A dashboard fix advances the number for
both builds, even when only the dashboard needs deploying. Separate
versions would describe the components individually but require two
release histories and decisions about shared code. Sharing the major and
minor numbers while splitting patch numbers would retain much of that
overhead. Keep the HTTP contract at v1 and document required capabilities
when a new feature needs an agent upgrade.

## When to change the number

The maintainer chose one version per functional OpenSpec change over
batching changes into releases. Start at `0.1.0` in a root `VERSION` file.
Use patch increments for fixes and minor increments for features.
During 0.x also use a minor increment for incompatible changes, with a
warning and migration steps. Reserve 1.0.0 for a maintainer decision.
After that, breaking changes require a major increment. Documentation,
tests and refactoring alone keep the number.

Have the assistant state the impact early, update the number during
apply and check it automatically. Feedback on the same change keeps
the same target. Leave the work open after apply. Only after approval,
verify, archive and include the number in the single local commit. Tags
and publication require separate permission.

## What an operator sees

Both programs support `--version` and log their identity on normal startup.
A clean build can print `yama 0.1.0 (commit: 4f8a2bc, api: v1)`.
A review build can print `yama-web 0.1.0-dev (commit: a076fec, dirty, api: v1)`.
Keep the separate bridge bundle version intact. Remote version discovery
and an agent directory column belong to a later change.
