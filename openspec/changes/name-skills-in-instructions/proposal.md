## Why

A person's standing skills are named only in the `skill` tool's description, and some clients don't show the model a tool's description until the tool is loaded. In Claude Desktop the model sees the technes tool names at the start of a chat, but not the skills or when to use them, so a skill is used only when the person asks for it. The server's instructions are sent once, when the session starts, and they name no skill.

## What Changes

- The server's instructions list each standing skill it serves, by name, with when to use it: the `description` the person approved, clipped shorter than in the `skill` tool's description. They ask the model to check the list when a task starts, and to load a skill that fits with the `skill` tool before it acts.
- The list comes right after any withdrawn reasons, which stay first, and before everything else, so that a client that cuts the instructions short still passes it on. A stale skill is marked in it as it is in the `skill` tool's description.
- The list is kept within a size limit. Past it, the remaining skills are listed by name only, and the model is pointed to the `skill` tool's description for the rest.
- Versions on trial stay out of the list. The instructions still name them, as they do now, and with `--trial` the `skill` tool's description still gives their text.
- The `skill` tool's description is unchanged, for clients that drop the instructions.

## Capabilities

### New Capabilities
<!-- none -->

### Modified Capabilities
- `mcp-server`: the instructions name the standing skills and when to use each, after any withdrawn reasons, within a size limit.

## Impact

- `internal/mcp/server.go`: `instructions` and `opening`, which already work out the served skills for the index.
- Tests in `internal/cli` for the instructions, and for their order and size.
- `README.md`, where it describes what the server tells the model.
- It builds on `draft-over-mcp` (PR #13), which changed the instructions, and should be implemented after that merges.
- No change to the tools, the bundle or what is served.
