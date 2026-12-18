# YAMA Default Ports Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development
> to implement this plan task-by-task. Track progress in [tasks.md](tasks.md).

**Goal:** Align agent APIs, dashboard destinations, examples and guides
on TCP 19260–19269 while preserving explicit addresses.

**Architecture:** Keep the existing YAML loaders and binding paths.
Change three defaults. Test the shipped endpoints through the same loaders.

**Tech Stack:** Go 1.27.1, YAML, Make, OpenSpec superpowers-bridge.

**Spec:** [Design](design.md), [agent](specs/agent-config/spec.md),
[dashboard](specs/ui-config/spec.md), [guides](specs/project-documentation/spec.md).

## Global Constraints

Work in the existing main checkout. Keep all repository content in
English. No new dependencies, port discovery or changes to PostgreSQL
settings or HTTP v1. Review each task in the working tree. Leave everything
unstaged through apply. The maintainer reserves a single commit for after
approval, verification, retrospective and archival.

## Review Focus

- Omitting both agent sections still selects the local default agent.
- Pinning old loopback ports preserves both the port and the interface.
- A named agent override must leave neighboring entries unchanged.
- An unnamed dashboard derives its log identity from the resolved listener.
- Sandbox agent IDs must point to the correct APIs even when both hosts match.

## Task 1. Runtime defaults and compatibility

**Files:** `VERSION`, `internal/config/{config.go,config_test.go}` and
`internal/web/config/{config.go,config_test.go,agents_test.go,logging_test.go}`.

**Interfaces:** Keep `LoadAgent(path string) (*AgentConfig, error)` and
`LoadSystem(path string) (*SystemConfig, error)` unchanged.

- [x] Confirm the version check detects the old 0.7.0 value with the
  breaking proposal. The controller updates `VERSION` once to 0.8.0
  and runs `make check-version` again.
- [x] Update `TestLoadAgentDefaults`, `TestLoadSystemDefaults`,
  `TestLoadSystemLegacyRegistry`, `TestLoadSystemAcceptsNamedAgents`
  and `TestDashboardLogging`. Cover empty listeners, explicit loopback
  overrides and mixed named ports. Check `cfg.API.Listen == ":19260"`,
  `cfg.Agents["default"].Port == 19260` and `cfg.UI.Listen == ":19269"`
  for defaults. Pin 8080 and 8081 for the upgrade case.
- [x] Run `go test -count=1 ./internal/config ./internal/web/config`.
  Expect the prior ports in default failures.
- [x] Change only `defaultListen`, `defaultAgentPort` and `defaultUIListen`
  to the expected values. Repeat the tests and build both packages.
- [x] Run `go test -count=1 ./cmd/yama ./cmd/yama-web -run 'TestServiceLifecycle|TestDashboardListenConflict'`
  and review the unstaged version, tests and code. Expect success.

## Task 2. Examples, sandbox and operator guidance

**Files:** `cmd/yama-web/logging_test.go`, `configs/{config,webui}.yaml.example`,
`sandbox/{config,config_uat,webui}.yaml`, `README.md` and
`docs/{agent,api,dashboard,development,logging,metrics}.md`.

**Interfaces:** Load the checked-in files through the task 1 functions.
Only read configurations. Never launch the shared sandbox.

- [x] Extend `TestDashboardExamples` or adjacent table-driven coverage.
  Assert both UI addresses equal `:19269` and check the derived log name.
  Check both sides of each pair against fixed expectations for `local`
  (19260), `agent-prod` (19260) and `agent-uat` (19261).
- [x] Run `go test -count=1 ./cmd/yama-web -run Example` and confirm
  failures show old ports. Align the five YAML files and comments.
  Repeat the test and build the affected command. Expect success.
- [x] Update Quick Start, Network ports, guide examples and the migration
  and rollback steps. Inspect every `git grep -nE '8080|8081|8089' -- README.md docs configs sandbox`
  hit. Only deliberate historical or explicitly configured ports should remain.
- [x] Review the unstaged task. The controller runs the checks in
  [tasks.md](tasks.md) section 2.4, including the documented browser suite
  with loopback fixtures. Check the full diff and new files before handing
  the active change to the maintainer.
