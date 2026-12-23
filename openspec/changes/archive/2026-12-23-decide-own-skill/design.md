## Context

`decide` shows a version in place, asks, and writes an act with the workspace's
`person` as author and no harness. `store.Draft` copies a directory in as the next
version, always with a `drafted` act, after checking both with the validator.
`store.Preview` puts the same version together in a temporary directory and checks
it, for the `dry_run` of the MCP `draft` tool.

What `decide` shows is built by `practice.Reader.Message`, for the terminal and for
the view of `decide_ask` alike. It takes a version that is in the workspace, and
reads its files from there.

This change joins these, without weakening either guard.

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
- **A directory in the app view.** `decide_ask` takes a version by name. A path
  given by a model would let it choose the files and the reasons that the person is
  shown as their own.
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
2. `store.Preview` puts the next version together in the system's temporary
   directory, not in the workspace, where another `draft` would sweep it away. It
   checks it with the validator as a proposed version, so a breach is reported
   before the person is asked. It removes the copy.
3. The message is built from what the preview read (decision 5) and shown.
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

So the message gives three choices here and not `practice.Answers`' four.

### 5. One message, over the workspace as it would be

The `decisions` spec asks for one function, and nothing in the message that a model
supplied. A second message for directories would drift from the first, so
`Reader.Message` is split: finding the version and reading its files, and building
the message from a version and files already in hand.

`Preview` already has the workspace as the validator read it with the proposed
version in place. It returns that, with the version and its files. The message is
built over it, so which version is in use, what this one would take the place of,
and what was withdrawn are worked out as they are for any other version. Other
files are said to be in the person's directory.

The references come from the command line, and not from a file in the workspace. A
model may have suggested them, as it may have suggested those in a harness's draft.
They are only references: what a reason says still comes from `particulars`, and
the person sees each one before they answer. The spec is changed to allow this and
nothing more.

It differs from the message about a version in place in these ways:
- in place of who drafted it, it says which version this would be, from which
  directory, and that it records the person as having written it. The act that the
  preview proposed isn't told, since nobody has performed it;
- if a harness wrote the skill, it says to have the harness draft it, since a
  version's first act says who wrote it;
- it gives three choices, and none is called setting the version back;
- before the question it says that any of the three answers is the person's
  decision, and that no harness can change this version's standing afterwards,
  though one can still draft the next version;
- **Not now** says that the version isn't added.

### 6. A version the person left `drafted` isn't asked about again

`decide` without a version goes through those with no decision. One the person
answered `drafted` has one, so it isn't listed. That stays, since asking again
would ignore their answer, and it is the same today for a harness's version
answered with `drafted`. So that it isn't lost, the closing line gives the command
that decides about it later.

### 7. The wording of a first act

Two maps turn a `drafted` decision into "set back to drafted": `done` in
`practice/text.go`, for `show` and the served text, and `decidedAs` in
`practice/message.go`, for the terminal and the view. The message also has a line
for who drafted the version, so of a person's own first draft it now says "Drafted
by you" and then "Set back to drafted by you", with one time for both.

When the act is the first about the version's files, `show` says "drafted it", and
the message has one line, which says that it was their decision. JSON is unchanged.

### 8. A model points to the command

Asked "I wrote this up, keep it as mine", a model with the MCP tools has only
`draft`, which would record its harness as the writer. The rules for drafting
therefore name the case, in the tool's description, in the instructions and in the
`technes` skill. The model still helps: it searches the claims for the reasons and
gives the whole command, flags included. If the person would sooner have it drafted
for them, that is their choice, and it is then the harness's draft.

`decide_ask` can't stand in for the command, and the skill says so, because it
otherwise tells its reader to prefer the view.

## Risks / Trade-offs

- **A harness fakes a terminal and records its own skill as the person's.** → The
  same risk as `decide` has now, and the README already says what it doesn't
  prove. The `technes` skill forbids it, for a directory too.
- **The person doesn't expect `drafted` to bind a harness.** → Said before the
  question, in the closing line and in the README.
- **The directory changes while it is shown,** such as an editor saving. → The
  digest differs, nothing is written, and the person runs it again.
- **Splitting `Message` changes what the view shows.** → Its tests, and the one
  that compares the terminal and the view, stay as they are and must pass.
- **The new rule makes a model stop drafting what it should.** → It is limited to a
  skill the person wrote and wants kept as theirs. The `keep/` scenarios of
  technes-bench are run before and after.
- **The `technes` skill is full.** → It is cut by as much as is added, and no rule
  that `skills/skills_test.go` checks is dropped.

## Open Questions

- Should a colleague's act by hand have a verb of its own? Left for an issue if
  somebody needs it.
