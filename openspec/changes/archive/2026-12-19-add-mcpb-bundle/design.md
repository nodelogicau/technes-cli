## Context

The other memory CLIs build their bundles in the same way (episodes-cli
@45b4a06, from intentions-cli):

- **Build:** GoReleaser's `universal_binaries` makes a darwin universal
  binary. Its post hook runs `scripts/build-bundle.sh <version> dist`, which
  waits until both the universal binary and the windows/amd64 one exist, then
  zips:
  - `manifest.json`, from `bundle/manifest.json.tmpl`, with `__VERSION__`
    replaced;
  - `icon.png`;
  - `server/darwin/<bin>` and `server/win32/<bin>.exe`.
- **Checks in the script:** it refuses a macOS binary that isn't universal,
  and checks that the manifest is JSON and names binaries that exist.
- **Release:** `release.extra_files` and `checksum.extra_files` attach the
  bundle.
- **Locally:** `make bundle` builds one from `make cross` output, with `lipo`.
- **CI:** a macOS job runs `make bundle` and unzips the result to check it.

technes's `.goreleaser.yaml` is already ported from episodes-cli @45b4a06,
with a comment saying the universal binary and the bundle were left out.

technes serve needs no author, because it writes nothing. Its claims come
from `--claims`, then `TECHNES_CLAIMS`, then the workspace `particulars`
finds. A blank `--claims` is treated as unset.

The 2026-12-17 and 2026-12-18 Desktop tests ran a macOS-only bundle that
called a wrapper script. They showed:
- Desktop passes the login shell's PATH to the server;
- both clients connect;
- the `skill` tool is how the model reaches skills.

## Goals / Non-Goals

**Goals:**

- A person installs technes in Claude Desktop from one file, picks their
  workspace, and the model can find, check and load their standing skills.
- The bundle is built, checked and released exactly as the other memory
  CLIs' bundles are, so one fix applies to all four.

**Non-Goals:**

- **Claims by URL** in the bundle. That is for a hosted technes, with a token.
  A person who has a hosted store connects to it as a remote connector.
- **A `--trial` setting.** Desktop is for standing practice. Trying a
  version is done from a harness with the CLI.
- **Signing or notarising the binaries.** The other bundles aren't either.
- **Linux.** Desktop doesn't run there.

## Decisions

### 1. Port the episodes-cli build, renamed

`scripts/build-bundle.sh` and the GoReleaser, Makefile and CI pieces are
copied from episodes-cli @45b4a06, with an origin comment, `episodes`
replaced by `technes`, and the main package `./cmd/technes`. The sanity
check in the script also asserts the `claims` setting. Keeping the four
scripts the same means a fix found in one can be applied to all.

### 2. Two settings: the workspace, and the claims folder

```
"args": ["serve", "--mcp",
         "--workspace", "${user_config.workspace}",
         "--claims",    "${user_config.claims}"]
```

- `workspace`: `directory`, required, described as the folder containing
  `technes.yaml` (or a `.technes` pointer), with how to create one.
- `claims`: `directory`, optional, default `""`, described as the
  `particulars` workspace that holds the claims. Left blank, `particulars`
  finds it from the technes workspace.

A blank optional setting doesn't arrive as an empty argument. On 2026-12-18 the
running episodes, intentions and particulars extensions, whose optional
`author` was blank, had each been given an unfilled `${…}` placeholder as
`--author`. So `technes serve` treats a `--claims` of exactly
`${user_config.claims}` as not given, as it already does an empty one. Otherwise
it would be taken as a folder, and every reason would go unchecked even where
`particulars` could find the claims. Only that exact value is matched, and only
by `serve`: a wrong folder is still reported as one. A test ties the value to
the manifest. Task 3.3 confirmed it on 2026-12-19: with the setting blank,
Desktop started technes with `--claims` `${user_config.claims}`.

*Alternative:* no claims setting, relying on `particulars` finding the
claims. That works when the person's `.dkf` pointer or layout lets
`particulars` find them from the technes workspace. It fails when the claims
are elsewhere, as they were in the trial. One optional folder costs nothing
when it's left blank.

### 3. The manifest lists the tools, read-only ones only

`tools` names `skill`, `staleness` and `show`, with short descriptions, so
Desktop's install page shows what the extension can do. All three only read.
The long description says that the extension serves standing skills, that
the model can't approve one, and that withdrawn reasons are looked up with
`particulars` when it is installed.

### 4. An icon of its own

`bundle/icon.png` is a 64×64 RGBA PNG, like the other three bundles' icons,
with a mark distinct from theirs.

## Risks / Trade-offs

- **Windows PATH.** The test showed only that macOS passes the shell's PATH.
  If Windows doesn't, `particulars` isn't found there. Then every reason is
  counted as unchecked, never as withdrawn, and the skills are still served.
  → The README says so. Giving the claims folder doesn't help without the
  command. Revisit if a Windows user reports it.
- **Unsigned binaries.** Gatekeeper may warn about the bundled binary on
  first run, as with the other three bundles. → Same as the siblings.
- **Settings change later.** `claims-from-several-workspaces` may turn one
  claims folder into several. → A manifest setting can be added or widened in
  a later release. Desktop asks again for a required setting it doesn't have,
  and the new one would be optional.
