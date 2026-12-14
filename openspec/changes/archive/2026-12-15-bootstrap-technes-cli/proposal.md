## Why

`technes/0.1` can be validated and not yet used: nothing writes a version or an act, and
nothing tells a person that a skill's reason was withdrawn. The other three formats in
the family each have a CLI that does this for theirs, with an MCP server in it.

A small trial by hand (`technes-trial`, December 2026, seven runs and one reader) says what
to build first. An agent given a staleness report raised the withdrawn reason in both cases
it was tried on. An agent given the reasons as prose raised it in neither, and one with the
technes files alone in one of two. The reader also took the person who found a reason for
the person who approved the skill. One run per cell proves nothing, so this change builds
only what a repeat of the trial needs.

## What Changes

- **The validator becomes `technes validate` in a family CLI.** It was brought here from the
  technes repository with its history. **BREAKING:** exit codes become the family's, so a
  breach is 4 and not 1.
- **`init`** makes a workspace for one named person.
- **`draft`** writes the next version of a skill, and its first act. **`trial`** and
  **`retire`** set a harness's own version's standing.
- **`decide`** writes the person's own act. It needs a terminal, and shows the skill, its
  reasons, and any that were withdrawn, before it asks.
- **`list`** and **`show`** give standing, who recorded each reason, and separately who
  decided about the skill.
- **`stale`** names each version that rests on a withdrawn claim, with the reason first. It
  asks the `particulars` command, when there is one.
- **`index`** rebuilds or checks the index.
- **`mcp`** serves the person's standing skills over the MCP Skills extension, and reports
  withdrawn reasons in its instructions and through a tool. It writes nothing.

## Capabilities

### New Capabilities

- `cli-interface`: JSON output, exit codes, finding the workspace, and who an act is by.
- `workspace`: `init`.
- `skill-writing`: `draft`, `trial` and `retire`, and what a harness is refused.
- `decisions`: `decide`.
- `reading`: `list` and `show`.
- `staleness`: `stale`, how a claim is looked up, and what is said when it can't be.
- `act-index`: `index`, and keeping it up to date on each write.
- `mcp-server`: `mcp`.

### Modified Capabilities

None.

## Impact

- New packages beside `internal/validate`, and dependencies on `spf13/cobra`,
  `google/uuid` and `modelcontextprotocol/go-sdk`, as the siblings have.
- **It needs something particulars doesn't have.** No JSON output of `particulars` 0.25.0
  gives a retraction's reason, date or kind; it says only that a claim is retracted and what
  superseded it. The change is proposed in `particulars-cli`, with the maintainer's agreement.
  Until then `stale` says that the reason isn't available.
- `technes`: once this repository is published, `cli/` is removed there and its README links
  here. That is a change of its own in that repository.

Out of scope until the trial has been repeated: an installer, releases and a Claude Desktop
bundle; a hosted connector in `memory-workers`; writing or deciding over MCP; acts under a
policy; an agent skill that teaches the tool; and a benchmark.
