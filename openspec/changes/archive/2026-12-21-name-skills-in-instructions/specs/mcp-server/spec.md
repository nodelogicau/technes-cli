## ADDED Requirements

### Requirement: The skills reach the model before a tool is loaded
The server's instructions SHALL list each `standing` skill it serves, by name, in the order the `skill` tool's description lists them. Each SHALL be given with its `description` on one line, clipped to 150 characters, and a stale one SHALL be marked as resting on a withdrawn reason before its description, as in the `skill` tool's description. The list SHALL say that these are the person's standing practice, and ask the model to load one that fits a request with the `skill` tool before it acts.

The list SHALL come after any withdrawn reason and before everything else in the instructions. Skills SHALL be given with their descriptions while the list stays within 2,000 characters. The skills after that SHALL be given by name only, on one line, with a note that the `skill` tool's description lists them all. No standing skill that is served SHALL be left out.

Versions on trial SHALL NOT be in the list, with or without `--trial`. With no `standing` skill, the instructions SHALL say that no skill was standing practice when the session started. The list SHALL be worked out from the same report as the `skill` tool's description.

#### Scenario: A session starts
- **WHEN** `search-web/v1` and `plan-day/v2` are `standing` and a client connects
- **THEN** the instructions name both, each with its description, and ask the model to load one that fits with the `skill` tool

#### Scenario: A stale skill
- **WHEN** `search-web/v1` is `standing` and rests on a retracted claim
- **THEN** the instructions begin with the claim and why it was withdrawn, and then list the skills, with `search-web` marked as resting on a withdrawn reason

#### Scenario: Many skills
- **WHEN** forty skills are `standing`, each with a 300-character description
- **THEN** the list is within 2,000 characters until the skills given by name only, every one of the forty is named, and the note points to the `skill` tool

#### Scenario: A version on trial
- **WHEN** `search-web/v1` is `standing`, `v2` is on trial and the server runs with `--trial`
- **THEN** the list has `search-web` with `v1`'s description, and not `v2`'s

#### Scenario: Nothing standing
- **WHEN** the workspace has no `standing` version
- **THEN** the instructions say that no skill was standing practice when the session started
