## Context

`decide` shows a version in place, asks, and writes an act with the workspace's
`person` as author and no harness. `store.Draft` copies a directory in as the next
version, always with a `drafted` act, after checking both with the validator.
This change joins the two, without weakening either guard.

## Goals / Non-Goals

**Goals:**
- A person can record a skill they wrote, with its reasons, in one command.
- What is written is what they were shown.
- A harness still can't write an act without a harness by a slip.

**Non-Goals:**
- **A colleague who writes by hand.** The profile lets someone other than the
  `person` draft with no harness. `decide` only ever writes as the `person`, so a
  colleague still has to name a harness. That needs its own design, because their
  act isn't a decision.
- **Trial and retire by hand.** The person already has `decide <version>`.
- **Any format change.**

## Decisions

### 1. `decide` takes the directory, not `draft --by-hand`

`--by-hand` would give a harness a flag that drops its name from an act, and for
an author who isn't the `person` nothing would ask for confirmation. `decide`
already has the terminal, the message and the typed answer, and the advice in
`draft`'s refusal stays true. Documenting the copy by hand was rejected because it
leaves the person to write the path, the marker and the digest.

### 2. A directory is written as a path

`search-web/v1` could be a version or a relative directory. An argument is a
directory when it is absolute, is `.` or `..`, or begins with `./` or `../` (or
the same with `\` on Windows). Anything else is a version, as now. When no such
version exists and a directory of that name does, the error says to write it with
`./`. Guessing from what exists was rejected: the same command would change its
meaning when a version is added.

### 3. Nothing enters the workspace before the answer

1. The flags are checked, then the directory is read with `draft`'s own checks.
2. The next version is put together in the system's temporary directory, not in
   the workspace, where another `draft` would sweep it away. It is checked with
   the validator as a proposed version, so a breach is reported before the person
   is asked.
3. The message is built from it and shown, and the copy is removed.
4. After a valid answer, the version is put together again under the workspace
   lock. It is written only if its digest is the one shown and the workspace names
   the same person.

The digest covers the skill's files and its `technes.yaml`, and so the reasons and
the `supersedes` reference. If another version is added meanwhile, `supersedes`
differs and so does the digest, and nothing is written. The lock isn't held while
the person reads.

### 4. The answer gives the standing of the one act

The profile says that a version's first act is *usually* `drafted`, so one act
with the chosen standing is enough. `retired` isn't offered: a new version that is
set aside at once needn't be written.

### 5. The message says what is particular to this case

It is `decide`'s message, withdrawn reasons first, with these differences:
- in place of who drafted it, it says which version this would be, from which
  directory, and that it records the person as having written it;
- if a harness wrote the skill, it says to have the harness draft it, since a
  version's first act says who wrote it;
- before the question it says that any of the three answers is the person's
  decision, and that no harness can change this version's standing afterwards,
  though one can still draft the next version.

It recommends no standing, as `decide-in-app-view` also asks of the message.

### 6. A version the person left `drafted` isn't asked about again

`decide` without a version goes through those with no decision. One the person
answered `drafted` has one, so it isn't listed. That stays, since asking again
would ignore their answer, and it is the same today for a harness's version
answered with `drafted`. So that it isn't lost, the closing line gives the command
that decides about it later.

### 7. The wording of a first act

`practice.Decided` turns a `drafted` decision into "set it back to drafted". When
that act is the first about the version's files, the text is "drafted it". It
applies to `show`, `decide` and the served text alike. JSON is unchanged.

## Risks / Trade-offs

- **A harness fakes a terminal and records its own skill as the person's.** → The
  same risk as `decide` has now, and the README already says what it doesn't
  prove. The `technes` skill forbids it, for a directory too.
- **The person doesn't expect `drafted` to bind a harness.** → Said before the
  question, in the closing line and in the README.
- **The directory changes while it is shown,** such as an editor saving. → The
  digest differs, nothing is written, and the person runs it again.
- **Two changes to one message.** → `decide-in-app-view` and this one both touch
  it. Whichever lands second keeps these lines for the terminal only.

## Open Questions

- Should a colleague's act by hand have a verb of its own? Left for an issue if
  somebody needs it.
