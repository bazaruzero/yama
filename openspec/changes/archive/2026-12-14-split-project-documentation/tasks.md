## 1. Detailed guides

- [x] 1.1 Inventory the current sections of `README.md`, the four files in `configs/` and the bridge setup link. Verify the baseline lacks a route to the requested guides.
- [x] 1.2 Create `docs/agent.md`, `docs/metrics.md` and `docs/api.md`. Verify settings, SQL contracts, source history and requests against the examples, loaders and handlers.
- [x] 1.3 Create `docs/dashboard.md`, `docs/graphs.md` and `docs/charts.md`. Verify agent selection, configuration, display modes, limits and troubleshooting against the examples and web implementation.
- [x] 1.4 Move contributor setup, browser checks, project layout and styling notes to `docs/development.md`. Verify the commands and paths and update the contributor link in `openspec/schemas/superpowers-bridge/README.md`.

## 2. First run and navigation

- [x] 2.1 Create `docs/README.md`. Verify that all guides and the original YAML examples are reachable from the index.
- [x] 2.2 Shorten `README.md` to the introduction, Quick Start and documentation link. Verify the sequence from build through the first sample, optional dashboard and shutdown.
- [x] 2.3 Check all local paths and anchors in the changed documentation, review coverage against the old README and confirm English-only additions.
- [x] 2.4 Add the existing YAMA logo to `README.md`. Verify the image path, display size, alternative text and unchanged Quick Start.

## 3. Apply checks

- [x] 3.1 Run `make lint`, `make test`, `openspec validate --all --strict` and `git diff --check`. Verify that product code, configuration examples and existing specifications are unchanged. Leave the change open for maintainer review.
