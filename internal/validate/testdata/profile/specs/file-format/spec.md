# file-format Specification

## Purpose

Gives every program the same reading of the files the profile defines, so that whether a value is a string, or a time is well formed, does not depend on the parser.

## Requirements

### Requirement: Files are YAML 1.2 read by the core schema
Every file the profile defines, which are a skill's `technes.yaml`, the workspace's `technes.yaml`, acts, and the files of the index, SHALL be one YAML 1.2 document in UTF-8 whose top level is a mapping. No mapping in it SHALL have a key twice. The types of its values, and of those in a `SKILL.md`'s frontmatter, SHALL be those of the YAML 1.2 core schema.

#### Scenario: An identifier looks like a number
- **WHEN** `drawn_from` has the entry `- 4821`, without quotes
- **THEN** a validator reports a breach, and `- "4821"` is accepted

#### Scenario: A plain value looks like a date
- **WHEN** `drawn_from` has the entry `- 2026-12-08`, or an act's `timestamp` is written without quotes
- **THEN** the value is a string, and a validator accepts it

#### Scenario: A key is written twice
- **WHEN** an act's `source` has `harness` twice
- **THEN** a validator reports a breach

#### Scenario: A file holds two documents
- **WHEN** a skill's `technes.yaml` holds two YAML documents
- **THEN** a validator reports a breach

### Requirement: A field with nothing after it has no value
A field written with nothing after it is null. It SHALL NOT stand for an empty list or an empty string, and an empty list SHALL be written `[]`.

#### Scenario: A list is left blank
- **WHEN** a skill's `technes.yaml` has `drawn_from:` with nothing after it
- **THEN** a validator reports a breach

### Requirement: A timestamp has one form
A `timestamp` SHALL have the form `YYYY-MM-DDThh:mm:ssZ`, with an uppercase `T` and `Z` and a second from 00 to 59, and SHALL name a time that exists.

#### Scenario: A timestamp is in lowercase
- **WHEN** an act's `timestamp` is `2026-12-08t09:14:37z`
- **THEN** a validator reports a breach

#### Scenario: A timestamp is a leap second
- **WHEN** an act's `timestamp` ends in `23:59:60Z`
- **THEN** a validator reports a breach

### Requirement: A workspace id is a bare UUID version 7
`workspace.id` SHALL be a UUID version 7 in lowercase canonical form, with no prefix.

#### Scenario: A workspace id has a prefix
- **WHEN** a workspace's `technes.yaml` has an `id` that begins `ws_`
- **THEN** a validator reports a breach
