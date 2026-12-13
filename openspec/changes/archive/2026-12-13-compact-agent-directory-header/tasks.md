## 1. Directory header

- [x] 1.1 Add regression checks in internal/web/server/testdata/agent_directory.cjs for placement, spacing, removed elements and completion time. Reproduce the failures on the previous binary.
- [x] 1.2 Update internal/web/server/templates/agents.tmpl, internal/web/server/assets/agents.css and internal/web/server/assets/agents.js. Verify single-row desktop placement and the preserved refresh schedule.
- [x] 1.3 Exercise active and empty filters, large counts, sorting, keyboard focus, refresh visibility and narrow views. Run the directory browser suite and Go server tests.

## 2. Delivery

- [x] 2.1 Update README.md and verify the existing YAML examples still apply. Run make lint test build.
- [x] 2.2 Check the rendered header with simulated agents, review the implementation and validate OpenSpec strictly. Pause at Apply for operator acceptance.
