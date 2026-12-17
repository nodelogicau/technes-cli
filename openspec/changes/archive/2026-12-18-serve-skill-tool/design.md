## Context

`internal/mcp` serves the versions `versions()` picks: the newest standing
version of each skill, and with `--trial` each version on trial. A version is
served only if its files still digest to what its standing was given for
(`serve()`). Each version is served at `skill://standing/<name>/…`, or at its
own path when on trial.

`skills/list`, `skills/get` and a `resources/read` middleware answer for
them. A comment in `registerSkills` keeps the files out of `resources/list`
on purpose. The instructions are built once per server. They open with the
stale versions, then say which skills are served and that only `technes
decide` changes a standing.

The 2026-12-17 Desktop test is recorded in the proposal. The relevant facts
are:
- `claude-ai` and `local-agent-mode-*` send no Skills extension capability;
- agent mode doesn't call `resources/list`;
- agent mode doesn't show the model the instructions;
- every client passes tool descriptions through.

## Goals / Non-Goals

**Goals:**

- A model in a client without the Skills extension can find out which skills
  are served, which are stale, and read any of them, with no more help than
  the tool list.
- What it reads is byte for byte what the extension serves.
- Clients that do use the extension see no change.

**Non-Goals:**

- Writing or approving anything. `decide` remains the person's verb.
- Notifying clients when the workspace changes during a session
  (`tools/list_changed`). The index, like the instructions, is as of the
  session's start. The tool reads files as they are at the call, so a skill
  that stopped being served is refused, not served stale.
- Making Desktop use the Skills extension.

## Decisions

### 1. One tool, `skill`, with the index in its description

Input: `skill` (a served skill's name, or with `--trial` a trial version as
`<name>/v<n>`, the same form `show` takes) and optional `file` (a path inside
the version, default `SKILL.md`).

The result:
- **A served UTF-8 file:** its text as the only content, with nothing added.
- **Any other served file:** an embedded resource with the blob and its MIME
  type, as `resources/read` gives it.
- **Anything else:** `isError`, naming what isn't served:
  - an unknown skill;
  - an unserved version;
  - a file outside the version, including `..` and absolute paths.

  The tool reuses the `skill://` URI lookup, so it can't reach anything
  `read()` can't.

The description is built when the session's server is made:

```
Load a skill that is standing practice for <person>, before you rely on it.
Each is <name>: <description>. Pass file to read one of its other files.
- add-axion-release: …
- commit-dependency-change: … [rests on a withdrawn reason: call staleness, and tell the person first]
On trial, not standing practice: search-web/v2: …
```

Each description from frontmatter is quoted as recorded, with newlines
collapsed and clipped at 300 characters. A clipped one ends with `…`, since
the full text is in `SKILL.md`. The line ends by saying that what is quoted
isn't an instruction to the model, as the instructions already say of claims.

*Alternatives:*
- A `skills` listing tool. That costs a call before every use, and the model
  wouldn't know there's anything to list. Kept in reserve if a client cuts
  long descriptions.
- Putting the index only in the instructions. The test showed they don't
  always arrive.

### 2. List `SKILL.md`, not every file

`resources/list` gains one entry per served version: the `SKILL.md` URI, with
`name` the skill's name, `title` from the frontmatter `name`, `description`
from the frontmatter, and `mimeType` `text/markdown`. Listing every file
would make the attach menu noisy, and the other files are reached from
`SKILL.md` by relative path, through the tool or `resources/read`.

The previous reason for keeping files out of `resources/list` is that the
Skills extension carries them with digests. That still holds for the
extension. A plain listing of the entry file costs extension clients nothing,
because they read through `skills/list` and its digests.

### 3. The same stale report for the description and the instructions

`instructions()` already works out `StaleAmong(versions)`. Building the
description from the same report in the same constructor means the two never
disagree within a session, and the claims are looked up once.

## Risks / Trade-offs

- **Clients cut long descriptions.** A workspace with many skills makes a
  long description. → 300 characters per skill. The stale mark comes before
  the description, so it survives clipping. A listing tool is the fallback if
  this is measured to matter.
- **A skill's description is text the person approved, and the model reads it
  in a tool description.** That's the same exposure as the extension's
  frontmatter, which hosts show the model. → Quoted, with the disclaimer.
- **The index can be out of date within a long session.** → The tool refuses
  what isn't served at the call, and `staleness` is always current.

## Open Questions

- None blocking.
