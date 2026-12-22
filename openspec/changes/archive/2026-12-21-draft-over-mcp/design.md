## Context

`internal/mcp` offers `staleness`, `show` and `skill`, all reading. `store.Draft`
copies a directory in as the next version with a `drafted` act, checking it with
the validator first, and `store.WriteAct` writes `trial` and `retired`. Both take
the workspace's lock. `mayAct`, in `internal/cli/write.go`, refuses what a harness
must not do.

episodes-cli binds the author and harness to its server, takes the harness from
the client's name when none is set, and falls back to `http` for a nameless
remote client and to nothing on stdio.

Tests of Claude Desktop in December 2026 found that its chat and agent mode pass
on tools and their descriptions, and not the server's instructions.

## Goals / Non-Goals

**Goals:**
- A harness with no shell can draft, try and set aside its own skills.
- No call of any tool, by a slip or by design, writes an act that counts as the
  person's.
- A tool writes and refuses exactly what its verb does.

**Non-Goals:**
- **Deciding.** No tool here writes `standing`, or acts for the person. See
  `decide-in-app-view` for a local client. A hosted one needs its own design.
- **Writing over REST.** The views stay read-only.
- **Acts under a policy.** Still not written by anything.
- **A colleague's server.** The author is always the workspace's person.
- **Binary files.** `draft` takes text. A binary file can be carried over with
  `based_on`, and added first with the CLI.
- **Hosting.** What memory-workers needs is in the proposal.

## Decisions

### 1. Writing is on unless `--read-only`

The siblings write by default, and memory-workers starts each store with the same
arguments. An opt-in flag would need a special case there, and would leave the
Desktop extension unable to draft. The cost is that an upgrade adds tools that
write, so the release notes and README say so.

*Alternative:* `--write`. Safer on upgrade, and rejected for the reasons above.
What an unwanted draft costs is a version that stays in the history. It can't
become standing practice.

### 2. A nameless client can't write

The harness is `--harness`, then `TECHNES_HARNESS`, then the client's name from
the handshake, trimmed. When all are empty the three tools refuse and name
`--harness`.

This differs from the siblings on purpose. On stdio they leave the harness out,
which here would make a model's act the person's decision. A fallback such as
`http` would be shared by every nameless client, and each would then take the
others' drafts for its own. The profile says that a harness that can't tell must
not.

`--harness` is for a server with one client. On a shared one it would make every
client the same harness, and the README says so.

A client's name is a claim, not proof, as `--harness` is at the CLI.

### 3. The author is the workspace's person

The technes skill already tells a harness to give the person as author. Binding it
means no tool has to take it, and a version drafted with the CLI by the same
harness is that harness's own here too. `TECHNES_AUTHOR` isn't read: another
author would silently make every version somebody else's.

A call that passes `author`, `harness`, `policy` or `standing` is refused rather
than ignored, so that a model learns that it didn't set it.

### 4. `draft` puts the files in a temporary directory and calls the store

```
draft{files, based_on?, remove?, rests_on, drawn_from, adapted_from?, model?, dry_run?}
   │ check the paths and sizes
   ▼
temporary directory, outside the workspace ── based_on's files, then files, less remove
   ▼
store.Draft (or the preview) ── the checks, digest, supersedes and act, as for the verb
```

One path into the workspace means that the two can't come to differ.

- **`files`** is a list of `{path, text, executable?}`. A path is relative, with
  `/` between segments, and has no empty, `.` or `..` segment, backslash or
  control character. Two paths that differ only in case or Unicode form are
  refused, because one would replace the other on some disks. `technes.yaml` is
  refused, since `draft` writes it.
- **Limits:** 100 files and 1 MiB in all, counted after `based_on`. They are
  constants, and the refusal names the limit.
- **`based_on`** is `<name>/v<n>`, a version of the same skill whose files are
  unchanged. Its `technes.yaml` is left out: reasons are given again each time,
  so a withdrawn one isn't carried over unseen.
