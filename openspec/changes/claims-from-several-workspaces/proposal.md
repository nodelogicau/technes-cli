## Why

A person may keep one technes workspace and several particulars workspaces:
one per project, and a personal one. A skill can rest on claims from any of
them. technes looks claims up in one workspace only, given by `--claims`, by
`TECHNES_CLAIMS` or found by `particulars` from the technes workspace. A claim
kept anywhere else is unresolved, so its retraction is never reported.

technes/0.1 lets a `rests_on` entry be any string, and a particulars id is
unique, so a bare id needs no namespace to be found. What it needs is a list of
places to look, and a rule for when two of them answer differently.

## What Changes

- **`--claims` may be given more than once**, and `TECHNES_CLAIMS` may hold a
  list of workspaces separated as `PATH` is (`:`, or `;` on Windows). Order
  doesn't matter. With neither, the one workspace `particulars` finds from the
  technes workspace is used, as now. Nothing goes in `technes.yaml`.
- **Every workspace is asked about every id**, in parallel, each with the
  existing timeout. A lookup doesn't stop at the first workspace that has the
  id, because a disagreement would then go unseen and the answer would depend
  on the order.
- **Answers are combined.** Found in one workspace: its answer. Found in
  several that agree: that answer. Found in several where any says withdrawn:
  **withdrawn**, naming the workspaces that withdrew it and those where it
  still stands. Found nowhere: unresolved, saying how many workspaces were asked
  and naming any that couldn't answer.
- **A workspace that fails is set aside alone.** No `dkf.yaml`, a timeout or a
  failed command marks that workspace; the others are still asked.
- **Each reason says where it was found.** JSON gains `found_in`: each
  workspace's `root`, its `id` from `particulars workspace`, and what it said.
  Text names a workspace by the base name of its root, and only when more than
  one was asked, so the output for one workspace is unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `staleness`: claims are looked up in every workspace given, and a claim
  withdrawn in any of them is withdrawn, with the disagreement named.
- `reading`: `show` says which workspace held a reason when several were asked.

## Impact

- **Code:**
  - `internal/claims`: `Lookup` holds a list of workspaces, each with its own
    sticky failure and its id. `Reason` gains `found_in`. The combining rule is
    one function with its own tests.
  - `internal/cli/root.go`: `--claims` becomes a string slice, and
    `TECHNES_CLAIMS` is split with `filepath.SplitList`. Every verb that takes
    `--claims` (`stale`, `show`, `lineage`, `decide`, `serve`) gets it.
  - `internal/practice/text.go`: the stale and show wording for a disagreement
    and for a workspace name.
- **Docs:** the README's section on where claims are looked up, and its MCP
  example. The `technes` skill if it names `--claims`.
- **Cost:** a skill with three reasons and five workspaces runs `particulars`
  fifteen times. They run in parallel, so a report takes about as long as the
  slowest workspace.
- **Other changes:**
  - `add-workspace-pointer` reports `claims` as one place. If it lands first,
    this change makes `claims` a list in `technes workspace`. If this lands
    first, that change reports a list. Each entry keeps `given_by`, `root` and
    `note`.
  - `rename-mcp-to-serve` renames the verb that takes `--claims`, and nothing
    else here.
  - `decide-in-app-view` builds its message from the same reasons, so it shows
    a disagreement as `stale` does.
- **technes (the spec):** the reading of "withdrawn by whoever keeps it" as
  "by any workspace that keeps a copy" goes in `SPEC-FEEDBACK.md`, beside the
  question of a qualified claim reference. Nothing in technes/0.1 changes.
- **Not in this change:** qualified references such as
  `urn:dkf:<workspace-id>:clm_…`, which wait for DKF to define them; remote
  workspaces; and `draft` checking that a reference resolves.
