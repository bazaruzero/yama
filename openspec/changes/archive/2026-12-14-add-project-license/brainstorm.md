# Licensing YAMA

YAMA has a PostgreSQL monitoring agent and an optional dashboard. A DBA
should be able to use and improve both, including at work. The maintainer
wants users of a commercial fork to have access to its improvements, even
when a vendor hosts the dashboard instead of handing over a binary.

## Approaches

- GNU AGPL version 3 covers distribution and adds a source offer for
  remote users of a modified program. It permits paid services and does
  not require a public fork or a pull request to YAMA.
- RPL 1.5 would require publication of extensions even in many internal
  deployments. That would add work for teams monitoring their own databases.
- Restrictions on commercial hosting would limit how operators can use
  YAMA and would give up the open source requirement.

The maintainer selected the first approach, version 3 only. Put the
standard text in `LICENSE`, state the choice in `README.md` and keep
third-party terms in `THIRD_PARTY_NOTICES.md`. Check the bundled htmx
file, the imported OpenSpec bridge and the dependencies of both binaries.
Keep the existing Quick Start and runtime behavior. Work directly on
`main` and leave the result uncommitted for review after apply.

## Maintainer review

Keep the notices current when third-party inputs change. Give future
agents a short checklist in `AGENTS.md`. The maintainer also chose
`main` for all new work unless the user explicitly names another branch
in the prompt. The bridge currently tells agents to create a separate
worktree, so its workspace step needs to follow the same rule.