- **`rests_on` and `drawn_from`** are required. `[]` is how none is asked for, as
  `--no-claims` is. The result then says that the reason isn't recorded, for the
  model to pass on.
- **Errors** name the path given in the call, and never the temporary directory.

### 5. `dry_run` gives what would be written

It returns the version's name, digest, `supersedes`, warnings and any breach, and
leaves nothing behind. A version can't be edited once it is shared, and a hosted
workspace is pushed within seconds, so this is the only chance to look first. It
isn't required: a draft that isn't valid is refused anyway.

### 6. `on_request` is kept

`trial` and `retire` take `on_request`, as the verbs do. The model could set it
falsely, as it could at the CLI. It is never enough for a version the person has
decided about. Its description says that the person must have asked for this in so
many words.

### 7. Trials are loadable, and kept apart

Without this, a client with no shell could put a version on trial and nothing
could use it. So the `skill` tool loads any version on trial by its full name.

The description lists trials after standing practice, under "On trial, and not
approved", with **only the name and the harness that drafted it**. A skill's own
description is text that a model wrote, perhaps from something it read, and every
client gets this list at the start of every session. Standing skills' descriptions
are there because the person approved them. Loading a trial is then a deliberate
step.

With `--trial`, which the person sets, trials are listed with their descriptions
and served through the extension, as now. Without it the extension leaves them
out, because a host loads what it lists as an ordinary skill, with no mark.

With `--read-only` and no `--trial`, trials aren't loadable, as now.

### 8. The rules go in the tool descriptions, and shortly in the instructions

The `draft` tool's description carries what matters most from the technes skill:

- offer first, and draft once the person agrees or has asked;
- check the listed skills, and draft a new version of one that exists;
- `rests_on` names a statement that could be withdrawn, and `drawn_from` a record
  of what happened; never invent one, copy what it says, or cite a link that gives
  access;
- the person decides, by running `technes decide`; a draft isn't approval.

The instructions say it in a paragraph after the withdrawn reasons, which still
come first. The whole skill isn't put there: it is written for the command line,
and would push the report out of reach of a client that cuts instructions short.

### 9. The result says what the person does next

`draft` and `trial` return the verb's JSON, and a `decide` field with the command
for the person, such as `technes decide search-web/v2`. It is there because a
model that is asked to approve something needs a true answer to give.

### 10. Annotations

The three have `readOnlyHint: false`, `destructiveHint: false`,
`idempotentHint: false` and `openWorldHint: false`. Nothing is deleted or
overwritten, and a second `draft` writes a second version.

## Risks / Trade-offs

- **An injected instruction gets a skill drafted and put on trial,** and it is
  still there in later sessions. → It can't become standing. Trials are listed
  without their text, are loaded only by full name, and say who drafted them.
  `--read-only` removes the tools. A model that loads one is still exposed, as it
  is to any untrusted text.
- **Drafts pile up with nobody to decide.** → The description says to offer first,
  and the result names the command. If it happens anyway, technes-bench should
  show it.
- **A client changes its name between releases.** → Its earlier drafts are then
  another harness's, and it needs `on_request`. This errs the safe way.
- **Two clients draft at once.** → The store's lock puts them in order, and they
  become `v2` and `v3`. The second supersedes one its author may not have seen,
  which the result's `supersedes` shows.
- **The trial hasn't been repeated,** which the first proposal waited for. →
  technes-bench is to do that, and it needs these tools to measure drafting.

## Migration Plan

A minor release. The notes say that `serve --mcp` now offers tools that write and
that `--read-only` restores what it did. No workspace changes.

## Open Questions

- **Does claude.ai send a usable client name?** If it sends none, hosted writes
  need `--harness` set by the deployment. To check in task 6.3.
- **Are the limits right?** 100 files and 1 MiB are guesses. Real skills with
  scripts and references should be measured first.
