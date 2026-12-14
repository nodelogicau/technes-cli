# validation Specification

## Purpose

Makes two validators that follow the README give the same verdict on the same files, by saying what is a breach, what is a warning, and when there is no verdict to give.

## Requirements

### Requirement: A breach and a warning are told apart by rule
A validator SHALL report as a breach each departure, in the files it checks, from a MUST or MUST NOT, or from a plain statement in a normative section of what a file, path, field or value is. It SHOULD report as a warning each departure from a SHOULD that it can check, and what may be wrong but cannot be told from the files. Where the README says which of the two a thing is, that SHALL decide. A warning SHALL NOT affect the verdict.

#### Scenario: A plain statement of form is broken
- **WHEN** a workspace's `technes.yaml` has no `person`, which the README says is required without using a key word
- **THEN** a validator reports a breach

#### Scenario: A recommendation is not followed
- **WHEN** an act's fields are in another order than the README recommends, and nothing else is wrong
- **THEN** a validator may warn, and the workspace is valid

#### Scenario: An origin is repeated
- **WHEN** `v2` of a skill has the same `adapted_from` as `v1`
- **THEN** a validator does not report a breach

### Requirement: A validator gives no verdict on a version it does not implement
A validator SHALL follow the rules the README gives for readers. On a workspace whose `format`, or a skill checked on its own whose declaration, is a version of the profile it does not implement, it SHALL say that it gives no verdict and name the version, and SHALL NOT call it valid or not valid.

#### Scenario: A workspace follows a later version
- **WHEN** a validator for `technes/0.1` checks a workspace whose `format` is `technes/0.2`
- **THEN** it gives no verdict, and names `technes/0.2`

#### Scenario: A skill follows a later version
- **WHEN** a validator for `technes/0.1` checks a skill on its own that declares `technes/0.2`
- **THEN** it gives no verdict, and names `technes/0.2`

#### Scenario: A file has an unknown key
- **WHEN** a skill's `technes.yaml` has a key the profile does not define
- **THEN** a validator does not report a breach for it

### Requirement: What is checked is told from its SKILL.md
A validator given a directory SHALL check it as a skill when it holds a `SKILL.md`, whatever its `technes.yaml` says, and otherwise as a workspace when it holds a `technes.yaml`.

#### Scenario: A skill has a workspace key
- **WHEN** a directory with a `SKILL.md` has a `technes.yaml` with a `workspace` key
- **THEN** it is checked as a skill, and the key is reported as a breach

#### Scenario: A workspace has no workspace key
- **WHEN** a directory with no `SKILL.md` has a `technes.yaml` with no `workspace` key
- **THEN** it is checked as a workspace, and the missing key is reported as a breach
