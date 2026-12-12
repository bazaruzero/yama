## ADDED Requirements

### Requirement: Optional graph category

Each `metric` or `family` graph in `graphs.yaml` MAY declare a single `category` string at graph level. The frontend SHALL trim surrounding whitespace, preserve internal spelling and case, and use `Default` for missing or blank strings. An explicit `Default` SHALL address the same category. The frontend SHALL reject non-string values including explicit null at startup with the file, graph and field identified. Graph names SHALL remain unique across the file.

#### Scenario: Mixed configuration
- **WHEN** one graph omits the field, one uses a whitespace string and one uses `Default`
- **THEN** all three belong to the same Default category

#### Scenario: Shared names and case
- **WHEN** a named graph specifies `" Sessions "`, a family graph specifies `Sessions` and another graph specifies `sessions`
- **THEN** the first two share Sessions and the last belongs to a separate lowercase category
- **AND** the category has no effect on dynamic series identities

#### Scenario: Invalid category
- **WHEN** a graph uses a number, Boolean, null, sequence or mapping for category
- **THEN** startup fails with the file, graph name and category field in the diagnostic

#### Scenario: Duplicate graph across categories
- **WHEN** graphs in two categories use the same graph name
- **THEN** startup fails with a duplicate graph diagnostic
