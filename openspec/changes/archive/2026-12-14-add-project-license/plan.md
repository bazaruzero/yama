# Project licensing implementation plan

> **For agentic workers:** Use superpowers:subagent-driven-development
> for implementation and independent review.

**Goal** — Give readers the YAMA license and the applicable third-party notices.

**Architecture** — The README states the version choice and provides two
local links. The root license stays verbatim and a separate document
collects the upstream notices. The agent handoff covers future updates
and the bridge follows its workspace policy.

**Tech stack** — Markdown, plain text, Go 1.27.1 and OpenSpec.

**Spec** — [Licensing scenarios](specs/project-documentation/spec.md)
and [design](design.md).

## Global Constraints

- Work in English on `main`. Keep the change unstaged and uncommitted.
- Preserve the Quick Start, runtime, examples, dependencies and dashboard assets.
- Use `AGPL-3.0-only` for YAMA. Preserve separate third-party terms.

## Review Focus

Check for a misleading later-version grant, broken local links, missing
MIT attribution, omitted transitive dependencies, a source summary
that mistakenly requires a public fork and conflicting workspace rules.

---

### Task 1: Document the grant and third-party terms

**Files** — Create `LICENSE` and `THIRD_PARTY_NOTICES.md`. Append to
`README.md`. These form one linked licensing section.

- [x] Check the two local destinations and the grant on the original
  checkout. Expect both paths and the license section to be missing.
  Compare the vendored htmx file with 2.0.4 and the schema version with
  its upstream. Collect the build inventory with
  `CGO_ENABLED=0 go list -deps ./cmd/yama ./cmd/yama-web`.
- [x] Copy [GNU AGPL v3](https://www.gnu.org/licenses/agpl-3.0.txt)
  verbatim to `LICENSE`. Verify `sha256sum LICENSE` gives
  `0d96a4ff68ad6d4b6f1f30f713b18d5184912ba8dd389f86aa7710db079abcb0`.
- [x] Create `THIRD_PARTY_NOTICES.md` with the adapted bridge MIT
  notice, htmx 0BSD text, Go version and versioned module inventory.
  Compare the local texts with the upstream licenses and any supplemental
  notices, including YAML, Ristretto and compression packages. Group
  shared terms and make long blocks easy to navigate.
- [x] Append a brief license section to `README.md` with a 2026 YAMA
  contributors credit, the full license name, version 3 only, SPDX
  identifier, binary distribution and modified network use guidance
  (sections 6 and 13), and links to both files. Check the grant and
  resolve the links offline. Compare the preceding text with the original.
- [x] Run `make build`, `make lint`, `make test` and
  `go version -m bin/yama bin/yama-web`. Match the inventory to both
  binaries. Check links, language, upstream credits and whitespace.
- [x] Run `openspec schema validate superpowers-bridge` and
  `openspec validate --all --strict`. Review the task and complete diff
  independently. Stop after apply for maintainer review.

### Task 2: Apply maintainer feedback to contributor guidance

**Files** — Edit `AGENTS.md`, `openspec/schemas/superpowers-bridge/schema.yaml`
and `openspec/schemas/superpowers-bridge/README.md`. Keep the license files
and root README from Task 1 unchanged.

- [x] Check the existing branch and dependency guidance. Confirm that
  `openspec instructions apply --change add-project-license` asks for an
  isolated worktree and that the handoff lacks both new defaults.
- [x] Set a standing instruction in `AGENTS.md` to work directly on `main`
  for all new changes unless the user's prompt explicitly specifies a
  different target branch. Reuse its checkout. Preserve the resume rules
  and unrelated edits. Align the bridge workspace step and walkthrough
  with this policy without changing the schema graph or required skills.
- [x] Add a short license section to `AGENTS.md`. Keep the grant unless
  the maintainer explicitly approves a change. Check compatibility before
  adding dependencies and flag uncertainty before proceeding. Preserve
  upstream notices. Review additions, updates and removals of dependencies,
  vendored assets or bundled tools and update the notices as needed.
  For Go module or toolchain changes use `make build` and compare
  `go version -m bin/yama bin/yama-web` with the inventory.
- [x] Check branch selection for a new change with and without an explicit
  branch and for a resumed change. Verify generated apply guidance,
  relative links and notice instructions. Repeat the build, lint, tests,
  OpenSpec validation and reviews before handing back the unstaged work.
