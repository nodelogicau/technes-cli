## Context

`store.Find` (`internal/store/store.go`) takes `--workspace`, then
`TECHNES_WORKSPACE`, then the nearest directory whose `technes.yaml` has a
`workspace` key. A skill version's own `technes.yaml` has no such key and is
passed over. `Find` returns only the root, and no verb reports it.

The siblings share one design, implemented most compactly in episodes-cli's
`internal/store/workspace.go`:
- `Discover` walks up, checking the marker and then the pointer in each
  directory.
- `openExplicit` lets `--workspace` or the environment name a pointer's
  directory, one hop.
- `readPointer` takes the first non-blank, non-comment line, relative to the
  pointer's directory.
- `WritePointer` won't replace a different pointer without `--force`.

intentions' spec adds that a pointer can't be written beside a marker, and that
`--pointer` on `init` needs an explicit directory other than the current one.

A technes workspace differs from the siblings' in two ways that matter here.
Its skill versions are digested over every file in them, hidden files included.
And its claims are looked up by running `particulars` in the workspace's
directory, not in the current one.

## Goals / Non-Goals

**Goals:**

- Discovery, the `workspace` verb and `workspace pointer` behave as in the
  siblings, so a person who knows one knows this one.
- No pointer can be written where it would change a version's digest.
- `technes workspace` shows where claims would come from.

**Non-Goals:**

- A shared Go module for discovery across the four CLIs. The skill code already
  has four copies and the README says a shared module is due. This adds a
  fourth copy of discovery, with the same origin-comment convention.
- Changing how claims are found. Only reporting it.
- A validator warning for a `.technes` inside a workspace. The profile doesn't
  know about pointers, and a pointer inside a version already breaks its
  digest, which `validate` reports.

## Decisions

**Marker before pointer, in each directory.** As in the siblings, a directory
with a workspace `technes.yaml` is the workspace, whatever pointer sits beside
it. Unlike the siblings, a `technes.yaml` without a `workspace` key (a skill's)
isn't a marker, so the search goes on to that directory's pointer and then
upward. That keeps "Run from inside a skill" true.

**Strict when named.** If `--workspace`, `TECHNES_WORKSPACE` or a pointer names
something that isn't a workspace, the result is exit 5, naming what was named
and by what. It isn't a fallback to the search. This is already true of the
flag and the environment variable, and the pointer follows them. One hop only:
a pointer that names a directory holding another pointer is an error, so a
chain can't loop.

**Where a pointer may not be written.** `workspace pointer` and
`init --pointer` refuse, exit 2, when the pointer's directory has a
`technes.yaml` of any kind, or is at or below a workspace root. The first
covers the siblings' "marker beside pointer" and a skill's own directory. The
second covers every directory of a version, and also `skills/` and `acts/`,
where a pointer would make no sense. The check walks up from `--at` with the
same rules as discovery. Refusing these spots is cheaper than detecting them
later, because after a write the only sign would be a skill that stopped
being served.

**Exit 2 for a pointer that names another workspace.** Elsewhere technes uses
exit 2 for a refused write. `skill install` refuses a foreign file in the same
way. The siblings exit 1 here. technes keeps its own exit codes, because they
are stated once in `cli-interface` and an agent reads them from the skill.

**`init --pointer` needs a directory other than the current one,** as in
intentions. With none, there is nowhere to point from that isn't the workspace.

**What `technes workspace` reports.**

```json
{
  "root": "/home/ada/practice",
  "found_by": "pointer",
  "pointer": "/home/ada/code/repo/.technes",
  "format": "technes/0.1",
  "person": "https://example.com/ada",
  "claims": {"given_by": "particulars", "root": "/home/ada/practice/knowledge"}
}
```

`claims.given_by` is `--claims`, `TECHNES_CLAIMS`, `particulars` or `none`.
For `particulars`, technes runs `particulars workspace --json` in the
workspace root, the directory where it runs particulars for claims, and reports
the root it gives. If particulars isn't installed or finds nothing,
`given_by` is `none` and a `note` says why, in the same words `stale` uses.
That isn't an error: `technes workspace` exits 0, because the workspace was
found. The text form is a few lines, the workspace first.

**The pointer verb's result** follows intentions:
`{"pointer", "root", "target", "relative"}`. Writing the same target again
succeeds and changes nothing.

## Risks / Trade-offs

- [A person puts `.technes` and `.dkf` side by side in a project and expects
  technes to use that `.dkf`] → `technes workspace` shows the claims workspace
  actually used. The README says that claims are found from the technes
  workspace. `--claims` overrides it.
- [A `.technes` committed with an absolute path breaks on another machine] →
  The verb says the path is machine-specific when it is absolute, as the
  siblings do.
- [A fourth copy of discovery drifts from the siblings] → Origin comment, and
  the same scenarios as intentions' spec.
- [`particulars workspace` changes its JSON] → Only `root` is read, and a
  failure to read it gives `given_by: none` with a note, not an error.

## Migration Plan

Additive. A workspace without a pointer is found exactly as before. Releases
with the next minor version, alongside or after `rename-mcp-to-serve`.
