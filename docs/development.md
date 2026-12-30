# Development

[Documentation](README.md)

Use Go 1.27.1 as specified in [go.mod](../go.mod), Make and gzip.
Run shell commands from the repository root. For a fresh checkout see
[contributor setup](#after-cloning-to-a-new-computer).
If your assistant does not load repository instructions automatically, ask it
to read [AGENTS.md](../AGENTS.md) before starting work.

## Build and test

```sh
make build         # build both binaries (yama, yama-web)
make report        # refresh the embedded offline reader alone
make check-version # check the product version against the active proposal
make test          # run tests
make lint          # go vet + gofmt check
make css           # optional: recompile the dashboard CSS (Tailwind standalone CLI)
make clean         # remove build artifacts
```

The [Makefile](../Makefile) builds both programs with `CGO_ENABLED=0`.
The optional CSS target uses the committed stylesheet unless both
`tailwindcss` and `internal/web/server/assets/tailwind.src.css` are available.
Rebuild after editing embedded assets. `make clean` removes `bin/` and
the generated reader files.

`make build` and `make test` run `make report` first. It builds
[`cmd/yama-report`](../cmd/yama-report) for `js/wasm`, compresses it with
`gzip` and copies the matching Go `wasm_exec.js`, license and notices into
`internal/web/server/reader/`. Keep generated assets out of Git.
`yama-web` embeds these files so a recipient can open an
[offline report](charts.md#share-an-offline-report) from disk. A plain
`go build ./cmd/yama-web` on a fresh checkout lacks the reader and
export returns HTTP 503. Use `make build` to prepare a complete binary.

**Linux can rewrite the input YAML.** Never put a real password
in a tracked file. For password tests, use copies in a private directory
on a Linux filesystem with owner-only permissions, a temporary data
directory and a disposable role or protocol fixture. A nonempty inline
password triggers [automatic import](agent.md#local-postgresql-passwords)
before the first login. Even a failed login can leave a modified file.

`make test` and `go test ./...` run independently of `sandbox/`. They use
temporary files to check the optional examples in [configs/](../configs),
including [checkpoint duration](graphs.md#duration-units) and
[automatic comparisons and stacks](graphs.md#automatic-units-for-comparisons-and-stacks).

To check the sandbox separately, run the launcher tests on temporary copies
and validate the current monitoring files offline. Neither command starts
services or executes SQL.

```sh
go test -tags sandbox ./sandbox
(cd sandbox && ../bin/yama --check-template --config configs/config.yaml --metrics configs/metrics.yaml --graphs configs/graphs.yaml)
```

When adding diagnostics to either binary, follow the
[contributor checklist](../AGENTS.md#review-logging-for-both-binaries)
and the [logging guide](logging.md). Test safe fields and level filtering
in text and JSON. For dashboard request changes, include cancellation,
overlapping tabs and partial history in `go test -race ./internal/web/...`.

## Sandbox HTTPS

Use Linux with Bash, OpenSSL 3, `flock`, `cmp` and standard GNU utilities.
Work in a private copy on a filesystem that enforces owner-only permissions.
In WSL use your Linux home if the Windows mount cannot enforce these modes.

From the repository root, prepare certificates without building, accessing
PostgreSQL or stopping or starting any process.

```sh
bash sandbox/run.sh --certs-only
openssl verify -purpose sslserver -verify_hostname localhost \
  -CAfile sandbox/tls/ca.crt sandbox/tls/server.crt
```

Expect `sandbox/tls/server.crt: OK`. The ignored `sandbox/tls/` holds
a private CA pair and a server pair. Protect both keys. This CA can sign
other names, so share only `ca.crt` with designated test clients over a
trusted channel. The launcher never installs trust. See
[browser verification](dashboard.md#serve-https-directly).

The certificate covers `localhost`, `127.0.0.1` and `::1`. Set
`YAMA_WEB_HOST=lab.example.test` or a single IPv4 address on **each**
invocation to add one SAN. This leaves the listener unchanged.
[webui.yaml](../sandbox/configs/webui.yaml) uses `../tls/server.crt`,
`../tls/server.key` and `../tls/ca.crt` relative to the YAML file.
To check the dashboard alone after `make build`, run it in the foreground.
Run curl from another terminal at the repository root.

```sh
(cd sandbox && ../bin/yama-web --config configs/webui.yaml --graphs configs/graphs.yaml)
```

```sh
curl --fail --cacert sandbox/tls/ca.crt https://127.0.0.1:19269/
```

Rerun preparation to reuse a valid pair or renew a missing, unsuitable
or mismatched server pair, including within seven days of expiry.
Restart the dashboard after replacement. If the CA is damaged, restore
the original pair. To deliberately replace it, retire the entire TLS
directory securely, remove old client trust, prepare again and distribute
the new public CA.

**The shared [launcher](../sandbox/run.sh) without flags runs `pkill yama`.**
It can stop any matching process you can signal, including unrelated
services. Use it only on an isolated host with a disposable configuration.
Review the [agent settings](../sandbox/configs/config.yaml) before launch.
The supplied inline password is public and for disposable testing only.
Run the sandbox from the private copy because Linux can rewrite the YAML
when [importing the password](agent.md#local-postgresql-passwords) before
login. To use `PGPASSFILE`, omit `postgres.password` from the private copy
and point `PGPASSFILE` to a passfile readable only by the agent account
(mode `0600` on Linux).
Use the [sandbox instructions](metrics.md#postgresql-monitoring-template)
to start each process separately.

Normal launch prepares TLS and builds before stopping processes. It starts
one `agent-example` on `:19260` and an HTTPS dashboard on `127.0.0.1:19269`
using `sandbox/configs/`. Restrict API access or bind the agent to loopback.
For a second local agent use a distinct name and `127.0.0.1:19261` with a
[matching directory entry](dashboard.md#configure-multiple-agents).

The launcher preserves data and discards both programs' stdout and stderr.
Check the separate [agent](logging.md#find-the-current-log) and
[dashboard](logging.md#find-the-dashboard-log) files under `sandbox/logs/`.
For early configuration or logging failures, run the stopped program in
the foreground with the same arguments to inspect stderr.

## Product version policy

Both executables take their product number from the root [VERSION](../VERSION).
YAMA uses the numeric core of Semantic Versioning (SemVer), `MAJOR.MINOR.PATCH`,
with the following impact rules for stable releases. Multi-digit fields have no leading zeroes.
Use the committed `git show HEAD:VERSION` as the baseline for the active change.

Add exactly one plain `Version impact: <kind>` line to the proposal and
explain the choice alongside it. Consider HTTP routes and JSON responses,
YAML configuration, CLI flags, on-disk storage and metric semantics. For
an incompatible change, warn operators and include migration steps. When a
feature needs a newer agent, state its minimum agent version or capability.

| Impact | When to use it | Target |
| --- | --- | --- |
| `none` | Documentation, tests or internal refactoring that preserves behavior | Keep the baseline |
| `patch` | Compatible fix | Increment patch, such as `1.4.9` to `1.4.10` |
| `minor` | Compatible feature | Increment minor and reset patch, such as `1.4.9` to `1.5.0` |
| `breaking` | Incompatible change | Increment major and reset minor and patch, such as `1.4.9` to `2.0.0` |

The policy reserves `initial` for a readable HEAD without a version file
and `stable` for the explicitly authorized transition to `1.0.0`.
The [policy test](../tests/version_policy_test.go) defines the bootstrap target
and the increment for incompatible changes before the first stable release.

Run baseline tests before declaring the impact. When it requires a new
version, update `VERSION` yourself exactly once early in apply, before the
first full-suite run. Keep the calculated target through feedback and
include it in the single approved commit. Run
`make check-version` before review, after feedback and again before archival
while the proposal is still active. The check runs uncached in `make test`
as well. With no active proposal it checks the numeric file alone.

Wait for explicit maintainer approval of the current work before finalizing.
Get explicit authorization for the first stable version, tags and publication.
For a separately authorized release, use a tag of the form
`vMAJOR.MINOR.PATCH`, such as `v1.0.1`. Build from a clean checkout of the
approved commit for an unmarked version and the seven-character revision.
On a review build, when Go records local changes, both programs report
`1.0.1-dev` for a `1.0.1` base and mark the commit `dirty`. Both report API
generation `v1` independently of the product version.

## Export release sources

Export the approved release commit from a clean checkout with that commit at `HEAD`.

```sh
git archive --format=tar.gz --prefix=yama-1.0.1/ --output=../yama-1.0.1.tar.gz HEAD
```

`git archive HEAD` reads committed files only. Uncommitted edits to the
version, settings or documentation appear in an export only after commit.
The archive includes build inputs, tests, guides, examples, artwork, license
and notices. It retains the OpenSpec configuration, current specifications
and workflow schema. Change records under `openspec/changes/` stay in Git.

Extract the archive outside any Git checkout and run `make build` from
its root to generate the offline reader and both binaries. Check
`bin/yama --version` and `bin/yama-web --version` for the shared product
version, commit `unknown` and API generation `v1`.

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
node --test internal/web/server/testdata/offline_report.cjs
node --test internal/web/server/testdata/compact_axis_labels.cjs
node --test internal/web/server/testdata/compact_axis_toggle.cjs
node --test internal/web/server/testdata/chart_units.cjs
node --test internal/web/server/testdata/source_history.cjs
node --test internal/web/server/testdata/graph_categories.cjs
node --test internal/web/server/testdata/metric_table.cjs
node --test internal/web/server/testdata/records.cjs
node --test internal/web/server/testdata/agent_directory.cjs
node --test internal/web/server/testdata/self_monitoring.cjs
node --test internal/web/server/testdata/empty_chart_panels.cjs
node --test internal/web/server/testdata/area_smoothing.cjs
node --test internal/web/server/testdata/area_smoothing_browser.cjs
node --test internal/web/server/testdata/dynamic_history.cjs
node --test internal/web/server/testdata/dynamic_rate.cjs
node --test internal/web/server/testdata/graph_rate.cjs
node --test internal/web/server/testdata/counter_delta.cjs
node --test internal/web/server/testdata/counter_identity.cjs
node --test internal/web/server/testdata/derived_metrics.cjs
node --test internal/web/server/testdata/metric_availability.cjs
node --test internal/web/server/testdata/family_omissions.cjs
node --test internal/web/server/testdata/rank_family.cjs
node --test internal/web/server/testdata/graph_transparency.cjs
node --test internal/web/server/testdata/dense_column_opacity.cjs
node --test internal/web/server/testdata/graph_thresholds.cjs
node --test internal/web/server/testdata/sampled_thresholds.cjs
CHROME_PATH=$(node -p 'require(process.env.PLAYWRIGHT_MODULE).chromium.executablePath()') \
  node --test internal/web/server/testdata/stacked_vectors.cjs
```

Set `YAMA_WEB_BINARY` to use a different built executable, `PLAYWRIGHT_MODULE`
to use Playwright from another location, or `CHROME_PATH` to use an installed
Chrome or Chromium executable. The checks run the built dashboard against a
temporary loopback agent fixture. The dashboard itself runs from the Go
binary with embedded assets.

For [offline reports](charts.md#share-an-offline-report), rebuild the
dashboard and matching reader after edits. With the browser tools above,
run the focused checks from the repository root.

```sh
make build
go test ./internal/web/chart ./internal/web/server -run 'Report|PairScale'
node --test internal/web/server/testdata/offline_report.cjs
node --test internal/web/server/testdata/area_smoothing_browser.cjs
```

The Go tests cover capture, replay, shared scales and attachment limits.
For a focused regression run, include `TestReportDayAndSparseRange`,
`TestReportComparisonAboveOldBudget`, `TestWalkReport` and
`TestReplayBlocks`. Run `go test -race ./internal/web/...` for concurrent
requests and cancellation. The shutdown tests in `./cmd/yama-web` include
an incomplete POST.

The HTML carries a versioned gzip manifest in `report-data` and individual
inert `report-block-N` elements. The reader validates the index before
asking for compressed bytes by ID. It checks the digest of each block
on use. Changing the format requires rebuilding both the dashboard and
its embedded reader. Previously saved files keep their matching reader.
When inspecting an attachment for private strings, decode the evidence
blocks as well as the manifest.

The server prepares the complete response under
[the export limits](dashboard.md#plan-offline-export-capacity).
`Content-Length` and `Yama-Report-Bytes` both carry the HTML byte count
at the origin. A proxy can change the former during compression. Preserve
the latter so the download client can check the decoded size.

The dashboard's `POST /agents/{id}/export` JSON uses `from` and `to` for A.
For B, include `compare_from` and `compare_to` exactly once each. Omit both
for a single period. Each pair must use increasing RFC3339 timestamps in
UTC ending in `Z`, with up to nine fractional digits. Both periods use
the same verified PostgreSQL source and OS host where applicable.

The offline browser check downloads single and paired files, stops both
services and opens the files in fresh Chromium contexts without network
access. It checks saved bounds, linked cursors, differences, zoom, series
visibility, independent table histories and reload. The smoothing check
also exercises paired area scales on resize.

For [ranked families](graphs.md#rank-a-family), run
`go test ./internal/web/... -run Rank` and `go test ./tests -run TestGroupedTemplates`.
The browser fixture checks inspection, visibility, colors and exact
range requests on both views. On a disposable PostgreSQL 12+ database,
enable the [table group](metrics.md#track-tables-indexes-and-queries)
as the monitoring role. As the table owner, populate several tables,
run `ANALYZE` and rename one between polls. Verify that the renamed
table keeps its identity and that its latest label appears in the
selected period. Compare a peak with a sustained increase under
`by: max` and `by: mean`. Check the omission count with 257 tables.

For [records panels](graphs.md#records-panels), run `records.cjs` to
exercise complete replacement, narrow screens, inert values, history
navigation and source changes. On a disposable PostgreSQL 12+ database,
enable the [progress group](metrics.md#record-vacuum-progress). Use an
unprivileged owner of a test table as the monitoring role. Run `VACUUM`
on that table from another session long enough to span a poll. Check
that [the text point](api.md#read-records-snapshots) contains the visible
PID and block counts. When the last worker finishes, verify an empty
snapshot and use the drawer to inspect the earlier reading.

For [bounded families](metrics.md#bound-large-families), run
`go test ./internal/config ./internal/postgres ./internal/web/... -run Omission`
and `go test ./tests -run TestGroupedTemplates`. The browser test checks zoom,
**Reset**, refresh, partial privileges and failed reads in both views.
On a designated PostgreSQL 12+ fixture, substitute synthetic catalog rows
in a copy of the example SQL and run as the monitoring role.

1. Give 257 databases one transaction each. Check for the first 256
   OIDs, a full total of 257 and `stats_omitted = 1`. Return reset keys
   only for selected databases with known times.
2. With checksums enabled, supply 257 non-NULL checksum readings. Set
   `datallowconn` to false for the second database. Check for
   `stats_omitted = 0` and `checksum_omitted = 1`. Include a shared
   objects reading when testing the independent checksum order.
3. Limit size access to a subset. Confirm that only readable databases
   compete for the 256 slots, and that permission loss has its own status.

For [family status](metrics.md#family-availability), run
`go test ./internal/config ./internal/postgres ./internal/web/... -run Availability`,
`go test -race ./internal/collect -run Availability` and
`go test ./tests -run TestGroupedTemplates`. The browser test checks the cutoff
on zoom, **Reset**, refresh and standalone views, including empty plots.
On a designated PostgreSQL 12+ fixture, run the two optional group queries
as the monitoring role. Compare checksums off with an enabled database
reporting zero failures, then check partial size coverage with access
to only some databases.

For [derived charts](graphs.md#derived-values), run
`go test ./internal/web/... -run Derived` and `go test ./tests -run TestGroupedTemplates`.
The browser fixture checks source-bound reads, weighted percentages,
signed gauge changes, fixed MB/s, automatic SI and duration rates,
thresholds, tooltip precision, zoom, **Reset**, refresh and standalone
views. It also checks selection on a named area and inspects smoothed
family estimates after resize. For automatic scales, run
`go test ./internal/web/... ./cmd/yama -run 'Auto|Derived|CheckTemplate'`.
Rebuild the embedded assets before rerunning the browser checks.

For [sampled thresholds](graphs.md#sampled-thresholds), run
`go test ./tests -run TestGroupedTemplates` to check the optional gauge and chart
examples. The browser check covers sparse settings, touch and keyboard
inspection, zoom, **Reset**, refresh, standalone charts and area rescaling.

To check the shared smoothing window on family areas, run the numerical
and browser cases together. They cover recorded zeros, missing values,
group colors, interval gaps and the limit on estimated layers.

```sh
node --test --test-name-pattern='zero mode' \
  internal/web/server/testdata/area_smoothing.cjs \
  internal/web/server/testdata/area_smoothing_browser.cjs \
  internal/web/server/testdata/dynamic_history.cjs
```

To repeat just the dashboard zoom checks, run the category and table tests
below. They cover shared intervals, delayed responses, table history and
restoring the original periods.

```sh
node --test --test-name-pattern='dashboard zoom' \
  internal/web/server/testdata/graph_categories.cjs \
  internal/web/server/testdata/metric_table.cjs
```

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

For named series the chart renderer uses `color_hex` when present and falls
back to the palette at the series' position in the graph's metric list.
Family charts retain server assignments, including
[inherited shades](graphs.md#inherit-group-colors), during local redraws.
The matching legend row supplies `--series-color` for its tooltip marker,
including when the chart shows a display estimate.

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

[openspec]: https://github.com/Fission-AI/OpenSpec
[bridge]: ../openspec/schemas/superpowers-bridge/README.md
[superpowers]: https://github.com/obra/superpowers

## Project structure

```
cmd/yama/              Agent entry point
cmd/yama-web/          Dashboard frontend entry point
cmd/yama-report/       Offline dashboard reader for WebAssembly
internal/config/       Agent configuration loading and validation
internal/logging/      Shared structured events, output and archives
internal/logname/      Agent and dashboard log filename rules
internal/postgres/     PostgreSQL connection management
internal/collect/      Metric collector and scheduler
internal/records/      Ordered records declarations and snapshot validation
internal/store/        BadgerDB storage layer
internal/api/          REST API handlers
internal/web/          Dashboard frontend (config, agent client, chart, server)
logo/                  YAMA logo, SVG tab icon and transparent logo PNGs
configs/               Example configuration files
docs/                  Operating and contributor guides
openspec/              Specifications, changes and workflow schemas
sandbox/               Local agent and HTTPS dashboard for Workload and Activity
tests/                 Repository checks for configuration examples and version policy
```
