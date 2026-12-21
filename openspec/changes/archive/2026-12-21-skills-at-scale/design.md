## Context

`New` in `internal/mcp/server.go` works out the instructions and the `skill` tool's description once, when the server is made, and gives them to the SDK as fixed values. Every client gets the same text. The Skills extension is offered in the server's capabilities, and `skills/list` and `skills/get` are answered, and an interactive Claude Code 2.1.353 session uses `skills/list` (found while implementing this, task 4.3). It declares `io.modelcontextprotocol/skills` on that request only: its `server/discover` and `tools/list` declare only `io.modelcontextprotocol/tasks`, as every request of `claude -p` does. Claude Desktop 19.39161.4 declares only `io.modelcontextprotocol/ui`, and never asked for `skills/list`. Both show the model a tool's name and not its description until the tool is loaded. Claude Code passes the instructions on, and Desktop doesn't.

With the go-sdk v1.9.1, a request's `ClientCapabilities()` gives what the client declared. Under protocol 2026-07-28 that comes in every request's `_meta`. Under earlier versions it comes from the session's `initialize`. Receiving middleware already wraps the server's methods, in `registerSkills`.

## Goals / Non-Goals

**Goals:**
- A client that declares the extension gets no list of skills outside it.
- For other clients, what the lists cost in context is bounded, however many skills there are, and every served skill can still be found.
- The model can't confuse technes's `skill` tool with a client's own.

**Non-Goals:**
- Ranking by meaning, such as embeddings, or any new dependency.
- Changing what `skills/list` and `skills/get` serve, or the files served.
- Making Desktop pass on the instructions.

## Decisions

**Decide per request, in middleware.** A receiving middleware rewrites the `instructions` in the result of `initialize` and `server/discover`, and the `skill` tool's description in the result of `tools/list`, from what that request's client declared. Both texts are still worked out from one report when the server starts: one version for clients with the extension and one for clients without it. Over HTTP several clients share a server, and each gets its own. *Alternative:* work them out when a session starts. Under 2026-07-28 there is no session to start, and over stdio it would change nothing.

**With the extension, the instructions keep the withdrawn reasons and say where the skills are.** The withdrawn reasons are not part of the extension, so they stay first. Then one line says that the person's standing skills are listed through the Skills extension and are to be loaded through it before relying on one. The `skill` tool's description says to use the extension, and the tool keeps working for a client that calls it anyway. *Alternative:* leave the tool out for such clients. A model may still call it by name, and tools are listed before most clients consult the extension.

**One limit of 2,000 characters for each list, with stale skills first.** In the instructions and in the tool's description, stale skills come first, then the others in name order, then versions on trial in the tool's description. Each list gives skills while it stays within 2,000 characters. The descriptions are clipped to 150 characters in the instructions and to 300 in the tool's description, as now. Past the limit, one sentence says how many more there are and to find them with `query`. Putting stale skills first means the limit can't drop the mark that the model most needs to see. *Alternative:* keep the names-only line. Names alone still grow without a limit, which is the problem this change solves.

**Search by shared words.** Text is split into words of Unicode letters and digits, lowercased, and words shorter than three characters are dropped, along with a short list of common English words ("the", "and", "for", "with", "when", "what", "that", "this", "you", "your", "from", "into"). A query word matches a skill's word when either begins with the other, so "plan" matches "planning" and "plans". A skill's score is 2 for each query word that matches a word in its name, plus 1 for each that matches its description. Skills scoring 0 are left out. The rest are ordered by score, then stale first, then by name, and the first 10 are given. Each result has the name, the stale mark where it applies, and the description clipped to 300 characters, as text in the same form as the tool's description. *Alternatives:* BM25 or embeddings. Both rank better on large sets, but they need more code or a dependency, and word matching over a few hundred descriptions is enough to find a skill whose name is known only roughly.

**`query` and `skill` are exclusive.** Exactly one is given. `file` is only allowed with `skill`. A call with both, or with neither, is refused, as other bad arguments are.

**What is searched is what is served.** The search covers the standing skills that are served, and versions on trial only with `--trial`, by the same rules as the tool's description. A trial's own text is never searched without `--trial`, because nobody approved it.

**The name says whose tool it is.** The instructions and the descriptions say "the technes `skill` tool". In a test, a model summarised the instructions as "load it with the Skill tool", which is Claude Code's own tool and can't load technes skills. *Alternative:* rename the tool to `technes_skill`. That breaks the bundle's manifest and the habits of existing clients, and the wording alone removes the ambiguity.

## Risks / Trade-offs

- [Claude Code declares the extension only on `skills/list`, so it gets the lists as well as its own] → Each is within 2,000 characters, and a skill can be loaded either way. The server can't know at `server/discover` what a client will declare later, and guessing from the client's name would be wrong for `claude -p`. A client that declares the extension when it connects gets no list.
- [A client declares the extension but doesn't show skills to the model] → It gets no list from technes. The `skill` tool still loads and searches, and its description says so. The server follows what the client declares.
- [Rewriting results in middleware depends on the SDK's result types] → Tests check the instructions and the description that a client actually receives, under both protocol versions.
- [Word matching misses synonyms] → The model can search again with other words, and the description says that searching with a few distinct words works best.
- [**BREAKING:** the names-only line goes] → A client without the extension and without loading the tool no longer sees every name. It sees the count and how to search, which is bounded.

## Migration Plan

Nothing to migrate. Clients get the new texts the next time a session starts, and a client that sends neither `skill` nor `query` is refused with a message that names both.

## Open Questions

- Whether a later Claude Code declares the extension when it connects, and whether a later Claude Desktop declares it at all.
