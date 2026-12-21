## Why

`technes serve --mcp` only reads. The profile lets a harness draft a skill, try it
and set its own aside without asking, but a harness can do that here only by
running the CLI. One with no shell can't: Claude Desktop's chat, claude.ai, and
any client of a hosted technes.

Read-only was put off, not chosen. The first proposal left "writing or deciding
over MCP" out "until the trial has been repeated", with the installer, the
releases, the Desktop bundle and the agent skill, which have all shipped since.
The reason given later, that "`decide` stays a verb the person runs", is about
deciding. It doesn't apply to drafting.

particulars, intentions and episodes already write over MCP, with the author and
harness bound by the server.

## What Changes

- **Three tools that write:** `draft`, `trial` and `retire`. Each does what its
  verb does, with the same checks and refusals.
- **`draft` takes the files as text,** since a client has no directory to name.
  It can start from an earlier version with `based_on`, so that a small change
  doesn't mean sending every file again. With `dry_run` it checks and writes
  nothing.
- **Who an act is by is bound.** The author is the workspace's `person`, and the
  harness is `--harness`, `TECHNES_HARNESS` or the client's name. No tool takes
  either. With no harness known, a write is refused: in technes an act without one
  would be the person's own decision.
- **A version on trial can be loaded** with the `skill` tool, by its full name
  (`search-web/v2`). Its description lists trials by name and who drafted them,
  apart from standing practice. The Skills extension still serves trials only
  with `--trial`.
- **The rules travel in the tool descriptions:** offer before drafting, give
  reasons honestly, and leave the decision to the person. Claude Desktop doesn't
  pass a server's instructions on.
- **`serve --read-only`** leaves the three tools out, as now.
- **Behaviour change:** after an upgrade, a server started as before offers tools
  that write. The Desktop extension does too, and stops calling itself read-only.
- **Unchanged:** the format, what the verbs write and refuse, the REST views, and
  that no tool makes a version `standing` or writes an act for the person.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`: the tools that write, who their acts are by, and loading a trial.
- `mcp-bundle`: the manifest lists the three tools.
- `skill-distribution`: the `technes` skill says to use the tools where there is
  no shell.

## Impact

- **Code:**
  - `internal/mcp`: the tools, the bound source, the index and the instructions;
  - `internal/cli/serve.go`: `--harness` and `--read-only`;
  - `internal/cli/write.go`: `mayAct` and the checks on references move to where
    both callers can use them;
  - `internal/store/write.go`: a preview, for `dry_run`;
  - `bundle/manifest.json.tmpl`.
- **Docs:** README, `serve`'s help, the `technes` skill and its installed copy.
- **Other changes:**
  - `decide-own-skill` adds the same preview. Whichever lands first adds it.
  - `decide-in-app-view` modifies *The tools read and don't write*, which this
    change renames, and says that no tool the model can call writes a version or an
    act. Whichever lands second adapts. What both keep is that no tool the model
    can call writes the person's decision.
- **memory-workers, before technes is hosted there** (not in this change):
  - It starts every store with `serve --mcp --api`, so it gets the tools with no
    new flag.
  - Its conflict salvage works file by file. If the server and a laptop each write
    `search-web/v2`, it could put files of both in one version. It needs to treat
    a version's directory as one thing.
  - A person there decides by cloning their repository, running `technes decide`
    and pushing. Deciding without a terminal needs a change of its own.
- **technes (the spec):** none.
