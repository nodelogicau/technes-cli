## Why

`particulars`, `intentions` and `episodes` each ship a Claude Desktop extension
(`.mcpb`) with every release, and technes doesn't. Until v0.3.0 one wasn't
worth shipping, because Desktop's clients use neither the MCP Skills
extension nor, in agent mode, the server's instructions. The model saw only
`show` and `staleness`, so it could neither find nor read a skill.

v0.3.0 added the `skill` tool and listed each `SKILL.md` in `resources/list`.
A test bundle on 2026-12-18 showed this working:
- both Desktop clients got the tool, with the stale skill marked in its
  description;
- the model called `staleness`, then `show`, then `skill`, and got the file
  byte for byte;
- Desktop passed the shell's PATH, so `particulars` was found and claims were
  looked up locally.

A bundle now lets a person use their own skills in Desktop with no account,
no token and no hosted store.

## What Changes

- **Each release attaches `technes-<version>.mcpb`**: a manifest, an icon,
  and the server for macOS (a universal binary) and Windows (x64). It's built
  the same way as the other memory CLIs' bundles: a GoReleaser universal
  binary, whose hook runs `scripts/build-bundle.sh`. `checksums.txt` lists the
  bundle.
- **The manifest runs `technes serve --mcp`** with two settings:
  - **the technes workspace folder**, which is required;
  - **the claims folder**, which is optional. Left blank, `particulars` finds
    the claims from the workspace, as it does on the command line.
- **The manifest lists the three tools** (`skill`, `staleness` and `show`), so
  Desktop shows them before the extension is installed.
- **`make bundle`** builds one locally, and **a CI job** checks that the
  bundle is complete and its macOS binary is universal.
- **README** gains a "Claude Desktop" section.

- **`technes serve` treats an unfilled claims setting as blank.** Desktop
  leaves the placeholder `${user_config.claims}` in the arguments when the
  setting is blank, so `serve` treats exactly that value as no `--claims`.

Nothing else changes in what the server serves or how.

## Capabilities

### New Capabilities

- `mcp-bundle`: the Claude Desktop extension. It covers:
  - its contents and manifest;
  - the settings it asks for;
  - how a blank setting is treated;
  - its attachment to every release.

  This is the same capability the other memory CLIs specify.

### Modified Capabilities

None. How `serve` reads a blank claims setting is specified in `mcp-bundle`,
because only the bundle produces it.

## Impact

- **New files:**
  - `bundle/manifest.json.tmpl`;
  - `bundle/icon.png`;
  - `scripts/build-bundle.sh`, ported from episodes-cli @45b4a06 with the
    binary renamed and the claims setting added.
- **Build:**
  - `.goreleaser.yaml` gains a `universal_binaries` entry, with the
    bundle hook, and `extra_files` for the release and the checksums;
  - `Makefile` gains `bundle`;
  - `.github/workflows/ci.yml` gains a `bundle` job on macOS.
- **Code:** `internal/cli/serve.go`, for the unfilled claims setting.
- **Docs:** README.
- **Elsewhere:** none. The Homebrew cask and `install.sh` are unchanged,
  because the per-arch archives are unaffected.
