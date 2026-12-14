# Helping a new assistant pick up YAMA

The maintainer is a PostgreSQL DBA who works with different assistants.
A new session should be able to answer three questions from the checkout.
Where does a sample travel? What work is already in progress? What can I
do before the maintainer has reviewed the result?

## Where should an assistant start?

The maintainer suggested a repository instruction file and accepted a
short, English `AGENTS.md` at the root. A paragraph in the product README
would compete with the Quick Start. Per-tool copies would drift and undo
the move to local integrations. A single plain Markdown file with a link
from the developer guide also works when automatic discovery is absent.

## What belongs there?

Explain the data path, point at the relevant code, examples and specs,
and show how to resume work using Git and OpenSpec. Keep configuration
rules, installation details and browser checks in their existing homes.
Distinguish the assistant from the monitored process described by
`docs/agent.md`.

## What must survive a handoff?

Use English for all repository content and commit messages. Work on one
change at a time and let the maintainer try the result after apply. A new
assistant must be able to recognize a pending review even if the CLI
offers the next step. Preserve local work and running database services.
Make the bridge requirements and the limits of a tool without delegation
clear. Test these decisions with a fresh assistant before and after the
guide is available.
