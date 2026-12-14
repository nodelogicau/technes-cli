# Act Index

## Purpose
Keeping `index.yaml` and its segments in step with the acts: they are brought up to date on every write, and `technes index` rebuilds or checks them.

## Requirements

### Requirement: Writing an act keeps the index up to date
Every verb that writes an act SHALL add it to `index.yaml` under a lock, and SHALL write a segment for each month that this seals. It SHALL refuse to write into a sealed month.

#### Scenario: Two drafts at once
- **WHEN** two processes draft different skills at the same time
- **THEN** both acts are in the index and `technes validate` reports no warning

### Requirement: The index can be rebuilt and checked
`technes index` SHALL rebuild the root and any segment that is missing, and SHALL NOT rewrite a segment that exists. It SHALL fail, naming the files, when a segment disagrees with its month. `--check` SHALL write nothing, and exit 4 when a rebuild would change something or fail.

#### Scenario: Two branches are merged
- **WHEN** a merge leaves `index.yaml` in conflict and `technes index` is run
- **THEN** it is rebuilt from the acts

#### Scenario: An act was removed from a sealed month
- **WHEN** a segment lists an act whose file is gone
- **THEN** the rebuild fails and names it, and the segment is unchanged
