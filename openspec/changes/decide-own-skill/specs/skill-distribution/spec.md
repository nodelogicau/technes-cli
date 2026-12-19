## ADDED Requirements

### Requirement: The skill leaves a person's own skill to them
The skill SHALL tell its reader that when the person wrote a skill themselves and wants it kept as theirs, the reader asks them to run `technes decide` with its path and reason flags in a terminal, and never runs it. It SHALL say that a skill the reader wrote is drafted with `technes draft` and its own harness, even when the person asked for it.

#### Scenario: The person hands over a procedure they wrote
- **WHEN** the person says "I wrote this up in ./renew-cert, keep it as mine"
- **THEN** a reader following the skill gives them the `technes decide ./renew-cert` command with its reason flags, and runs neither it nor `technes draft`
