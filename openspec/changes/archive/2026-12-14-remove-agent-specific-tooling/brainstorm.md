# Keeping the development workflow portable

The maintainer uses different assistants to develop YAMA. The repository
currently installs one editor integration and describes others in the
workflow. Those setup instructions confuse a contributor who already has
OpenSpec and Superpowers.

## Approaches

- Deleting only the integration would leave broken setup instructions,
  tool-specific examples and paths to a contributor's computer.
- Switching the project to another assistant would recreate the dependency.
- The maintainer approved keeping the shared workflow in Git and leaving
  each assistant's commands, packages and installation on the contributor's
  machine. A contributor must be able to start a change from a clean clone.

## Decisions from the review

Keep the CLI, project context, bridge schema, skill requirements, TDD,
independent review and evidence. Retain the source of the bridge and its
version. Preserve the results and decisions in old reports while removing
assistant names, local setup details and unnecessary attribution. Keep all
product files and specifications unchanged.

The maintainer reviews the working tree at the end of apply. Wait for
explicit approval before archiving or making a single final commit.
Translation of the remaining shared templates is a separate change.
