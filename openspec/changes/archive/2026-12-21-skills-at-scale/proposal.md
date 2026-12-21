## Why

The server puts its list of skills in two places: the instructions, and the `skill` tool's description. Both grow with the workspace. Past 2,000 characters the instructions still name every skill on one unbounded line, and the tool's description has no limit at all. A person who keeps hundreds of skills would fill a client's context with them, or have them cut off where nobody can see. The MCP Skills extension is the way out: a client that supports it lists skills itself and fetches each one only when it needs it. The server already offers the extension, but it sends the full lists to every client, including ones that use the extension. Not every client uses it: `claude -p` in 2.1.353 doesn't, and neither does Claude Desktop 19.39161.4. An interactive Claude Code session does, but declares it only when it asks for `skills/list`, and not when it asks for the instructions or the tools. So the lists outside the extension need a fixed size, and a way to find a skill that isn't in them.

## What Changes

- **A client that declares the extension:** when a client declares `io.modelcontextprotocol/skills` as it asks for them, the instructions and the `skill` tool's description list no skill. They say that the skills come through the extension. Withdrawn reasons stay first in the instructions.
- **A client that doesn't:** both lists are kept within 2,000 characters. Stale skills come first, so the limit can't drop their mark. Past the limit, the list says how many more skills there are and how to search for them. **BREAKING** for the instructions: the names-only line that named every skill past the limit is removed.
- **Search:** the `skill` tool takes `query` in place of `skill`. It gives up to 10 served skills whose name or description share words with the query, most matches first, each with its description. Versions on trial are searched only with `--trial`.
- **Naming:** the instructions and descriptions call it "the technes `skill` tool", so that a model doesn't confuse it with a client's own skill tool, such as Claude Code's `Skill`.

## Capabilities

### New Capabilities
<!-- none -->

### Modified Capabilities
- `mcp-server`: the lists of skills depend on whether the client declares the Skills extension, have a fixed size, and the `skill` tool can search. This modifies "Withdrawn reasons reach the model without being asked for", "The tools that read" and "The skills reach the model before a tool is loaded".

## Impact

- `internal/mcp/server.go` and `internal/mcp/skills.go`: the instructions and the tool's description are worked out per request, from what the client declares, and `load` gains the query.
- A new word-matching search over the served skills, in `internal/mcp`. It needs no new dependency.
- Tests in `internal/cli`: a client that declares the extension, the limits, and the query.
- `README.md` and the `technes` skill, where they describe the `skill` tool. The bundle's manifest gets the tool's new description.
