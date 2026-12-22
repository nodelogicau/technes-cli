## Why

Only the person makes a version standing, and today they can do it only at a
terminal with `technes decide`. A person who works with Claude Desktop is told
about a withdrawn reason by `technes serve --mcp`, and then has to leave the conversation
to answer it. In practice the decision is put off, or the model is asked to make
it and has to refuse.

`technes-trial` also showed what the person needs to see when they decide. Reading
three transcripts, they took a withdrawal reported by the agent as the agent
ignoring the skill (transcript 2), never learned that one of two reasons had gone
and kept the skill with full confidence (transcript 3), and named the tool with
themselves when asked who decided (all three).

`intentions-cli` solved the same problem for firming a terminus with an MCP Apps
view (`firm-terminus-by-app-view`, 2026-12-07). The host shows the server's view
in the conversation, the view's buttons call tools that the host keeps from the
model, and the act is written from the person's click. technes can do the same,
and show in the view what `decide` shows at the terminal.

## What Changes

- **New model-visible tool `decide_ask{version}`.** It carries
  `_meta.ui.resourceUri` for the decision view. It checks the version exists and
  that the workspace names a person, tells the model that the person has been
  shown the question and to wait, and writes nothing.
- **New app-only tools, never listed to the model:**
  - `decide_ask_open{version}`, called by the view when it opens. It builds the
    message from the workspace's files and from `particulars`, with the same
    builder as `decide`, and returns it with a signed state: version, digest,
    latest act, message digest and purpose.
  - `decide_ask_answer{state, standing}`, called by the view's buttons. It
    verifies the state, and writes the act through the same check as `decide`:
    `source: {author: person}`, with no harness, model or policy.
- **The view** is one HTML file embedded in the binary
  (`ui://technes/decide.html`). It shows the message, withdrawn reasons first,
  with a button for each standing and **Not now**. Afterwards it tells the model
  the outcome in one sentence through `ui/update-model-context`.
- **The message has rules** of its own, taken from the trial: what was withdrawn
  comes first, every sentence comes from a record, the reasons and who decided
  are kept apart, nothing is recommended, and each button says what it does.
  `technes decide` at the terminal shows the same message.
- **Where it applies:** `technes serve --mcp` over stdio, in a session whose client
  declared `io.modelcontextprotocol/ui` with `text/html;profile=mcp-app`.
  Elsewhere the three tools refuse and name `technes decide`. The app-only tools
  are left out of `tools/list` for other sessions. `--no-ask` turns all of it off, and
  so does `--read-only`. Over HTTP it isn't offered.
- **The server can write the person's act, but not for the model.** *No tool writes
  the person's decision* changes: it still holds of every tool the model can call
  (`draft`, `trial` and `retire` came with `draft-over-mcp`), and the one other write is the
  person's answer in the view.
- **Unchanged:** the format, `validate`, the acts that `decide` writes, and
  `draft`, `trial` and `retire`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `decisions`: a person may also decide in an app view, and what they are shown,
  there and at the terminal, follows the rules of the decision message.
- `mcp-server`: the decision tools, the app-only tools and when they are offered.
- `mcp-bundle`: the manifest lists `decide_ask`.
- `skill-distribution`: the `technes` skill says when to call `decide_ask`.

## Impact

- **Code:**
  - `internal/mcp/decide_ask.go` (new): the three tools and the capability check;
  - `internal/mcp/decide.html` (new, embedded): the view;
  - `internal/mcp/state.go` (new): the signed state, copied from intentions-cli;
  - `internal/mcp/server.go`: the resource, per-session filtering of `tools/list`,
    and instructions that name `decide_ask`;
  - `internal/cli/decide.go`: the message builder moves where both can use it,
    and the act's check is shared.
- **Copied from intentions-cli**, with origin headers: the capability check, the
  signed state, the `tools/list` filter and the view's postMessage code.
- **Clients:** checked in Claude Desktop, local agent mode, over stdio. claude.ai
  and remote connectors are not covered: over HTTP the tools refuse.
- **Docs:** the `technes` skill and its installed copy, README, `docs/`, the
  server's instructions.
- **Other repos:** none. The `particulars show` verb this relies on is in
  particulars 0.26.0.
