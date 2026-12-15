## MODIFIED Requirements

### Requirement: Skills are listed with their standing
`technes list` SHALL give each skill's newest `standing` version and any newer version, with the standing of each and whether it is stale. `--all` SHALL give every version. A version with no valid act SHALL be shown as having no standing. With `--json` the result SHALL carry `person`, the workspace's person, also when there is no skill.

#### Scenario: A new version is on trial
- **WHEN** `search-web/v1` is `standing` and `v2` is on `trial`
- **THEN** both are listed, and `v1` is the one given as standing practice

#### Scenario: The files changed after the decision
- **WHEN** a file of a `standing` version was changed
- **THEN** it is listed with no standing, and as changed since the person decided

#### Scenario: An empty workspace
- **WHEN** `technes list --json` is run in a workspace made with `--person https://example.com/ada` that has no skill
- **THEN** the result's `person` is `https://example.com/ada`
