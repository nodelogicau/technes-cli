## Why

particulars, intentions and episodes find a workspace through a pointer file,
`.dkf`, `.intentions` or `.episodes`, and can say which workspace they found and
how. technes can do neither. From a directory that isn't in a workspace, such
as the root of `technes-trial`, whose workspace is in `technes/`, every verb
needs `--workspace` or `TECHNES_WORKSPACE`. There is also no way to ask which
workspace a verb would use, or which claims it would check.

## What Changes

- **A `.technes` pointer.** Its first line that isn't blank or a comment is a
  path to a workspace: relative to the pointer's directory, or absolute. The
  upward search follows the nearest pointer, checking each directory for a
  workspace `technes.yaml` first. `--workspace` and `TECHNES_WORKSPACE` may
  name a directory that holds a pointer. A pointer is followed one hop, and one
  that doesn't name a workspace is the no-workspace error (exit 5), never a
  fallback to the search.
- **`technes workspace`** prints the workspace that would be used and how it
  was found (`flag`, `env`, `marker` or `pointer`), with the pointer followed,
  its `format` and `person`. It also says where claims would be looked up:
  given by `--claims` or `TECHNES_CLAIMS`, found by `particulars` from the
  workspace, or not found. The siblings report only the workspace. technes
  adds the claims because they're looked up from the workspace, not from the
  current directory, so a `.dkf` beside a `.technes` isn't the one used.
- **`technes workspace pointer [dir] [--at D] [--force]`** writes a `.technes`
  pointer to a workspace that exists. The path is relative when the workspace
  is at or below the pointer's directory, and absolute, with a note that it is
  machine-specific, otherwise. It refuses to write in a directory that has a
  `technes.yaml` or that is inside a workspace. A pointer inside a skill
  version would change the version's digest and take it out of standing.
- **`technes init [dir] --pointer`** also writes `./.technes` naming the new
  workspace.
- Refusals use technes's exit codes. Replacing a pointer that names another
  workspace without `--force` is a refused write, exit 2. The siblings use
  exit 1 for it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli-interface`: finding the workspace follows `.technes` pointers.
- `workspace`: `init --pointer`, and the new `workspace` and
  `workspace pointer` verbs.

## Impact

- **Code:**
  - `internal/store`: `Find` reports how the workspace was found and follows
    pointers. New functions read and write a pointer, adapted from
    episodes-cli's `internal/store/workspace.go` with an origin comment.
  - `internal/cli`: a new `workspace.go` holds `workspace` and
    `workspace pointer`. `init` gains `--pointer`, and `--workspace` gets new
    help text.
  - `internal/claims`: a way to ask `particulars` which workspace it would use
    from a directory, for `technes workspace`.
- **Docs:** the README's verb table and its section on finding the workspace.
  The `technes` skill, its test of the verbs it names, and the installed copy.
- **MCP:** `serve --mcp`, or `mcp` until `rename-mcp-to-serve` lands, finds a
  workspace through a pointer like every other verb. Nothing else changes.
- **Other changes:** `rename-mcp-to-serve` and `decide-in-app-view` don't touch
  discovery. If this one lands first, they apply unchanged.
- **Other repos:** none. `technes-trial` could add a `.technes` at its root, but
  that is its own decision.
