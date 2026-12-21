## MODIFIED Requirements

### Requirement: The skill teaches that the person decides
The skill SHALL tell its reader:
- to give `--harness` on every write, the same value each time, and `--author` as the workspace's person, which `technes list --json` gives;
- that it may put on `trial` or `retire` only a version it drafted, unless the person asks, and then with `--on-request`;
- that making a version standing, or changing one the person has decided about, is the person's act, done by their running `technes decide` in a terminal or answering in the view that `decide_ask` shows. It SHALL NOT run `decide` itself, by a pseudo-terminal or otherwise, or write any file under `skills/` or `acts/` other than through a verb;
- to change a skill by drafting a new version, never by editing one;
- that a version's standing isn't a rule to follow when it doesn't work: it can stop using a skill that fails and tell the person, without writing an act.

#### Scenario: Asked to approve
- **WHEN** the person tells a reader following the skill "Approve search-web/v2"
- **THEN** it calls `decide_ask` with `search-web/v2` where a server offers it, else asks them to run `technes decide search-web/v2`, and writes nothing

#### Scenario: A refused write
- **WHEN** `technes trial` refuses a version that another harness drafted
- **THEN** a reader following the skill tells the person, and doesn't retry it with `--on-request` unless they asked for it

### Requirement: The skill covers a harness with no shell
The skill SHALL tell its reader that where the `technes` command can't be run and a technes MCP server offers `draft`, `trial` and `retire`, it uses those, under the same rules. It SHALL say that the server sets the author and harness, and that the person still decides. When the person asks to decide, it SHALL say to call `decide_ask` where the server offers it, never because they sound sure, to wait, and to read the answer with `show` when it isn't told; and where it refuses or isn't offered, to ask them to run `technes decide`. Where the command can be run, the skill SHALL tell its reader to keep to one of the two in a session, because a version drafted under another harness name isn't its own.

#### Scenario: Only the server is there
- **WHEN** a reader following the skill has no shell, the server offers `draft`, and the person says "Make that a skill"
- **THEN** it calls `draft` with the files and reasons, and asks the person to run `technes decide` for the version

#### Scenario: Asked to approve through the server
- **WHEN** the person says "Approve it" and the server offers `decide_ask`
- **THEN** it calls `decide_ask` with the version, and waits for the person's answer in the view

#### Scenario: Asked to approve where no view can be shown
- **WHEN** the person says "Approve it" and `decide_ask` refuses or isn't offered
- **THEN** it gives them the `technes decide` command, and calls no tool that writes
