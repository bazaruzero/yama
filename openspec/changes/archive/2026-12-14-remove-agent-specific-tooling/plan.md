# Portable development setup implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development to implement this plan task by task. Track completion in tasks.md.

**Goal:** Let contributors use the shared YAMA workflow with their own assistant setup.

**Architecture:** Keep OpenSpec configuration, the local bridge and its evidence requirements in the repository. Contributors install the integrations they use locally.

**Tech stack:** Git, OpenSpec CLI 1.12.0, Superpowers, Go 1.27.1 and Make.

**Spec:** [Design](design.md) and [tasks](tasks.md). This change has no product specification delta.

## Global constraints

Keep all changes in documentation and development metadata. Use English.
Preserve the six product specifications and all runtime, build and test files.
Stop after apply for maintainer review. Defer archive and the single commit
until the maintainer authorizes them.

## Review focus

- Hidden integration files must be included in the scan.
- Local setup must cover verification as well as planning.
- Default schema selection and task tracking must work in a fresh checkout.
- Links must survive the removal of client examples and translations.
- Historical claims need to retain their dates, outcomes and limitations.

## Task 1. Contributor setup and bridge

- [x] Scan tracked paths and contents for the names, install paths and local settings identified in the audit. Expect 24 affected files outside the archive and 18 inside it. Save the baseline outside the checkout.
- [x] Remove the 15 generated files and their ignore rule. Update only the setup section in `README.md` and remove only the client preference from `openspec/config.yaml`. Compare the unaffected sections with `HEAD`.
- [x] In `openspec/schemas/superpowers-bridge/`, update `README.md`, `schema.yaml` and `templates/retrospective.md`. Remove the client fragments under `templates/adopters/` and the localized guide. Preserve provenance, version, skill names, prechecks and lifecycle.
- [x] Run `openspec schema validate superpowers-bridge` and compare the artifact IDs, templates, dependency edges, apply prerequisites and task tracker with the baseline. Check local links and rescan outside the archive.

## Task 2. Archived records

- [x] Review each match in `openspec/changes/archive/`. Replace client shortcuts and local paths with portable equivalents. Preserve the meaning of branch references and distinguish automated verification from maintainer approval.
- [x] Check `git diff --word-diff=plain -- openspec/changes/archive`. Expect 18 edited Markdown files, no deleted reports or altered specifications. Repeat the scan over the whole working tree including new artifacts and hidden files. Expect zero matches.

## Task 3. Workflow rehearsal and regression checks

- [x] In a disposable copy with the shared settings and no client configuration, run `openspec new change check-portability`. Check `openspec status --change check-portability --json` and request the instructions for each stage. Exercise a normal specification delta, then verify apply reads the task file and recognizes completed checkboxes.
- [x] Try local workflow generation in isolation. Confirm the verification skill is available with the documented setup, and ensure no generated files leak into the checkout.
- [x] Run schema validation, `openspec validate --all --strict`, `make lint`, `make test` and `git diff --check`. Check `git status --short` against the audit and the current change directory. Review the result before handing it to the maintainer.
