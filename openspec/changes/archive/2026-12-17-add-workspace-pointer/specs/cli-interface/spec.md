## MODIFIED Requirements

### Requirement: Finding the workspace
The workspace SHALL be the one given by `--workspace`, then by `TECHNES_WORKSPACE`, then found by searching from the current directory upward. In each directory the search SHALL take a `technes.yaml` that has a `workspace` key, and failing that a `.technes` pointer, before going on to the parent. A `technes.yaml` without that key SHALL be passed over. A pointer's first line that is neither blank nor a comment SHALL be the path of the workspace, relative to the pointer's directory or absolute. `--workspace` and `TECHNES_WORKSPACE` MAY name a directory that holds a pointer. A pointer SHALL be followed one hop. When the flag, the variable or a pointer names a directory that isn't a workspace, the verb SHALL exit 5, naming it and what named it, and SHALL NOT search further. A verb other than `validate` SHALL refuse a workspace whose `format` is not `technes/0.1`, naming the version.

#### Scenario: Run from inside a skill
- **WHEN** `technes list` is run in `skills/search-web/v1/search-web/`
- **THEN** the skill's own `technes.yaml` is passed over and the workspace above it is used

#### Scenario: A pointer at a repository's root
- **WHEN** `technes list` is run in `repo/src/`, and `repo/.technes` contains `practice`
- **THEN** the workspace at `repo/practice` is used

#### Scenario: A workspace beside a pointer
- **WHEN** a directory has both a workspace `technes.yaml` and a `.technes` naming another workspace
- **THEN** the directory's own workspace is used

#### Scenario: A pointer names no workspace
- **WHEN** the nearest `.technes` names a directory with no workspace, and a directory further up is a workspace
- **THEN** the verb exits 5, naming the pointer

#### Scenario: A pointer names a pointer
- **WHEN** a `.technes` names a directory that holds only another `.technes`
- **THEN** the verb exits 5
