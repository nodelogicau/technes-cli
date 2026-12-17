## Why

particulars, intentions and episodes all serve their workspace with
`serve --mcp`. technes is the only one of the four that uses a verb named
`mcp` instead. Someone who has set up one of the others will look for `serve`,
and an agent that learnt the family's verbs will guess it. v0.1.x has been out
for a day, so renaming it now costs almost nothing.

## What Changes

- **BREAKING:** `technes mcp [--trial]` becomes `technes serve --mcp [--trial]`.
  The server, its resources, tools and instructions are unchanged.
- `technes serve` without `--mcp` is refused as a usage error (exit 2), naming
  `--mcp`, as `serve` is in the other three. Requiring the flag leaves room for
  `--api` and `--http` later without changing what plain `serve` does.
- **BREAKING:** `mcp` is removed with no alias. Running it is an unknown verb
  (exit 2), like any other.
- `serve`, like `mcp` before it, doesn't take `--json`.
- The README verb table and client setup, the `technes` skill and its installed
  copy, and the help text say `serve --mcp`.
- Released as v0.2.0, since the change breaks a published command.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`: the server is started by `technes serve --mcp`, and `serve`
  without `--mcp` is refused.
- `cli-interface`: the verb exempt from `--json` is `serve`, not `mcp`.
- `skill-distribution`: the skill says that every verb but `decide` and `serve`
  takes `--json`.

## Impact

- **Code:** `internal/cli/mcp.go` becomes `serve.go`, with the command renamed
  and the `--mcp` flag added. `internal/cli/root.go` registers it. The tests
  that start the server or list verbs (`mcp_test.go`, `write_test.go`) use
  `serve --mcp`. The `internal/mcp` package keeps its name: it is what is
  served, not the verb.
- **Docs:** `README.md`, `skills/technes/SKILL.md`, `skills/skills_test.go` and
  `.claude/skills/technes/SKILL.md`.
- **People:** anyone whose MCP client runs `technes mcp` must change it to
  `technes serve --mcp`. The release notes for v0.2.0 say so.
- **Other changes:** `decide-in-app-view` is in progress and names
  `technes mcp` and `technes mcp --no-ask`. Whichever of the two lands second
  updates those mentions. `--no-ask` would become a flag of `serve`.
- **Other repos:** none.
