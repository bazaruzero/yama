<!--
Use the delta sections that apply to this change. Save the file at
openspec/changes/<change-name>/specs/<capability>/spec.md. Use the same
capability name as the directory under openspec/specs/.

Write each requirement with SHALL or MUST. Give each at least one
"#### Scenario:" heading. OpenSpec expects exactly four heading markers.
-->

## ADDED Requirements

<!-- List new behavior for this capability. -->

### Requirement: <!-- requirement name -->
<!-- State the new requirement using SHALL or MUST. -->

#### Scenario: <!-- scenario name -->
- **WHEN** <!-- condition -->
- **THEN** <!-- expected outcome -->

---

## MODIFIED Requirements

<!--
Copy the existing requirement heading from openspec/specs/<capability>/spec.md.
Archive matches the trimmed heading case-sensitively. Supply the complete
updated requirement and all scenarios because archive replaces the entire entry.
-->

### Requirement: <!-- existing requirement name -->
<!-- State the full updated requirement using SHALL or MUST. -->

#### Scenario: <!-- scenario name -->
- **WHEN** <!-- condition -->
- **THEN** <!-- expected outcome -->

---

## REMOVED Requirements

<!-- Identify the existing requirement and provide both fields below. -->

### Requirement: <!-- exact existing requirement name -->

**Reason**: <!-- why the requirement is being removed -->

**Migration**: <!-- how affected callers or dependents should adapt -->

---

## RENAMED Requirements

<!--
Use the FROM and TO inline-code headings below. If the behavior also changes,
include the full updated content under the new heading in MODIFIED Requirements.
Archive applies sections in this order: RENAMED, REMOVED, MODIFIED, ADDED.
-->

- FROM: `### Requirement: <Old Name>`
- TO: `### Requirement: <New Name>`
