## Context

A fresh assistant can find build instructions but has to infer the
maintainer's rules. In a trial without the guide, the assistant proposed
one implementation commit followed by a separate archive commit.

## Goals / Non-Goals

Make orientation and review decisions reproducible from a plain checkout.
Keep the existing bridge, product documentation and local tool setup.

## Decisions

- Use one root guide and a short developer link. Tool-specific copies
  would require every workflow correction in several places.
- Trace a sample from configuration through collection, storage and HTTP
  to the dashboard. Link to the actual examples, specs and checks so the
  guide stays useful as features change.
- Start from local work and the active change. Explicitly distinguish the
  end of apply from maintainer approval. Keep review fixes, verification,
  retrospective, spec sync and archive within one change and one final
  commit in the working repository.
- Document the existing option to check the reviewed files in a disposable
  local copy after approval when the bridge needs commit evidence. A commit
  count alone can include unrelated work. A schema change would affect all
  bridge users and is outside this documentation update.

## Risks / Trade-offs

Some clients do not load root instructions. The contributor guide tells
the reader how to supply them. Missing skills or delegation can block
implementation. Identify the missing capability and keep setup local.
A shared sandbox can stop unrelated services. Point to isolated checks.

## Migration Plan

No runtime migration is required. Removing the guide and its incoming
link reverses the documentation update.

## Open Questions

None.
