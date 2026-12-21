## 1. Lists that depend on the client

- [x] 1.1 Work out, from one report when the server starts, the instructions and the `skill` tool's description for a client with the Skills extension and for one without
- [x] 1.2 Add receiving middleware that gives each `initialize`, `server/discover` and `tools/list` the version for what that request's client declares, under protocol 2026-07-28 and earlier
- [x] 1.3 Order the lists with stale skills first, keep each within 2,000 characters, and past that say how many more there are and to use `query`. Remove the names-only line.
- [x] 1.4 Call it "the technes `skill` tool" in the instructions and the descriptions

## 2. Search

- [x] 2.1 Write the word matching in `internal/mcp`: words, the list of common words, prefix matches, scores, order and the limit of 10
- [x] 2.2 Give the `skill` tool a `query` input, exclusive of `skill` and `file`, and refuse a call with both or neither
- [x] 2.3 Search only what is served, with versions on trial only under `--trial`

## 3. Tests and docs

- [x] 3.1 Test a client that declares the extension and one that doesn't, under both protocol versions: the instructions, the description, and loading by name
- [x] 3.2 Test the limits with three hundred skills, stale skills first, and the note on how many more
- [x] 3.3 Test the search: prefix matches, order, no match, trials with and without `--trial`, and the refusals
- [x] 3.4 Update `README.md`, the `technes` skill and its installed copy, and the bundle's manifest
- [x] 3.5 Run `go test ./...`, `go vet ./...`, golangci-lint, `make bundle`, `technes skill install --check` and `openspec validate skills-at-scale --strict`

## 4. Checking by hand

- [x] 4.1 In Claude Code, ask about something a skill covers without naming it, and record whether the model finds it from the instructions
  - Done on 2026-12-21 with `claude -p` 2.1.353: asked "What's on today?", it loaded `day-view-without-resolve`, which wasn't named to it.
- [x] 4.2 With more skills than fit in the list, record whether the model uses `query` to find one that isn't listed
  - Done on 2026-12-21 with `claude -p` and 60 made-up skills: asked when to water orchids, it called `query` "orchids watering plants", loaded `water-orchids`, which wasn't listed, and followed it.
- [x] 4.3 Record which extensions the installed Claude Code and Claude Desktop declare
  - Claude Code 2.1.353, on 2026-12-21: an interactive session declares `io.modelcontextprotocol/skills` on `skills/list` only, and listed all 60 skills. `claude -p` never declares it.
  - Claude Desktop 19.39161.4, on 2026-12-21, with a wrapper that logged each request: it connects twice, as `claude-ai` and as `local-agent-mode-<extension's display name>`. Both send `initialize` with protocol 2025-11-25 and declare only `io.modelcontextprotocol/ui`. Neither declares the Skills extension or asked for `skills/list`.
