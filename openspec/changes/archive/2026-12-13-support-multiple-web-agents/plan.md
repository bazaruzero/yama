# Multiple YAMA agents implementation plan

> Use Superpowers subagent-driven development with test-driven development and task reviews.

**Goal** Give DBAs one grouped directory and isolated, source-aware dashboards for multiple servers.

**Architecture** Normalize strict configuration and graph sets. Compose existing per-agent dashboards under one frontend and let the visible directory initiate bounded metadata checks.

**Tech stack** Go 1.27, yaml.v3, embedded Go templates, CSS, JavaScript, htmx and existing browser fixtures.

**Spec** [Configuration](specs/ui-config/spec.md), [dashboard](specs/web-dashboard/spec.md) and [design](design.md).

## Global Constraints

- Work in the existing main checkout. English only. No new dependencies. No staging, commits, archive or publication before operator approval.
- Use red, green and refactor cycles. Run focused checks then go test ./... and document evidence. Preserve independent tabs, verified sources, same-origin assets and the frontend-wide bound of two dynamic histories.
- Only configured agents are eligible. Agent availability uses source discovery alone. Keep existing zero-network startup and the agent binary unchanged.

## Review Focus

- A misspelled field or host omission must not select localhost by accident.
- Two agents with the same PostgreSQL host, port and database must stay separate.
- Repeated query fields and encoded panel names must survive routing and source recovery.
- A slow check or cancelled tab must not corrupt retained state or stall fast results.
- Filtering while health results arrive must preserve keyboard focus and group controls on a phone.

---

### Task 1: Strict configuration and graph sets

**Files** internal/web/config/config.go, internal/web/config/agents.go and corresponding tests.

**Interfaces** Keep LoadSystem(path string) (*SystemConfig, error), legacy SystemConfig.Agent and its existing public fields. Add SystemConfig.Agents map[string]AgentConfig normalized also for default. Add Description, Environment, Group, Graphs strings, RefreshConfig.EffectiveAgentHealthcheckInterval() time.Duration and LoadAgentGraphs(cfg *SystemConfig, configPath, graphsPath string) (map[string][]Graph, error).

- [x] Exercise LoadSystem with mixed formats, valid named agents, legacy defaults, duplicate or unsafe IDs, unknown or malformed entries, host, port, timeout and independent positive health intervals. Verify red with go test ./internal/web/config.
- [x] Implement strict normalization, preserving legacy configuration, names, all defaults and file/field error context. Verify the loader tests pass.
- [x] Red-test graph resolution with shared definitions, relative overrides, absolute files, missing files and graph name reuse. Load referenced files once and verify go test ./internal/web/config and go test ./....

### Task 2: Agent routing and bounded discovery

**Files** cmd/yama-web/main.go, internal/web/server/{server.go,directory.go,health.go,templates/dashboard.tmpl,assets/app.js} and associated Go tests. The controller covers existing browser fixture migration in testdata.

**Interfaces** Consume Task 1's normalized configuration and graph sets. Add NewDirectory(cfg config.SystemConfig, graphs map[string][]config.Graph, log *slog.Logger) (*Directory, error) and Handler() http.Handler. Give the directory template .WebEndpoint, .IntervalSeconds and .Agents sorted by group then ID with .ID, .Description, .Environment, .Group, .Endpoint and .URL. GET /agents/{id}/status returns no-store JSON with status UP or DOWN, source formatted as host:port/database and last_success in RFC3339 when known. Keep the CLI readiness log phrase.

- [x] Red-test two HTTP agents with identical source IDs and different readings and graphs, unknown paths, bare and legacy routes, links, source transitions, encoded names and scoped fragments. Run go test ./internal/web/server.
- [x] Compose scoped routes, share the dynamic concurrency limit, render the existing dashboard by agent, link logos and carry the prefix in JavaScript, Go, htmx and recovery. Use the directory template agents.tmpl, with initial accessible grouped links and no upstream requests until browser checks. Wire the executable. Verify focused routing tests. Preserve the per-dashboard handler for existing package tests where practical.
- [x] Red-test source-only health, malformed responses, timeouts, cancellation, bounded concurrency, retained timestamps and restart. Implement synchronized per-ID health memory, no network on startup or HTML rendering, globally bounded active probes (12) with per-agent deadlines. Verify go test -race ./internal/web/server and go test ./....
- [x] Exercise scoped legacy fixture dashboards, fragment URLs, standalone charts and browser history with the existing browser suites. Verify canonical paths and keep the original behavioral assertions.

### Task 3: Approved grouped table and integrated behavior

**Files** internal/web/server/{assets.go,templates/agents.tmpl,assets/agents.css,assets/agents.js}, directory rendering tests and testdata/agent_directory.cjs.

**Interfaces** Consume Task 2's template and status endpoint. Keep all assets embedded and links functional before scripting. The controller covers integrated fixture review, README.md, configs/webui.yaml.example and final checks.

- [x] Add red Go rendering tests and real browser coverage with two loopback agents for controls, asynchronous and partial failures, loss, retained source, refresh, navigation, distinct readings, empty results and responsive rows. Verify the initial failures against the basic directory.
- [x] Implement B with the existing logo, styles, header and controls per design. Keep columns in the revised order (Agent, Environment, Agent endpoint, Metrics source, Status). Grouped table with all groups initially collapsed, matching disclosure, filters, search, counter buttons, sorting, keyboard access and compact mobile rows. Keep untrusted values plain text. Verify interactive checks.
- [x] Add initial and manual checks and visible-only scheduling with at most six active browser requests. Avoid overlap, cancel on departure, preserve filters and disclosure, render independent results, last success, last check and next check. Verify with the Chrome fixture, go test ./... and the browser suite.

### Task 4: Operator review of group defaults, logo feedback and tab identity

**Files** internal/web/server/{templates/agents.tmpl,templates/dashboard.tmpl,assets/agents.js,assets/agents.css,assets/app.css,assets.go}, logo/{favicon.svg,embed.go}, and affected Go and Chrome tests under internal/web/server. The controller owns documentation and delivery.

**Interfaces** Preserve the existing header artwork, titles, home links, status endpoints and service controls. Keep all assets same-origin and embedded. The browser tab uses a small standalone SVG with a clearly legible Y and the coffee and copper palette.

- [x] First reproduce the unwanted automatic opening, then start every group collapsed, even with a single agent. Avoid a flash of expanded rows on first render. Support native disclosure and selection without JavaScript, checks of collapsed groups, search and filter reveal, restoration on clearing, user choices during refresh and Expand all. Verify keyboard, phone, no-script and browser navigation cases.
- [x] First demonstrate the absence of hover feedback. Give the logo link a subtle visible change on hover and keyboard focus on all three views without shifting layout. Preserve the focus outline, full logo, accessible name and root destination. Respect reduced motion. Verify all three views with Chrome.
- [x] Red-test a shared embedded SVG favicon on the directory, dashboard and standalone chart. Implement a legible geometric Y in the project palette, serve it with the correct media type and reference it in each page head. Verify offline and ordinary pages, titles, local asset loading and focused Go and Chrome regressions.

### Delivery checks

- [x] Document startup, compatibility, links, access scope, availability and examples. Exercise the checked-in example. Run make lint test build, race tests, all browser checks, strict OpenSpec validation and review the complete working diff.
- [x] Provide the operator with a review build and checks after Apply. Keep verification reports, retrospective, synchronization, archive and the single final commit for the authorized closeout.
