## 1. Configuration and graph resolution

- [x] 1.1 Add table-driven red tests in internal/web/config for legacy defaults, named endpoints and metadata, invalid YAML, durations, ports and path selection. Verify focused failures.
- [x] 1.2 Extend internal/web/config/config.go and add graph resolution. Verify go test ./internal/web/config and shared, absolute, relative and invalid graph files.

## 2. Routing and discovery

- [x] 2.1 Add failing HTTP tests under internal/web/server for same-source agents, scoped URLs, legacy selection, unknown IDs, timeout, cancellation and last known state. Verify failures against the single-agent frontend.
- [x] 2.2 Wire cmd/yama-web/main.go and internal/web/server to the registry. Scope dashboard, chart, panel, banner, browser links and recovery. Link the logo. Verify focused server tests.
- [x] 2.3 Implement bounded, independent source-only status requests and per-agent memory in internal/web/server. Verify concurrency, cancellation, reset and recovery with go test -race.
- [x] 2.4 Update existing browser tests under internal/web/server/testdata to use canonical dashboards and assert prefixed chart and fragment requests. Verify the existing investigation behavior.

## 3. Grouped directory

- [x] 3.1 Add failing directory and multi-agent browser checks in internal/web/server/testdata and Go rendering checks in internal/web/server. Verify the missing behavior.
- [x] 3.2 Build the approved responsive B table in internal/web/server/templates and internal/web/server/assets with accessible controls, links, grouped summaries and filters. Verify column order (Agent, Environment, Agent endpoint, Metrics source, Status), search, selection, expansion, sorting, narrow and empty states.
- [x] 3.3 Implement visible-only refresh with incremental results and non-overlap. Verify timing, mixed states, no history, status filtering, isolation, navigation, stale and unavailable states in a browser.

## 4. Delivery

- [x] 4.1 Update README.md and configs/webui.yaml.example and exercise the example, migration and graph overrides.
- [x] 4.2 Run make lint, make test, make build, race checks, browser regressions, strict OpenSpec validation and integrated review. Provide a local review target and stop after Apply.

## 5. Operator review

- [x] 5.1 Start all groups collapsed on fresh loads. Test initial markup, keyboard and no-script access, search, refresh, group counts and phone layout.
- [x] 5.2 Make the home link on the YAMA logo visibly respond to hover and keyboard focus on the directory, dashboard and chart. Test feedback and unchanged layout.
- [x] 5.3 Embed a coffee and copper Y favicon and test the shared icon on each page, including offline views.
- [x] 5.4 Check the revised build, browser behavior, strict OpenSpec validation and review results. Return to the operator at Apply without archiving or committing.
