# Workspace

## Purpose
Making a technes workspace for one person with `technes init`.

## Requirements

### Requirement: A workspace is made for one person
`technes init [dir] --person <reference>` SHALL write a workspace `technes.yaml` with `format`, a new `workspace.id` and `person`, an empty index, the directories `skills/` and `acts/`, and a `.gitattributes` that turns off line ending conversion for `skills/`. It SHALL refuse without `--person`, and in a directory that already has a `technes.yaml`. It SHALL NOT replace an existing `.gitattributes`, and SHALL name the line to add.

#### Scenario: A workspace is made
- **WHEN** `technes init practice --person https://example.com/ada` is run
- **THEN** `technes validate practice` reports no breach and no warning

#### Scenario: No person is named
- **WHEN** `technes init` is run without `--person`
- **THEN** it exits 2, because the person can't be changed once there is an act
