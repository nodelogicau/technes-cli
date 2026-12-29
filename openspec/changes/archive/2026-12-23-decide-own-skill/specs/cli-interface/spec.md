## MODIFIED Requirements

### Requirement: Who a harness's act is by
`draft`, `trial` and `retire` SHALL take `--author`, `--harness` and `--model`, falling back to `TECHNES_AUTHOR`, `TECHNES_HARNESS` and `TECHNES_MODEL`. They SHALL refuse to write without a harness, and SHALL name `decide` as the way for a person to act. For `draft` the refusal SHALL name `decide` with a directory.

#### Scenario: No harness is given
- **WHEN** `technes retire search-web/v1` is run with an author and no harness
- **THEN** it exits 2 and writes nothing, because an act without a harness could be taken for the person's own

#### Scenario: A person tries to draft
- **WHEN** `technes draft ./search-web --no-claims --no-episodes` is run with no harness
- **THEN** it exits 2 and writes nothing, and the message says that a person records a skill they wrote with `technes decide` and its path
