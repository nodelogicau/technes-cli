## Why

Over HTTP, `decide_ask` always refuses and sends the person to `technes decide`
in a terminal. With a hosted workspace that advice can be useless: the workspace
is on the server, and the person may have only Claude on the web or a phone.

It refused because nobody had checked whether a remote host keeps a view's tools
from its model. A spike on 2026-12-29 checked: Claude on the web, on Desktop and
on a phone showed the view over a remote connector and passed on the person's
click, and in none of them could the model see the tools behind it.

## What Changes

- **`technes serve --ask-over-http`** lets `decide_ask` show its view over HTTP, to
  a client that declares MCP Apps. Without it, everything over HTTP stays as it is.
- **It needs a token**, on loopback too. Whoever holds the token can decide as the
  workspace's person, and the help and README say so: it is for a server that
  only one person uses.
- **An answer is accepted in any session of the server that asked**, not only in
  the session where the view was opened.
- **Refusals over HTTP say where to run `technes decide`**: where the workspace is.
- **`decide_ask` no longer tells the model that the person has been shown the view**,
  over stdio too. It says that the client was asked to show it, and names `technes
  decide` in case it didn't appear.
- **The README's table of checked clients** has the spike's results.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`: when the decision view is offered over HTTP, what a refusal there
  says, and the usage errors for the flag.
- `http-serving`: asking over HTTP needs a token.
- `decisions`: a state is good in any session of the process that issued it.

## Impact

- **Code:** `internal/cli/serve.go` (the flag and its checks), `internal/mcp/`
  (`canShowView`, the refusals, the instructions, and where the signing key is
  made). The view, `decide.html`, doesn't change.
- **Docs:** `serve`'s help and the README.
- **Not affected:** stdio, apart from the text of `decide_ask`'s result, the Desktop extension, the format, and every tool the
  model can call.
- **Hosting:** the `memory-workers` gateway doesn't serve technes yet. Turning this
  on there is separate work in that repository (see the design's open questions).
- **intentions-cli** refuses its `terminus_ask` view over HTTP too, but doesn't need
  it in Claude on the web: `intention_firm` asks there with a form.
