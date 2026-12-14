# YAMA documentation implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development to implement this plan task by task. Track progress in tasks.md.

**Goal:** Let a DBA start YAMA from a short README and find the full operating and development guides.

**Architecture:** Keep the first run in the repository root. Group reference material by task, link between guides and use the four shipped examples as the configuration baseline.

**Tech Stack:** Markdown, Git, OpenSpec, Go 1.27.1, Make, curl and PostgreSQL.

**Spec:** [Reader workflows](specs/project-documentation/spec.md), [design](design.md) and [checklist](tasks.md).

## Global Constraints

Write in English. Work on main without staging, committing, archiving or
changing application code, tests, build files or example YAML. Use relative
links. Keep shell commands relative to the repository root. The maintainer
reviews the work after apply and authorizes the single commit separately.

## Review Focus

- An API health check can succeed without recent readings.
- Example listeners bind beyond loopback unless explicitly changed.
- Disabled example queries and panels have to be enabled together.
- Agent IDs and PostgreSQL source IDs serve different purposes.
- Moved headings and example links can break from another directory.

---

## Task 1. Topic guides and contributor links

- [x] Compare the sections from `git show HEAD:README.md` with the existing guide paths and the contributor link. Confirm there is no `docs/README.md` to navigate to yet.
- [x] Create `docs/agent.md`, `docs/metrics.md` and `docs/api.md` from the reference material. Check startup, defaults, timing, persistence, SQL files, all four query types, endpoints, source selection and limits against `cmd/yama/`, `internal/` and `configs/`. Connect a query to its API call and panel.
- [x] Create `docs/dashboard.md`, `docs/graphs.md` and `docs/charts.md`. Preserve setup, multi-agent operation, health, migration and rollback, graph fields, counters, dynamic families, examples, display limits, ranges, zoom, visibility, sharing and refresh. Compare with `configs/` and `internal/web/`.
- [x] Create `docs/development.md` with the build, tests, browser commands, styling, project map and OpenSpec setup. Compare with `Makefile` and `sandbox/run.sh`. Fix the setup link in `openspec/schemas/superpowers-bridge/README.md`.
- [x] Review every moved section against the original and check links and fenced examples. Each guide must link back to the forthcoming index at `docs/README.md`.

## Task 2. Quick Start and index

- [x] Follow the planned path from `README.md` to the topic guides. Confirm the missing entry point, then create `docs/README.md` with links to all guides, examples and the Quick Start.
- [x] Replace `README.md` with a short introduction, link to the index and a first run from a fresh checkout. Include prerequisites, `make build`, copying the example files, connection and loopback settings, password handling, foreground commands in two terminals, `curl -fsS http://127.0.0.1:8080/api/v1/metrics/select_1/data`, expected value 1, empty-result advice, optional web UI navigation and shutdown.
- [x] Resolve relative links and fragments from each page. Confirm coverage against `git show HEAD:README.md`, no Cyrillic in the change and no edits to the supplied examples.
- [x] Use `logo/yama.svg` at a width of 256 pixels as the root README heading. Include the full name in the alternative text and place the introduction directly below the logo. Check the image, documentation links and Quick Start.

## Apply checks

- [x] Run the documented commands with temporary configuration, storage and a disposable PostgreSQL instance. Verify the JSON reading, directory, local dashboard and Connectivity panel, then stop both processes.
- [x] Run `make lint`, `GOFLAGS=-count=1 make test`, `openspec validate --all --strict`, `git diff --check` and `git status --short`. Expect passing checks and only documentation and active change files. Hand off for maintainer review.
