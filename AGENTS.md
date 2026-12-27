# YAMA contributor handoff

Use English for all repository content and commit messages. This includes
code, comments, user-facing text, documentation and OpenSpec artifacts.

Start with the [documentation index](docs/README.md) and
the [development guide](docs/development.md) for setup and commands.

## Follow a metric to a dashboard panel

- [`yama`](cmd/yama) reads [agent settings](configs/config.yaml.example)
  and [metric definitions](configs/metrics.yaml.example) through
  [`internal/config`](internal/config). [`internal/postgres`](internal/postgres)
  connects to PostgreSQL. [`internal/collect`](internal/collect) schedules
  and runs queries, [`internal/store`](internal/store) saves history in
  Badger, and [`internal/api`](internal/api) serves it over read-only HTTP.
- [`yama-web`](cmd/yama-web) reads [dashboard settings](configs/webui.yaml.example)
  and [graph definitions](configs/graphs.yaml.example) through
  [`internal/web/config`](internal/web/config). Its server-side
  [agent client](internal/web/agent) fetches history, the
  [chart renderer](internal/web/chart) plots it, and the
  [web server](internal/web/server) serves the panels and embedded assets.

Check the [project context and rules](openspec/config.yaml) and the affected
specs before editing. See [agent configuration](openspec/specs/agent-config/spec.md),
[collection](openspec/specs/metric-collection/spec.md),
[storage](openspec/specs/metric-storage/spec.md), [API](openspec/specs/metric-api/spec.md),
[dashboard configuration](openspec/specs/ui-config/spec.md),
[dashboard behavior](openspec/specs/web-dashboard/spec.md) and
[project documentation](openspec/specs/project-documentation/spec.md).
Go tests sit alongside their packages. Dashboard browser tests live in
[`internal/web/server/testdata`](internal/web/server/testdata).

## Review logging for both binaries

For every change, assess both binaries against the
[logging guide](docs/logging.md), `agent-logging`, `ui-config` and
`web-dashboard` specs.
State when no diagnostics change. For new behavior, choose a stable
snake_case event and component, safe fields and a repeat and recovery
policy. Use the scoped [logger](internal/logging) with UTC millisecond
timestamps, milliseconds for operation times and bytes for sizes.

Use ERROR for failures, INFO for lifecycle and state transitions and
DEBUG for routine job and request details. Keep collector statistics
independently enabled. Group repeated collection failures by metric or
confirmed source outage.
Report safe causes and available SQLSTATE. Exclude credentials, DSNs,
raw driver errors, row values and SQL. Only the startup DEBUG opt-in
may disclose inline SQL. Keep file SQL private.

