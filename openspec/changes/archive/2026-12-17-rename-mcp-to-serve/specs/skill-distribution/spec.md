## MODIFIED Requirements

### Requirement: The skill says what is true of the tool
Every `technes` verb that the skill names SHALL exist, and every flag that it gives a verb SHALL be one that verb takes. The skill SHALL list the exit codes and the environment variables, say that every verb but `decide` and `serve` takes `--json`, and say that no verb runs git.

#### Scenario: A verb is renamed
- **WHEN** the skill names a verb or a flag that the command tree doesn't have
- **THEN** a test fails, naming it
