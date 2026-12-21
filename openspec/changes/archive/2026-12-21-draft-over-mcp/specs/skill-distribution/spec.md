## ADDED Requirements

### Requirement: The skill covers a harness with no shell
The skill SHALL tell its reader that where the `technes` command can't be run and a technes MCP server offers `draft`, `trial` and `retire`, it uses those, under the same rules. It SHALL say that the server sets the author and harness, and that the person still decides by running `technes decide`. Where the command can be run, the skill SHALL tell its reader to keep to one of the two in a session, because a version drafted under another harness name isn't its own.

#### Scenario: Only the server is there
- **WHEN** a reader following the skill has no shell, the server offers `draft`, and the person says "Make that a skill"
- **THEN** it calls `draft` with the files and reasons, and asks the person to run `technes decide` for the version

#### Scenario: Asked to approve through the server
- **WHEN** the person says "Approve it" and the server has no tool that does
- **THEN** it gives them the `technes decide` command, and calls no tool that writes
