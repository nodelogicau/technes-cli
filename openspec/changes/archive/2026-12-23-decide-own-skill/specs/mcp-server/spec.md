## MODIFIED Requirements

### Requirement: The rules for drafting reach the model
The `draft` tool's description SHALL say:
- to offer the skill first, and draft it once the person agrees or has asked;
- to draft a new version of a skill that exists, not a second skill;
- to search the recorded claims for what each new or changed step depends on, where a tool can, and to name a claim only if the step depends on it;
- with `based_on`, to give again the reasons for the steps that are kept, unless one was withdrawn, and that they don't support a new step;
- that an empty `rests_on` is for when the model has looked and there is none;
- what `rests_on` and `drawn_from` name, and never to invent a reason, copy what one says, or give a link that grants access;
- that a skill the person wrote themselves, and wants kept as theirs, isn't for this tool, which would record the harness as its writer: the model gives them the `technes decide` command with the skill's path and its reasons, to run in a terminal, unless they would sooner have it drafted for them;
- that a draft or a trial isn't the person's approval, which they give with `technes decide`.

The server's instructions SHALL say the same in short, after any withdrawn reason. With `--read-only` they SHALL say that no tool changes a skill.

#### Scenario: A client that drops the instructions
- **WHEN** a client passes on only the tools
- **THEN** the model still has each of these rules, in the `draft` tool's description

#### Scenario: A stale skill
- **WHEN** a standing skill rests on a retracted claim and a session starts
- **THEN** the instructions begin with the claim, and the rules for drafting come after it

#### Scenario: A correction whose reason is recorded
- **WHEN** the person corrects a step, a recorded claim states why, and the model has a tool that searches claims
- **THEN** the description has told it to search for that claim before it drafts, and to name it in `rests_on` with the reasons for the steps it keeps

#### Scenario: A procedure the person wrote
- **WHEN** the person says "I wrote this up in ./renew-cert, keep it as mine" to a model that has only the server's tools
- **THEN** the description has told it to give them the `technes decide ./renew-cert` command with its reason flags, and not to call `draft`
