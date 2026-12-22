## Why

When a person corrects how something was done, the reason is often recorded already, as a claim. In the first technes-bench report an agent (Claude Haiku 5.5) drafted a new version after such a correction and never named the claim: it failed all 12 `keep/offer` runs, 11 of them for this. A tool that searches claims was offered every time, and it was never called. Some drafts gave `[]`, and others gave the earlier version's claim, which says nothing about the new step. A draft like that can't be found stale when its real reason is withdrawn.

The `draft` tool says what `rests_on` names, and never says to look for it.

## What Changes

- The `draft` tool's description, its `rests_on` argument and the server's instructions say to search the recorded claims for what each new or changed step depends on, and to name a claim only if the step depends on it.
- They also say to give again the earlier version's reasons for the steps that are kept. Without this, an agent that looks for a new reason tends to give only that one.
- An empty list is for when the agent has looked and found nothing.
- The `technes` skill says to search the claims before recording a new one, and that an earlier version's reasons don't support a new step.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`: what the drafting rules say about finding reasons.
- `skill-distribution`: the skill says to search the claims first.

## Impact

- `internal/mcp/write.go` and `internal/mcp/server.go`: wording only. No tool, argument, result or refusal changes.
- `skills/technes/SKILL.md` and its installed copy. Three lines that repeated something said elsewhere are cut, to stay within the size limit.
- Technes still searches no claims itself. It names `claim_find` of particulars as an example, and an agent without such a tool goes on as before.