For [dashboard requests](docs/logging.md#diagnose-an-agent-request), log
the configured `agent_id`, operation and safe cause. Use only safe configured
names for graphs, metrics and families. Exclude URLs, request parameters,
raw errors, responses and samples. Group connection failures by agent and
other failures by operation and metric or family. Preserve the minute
repeat limit and require a later, complete success for recovery. Keep
cancellations, queued checks, source changes and expected range splitting
out of incidents. Avoid new probes and access logs.

Keep file logging support files beside the active log. Derive
`.yama-<agent>.yama-lock` and `.yama-<agent>.yama-start` from the stable
filename identity, independent of mask, date and sequence, on every platform.
Use `.yama-web-<ui>.yama-lock` and `.yama-web-<ui>.yama-start` for the dashboard.
Hold the identity lock across rotation and lock each active file by identity.
Apply archive maintenance only to closed regular files that exactly match
the identity and mask, including the optional `.gz` suffix. Keep generated
paths isolated from configuration, enabled SQL inputs and all graph files.

Test new diagnostics with captured text and JSON at each level. Check
fields and filtering, inject sensitive values to test redaction and
exercise repeats, recovery and statistics when affected. Update the
operator guide alongside observable changes. Test dashboard incidents for
independent agents, overlapping requests, cancellation and partial history
with `go test -race ./internal/web/...`.

## Find and resume the change

Start from the repository root.

```sh
git status --short --branch
git diff
git diff --cached
git worktree list
openspec list
```

`openspec list` reports changes in the current worktree. Before creating a
change, run it from the roots of relevant worktrees listed by Git. Leave
unrelated worktrees untouched and inspect relevant untracked files.

For a matching change, run these from its worktree. Replace `my-change` with
its name and `plan` with the artifact that `status` shows you need.

```sh
openspec status --change my-change
openspec instructions plan --change my-change
openspec instructions apply --change my-change
```

Take each requested improvement, including documentation, through one full
OpenSpec cycle unless the maintainer directs otherwise. Work on one change
at a time. Reuse the matching active change and its workspace. Read its design,
plan and tasks to find the next incomplete step. Preserve unrelated staged
and unstaged edits.

For all new changes, work directly in the existing `main` checkout unless
the user's prompt explicitly names a different target branch. Use that branch
throughout the change, including apply. This repository policy takes precedence
over generic skill and worktree defaults. If no active change matches, start it
with `openspec new change my-change` and record the starting commit with
`git rev-parse HEAD`.

OpenSpec CLI instructions work without generated editor commands or skills.
Follow the checked-in [Superpowers bridge](openspec/schemas/superpowers-bridge/README.md)
and check its required skills and subagent support before bridge apply. Use
Superpowers for design and planning and test-driven development for code.
Get independent spec and quality review on each task and the full diff.
If required bridge support is missing, report the exact gap and pause the
blocked step. Keep the selected schema until the maintainer authorizes a
change. Keep any generated tooling local.

## Set the product version

Write one plain `Version impact: <kind>` line in the active proposal, followed
by the rationale. Review compatibility across HTTP routes and JSON, YAML
configuration, CLI flags, on-disk storage and metric semantics. For a breaking
change, warn operators and provide migration steps.

Use the [version rules](docs/development.md#product-version-policy) to derive
one shared target for both programs from `git show HEAD:VERSION`. If the file
is absent from a readable HEAD, only `initial` applies. During apply, update
the root `VERSION` yourself exactly once when the decision requires a change,
before requesting review. Keep that target through review and rerun
`make check-version` after feedback and before archival, while the proposal
is active. Keep `VERSION` with the rest of the change in the single approved
commit. Get explicit maintainer authorization before choosing `stable`,
creating a tag or publishing a release.

## Maintain the license and notices

YAMA uses the [GNU Affero General Public License version 3](LICENSE) only
(`AGPL-3.0-only`). Change this grant only with explicit maintainer approval.

Check license compatibility before adding a dependency and raise any unresolved
concerns with the maintainer before proceeding. Review the applicable terms when
adding, updating or removing dependencies, vendored assets or bundled tools.
Preserve upstream notices and update the [third-party notices](THIRD_PARTY_NOTICES.md)
as needed.
When Go modules or the toolchain change, run `make build` and compare
`go version -m bin/yama bin/yama-web` with the documented inventory.

## Check the work safely

Follow the plan and update the task checkboxes as work is checked. Before
handoff, run `make build`, `make check-version`, `make lint` and `make test`.
Check whitespace with `git diff --check` and `git diff --cached --check`,
scoped to the relevant paths. For each intended untracked file, run
`git diff --no-index --check -- /dev/null path/to/new-file` and inspect any
diagnostics. A new file can return status 1 with no diagnostics.

For OpenSpec work, run `openspec schema validate superpowers-bridge` and
`openspec validate --all --strict`. Use the [browser checks](docs/development.md#dashboard-browser-checks)
for dashboard changes. Keep the relevant configuration examples and user
guides aligned when behavior changes.

Use a fixture or a designated test PostgreSQL database with a least-privilege
role for smoke tests. Keep credentials out of diffs and output. Use copies of
the examples, an unused loopback port for each process, and a temporary Badger
data directory. Pass those config paths with the flags in the
[agent](docs/agent.md) and [dashboard](docs/dashboard.md) guides. Preserve
existing configs and data, avoid the shared [sandbox launcher](sandbox/run.sh)
which can stop unrelated YAMA processes, and stop only processes you started.

## Hand off for review and finish after approval

At the end of implementation, report the result, checks, gaps and review
findings. Leave the work unstaged and uncommitted and keep the change
active for maintainer review. Apply feedback within the same change,
rerun the relevant checks and report the revised result. On resume, require
explicit approval of the current work before finalization, even if OpenSpec
shows all tasks done or a finalization artifact as ready.

After approval, follow `openspec instructions verify --change my-change`.
The [development guide](docs/development.md#isolated-commit-evidence) explains
how to satisfy the commit evidence check without an early commit in the
working repository. Resolve blocking findings and send any changes to the
reviewed work back for approval. Follow
`openspec instructions retrospective --change my-change`, then run
`openspec archive my-change -y` to sync the capability specs and archive
the change. Inspect the resulting diff and create one local commit containing
the approved changes, verification, retrospective, synced specs and archive.
Include only that scope in the commit and preserve any unrelated staged
changes. Obtain separate permission before pushing, opening a pull request
or publishing elsewhere.
