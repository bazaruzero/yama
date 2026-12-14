# Development

[Documentation](README.md)

Use Go 1.27.1 as specified in [go.mod](../go.mod) and Make.
Run shell commands from the repository root. For a fresh checkout see
[contributor setup](#after-cloning-to-a-new-computer).
If your assistant does not load repository instructions automatically, ask it
to read [AGENTS.md](../AGENTS.md) before starting work.

## Build and test

```sh
make build    # build both binaries (yama, yama-web)
make test     # run tests
make lint     # go vet + gofmt check
make css      # optional: recompile the dashboard CSS (Tailwind standalone CLI)
make clean    # remove build artifacts
```

The [Makefile](../Makefile) builds both programs with `CGO_ENABLED=0`.
The optional CSS target uses the committed stylesheet unless both
`tailwindcss` and `internal/web/server/assets/tailwind.src.css` are available.
Rebuild after editing embedded assets. `make clean` removes `bin/`.

The [sandbox launcher](../sandbox/run.sh) assumes a working directory of
`sandbox/` and calls `pkill yama`, which can stop unrelated YAMA processes.
It starts two agents and one frontend, appends logs and leaves existing
data in place. For an isolated run, start the [agent](agent.md) and
[dashboard](dashboard.md) directly with your own paths and ports.

## Dashboard browser checks

From the repository root, install the development browser tools in a temporary
directory and run the checks against the built dashboard.

```sh
make build
browser_tools=$(mktemp -d)
npm install --prefix "$browser_tools" playwright
"$browser_tools/node_modules/.bin/playwright" install chromium
export PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright"
node --test internal/web/server/testdata/chart_tab.cjs
node --test internal/web/server/testdata/reuse_samples_on_zoom.cjs
node --test internal/web/server/testdata/date_time_picker.cjs
node --test internal/web/server/testdata/compact_axis_labels.cjs
node --test internal/web/server/testdata/compact_axis_toggle.cjs
node --test internal/web/server/testdata/source_history.cjs
node --test internal/web/server/testdata/graph_categories.cjs
node --test internal/web/server/testdata/agent_directory.cjs
node --test internal/web/server/testdata/empty_chart_panels.cjs
node --test internal/web/server/testdata/dynamic_history.cjs
node --test internal/web/server/testdata/graph_rate.cjs
node --test internal/web/server/testdata/graph_transparency.cjs
node --test internal/web/server/testdata/dense_column_opacity.cjs
node --test internal/web/server/testdata/graph_thresholds.cjs
CHROME_PATH=$(node -p 'require(process.env.PLAYWRIGHT_MODULE).chromium.executablePath()') \
  node --test internal/web/server/testdata/stacked_vectors.cjs
```

Set `YAMA_WEB_BINARY` to use a different built executable, `PLAYWRIGHT_MODULE`
to use Playwright from another location, or `CHROME_PATH` to use an installed
Chrome or Chromium executable. The checks run the built dashboard against a
temporary loopback agent fixture. The dashboard itself runs from the Go
binary with embedded assets.

## Dashboard design tokens

The embedded stylesheet in `internal/web/server/assets/app.css` defines
the tokens shared by panels, legends, tooltips and dashboard controls.

| Purpose | CSS custom properties |
| --- | --- |
| Page, panel and inset backgrounds | `--bg`, `--panel`, `--surface-soft` |
| Borders and chart guides | `--border`, `--grid` |
| Text, secondary text, accent and errors | `--text`, `--muted`, `--accent`, `--error` |
| Interface and detail typography | `--font-ui`, `--font-detail` |
| Spacing scale | `--space-1`, `--space-2`, `--space-3`, `--space-4`, `--space-6` |
| Corner radii and floating tooltip shadow | `--radius-sm`, `--radius-panel`, `--shadow-float` |

The chart renderer uses the configured `color_hex` when present and falls
back to the palette at the series' position in the graph's metric list.
The matching legend row receives `--series-color`, which also colors its
tooltip marker.

## After cloning to a new computer

Install the Go version in `go.mod` and download the modules with
`go mod download`.

For spec-driven development, install the [OpenSpec CLI][openspec] and use
the checked-in [Superpowers bridge][bridge]. Validate them from the
repository root.

```sh
openspec schema validate superpowers-bridge
openspec validate --all --strict
```

When you are ready to start work, replace `my-change` with the name of
your change. The project config selects `superpowers-bridge` by default.

```sh
openspec new change my-change
openspec status --change my-change
openspec instructions brainstorm --change my-change
```

Use `openspec status` to find the next artifact and `openspec instructions`
to read its instructions. Once the plan is ready, use
`openspec instructions apply --change my-change` for the ordered apply steps.
When a change is held for maintainer review after apply, keep the worktree
available for review and wait for approval before committing or archiving.

To run the bridge with an assistant, install [Superpowers][superpowers] using
your assistant's setup instructions. The bridge's apply phase requires
subagent support and the skills listed in the [bridge guide][bridge].

For optional editor integration, run `openspec config profile` to set your
global OpenSpec workflow profile.
Keep the default workflows and enable **Verify change**. Select a delivery
mode that includes skills so the CLI generates `openspec-verify-change`. Run
`openspec init` and select your assistant, or run `openspec update` if its
integration is already set up. Keep generated files local with the repository's
Git exclude file (see `git rev-parse --git-path info/exclude`) and check
`git status --short` before committing. If the verification skill is
unavailable, use `openspec instructions verify --change my-change` and
record the prescribed checks in the change's `verify.md`.

### Isolated commit evidence

After explicit maintainer approval, use a disposable local copy if the bridge
requires commit evidence before the one final commit in the working repository.
For example, clone the local repository while `main` still points to the
recorded pre-change commit. The clone's `origin/main` then supplies the bridge's
base. Make one temporary commit containing only the reviewed changes and their
OpenSpec artifacts. Confirm the copy is clean and the bridge's comparison base
matches the recorded starting commit. Compare the complete commit diff and file
contents with the approved working copy, including additions and deletions.
Run the bridge's commit evidence precheck against the copy and record the base
and matching evidence in `verify.md`. Keep the copy local and remove it after
the check.
A positive commit count alone can include unrelated work. Keep verification,
retrospective, synced specs and the archive in the single final local commit.
See the [split documentation verification report](../openspec/changes/archive/2026-12-14-split-project-documentation/verify.md#5-implementation-evidence)
for an example.

[openspec]: https://github.com/Fission-AI/OpenSpec
[bridge]: ../openspec/schemas/superpowers-bridge/README.md
[superpowers]: https://github.com/obra/superpowers

## Project structure

```
cmd/yama/              Agent entry point
cmd/yama-web/          Dashboard frontend entry point
internal/config/       Agent configuration loading and validation
internal/postgres/     PostgreSQL connection management
internal/collect/      Metric collector and scheduler
internal/store/        BadgerDB storage layer
internal/api/          REST API handlers
internal/web/          Dashboard frontend (config, agent client, chart, server)
logo/                  YAMA logo, SVG tab icon and transparent logo PNGs
configs/               Example configuration files
docs/                  Operating and contributor guides
openspec/              Specifications, changes and workflow schemas
sandbox/               Local multi-agent example
```
