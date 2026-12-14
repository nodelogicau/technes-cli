## Context

The profile names three roles: writer, reader and validator. Only the last exists. The
siblings settle most of the rest: Go, one static binary, cobra, `--json` on every verb, shared
exit codes, no git operations, and code copied between them and not shared.

Three things are different here:

- The unit is a directory of files, not one YAML file, and its digest is its identity.
- One kind of act belongs to the person, and a harness must not write it.
- Staleness depends on records that another tool keeps.

## Goals / Non-Goals

**Goals:**
- A person finds out that a reason was withdrawn without having to ask, and can tell who found
  the reason from who approved the skill.
- Everything the next trial needs comes from this tool, and nothing is written by hand.
- It works with no other tool of the family installed.

**Non-Goals:**
- Matching the siblings' features.
- Proving that an act was the person's. No file can.
- Judging whether a claim is true, or whether a skill should change.

## Decisions

### D1. Keep the validator as the one reader of the format

`internal/validate` already parses versions, acts and the index, and works out digests and
standing. `list`, `show` and `stale` read through it, so the tool can't give a standing that its
own validator wouldn't. Its parsing and its findings are split into two packages where that
helps. New writing code goes in `internal/store`.

*Alternative:* copy a store from a sibling whole. It would be a second reading of the same rules.
Only the lock, atomic writes and month arithmetic are copied, with a comment naming their origin.

### D2. The family's exit codes

0 success, 1 runtime error, 2 usage error or a refused write, 3 not found, 4 check failed, 5 no
workspace. The validator used 1 for a breach and 2 for no verdict. It was never released, so it
changes now: a breach is 4, and no verdict is 1.

`stale` exits 0 when it finds something. It is a report, and nothing has failed.

### D3. `draft` takes a directory and copies it

The harness writes an ordinary skill directory wherever it likes, and `draft <dir>` copies it to
the next `v<n>`, writes `technes.yaml` from its flags, checks the result with the validator, and
writes the `drafted` act. Nothing is left behind when the check fails. It refuses a directory whose
`SKILL.md` doesn't declare `technes/0.1`, and says what to add: changing someone's `SKILL.md`
quietly would be worse than one more step.

Reasons are asked for, and an empty list has to be meant: `draft` needs `--rests-on` or
`--no-claims`, and `--drawn-from` or `--no-episodes`.

### D4. `decide` is for a person at a terminal

It refuses unless standard input and output are a terminal, and has no flag that answers for the
person. It shows the instructions (or what changed since the version it supersedes), each reason,
who drafted it, and whether any reason has been withdrawn. Then it asks for the new standing to be
typed in full. The act has the workspace's `person` as `author`, and no `harness`.

The withdrawn reasons matter here. In the trial the person approved a skill six minutes after its
only reason had been withdrawn, and nothing told them.

This makes a harness's slip unlikely. It doesn't stop a program that fakes a terminal, and the
documentation says so.

*Alternative:* a question shown through MCP, as `intentions` does for a terminus. Clients differ in
how they show one. It is left until the terminal has been tried.

### D5. Ask `particulars`, and don't read its files

For a reference in the form of a claim id, `stale` runs the `particulars` command and reads its JSON.
Every other reference is reported as unresolved, which the profile allows. Where the claims are is
given by `--claims <dir>`, then `TECHNES_CLAIMS`, then whatever `particulars` finds for itself from
the technes workspace. It isn't kept in the workspace's `technes.yaml`, because a path on one machine
doesn't belong in a shared file.

`particulars lineage <id> --json` says whether a claim is retracted and what superseded it. It
doesn't say why, when or of what kind, or who recorded the claim. Those need a new verb there, such
as `particulars show <id> --json`, giving the whole claim. `stale` uses that when it is there and
falls back to `lineage`.

*Alternatives:*
- *Read the claim files.* It would work today, and would be a second reader of DKF to keep up with
  its versions.
- *Import its Go packages.* They are internal, and the family copies and doesn't share.

This doesn't carry over to a hosted server, where each store runs in its own container. That is a
question for the change that hosts it.

### D6. The withdrawn reason comes first

A report of a stale version has a fixed order: what was withdrawn and why, the skill that rests on
it and how many of its reasons still stand, who approved it and when, and that the decision is the
person's. The trial's reader took a correct agent for one that had ignored its instructions, because
its message opened with the step it had skipped.

Reasons and decisions are never under one heading. JSON has `reasons[].recorded_by` and, apart from
it, `decision.by`.

### D7. The server reports in its instructions and through a tool

`technes mcp` serves over stdio and writes nothing. It serves the newest `standing` version of each
skill at `skill://standing/<name>/SKILL.md`, with the bytes its digest covers. With `--trial` it
also serves versions on trial, at their own paths.

A withdrawn reason can't go in the served skill, since that would change what was approved. So:

- the server's instructions list each stale version it serves, with the withdrawn reason first, and
  ask the model to tell the person before relying on it;
- a `staleness` tool gives the full report, worked out when it is called;
- a `show` tool gives a skill's reasons, decision and history.

Instructions may be cut short by a client, so the stale versions come before anything else in them.
They are worked out at the start of a session, and the tool is what stays current.

*Alternative:* leave a stale skill out of what is served. That would act on staleness, which the
profile forbids.

### D8. No acts under a policy yet

A writer must not name a policy the person didn't set, and the tool can't check that. It refuses to
write one until there is a way to record a policy. It reads and shows such acts as any reader must.

## Risks / Trade-offs

- *Running another command is slow or fails.* → Each claim is looked up once per report, with a time
  limit. A failure makes the reference unresolved and says why. It never hides a version.
- *A claim id is passed to another program.* → Only strings in the exact form of a claim id are, and
  never through a shell.
- *A client ignores a server's instructions.* → This is what the repeat of the trial should find out.
  Claude Code's documentation says it loads skills over MCP in a session but not under `claude -p`, so
  the trial may have to keep installing skills as files.
- *`decide` gives false assurance.* → The documentation says what it doesn't prove.

## Migration Plan

None for users. The validator's exit codes change before any release.

## Open Questions

- Should `list` and the server's instructions mention references that couldn't be resolved? They
  aren't staleness, but a missing `particulars` makes every reason unresolved, and silence could be
  taken for a clean report. The specs here say it once, as a count.
