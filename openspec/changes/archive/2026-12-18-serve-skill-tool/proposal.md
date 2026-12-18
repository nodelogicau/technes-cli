## Why

technes serves skills only through the MCP Skills extension: `skills/list`,
`skills/get`, and reads of `skill://` URIs that `resources/list` leaves out.
A test with Claude Desktop on 2026-12-17 showed what that costs. Both its chat
client (`claude-ai`) and its agent mode called `initialize` and `tools/list`.
The chat client also called `resources/list`, and got an empty list. Neither
advertised or used the Skills extension. In agent mode, the server's
instructions didn't reach the model either.

All the model saw were the `show` and `staleness` tools. It could neither
learn that a skill exists nor read one. A hosted technes reached from claude.ai
or Desktop as a connector would be just as blind.

Tools are the one thing every client passed on intact, descriptions included.

## What Changes

- **A read-only `skill` tool loads a served skill's file**: `SKILL.md` by
  default, or another file of the version given as `file`. It returns the
  bytes the person approved, unchanged. It serves exactly what the Skills
  extension serves, and nothing that isn't served.
- **The tool's description is the index.** When a session starts, it lists
  each served skill's name and the `description` from its frontmatter. Each
  skill that rests on a withdrawn reason is marked as such and pointed to
  `staleness`. A model therefore learns what skills there are, and which are
  stale, without the instructions and without a call.
- **Each served `SKILL.md` is listed in `resources/list`**, with its name and
  description, so a client like Desktop chat can offer it to attach. The
  other files are still read by URI, as now.
- The Skills extension, `skill://` reads and the instructions are unchanged
  for the clients that use them.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`:
  - "Standing skills are served": `SKILL.md` files are also listed as
    resources.
  - "Withdrawn reasons reach the model without being asked for": the `skill`
    tool's description carries the stale marks too.
  - "The tools read and don't write": adds the `skill` tool.

## Impact

- **Code:** `internal/mcp`:
  - the `skill` tool and its description, built from `s.skills()` and the
    same stale report the instructions use;
  - a `resources/list` that includes each served `SKILL.md`;
  - the comment that kept files out of `resources/list` changes.
- **Over HTTP** (`serve-over-http`): the description is built per session, as
  the instructions are. No dependency either way. Whichever change lands
  second builds it in the per-session constructor.
- **Docs:**
  - README's MCP section: the tool, and why it exists beside the extension.
  - The `technes` skill: one line saying that a harness without the Skills
    extension loads skills with the `skill` tool. It has to stay under the
    10,000-byte limit.
