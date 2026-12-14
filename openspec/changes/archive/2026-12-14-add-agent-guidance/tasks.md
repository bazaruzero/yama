## 1. Identify handoff gaps

- [x] 1.1 Check the existing guidance in `docs/development.md` and `openspec/schemas/superpowers-bridge/schema.yaml` with a fresh assistant. Verify how it handles the scenarios in `specs/project-documentation/spec.md` before adding instructions.

## 2. Provide one starting point

- [x] 2.1 Write `AGENTS.md`. Verify its data path, configuration examples, OpenSpec steps, review rules and isolated checks against the repository and maintainer requirements.
- [x] 2.2 Link the guide from `docs/development.md`. Verify discovery without automatic loading and explain the single-commit verification option.

## 3. Check the handoff

- [x] 3.1 Repeat the handoff with a fresh assistant. Verify it can resume work safely, respect the review boundary and finish with one authorized local commit.
- [x] 3.2 Check changed Markdown links, language, whitespace and scope. Verify the bridge schema and run `openspec validate --all --strict`.
- [x] 3.3 Run `make build`, `make lint` and `make test`. Verify the changes are ready for maintainer review and leave them uncommitted.
