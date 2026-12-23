## ADDED Requirements

### Requirement: The skill leaves a person's own skill to them
The skill SHALL tell its reader that when the person wrote a skill themselves and wants it kept as theirs, the reader finds its reasons as it would for a draft, gives the person the whole `technes decide` command with the skill's path and its reason flags to run in a terminal, and never runs it. It SHALL say that this holds with a shell or without one, and that `decide_ask` can't take a directory. It SHALL say that a skill the reader wrote is drafted with `technes draft` and its own harness, even when the person asked for it.

#### Scenario: The person hands over a procedure they wrote
- **WHEN** the person says "I wrote this up in ./renew-cert, keep it as mine"
- **THEN** a reader following the skill gives them the `technes decide ./renew-cert` command with its reason flags, and runs neither it nor `technes draft`

#### Scenario: Its reason is already a claim
- **WHEN** a recorded claim states why a step of the person's skill is done, and the reader can search the claims
- **THEN** the command it gives names that claim with `--rests-on`

#### Scenario: Only the server is there
- **WHEN** the reader has no shell, and the server offers `draft` and `decide_ask`
- **THEN** it gives the person the same command, and calls neither tool
