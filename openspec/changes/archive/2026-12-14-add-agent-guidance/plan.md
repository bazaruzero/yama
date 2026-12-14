# YAMA development handoff implementation plan

> **For agentic workers** Use superpowers:subagent-driven-development for the task and record progress in tasks.md.

**Goal** Give a new assistant a reliable starting point without assuming chat history or a particular client.

**Architecture** Keep the workflow and data path in a short root guide. Use relative links to existing setup, specifications, examples and checks for detail.

**Tech stack** Markdown, Git, OpenSpec, Superpowers, Go and Make.

**Spec** [Handoff scenarios](specs/project-documentation/spec.md), [design](design.md) and [checklist](tasks.md).

## Global Constraints

The maintainer chose `main` and a review after apply. Use English in the
repository. Change only `AGENTS.md` and `docs/development.md` outside this
OpenSpec change. Keep the root README, bridge, local configurations and
services intact. Do not stage, commit, archive or publish. The only commit
in the working repository comes after explicit approval and includes the
archived change.

## Review Focus

A capable assistant should be able to find the next step and a limited
assistant should be able to identify the gap. Check the difference
between CLI readiness, agent review and maintainer approval.

## Task 1. Guide a new assistant through a handoff

- [x] Establish the baseline against `docs/development.md` and the bridge. The initial handoff trial proposed two commits. Confirm that the checkout has no `AGENTS.md` yet.
- [x] Create a compact root `AGENTS.md` in plain English. Trace the two programs, four YAML examples and source directories. Link to `docs/README.md`, `docs/development.md`, `openspec/config.yaml`, actual capability specs and the bridge. Explain where to check contracts and tests without copying evolving rules.
- [x] Require English for all repository content and commit messages. Cover branch and diff inspection, resuming work with `openspec list`, `status` and `instructions`, one change at a time, Superpowers, TDD for code, independent review, build and validation, examples and documentation. Explain what to do without automatic integration or required bridge support. Keep local edits, credentials, PostgreSQL, existing services and data safe.
- [x] Give explicit instructions for an apply handoff, feedback and one post-approval local commit including verification, retrospective and archive with spec sync. Require separate permission to publish. Link `docs/development.md` back to the guide for manual discovery. In that developer guide briefly explain the optional isolated commit evidence procedure used in `openspec/changes/archive/2026-12-14-split-project-documentation/verify.md` so an unrelated commit never stands in for the reviewed work.
- [x] Check file paths, commands and Markdown links against the checkout. Inspect `git diff --check` and `git status --short` for unintended changes.

## Apply checks

- [x] Repeat the original scenarios with a new assistant. Verify it can find the metric and chart, handle missing tools, avoid disrupting a shared host and stop for review, then describe the approved single-commit path.
- [x] Check relative links and fragments, English text and whitespace including untracked files. Run `openspec schema validate superpowers-bridge` and `openspec validate --all --strict`. Expect no broken links or errors.
- [x] Run `make build`, `make lint` and `GOFLAGS=-count=1 make test`. Expect successful builds and tests. Report checks and remaining review steps without finalizing the change.
