# profile-declaration Specification

## Purpose

Lets a reader tell, from a skill's frontmatter alone, that the skill follows technes and which version of the profile it follows.

## Requirements

### Requirement: A skill declares the profile in its metadata
A conforming skill SHALL carry, in its `SKILL.md` frontmatter `metadata`, the key `technes` with a string value naming the profile version it follows, in the form `technes/<version>`, where `<version>` is two decimal integers without leading zeros, joined by a dot. The value SHALL be a string, because Agent Skills restricts `metadata` values to strings.

#### Scenario: A declared skill is read
- **WHEN** a reader parses a `SKILL.md` whose frontmatter has `metadata: {technes: "technes/0.1"}`
- **THEN** it treats the skill as following technes version 0.1

#### Scenario: A skill without the key is read
- **WHEN** a reader parses a `SKILL.md` whose `metadata` has no `technes` key
- **THEN** it treats the skill as an ordinary Agent Skill and applies no technes rule to it

#### Scenario: A version has a leading zero
- **WHEN** a skill declares `technes/0.01`
- **THEN** a validator reports a breach

### Requirement: The declaration leaves the skill a valid Agent Skill
Declaring the profile SHALL NOT require any frontmatter field, value or directory that the Agent Skills specification disallows. A conforming skill SHALL be valid, unchanged, by the text of the Agent Skills specification at the revision the README names. Where a validator of Agent Skills differs from that text, the text SHALL decide. A frontmatter field that the text does not define SHALL NOT be a breach, and a validator SHOULD warn about it.

#### Scenario: A conforming skill is validated as an Agent Skill
- **WHEN** a conforming skill is checked with an Agent Skills validator
- **THEN** it passes, and the `technes` key and `technes.yaml` file are ignored as additional metadata and an additional file

#### Scenario: A skill has a host's own field
- **WHEN** a skill's frontmatter has a field that the Agent Skills specification does not define, and nothing else is wrong
- **THEN** a validator may warn about the field, and the skill is valid

#### Scenario: The reference validator is more lenient
- **WHEN** a skill has `metadata: {version: 1.0}`, whose value is a number, and the reference validator accepts it
- **THEN** a technes validator reports a breach, because the specification makes the values strings

### Requirement: Every skill in a workspace declares the profile
Every skill under a workspace's `skills/` SHALL declare the profile. A skill there that does not is not a version: a validator SHALL report it as a breach of the workspace, a reader SHALL NOT give it a standing, and an act or a `supersedes` that names it names a version that is not in the workspace. It MAY be given a declaration in place, or removed.

#### Scenario: An undeclared skill is in a workspace
- **WHEN** a validator checks a workspace with a skill under `skills/` whose `metadata` has no `technes` key
- **THEN** it reports a breach, and lists no version and no standing for that skill

#### Scenario: The same skill is checked on its own
- **WHEN** a validator checks that skill's directory by itself
- **THEN** it is an ordinary Agent Skill, and no technes rule is applied to it

### Requirement: A workspace holds no later version of the profile
A version in a workspace SHALL declare the version of the profile that the workspace's `format` names, or an earlier one. Versions of the profile SHALL be compared by their first integer and then their second.

#### Scenario: A later skill is in an earlier workspace
- **WHEN** a workspace whose `format` is `technes/0.1` holds a skill that declares `technes/0.2`
- **THEN** a validator reports a breach

#### Scenario: A workspace moves to a later version
- **WHEN** a workspace's `format` becomes a later version of the profile, and its skills declare the earlier one
- **THEN** the skills' files are unchanged, and their declarations are not a breach
