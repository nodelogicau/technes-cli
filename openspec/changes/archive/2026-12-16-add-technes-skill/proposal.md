## Why

An agent that meets technes has only `--help` to go on. The CLI refuses a bad
write, but it can't supply the judgement around it: when a way of working is worth
a skill, which reasons to give, that approval is the person's, and that a withdrawn
reason is told before anything else. `particulars`, `episodes` and `intentions`
each ship a skill that teaches this, with `skill show` and `skill install`. technes
has none.

## What Changes

- A `technes` agent skill, embedded in the binary and stamped with its version.
- `technes skill show` and `technes skill install`, as in `episodes`: the presets
  `claude`, `copilot`, `agents`, `cursor` and `agents-md`, `--user`, `--dir`,
  `--file`, `--force`, ownership markers, and `--check`, which exits 4 on drift.
  Neither needs a workspace.
- What the skill teaches. Above all:
  - **Offer first.** When the agent sees a way of working worth keeping, it says
    so and drafts only after the person agrees.
  - **Cite a URL when there is no claim to cite.** Without `particulars`, a reason
    is the URL of where the rule is stated, such as an issue or a document.
    `--no-claims` is for when nothing states it, and the agent says so.
  - **The person decides.** The agent asks them to run `technes decide`. It never
    runs it for them, and never writes an act by hand.
  - **A withdrawn reason comes first**, and keeping, changing or retiring the skill
    is left to the person.
- `technes list --json` gains `person`, so that an agent can learn whose workspace
  it is before anything has been drafted.
- This repository installs the skill for Claude Code, and CI checks it with
  `skill install --check`.

The MCP server is unchanged. The skill is neither served nor put in its
instructions.

## Capabilities

### New Capabilities

- `skill-distribution`: the embedded `technes` skill, what it teaches, and
  `skill show` and `skill install`.

### Modified Capabilities

- `reading`: `list --json` gives the workspace's person.

## Impact

- New `skills/technes/SKILL.md` and a `skills` package that embeds it, copied from
  `episodes-cli` with the names changed. That is the fourth copy of about 780
  lines. A shared module is left for later.
- `internal/cli`: a `skill` command. `internal/practice`: `person` on the listing.
- `.claude/skills/technes/SKILL.md`, a CI step and the README.
- No new dependency. The `technes-trial` cells are unaffected: they load project
  settings only, and the skill is not put in their projects.
