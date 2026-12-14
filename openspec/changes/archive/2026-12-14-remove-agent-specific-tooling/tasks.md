## 1. Portable contributor setup

- [x] 1.1 Check the baseline for client files, names and workstation paths. Verify that the checks detect the known items in the checkout and archive.
- [x] 1.2 Remove the generated integration, its entry in `.gitignore` and the client preference in `openspec/config.yaml`. Document local setup in `README.md`. Verify the remaining project settings and build and browser instructions match the baseline.
- [x] 1.3 Update the guide, adoption examples, schema text and retrospective template under `openspec/schemas/superpowers-bridge/`. Verify the bridge still validates and retains its artifact graph, skill requirements and checks.

## 2. Portable historical records

- [x] 2.1 Edit the affected plans, brainstorm, verification reports and retrospectives in `openspec/changes/archive/`. Verify that the 18 affected records preserve their decisions, dates, outcomes and technical evidence.
- [x] 2.2 Repeat the name and path checks including new change files. Verify there are no remaining references or broken local documentation links.

## 3. Regression checks

- [x] 3.1 Exercise change creation, artifact instructions and apply tracking in a disposable copy of `openspec/`. Verify that local integration setup can provide the required workflows.
- [x] 3.2 Run `openspec schema validate superpowers-bridge`, `openspec validate --all --strict`, `make lint` and `make test`. Verify a clean diff check and unchanged product files and specifications. Leave the working tree for maintainer review.
