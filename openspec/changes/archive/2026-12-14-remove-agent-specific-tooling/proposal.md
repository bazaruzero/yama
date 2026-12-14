## Why

Contributors should be able to use the same specification and test workflow
regardless of their development assistant. The current checkout includes one
integration's packages and command files, instructions for other clients and
workstation paths that cannot be reused on another machine.

## What Changes

- Keep assistant setup local. Explain how to obtain the OpenSpec workflows
  and Superpowers skills for a contributor's environment.
- Remove the tracked integration, its ignore rule and the client preference
  from shared configuration. Keep the bridge and make its guidance portable.
- Edit only assistant references and location-specific details in old
  change records. Retain the engineering decisions and verification evidence.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This documentation and tooling change uses `skip_specs: true`.
The six product capabilities keep their current requirements.

## Impact

Contributors using bundled shortcuts will need their own local integration.
The OpenSpec CLI and project schema remain available independently.
Neither executable gains a dependency. The API, YAML formats, CLI flags,
storage and build and test commands stay the same.

## Non-Goals

No application or test changes, Git history edits, changes to the workflow
stages, replacement assistant configuration or general template translation.
