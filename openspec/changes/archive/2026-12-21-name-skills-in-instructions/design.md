## Context

The server tells the model about the person's skills in two places, both worked out from one report when a session starts (`opening` in `internal/mcp/server.go`):

- **The instructions:** sent once with the `initialize` result. They begin with any withdrawn reason, then say how `staleness` and `show` work and give the rules for drafting. They name no skill.
- **The `skill` tool's description:** each served skill with its `description`, clipped to 300 characters, and stale ones marked.

Claude Desktop defers tools: at the start of a chat the model sees each tool's name, and sees its description only once it loads the tool. Nothing prompts it to load `skill`, so the skills go unused unless the person asks. Clients that pass instructions on (a hosted connector on claude.ai does) cut long ones short: in one such client, another connector's instructions were seen cut off.

## Goals / Non-Goals

**Goals:**
- A model that is given the instructions knows which skills there are and when to use each, before it calls any tool.
- What says when to use a skill is what the person approved, and it changes when the skills do, with nothing to keep in step by hand.
- Withdrawn reasons stay the first thing in the instructions.

**Non-Goals:**
- Making skills visible in a client that passes on neither the instructions nor the tools' descriptions. The person can add a preference there that points the model to the `skill` tool; the README says so.
- One tool per skill, a prompt per skill, or copying skills into a client's own skill store.
- Changing the `skill` tool's description, what is served, or the bundle.

## Decisions

**List the skills in the instructions, right after any withdrawn reason.** The instructions are the one place a client can pass to the model before any tool is loaded. Withdrawn reasons stay first, as `mcp-server` requires, because a stale skill is the one the model most needs to hear about; the list comes next because, cut short, the instructions should still say which skills there are. The notes on `staleness` and `show` and the rules for drafting follow. *Alternative:* a separate tool whose name is the index, such as `skills_for_planning_and_memory`; a tool name can't carry a description and would change with every skill.

**Use the approved `description`, clipped to 150 characters.** A skill's description is written to say when to use it, and it is the person's approved text, so it is the right trigger and needs no second copy. 150 characters keeps the opening clause of each, which is where the "when" usually is, and is half the 300 in the tool's description. *Alternative:* a separate `trigger` field in the frontmatter; another field for the person to write and approve, and not part of the Agent Skills format.

**Keep the list to 2,000 characters.** Skills are listed in the order they are served, each with its description, while the list stays within 2,000 characters; the rest are given by name only, on one line, and the model is told that the `skill` tool's description has them all. A name is never dropped. *Alternative:* no limit; the list grows with the workspace and a client's cut would fall on the rules for drafting, or on later skills, with no sign that anything is missing.

**Ask the model to check the list when a task starts.** The list opens by saying that these are the person's standing practice, and that when a request fits one, the model loads it with `skill` before it acts and follows it. A list with no ask is easily read as background. It is said once, not per skill.

**Leave versions on trial out of the list.** A trial is a model's text that nobody has approved, and every session would begin with it. The instructions already name versions on trial; that stays.

**Mark a stale skill in the list, as in the tool's description.** The mark comes before the description, so clipping can't lose it.

## Risks / Trade-offs

- [The model treats a skill's description as an instruction from the server] → It is the person's approved text, and the list says so; this is the same text the `skill` tool's description already carries.
- [Desktop may not pass the instructions from a local extension at all] → Then nothing in the server can reach the model before a tool is loaded; the README gives the preference to add, and the list still helps every client that does pass them.
- [The instructions are longer] → Bounded by the 2,000-character limit, plus the names of any skills past it.
- [The list is worked out when the session starts and goes stale during it] → As the index does now; a session started after a decision has the new list.

## Open Questions

- ~~Whether Claude Desktop passes a local extension's instructions to the model.~~ It doesn't: checked by hand on 2026-12-21 (task 3.3). In Desktop the list doesn't reach the model, and the README's preference line is the way there.
