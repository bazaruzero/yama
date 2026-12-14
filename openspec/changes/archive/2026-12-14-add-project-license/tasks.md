## 1. Licensing and attribution

- [x] 1.1 Check the missing grant and links in the baseline `README.md`. Verify the source files for `internal/web/server/assets/htmx.min.js`, `openspec/schemas/superpowers-bridge/` and the module inventory for `cmd/yama` and `cmd/yama-web`.
- [x] 1.2 Add the official GNU text to `LICENSE`. Verify that its bytes match the reference.
- [x] 1.3 Create `THIRD_PARTY_NOTICES.md`. Verify bundled licenses, versions, dependency coverage and additional upstream notices against the actual builds.
- [x] 1.4 Add a license section to `README.md`. Verify both local links, the version-3-only grant, the source guidance and the original Quick Start.

## 2. Apply checks

- [x] 2.1 Run `make build`, `make lint` and `make test`. Check the built modules, the English documentation, whitespace and the scope of the unstaged changes.
- [x] 2.2 Validate the `superpowers-bridge` schema and all OpenSpec items in strict mode. Complete independent reviews and leave `openspec/changes/add-project-license/` active for the maintainer.

## 3. Maintainer feedback

- [x] 3.1 Update `AGENTS.md` and the workspace guidance in `openspec/schemas/superpowers-bridge/schema.yaml` and its `README.md`. Verify default, explicitly requested and resumed branches against the generated apply instructions.
- [x] 3.2 Add conditional license checks to `AGENTS.md`. Verify the notice links and the inventory command for both binaries.
- [x] 3.3 Rerun `make build`, `make lint`, `make test`, schema and strict validation, whitespace checks and independent reviews. Keep the change open for review.
