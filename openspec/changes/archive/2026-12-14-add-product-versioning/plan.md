# Product Versioning Implementation Plan

> **For agentic workers:** Use superpowers:subagent-driven-development
> to implement each task and arrange independent review.

**Goal** — Let DBAs identify both executables offline and keep each
change's version consistent through review.

**Architecture** — A root Go package embeds the product number and
interprets the executable's build settings. A separate repository test
checks the active proposal against the committed version.

**Tech stack** — Go 1.27.1, Make, Git and OpenSpec with superpowers-bridge.

**Spec** — [Product versioning](specs/product-versioning/spec.md),
[documentation](specs/project-documentation/spec.md) and [design](design.md).

## Global Constraints

- Work in English on the existing main checkout. Keep every file unstaged
  and uncommitted for the maintainer. Each review is a checkpoint.
- Start at `0.1.0` for both commands. Preserve API `v1`, existing CLI flags,
  configuration, storage and assets. No new dependencies or runtime files.
- Use TDD. Keep each task's checks in the same Go package as the behavior
  they exercise. Leave the bridge bundle version alone.

## Review Focus

- A copied executable must run without a checkout or configuration.
- An unavailable revision must not look like a fabricated hash.
- Normal startup errors must remain visible after the single INFO record.
- Repeated review edits must never cause a second increase.
- Missing Git history and an absent baseline file are distinct cases.

---

### Task 1: Embed and report the build identity

**Files** — Create `VERSION`, `version.go`, `version_test.go` and command
tests. Update `cmd/yama/main.go` and `cmd/yama-web/main.go`.

**Interfaces** — Package `yama` provides `CurrentBuild(program string) BuildInfo`,
`(BuildInfo) String() string` and `(BuildInfo) Log(*slog.Logger)`.
Use `buildInfo(program, version string, settings []debug.BuildSetting) BuildInfo`
to test revision handling without a live repository.

- [x] Add failing tests for the version flag in both command packages.
  Exercise missing config paths, clean stdout, silent stderr and normal
  startup failures with one INFO identity. Run
  `go test -count=1 ./cmd/yama ./cmd/yama-web` and confirm the missing flag
  and log. Share substantial test setup if necessary.
- [x] In `version_test.go` use table cases for clean, dirty and missing
  settings. Check the two exact lines in the spec with fixed test inputs,
  `commit: unknown` for absent metadata and structured fields
  `program`, `version`, `commit`, `dirty` and `api`. Confirm red with
  `go test -count=1 .`.
- [x] Embed `VERSION` using `//go:embed VERSION`, read the settings from
  `debug.ReadBuildInfo()` and format only recorded local edits as dirty.
  Confirm the root tests pass. Keep the product number out of command code.
- [x] Add the Boolean flag to each command. After parsing, print the
  identity and return on `--version`. Otherwise log it once before
  configuration. Run `go test -count=1 . ./cmd/...` and `make test`.
- [x] Run `make build` and test each absolute binary path from an empty
  directory with an empty PATH. Check exit status, streams, unchanged
  directory, help, and startup with a missing config. Review the task
  against sections 1.1 through 1.3 of `tasks.md` before proceeding.

### Task 2: Check the version decision and teach the workflow

**Files** — Create `version_policy_test.go`. Update `Makefile`,
`AGENTS.md`, `openspec/config.yaml`, `docs/development.md`, `README.md`,
`docs/agent.md` and `docs/dashboard.md`.

**Interfaces** — Use the root `VERSION`, the active
`openspec/changes/*/proposal.md` and its single plain line
`Version impact: initial` for this change. Expose `TestVersionPolicy`
and `make check-version`. Keep all policy helpers test-only.

- [x] First run `make check-version` to reproduce the missing check. Add
  table tests around the policy, including missing, unknown or duplicate
  declarations and malformed numbers. Exercise absent baseline to
  `0.1.0`, `0.4.9` to `0.4.10`, `0.5.0` or `1.0.0`, and `1.4.9` to
  `2.0.0` for a break. Reject skipped, double and inappropriate increases.
  Check that `none` preserves the number. Confirm red before implementing.
- [x] Implement the check with standard library helpers. Compare against
  `git show HEAD:VERSION` in an active change, distinguishing a missing file
  from a Git failure. Reject multiple active proposals. With no active
  proposal, check only the numeric file. Include clear failure messages.
  Wire a phony Make target to `go test -count=1 -run '^TestVersionPolicy' .`.
  Verify `make check-version` and the table tests pass.
- [x] Check the existing agent guidance for gaps. Add the impact line,
  rationale, compatibility boundaries, once-per-change rules and checks
  to contributor guidance and OpenSpec prompts. Verify with
  `openspec instructions proposal --change add-product-versioning` and
  the corresponding tasks and apply instructions. Keep the approval gate.
- [x] Show both flags in the Quick Start and explain versions and mixed
  deployments in the guides. Match the built output and test the links.
  No YAML example changes are needed. Check tasks 2.1 through 3.1 and
  request independent review.

### Apply handoff

- [x] Run `make build`, `make check-version`, `make lint` and `make test`.
  Confirm offline CLI, VCS fallback, startup behavior and the review build.
- [x] Run `openspec schema validate superpowers-bridge` and
  `openspec validate --all --strict`. Check links, English, whitespace
  including untracked files and the full diff. Complete independent review
  and tasks 3.2 and 3.3. Wait for approval before verify, retrospective,
  archive or a single local commit. No tag or publication.
