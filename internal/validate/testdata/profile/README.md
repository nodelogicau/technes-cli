# technes

*technes*: crafts, from the Greek *techne*, the know-how that comes with its
reasons.

An open profile of [Agent Skills](https://agentskills.io/specification) for
procedural memory that keeps its reasons. A harness writes and revises skills
as it learns to use its tools; technes says how each skill points at the
claims it rests on and the episodes it was drawn from, how one version
supersedes another, and how a skill becomes standing practice only on the
person's word.

> **`technes/0.1`.** This document declares version 0.1 of the profile. The
> declaration is the text at tag
> [`v0.1`](https://github.com/nodelogicau/technes/tree/v0.1); see
> [Conformance](#conformance) for what a later edit may change.

---

## The Problem

Harnesses now write their own skills. One that finds a search tool returning
only its first hundred results writes that down as a step to follow, and
follows it next time. Skills are easy to copy, and the
[MCP Skills extension](https://modelcontextprotocol.io/seps/2640-skills-extension)
serves them from one host to another. This is procedural memory, and it is
accumulating without its reasons.

A skill says what to do. It doesn't say why, what experience taught it, or who
decided that this is how things are done. Three things go wrong as a result:

- **Nothing notices when the reason goes.** The search tool gains a cursor, the
  belief about it is withdrawn, and the skill built on that belief carries on,
  the way a habit outlives its reason.
- **The person can't see why.** Someone who delegated the work no longer
  practises it. If they also can't find out why the harness does it this way,
  they can't step in when it fails.
- **Nobody decided.** A harness's first attempt and a practice the person
  settled on look the same on disk.

---

## Purpose

technes is **a way back from a skill to its reasons**. It adds three things to
a skill, and leaves the skill itself as it was:

| | Where it is kept | Who writes it |
|---|---|---|
| **Reasons**: what the skill rests on and was drawn from | in the skill, as references | whoever writes the version |
| **Versions**: what replaced what | in the skill, as a reference | whoever writes the version |
| **Standing**: whether this is how things are done | outside the skill, as acts | the person, for the step that matters |

It is a profile, not a format for skills. A conforming skill is an ordinary
Agent Skill to anything that has never heard of technes.

---

## The Approach

**A skill needs its reasons, not a new form.** [*Forgetting*
§8](https://forgetting.fyi/#procedural) argues that a harness's skills are its
procedural memory, and that, like a person's habits, they need a way back to
their reasons rather than a format of their own. A skill is know-how, a
sequence of steps and choices, and is neither true nor false. The rules of
thumb it follows *are* true or false, so they are claims, kept where claims are
kept. [§9](https://forgetting.fyi/#episode-to-habit) describes the chain that
makes this work: something happens, it happens again, a rule of thumb forms,
and the rule becomes a way of acting. Each step can be let go of because the
store keeps the citation back to the one before. technes writes down the last
of those citations.

**A harness may draft; the person decides.** A harness can write a skill and
try it without asking. Making it standing practice is the person's act, or an
act under a policy the person set. The paper calls this avowal over
attribution: a practice is the person's because they took it up, not because
something observed that they seem to have it.

**What was approved is what runs.** A version never changes once it is
written, and neither do the reasons it gives. A better step or a newly found
reason is a new version. So a skill can't quietly gain a justification it did
not have when the person approved it.

**Quiet until breakdown.** When a claim a skill rests on is withdrawn, the
skill is reported as stale. Nothing else happens to it. Whether the practice
should go too is for the person to judge.

---

## Conformance

The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are to be interpreted
as described in [BCP 14](https://www.rfc-editor.org/info/bcp14)
([RFC 2119](https://www.rfc-editor.org/rfc/rfc2119),
[RFC 8174](https://www.rfc-editor.org/rfc/rfc8174)) when, and only when, they
appear in all capitals.

This section, [The Skill](#the-skill), [Standing](#standing),
[Staleness](#staleness) and [File Layout](#file-layout) are normative, except
where a passage is marked informative. Every other section is informative.

**The profile stands alone.** An implementation conforms by implementing the
normative sections and the
[Agent Skills specification](https://agentskills.io/specification), with no
code, data or workspace from any other format. Where the normative text says
*claim* or *episode*, it means only this:

- a **claim** is a statement, recorded somewhere, that whoever keeps it may
  later withdraw;
- an **episode** is a record, kept somewhere and in any form, of something that
  happened. A conversation is one, and so is the log of a failed run.

How either is recorded is outside the profile.

**It changes nothing it builds on.** The profile defines no Agent Skills
frontmatter field, no MCP method, and no change to either.

Three roles conform separately, and one implementation may fill any of them:

- A **writer** writes versions and acts. It MUST write only what the normative
  sections allow, including the rules that no validator can check.
- A **reader** reads skills and their standing. It MUST derive a version's
  standing as [Current standing](#current-standing) says, and report staleness
  as [Staleness](#staleness) says.
- A **validator** checks a skill, or a workspace and every skill in it. It MUST
  report each breach of a rule that can be checked from the files, naming the
  file, and MUST NOT change any file. It MUST NOT fail a skill because a
  reference in it can't be resolved, except a [version
  reference](#version-references), in an act or in `supersedes`, to a version
  that should be in the workspace. It also follows the rules for readers.

**What a breach is.** A validator reports a **breach** where the files depart
from a MUST or a MUST NOT, or from a plain statement, in a normative section, of
what a file, path, field or value is. "Entries are sorted by `id`" is a rule,
though it has no key word. A plain statement of what someone does, or why, is an
explanation. A validator SHOULD report a **warning** where the files depart from
a SHOULD, and for what may be wrong but can't be told from the files. It MAY warn
of anything else. Where this text says which of the two a thing is, that decides.

**What the answer is.** A skill or a workspace is *valid* when a validator has no
breach to report. A warning changes nothing about that. A validator MUST give *no
verdict*, and name the version, on a workspace whose `format` is a version of the
profile it does not implement, or on a skill checked on its own that declares
one.

**Files are YAML 1.2.** Every file the profile defines, which are the
`technes.yaml` of a skill and of a workspace, acts, and the files of the index,
is one [YAML 1.2](https://yaml.org/spec/1.2.2/) document in UTF-8. Its top level
is a mapping, and no mapping in it, at any depth, has a key twice. The types of
its values are those of the YAML 1.2 core schema, and so are the types of the
values in a `SKILL.md`'s frontmatter. Where this text says that something is a
string, a plain value that the core schema reads as a number, a boolean or null
is not one. `4821` is an integer, so an identifier like that is written in
quotes: `"4821"`.

A field with nothing after it is null. It is not an empty list, which is written
`[]`, and not an empty string.

(Informative: the core schema has no dates, so `2026-12-08` and every
`timestamp` below are strings without quotes. `no` and `yes` are strings too.
Many parsers follow YAML 1.1 and turn these into dates and booleans. A program
that uses one has to take the value as it was written.)

**What is checked.** A validator is given a directory. One that holds a
`SKILL.md` is a skill, whatever its `technes.yaml` says. One that doesn't, and
holds a `technes.yaml`, is a workspace. A skill is checked on its own wherever
its directory lies, so its verdict is the same as for a copy of it somewhere
else. To have its references to other versions checked, the workspace is given
instead.

**What is declared.** This document declares `technes/0.1`, the version that a
skill's [declaration](#declaration) and a workspace's
[`format`](#technesyaml-at-the-workspace-root) name. The declaration is the text
at tag `v0.1` of this repository, and a later edit to the default branch does not
change what `technes/0.1` means. An edit names a new version of the profile when
it would change whether a skill or a workspace that follows `technes/0.1` is
valid, the [digest](#version-references) of a version, or a version's [current
standing](#current-standing), or would make a reader of `technes/0.1` misread a
file. Any other edit, such as a clarification or an informative note, may be made
under `technes/0.1`.

---

## The Skill

A conforming skill is a directory that is a valid Agent Skill, declares the
profile in its `SKILL.md`, and carries a `technes.yaml` at its root:

```
search-web/
  SKILL.md
  technes.yaml
```

It may hold any other files Agent Skills allows.

### Declaration

A skill declares the profile in its frontmatter `metadata`, under the key
`technes`. This is the whole of `SKILL.md` for the example used throughout
this document:

```markdown
---
name: search-web
description: Search the web and collect every result, not just the first page. Use when a question needs a complete list of results rather than one good answer.
metadata:
  technes: "technes/0.1"
---

# Search the web

1. Run the search with the narrowest query that still covers the question.
2. Count the results. If there are exactly 100, assume there are more: the
   tool stops there and does not say so.
3. Split the query by date range and repeat until every part returns fewer
   than 100.
4. Merge the parts and remove duplicates by URL.
```

The value MUST be a string of the form `technes/<version>`, where `<version>`
is the version of the profile the skill follows: two decimal integers without
leading zeros, joined by a dot. It is a string because Agent Skills makes
`metadata` a map from string keys to string values.

- A skill whose `metadata` has no `technes` key is an ordinary Agent Skill. A
  reader MUST NOT apply any rule of this profile to it.
- A reader that meets a version it does not implement MUST report the version,
  and otherwise treats the skill as an ordinary Agent Skill.
- A conforming skill MUST be a valid Agent Skill as it stands. Nothing in this
  profile requires a field, value or directory that Agent Skills disallows.

**The Agent Skills text decides.** A valid Agent Skill is one that follows the
[Agent Skills specification at revision
`83021e2`](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/docs/specification.mdx).
The revision is fixed so that a later edit there can't make a version invalid
whose files can't change. Where a validator of Agent Skills differs from that
text, the text decides. A frontmatter field that the text doesn't define is not a
breach. A validator SHOULD warn about one, because some hosts refuse it.

**Every skill in a workspace declares the profile.** A skill anywhere under a
workspace's `skills/` that has no `technes` key is a breach of the workspace. It
is not a version. A reader MUST NOT give it a standing, and an act or a
`supersedes` that names it names a version that isn't in the workspace. Since it
is not a version, it MAY be given a declaration where it is, or removed.

**A workspace holds no later version of the profile than its own.** A version in
a workspace MUST declare the version of the profile that the workspace's
[`format`](#technesyaml-at-the-workspace-root) names, or an earlier one. Versions
of the profile compare by their first integer and then by their second, so
`technes/0.10` is later than `technes/0.9`. (Informative: a version's files never
change, so a workspace that moves to a later `format` keeps versions that declare
the earlier one.)

### `technes.yaml`

The skill's reasons are in `technes.yaml`, beside `SKILL.md`:

```yaml
rests_on:
  - clm_01a24426-e78b-7e8e-8dbd-9d7381e74ef5
drawn_from:
  - epi_01a234f2-1f3a-70c5-b48f-c209128b2f33
  - epi_01a2432f-4304-7181-a54c-66175d9dc9f8
```

| Field | Required | Meaning |
|---|---|---|
| `rests_on` | yes | A list of references to the claims the skill relies on. May be empty. |
| `drawn_from` | yes | A list of references to the episodes the skill was learned from: records of what happened, in any form. May be empty. |
| `supersedes` | when the version replaces another | A [version reference](#version-references) to the version this one replaces, or a list of them when it replaces two or more. |
| `adapted_from` | when the version was made from a skill it does not replace | A reference to that skill, or a list of them when there are two or more. See [Skills from elsewhere](#skills-from-elsewhere). |

The file MUST be present, and MUST hold both lists even when they are empty. An
empty list says that no reason was recorded, which a reader can report; a
missing file says nothing, and a validator MUST report a skill that declares
the profile without one as not conforming.

**Entries are references, never copies.** Each entry is a string: a URI where
one is known, and otherwise an identifier that names the claim or episode to
whoever wrote it. A validator MUST report as a breach an entry that is not a
string, is empty, or is only white space. A list SHOULD NOT have the same entry
twice. A validator MUST treat what a string refers to as opaque: it checks
neither its form nor whether it resolves. A writer MUST NOT put a claim's
statement, an episode's content, or a quote from either anywhere in the file,
comments included. A copy would go on saying what the original no longer does.

**`drawn_from` names what happened, and nothing else.** An entry may name a
conversation, a CI run, a pull request or a log directly, by its URL or by an
identifier. A writer MUST NOT list a document, a belief, or anything else that
isn't a record of something that happened. When a step comes from a tool's
manual, what the skill relies on is what the manual says, which may be wrong or
go out of date. That is a claim, and belongs in `rests_on`, where withdrawing it
makes the skill [stale](#staleness).

Where one happening has more than one record, a writer SHOULD name the one that
says when it happened and whose record it is, and that is likely to last.

**A reference opens nothing.** A writer MUST NOT put in `technes.yaml` a
reference that gives whoever holds it access to what it names, such as a share
link, a signed URL or a URL with a credential in it. A skill is made to be
copied, and [a version's files never change](#versions), so a link written here
can't be taken out again. The URL of something already public is fine, and so is
one that asks its reader to sign in. Where the only URL grants access, the
writer gives an identifier that names the record without opening it, or leaves
the entry out.

A validator MAY warn about an entry that looks as if it grants access, such as
a URL with a password in it. It MUST NOT report one as a breach, since it can
only guess, and MUST NOT repeat the entry in the warning: what a validator
prints is often kept where more people can read it.

(Informative: a URL can also reveal something by its wording, such as the name
of a private project, and an identifier avoids that too. A link that grants
access and was written by mistake has to be revoked where it was issued.
Retiring the version keeps the file, and the link with it.)

**A skill points at claims; it does not have evidence.** `rests_on` is an
informal pointer. It does not make the skill a conclusion drawn from those
claims, because a skill is a procedure and concludes nothing. What supports
each claim is recorded with the claim.

**Field order.** Writers SHOULD write fields in the order of the table, and
readers MUST accept any order. Readers MUST ignore a key the profile does not
define. A skill's `technes.yaml` MUST NOT have a `workspace` key, which is what
marks the [workspace file](#technesyaml-at-the-workspace-root) of the same name,
or a `standing` key, because a skill doesn't carry its [standing](#standing).

### Versions

**A version's files never change.** Once a version is written, a writer MUST
NOT change, add, rename or remove any of its files, `SKILL.md` and
`technes.yaml` included. Any change, whether to the instructions, a supporting
file or the reasons, is a new version. A claim found later to support a skill
goes in the next version's `technes.yaml`.

A version is **written** once it is *shared*: in a history that others read or
build on. With git, that is the branch that others branch from. Until then
whoever wrote it MAY change it, and corrects or drops the acts that name its old
digest, as [*Acts are only ever added*](#act) allows.

A workspace keeps each version at

```
skills/<name>/v<n>/<name>/
```

where `<name>` is the skill's `name` and `<n>` is a positive decimal integer
with no leading zero. The first version is `v1`, and each new version takes the
next integer after the highest there is. The name appears twice because Agent
Skills requires a skill's directory to be called what the skill is called, so a
directory called `v2` can't hold a `SKILL.md`.

The part of the path after `skills/` is the version's **skill path**:
`search-web/v1/search-web`.

**A skill under `skills/` is a version.** Every `SKILL.md` there MUST be at
`skills/<name>/v<n>/<name>/SKILL.md`, or deeper inside a version, where it is
one of the version's files and not a skill of the workspace. A validator MUST
report any other as a breach. Other files outside a version are not part of the
profile and not a breach. A validator SHOULD warn about one, which may be a
version in the wrong place, unless its name or that of a directory under
`skills/` that holds it begins with a dot.

**Using a skill doesn't change it.** What runs a skill SHOULD NOT let it write
into the version's directory. A file left there, such as the `__pycache__` that
Python writes beside a script, [changes the version's
digest](#version-references) until it is deleted.

**A new version names what it supersedes.** The `supersedes` of every version
after `v1` MUST name the version before it: `v<n>` names `v<n-1>` of the same
skill, and no other version of that skill. A version that replaces nothing MUST
NOT have a `supersedes`, which is the usual case for a `v1`. A version that also
replaces skills of other names says so [in the same
field](#renaming-merging-and-splitting).

This is the second version of the example, written when one more use taught one
more rule:

```yaml
rests_on:
  - clm_01a24426-e78b-7e8e-8dbd-9d7381e74ef5
  - clm_01a2638b-ed92-70f2-a430-64b3d3ac94af
drawn_from:
  - epi_01a234f2-1f3a-70c5-b48f-c209128b2f33
  - epi_01a2432f-4304-7181-a54c-66175d9dc9f8
  - epi_01a2625b-6f26-7f28-a85c-2cce39263059
supersedes: search-web/v1/search-web@sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813
```

**Superseding passes nothing on.** It changes nothing about the standing of the
version superseded, which keeps what it had until an act changes it, and gives
the new version none. Nor does the new version take on the old one's reasons:
each version's `rests_on` and `drawn_from` are its own, and a reader MUST NOT
count a superseded version's entries as reasons of the version that replaced
it.

(Informative: two branches that each write `v2` collide on the same path, and
the merge shows it. The later branch renumbers its version before it merges. Its
`supersedes` changes, so its files do too, and the acts about it are dropped and
written again for the new path and digest. The person's own act is not written
again for them: what they decided about was other files, so they decide again.)

#### Renaming, merging and splitting

A skill's name is part of its path, so a skill under a new name is a new skill
and starts at `v1`. `supersedes` is what joins it to the old one. A version that
replaces a skill of another name MUST name the version it replaces, and MUST
NOT name more than one version of any skill: earlier ones are reached through
that one. A `v1` can name versions of other skills only.

- **Renaming.** The first version under the new name supersedes the last one
  under the old name.
- **Merging.** A version supersedes a version of each skill it takes in. It can
  be the `v1` of a new skill, or the next version of one of them.
- **Splitting.** Several skills each supersede the same version.

When `supersedes` names one version it MUST be a string, and when it names two
or more it MUST be a list, with no version named twice. A writer SHOULD put the
version's own predecessor first, and the others after it in order of their
skill path, by Unicode code point.

`web-search/v1`, which is `search-web` renamed:

```yaml
rests_on:
  - clm_01a24426-e78b-7e8e-8dbd-9d7381e74ef5
drawn_from: []
supersedes: search-web/v3/search-web@sha256:…
```

`search-web/v4`, which takes in `search-news`:

```yaml
rests_on:
  - clm_01a24426-e78b-7e8e-8dbd-9d7381e74ef5
drawn_from: []
supersedes:
  - search-web/v3/search-web@sha256:…
  - search-news/v2/search-news@sha256:…
```

**Walking the lineage.** A reader that gives a version's lineage MUST follow
every entry of every `supersedes` it meets. It reaches each earlier version of
the skill, and every version of another skill that any of them replaced, and
ends at versions with no `supersedes`. After a split and a merge it can come to
one version by two routes, and reports it once. It MUST NOT follow a reference
whose digest is not that of the files at its path, and MUST say that it stopped
there: those are not the files that were replaced. So the walk always ends,
because no two versions can each name the other's digest.

(Informative: superseding passes nothing on, so renaming a `standing` skill
takes two decisions of the person's, one that makes the new name `standing` and
one that retires the old. Until then the old name is still standing practice,
and both can be. An implementation can point this out and offer the two as one
step, provided it writes an act for each. A rename is undone in the same way, by
a new version under the old name that supersedes the new one.)

#### Skills from elsewhere

Many skills are copied or adapted from one that somebody else wrote. A version
made from a skill that it does not replace MUST name that skill under
`adapted_from`. The two fields say different things: `supersedes` says *use this
instead of that*, and `adapted_from` says *this was made from that*, which
carries on where it was.

`search-papers/v1`, adapted from a published skill:

```yaml
rests_on:
  - clm_01a24426-e78b-7e8e-8dbd-9d7381e74ef5
drawn_from: []
adapted_from: https://example.com/skills/paper-search@sha256:…
```

Each entry is a reference like those in `rests_on`: a URI where one is known,
otherwise an identifier, and opaque to a validator. `adapted_from` MUST be a
string when it names one skill and a list when it names two or more, and MUST
be absent when there is none. A writer that has all the original's files SHOULD
end the entry with `@` and their [version digest](#version-references), which
can be computed for any skill. What a URL returns can change, and the digest
says exactly what was copied.

**A skill brought in is a new version here.** This holds even when nothing in it
was changed. A writer that brings a skill into a workspace:

- MUST give it the next version number its name has in this workspace, whatever
  it had before. If the workspace already has a skill of that name, the new
  version supersedes the last one, as any version does. A skill that shouldn't
  replace it needs another name.
- MUST give it the [declaration](#declaration) and a `technes.yaml` of its own.
- MUST NOT carry over the original's `supersedes`, which names versions that
  are somewhere else.
- MUST carry over an entry of the original's `rests_on` or `drawn_from` only
  where the new version relies on it. The rest can still be found through
  `adapted_from`.

**Nothing comes with it.** The new version has no standing until an act in this
workspace gives it one, whatever standing the original had in another. When the
original changes or disappears, the version stays as it is, and a reader MUST
NOT report it as [stale](#staleness): no reason was withdrawn. Taking in an
update is a new version, which names the newer original under `adapted_from`. A
version that takes in nothing new SHOULD NOT repeat the field.

**Lineage includes it.** A reader that gives a version's lineage MUST give the
`adapted_from` of every version it reaches, so that a skill's source can still
be found after it has been revised.

The same field serves inside a workspace, for a skill based on another that
stays in use. The entry is then a version reference, such as
`search-web/v3/search-web@sha256:…`. A validator MUST NOT check it against the
workspace, because an entry of that form may name a version in someone else's.
A version SHOULD NOT have the same entry in `adapted_from` and in `supersedes`,
since the first is for a skill it does not replace.

#### Version references

A version is identified by its skill path together with a digest of its files,
written as one string:

```
<skill-path>@sha256:<64 lowercase hexadecimal digits>
```

The path tells apart two versions that share a `name`. The digest says which
files the path held, so that a reader can tell whether it still holds them.

The **version digest** is computed from the digests of the files:

1. Take every file at any depth under the version's directory, hidden files
   included, except the three named below that a desktop adds. Directories and
   file permissions do not count.
2. For each file, write the line `sha256:<hex> <path>`, ended by a single line
   feed. `<hex>` is the lowercase hexadecimal SHA-256 of the file's raw bytes,
   and `<path>` is its path from the version's directory, with `/` between
   segments, in UTF-8 and exactly as it is, without Unicode normalisation.
3. Sort the lines by `<path>`, comparing Unicode code points, with a string
   that is a prefix of another first.
4. The version digest is `sha256:` followed by the lowercase hexadecimal
   SHA-256 of the sorted lines joined together.

For `v1` above, with each file ending in a single line feed, the lines are

```
sha256:861a422d050d6fabd5df6fb617f856174289a42726a25350ddfe4dee55cce49e SKILL.md
sha256:0d447aaae15ba5a35180a460e8b830f5d946d3ae1016c99529429a2b2a86abb5 technes.yaml
```

and the version digest is

```
sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813
```

(Informative: a file's digest here is the one the MCP Skills extension gives
for it, so a host can compute the version digest of a served skill from its
`resources` list without fetching a file. A git workspace should turn off line
ending conversion for `skills/`, with `skills/** -text` in `.gitattributes`,
because a converted file has a different digest.)

**A version holds only regular files.** It MUST NOT contain a symbolic link, or
anything else that is not a directory or a regular file, or a file whose path
contains a line feed or is not valid UTF-8. A version that does has no digest,
so no version reference matches it and no act gives it a standing.

**Files a desktop adds are no part of it.** A file called exactly `.DS_Store`,
`Thumbs.db` or `desktop.ini` is not part of the version that holds it, at any
depth. Desktops write these when somebody looks at a directory, and that must
not end a skill's standing. Since a change to one doesn't show in the digest, a
reader MUST NOT serve one or use what it holds. A validator SHOULD warn about
one.

Nothing else is left out. A hidden file can be a script or a configuration, and
Python runs what is in `__pycache__` in place of the script beside it. A writer
SHOULD take a digest from a copy that holds only what it will share, such as a
fresh clone, because an act that was shared with a digest of other files can't
be corrected.

In a workspace, a validator MUST report a version reference, in an act or in
`supersedes`, whose path is not in the workspace, or whose digest is not that of
the files there. Each is a breach. The second means that the files were changed
after the reference was written, or that the reference was wrong when written.
Nothing in the workspace tells the two apart, so a writer checks its references
before it shares them. Files that were changed are put back as they were.

A validator that checks a skill [on its own](#conformance) has nowhere to look,
even when the skill lies in a workspace. It MUST check the form of the skill's
`supersedes`, and report the versions named there as unresolved, not as a
breach.

---

## Standing

A version's standing says whether it is how things are done. It is kept in a
technes workspace and never in the skill, so that changing it changes no file
of the skill, and no digest. A writer MUST NOT record a version's standing in
any of its files. A validator checks this only for a `standing` key in the
skill's `technes.yaml`.

| Standing | Meaning |
|---|---|
| `drafted` | Written, and not yet in use. |
| `trial` | In use to find out whether it works. |
| `standing` | Standing practice: the way things are done for this person. |
| `retired` | Set aside. Kept, and no longer used. |

### `ACT`

Every change of standing is one act, in one file:

```yaml
# acts/2026-12/act_01a254ee-fa17-7dda-b6d6-d7ea8f4d3e27.yaml
id: act_01a254ee-fa17-7dda-b6d6-d7ea8f4d3e27
type: act
skill: search-web/v1/search-web@sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813
standing: standing
source:
  author: https://github.com/benfortuna
timestamp: 2026-12-08T09:14:37Z
```

| Field | Required | Meaning |
|---|---|---|
| `id` | yes | `act_` followed by a lowercase canonical UUID version 7 ([RFC 9562](https://www.rfc-editor.org/rfc/rfc9562)). |
| `type` | yes | Always `act`. |
| `skill` | yes | A [version reference](#version-references) to the version the act is about. |
| `standing` | yes | The version's new standing: `drafted`, `trial`, `standing` or `retired`. |
| `policy` | when the act is under one | A reference to the policy the act was performed under. |
| `source` | yes | Who performed the act, below. |
| `timestamp` | yes | When it was performed: an [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339) `date-time` in UTC, of the form `2026-12-08T09:14:37Z`. |

`source` MUST have at least one of `author` and `harness`, and MUST NOT have a
key other than these three:

```yaml
source:
  author: https://github.com/benfortuna   # the person or agent the act is by, or on whose behalf
  harness: claude                          # the software that performed it, when nobody did by hand
  model: claude-opus-5-5                   # optional: only when a model took part
```

**A slip here must not decide for the person.** An act with no `harness` can be
the person's [own](#whose-act-it-is), so a key that is misspelt or misplaced
would turn a harness's act into their decision. `author`, `harness` and `model`
MUST NOT be fields of the act itself, beside `source`. `model` MUST NOT be
there without `harness`, since a model acts only through software.

A `timestamp` has an uppercase `T` and `Z`, no fraction of a second, and a second
from 00 to 59. With one form, the order of the text is the order of time. (RFC
3339 also allows a leap second, 60, which few programs can hold. A writer at one
writes 59.)

`author` and `policy` are references, as in `technes.yaml`: a URI where one is
known, otherwise an identifier, and opaque to a validator except where a rule
below compares one. Each of `author`, `harness`, `model` and `policy` is a
string that is not blank.

A writer MUST write `harness` on every act that no individual performed by
hand, and MUST NOT write `model` unless a model took part. An individual who
performs an act by hand, whether the person or someone else, is its `author`,
and the act needs no `harness`.

Writers SHOULD write fields in the order of the table and mint ids with a
monotonic counter. Readers MUST accept any order. Apart from the rules for
`source` above, they MUST ignore a field the profile does not define, so an act
can carry a note. A validator SHOULD warn about one, since it may be a field
that is misspelt.

**A file that isn't well formed is not an act.** A file under `acts/` is an act
only when it has the form above, it is [where its id puts it](#sharding), its
`timestamp` is no more than 24 hours later than now, and its id was not minted
two or more months after the current month. A reader MUST NOT count any other
file there as an act, and a validator MUST report it as a breach. (A `timestamp`
far ahead would otherwise outrank everything the person decides until that date.)

A file or directory under `acts/` whose name begins with a dot, such as
`.gitkeep` or `.DS_Store`, is passed over. It is not an act, not a breach, and
not counted.

**Acts are only ever added.** Once an act is shared, as a
[version](#versions) is, a writer MUST NOT edit, move or remove it. A mistaken
act is answered by another act. Until it is shared, whoever wrote it MAY correct
or drop it. A harness MUST NOT change what the person's own act says, or which
files it is about.

A file that is not an act never gave a version a standing, so it MAY be removed
at any time, and removing it is how the breach is put right. Once it is shared
it MUST NOT be corrected in place, because that would bring into effect a change
of standing that nobody had seen take effect. If the act is still meant, whoever
meant it writes a new one.

A writer SHOULD write a version's first act, usually `drafted`, when it writes
the version. Until an act or a later version names its digest, nothing in the
workspace can show that the version's files have changed.

### Current standing

**Standing is for the files an act names.** A version's acts are those whose
`skill` gives both its path and the [digest](#version-references) of the files
there now. An act that gives the path with another digest is about other files.
It gives the files there no standing, and has no bearing on later acts about
them. A reader MUST NOT present files as `standing` because an act made other
files at that path `standing`.

A version's acts are read in order of `timestamp` and, when two are equal, of
`id`. Whether an act is valid can depend on the acts before it (see [Whose act
it is](#whose-act-it-is)), so each is checked in turn against the valid acts
before it, and a reader MUST skip an invalid one. The version's current
standing is that of its latest valid act.

A reader asked for a version's history MUST give every act that names its path,
in that order, with its `source` and `timestamp`, and MUST mark those that are
invalid and those that are about other files.

A version with no valid act has no standing. A reader reports it so, and MUST
NOT present it as standing practice.

Each version's standing is its own. More than one version of a skill may be
`standing` at once, and a reader that offers only one MUST offer the one with the
highest version number.

### Whose act it is

An act is the person's **decision** when it is one of these, and the act shows
which:

- **The person's own act.** Its `source.author` equals the workspace's
  `person`, and it has neither `harness` nor `policy`.
- **An act under the person's policy.** It names the `policy`. Anyone may
  perform it, a harness included.

**Standing practice is the person's.** An act whose `standing` is `standing` is
valid only when it is a decision. A harness MUST NOT make a version `standing`
on its own initiative.

**What the person decided, only the person changes.** Once a version has a
valid decision, whatever standing it gave, a later act for that version is
valid only when it is a decision too. A harness MUST NOT retire or demote such
a version on its own initiative, or bring back into use one that the person
retired.

**A harness may draft, try and set aside its own.** For a version it wrote, and
for which there is no decision yet, a harness may write `drafted`, `trial` and
`retired` acts on its own initiative. For a version it did not write it MUST
NOT, unless the person asks it to. Asking is not enough for a `standing` act,
or for one that follows a decision.

The `source` of a version's first act says who wrote it. The version is a
harness's own when that `source` has the same `harness` as the harness would
write now, and the same `author` or none in both. A harness that can't tell
MUST take the version not to be its own. No file proves who wrote a version, so
this is a rule for writers: a validator MUST NOT report an act for breaking it,
and the act is valid.

**Anyone else is bound as a harness is.** A colleague who writes in the
workspace may do what a harness may: draft, try and retire versions they wrote
that the person has not decided about. An act of theirs that names no policy is
not a decision, even with no `harness`, because its `author` is not the
`person`. They MUST NOT make a version `standing`, or change the standing of
one the person has decided about, except under a policy the person set.

An act that breaks either of the first two rules is **invalid**. It has no
effect: it gives no standing, and later acts are judged as if it weren't there.
It stays in the workspace as part of the history. A validator MUST report it as
a warning, not a breach, and when it follows a decision MUST name the latest one
before it.

(Informative: it is only a warning because correct writers can produce one. The
person makes a version `standing` on one branch, a harness that can't see that
puts it on `trial` on another, and the merge makes the second act invalid. Since
no act is removed, a breach would leave the workspace invalid for good. A project
that wants to stop a harness from trying can refuse a change that adds such a
warning.)

(Informative: a harness that finds a `standing` skill failing doesn't need an
act to respond. Standing says what the practice is, not that it must be
followed when it doesn't work. The harness can stop using the skill, tell the
person, and draft and try a new version, while the decision about the old one
waits for them.)

A harness that makes a version `standing` under a policy writes the act like
this:

```yaml
id: act_01a2697b-6fc3-7c78-928d-fe8bf2d7d40f
type: act
skill: search-web/v1/search-web@sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813
standing: standing
policy: https://example.com/policies/skills#a-week-on-trial
source:
  author: https://github.com/benfortuna
  harness: claude
timestamp: 2026-12-12T09:00:26Z
```

A policy is something the person decided in advance, such as that a skill on
trial for a week without a failure becomes standing practice. The profile
requires that it be named, and not how it is written. A writer MUST NOT name a
policy the person did not set, or one whose conditions the version does not
meet. No validator can check either, or that an act which names no harness was
really the person's, so these are rules for writers.

(Informative: a person acts through a control of the implementation's own, such
as a button or a command, that writes the act without a model in between. A
harness asked in conversation to "make that the way we do it" has not been
given the person's act. It can show them the control, or act under a policy.)

### One person

A workspace records the standing practice of one person, the `person` in its
[`technes.yaml`](#technesyaml-at-the-workspace-root). A practice is someone's
because they took it up, and nobody can do that for someone else. The same skill
can be `standing` in one person's workspace and not in another's, and a reader
MUST NOT give a version's standing in one workspace as its standing for anyone
but that person.

(Informative: people who work together share skills, and each decides about
them. A shared skill is [brought in](#skills-from-elsewhere) to each person's
workspace, where `adapted_from` says which one it is. Someone who wants to
follow what their team adopts can set a policy that says so. A harness then
writes the `standing` act and names that policy, and the decision is still the
person's, who can withdraw the policy. A team's adopting a skill changes
nothing for a member who has set no such policy. Someone who needs no record of
their own can use the team's skills from a server, and leave the decision to
their host.)

### Retirement

A `retired` act sets a version aside and keeps its trace. A writer MUST NOT
delete or change the version's files, its `technes.yaml` or its earlier acts,
then or later. A reader that looks up a retired version finds all of them, with
`retired` as the latest valid act.

A retired version MAY be given another standing by a later act, under the same
rules as any other version. One that the person retired therefore comes back
only by another decision of theirs.

---

## Staleness

A version is **stale** when a claim named in its `rests_on` has been withdrawn
by whoever keeps it.

- A reader that can resolve a version's `rests_on` references MUST report the
  version as stale when any of those claims has been withdrawn, and MUST name
  each withdrawn claim.
- Staleness is worked out when it is asked for, and MUST NOT be written into
  the skill or the workspace.

**It is reported, never acted on.** Staleness does not change a version's
standing. A stale version that is `standing` is still `standing` until an act
says otherwise. An implementation surfaces the staleness to the person, and
MUST NOT write an act only because a version became stale, unless a policy of
the person's says to and the act names it.

**A missing source is not staleness.** A reference in `rests_on` or
`drawn_from` that can't be resolved is *unresolved*. One that resolves to a
record whose own source is gone is *unavailable*. A reader MUST NOT report a
version as stale for either reason, and reports the reference as what it is.
That a reason can't be reached is not a sign that it was wrong.

A reader that can resolve no references at all conforms. It reports every
reference as unresolved and no version as stale.

---

## File Layout

```
/technes.yaml                  workspace marker and configuration
/skills/
  search-web/
    v1/
      search-web/              a version: an ordinary Agent Skill
        SKILL.md
        technes.yaml
    v2/
      search-web/
        SKILL.md
        technes.yaml
/acts/
  2026-10/                     sealed: an id two months later exists
    …
  2026-12/
    act_01a24429-f89e-7160-9ac3-55266f03675a.yaml
    act_01a2442a-71d7-73d9-a344-5bb31738f7d9.yaml
    act_01a254ee-fa17-7dda-b6d6-d7ea8f4d3e27.yaml
/index.yaml                    derived cache: the open months
/index/
  2026-10.yaml                 sealed segments, one per sealed month
```

(Informative: the layout follows the family's other formats, adapted to one
kind of record that is never modified. Every rule is stated below.)

### `technes.yaml` at the workspace root

```yaml
format: technes/0.1
workspace:
  id: 01a0f9d8-c29e-7e74-a3d6-19fbdbdaff9f   # bare UUIDv7
person: https://github.com/benfortuna
```

All three are required. `format` is the version of the profile the workspace
follows. `workspace.id` is a UUID version 7 in lowercase canonical form, with no
prefix. `person` is a reference to the person whose standing practice the
workspace records, and is what the `source.author` of the person's own acts is
compared with, character for character. It MUST name an individual, and not a
team, an organisation, a role or a harness.

**`person` doesn't change.** Once the workspace holds an act, a writer MUST NOT
change it. The person's own acts are valid because their `author` equals
`person`, so changing it would make every decision they made by their own act
invalid. Someone who takes over another person's skills brings them into a
workspace of their own, as [skills from elsewhere](#skills-from-elsewhere), and
decides about them there. A person whose URI changes, because an account was
renamed, goes on using the old one here: it still identifies them.

A reader MUST refuse a workspace whose `format` it does not implement, naming
the version, rather than read what it can. Readers MUST ignore unknown keys.

The file shares its name with the one in each skill. The workspace's MUST have a
`workspace` key, and a skill's MUST NOT. An implementation that finds its
workspace by walking up from a directory passes over a `technes.yaml` without
one. A validator given a directory goes by its
[`SKILL.md`](#conformance) instead, so that it can report a file that breaks this
rule.

### Sharding

**An act's path derives from its id and nothing else.** A UUIDv7 carries its
minting instant in its first 48 bits. The calendar month of that instant, in
UTC, is the act's shard: an act minted on 2026-12-08 UTC lives at
`acts/2026-12/<id>.yaml`, whatever its `timestamp` says. A validator MUST
report a file under `acts/` that is not at the path its id derives, naming both
paths, and an id that is not a UUIDv7.

**A month is sealed** once any act in the workspace was minted two or more
months after it. Only an act seals a month: a file that is [not an act](#act)
doesn't, whatever its id. The newest act's month and the month before it are
open. The month of grace lets a branch written in late November merge in early
December. A writer MUST NOT mint into a sealed month.

**A late merge is detected by count.** The index records how many acts each
sealed month holds. A rebuild or a validator compares a directory listing with
that count, and needs to open a file only when they differ. A difference means
that a branch open across two or more month boundaries has added acts to a
sealed month, or that an act was removed. Either is a breach, and so is a
segment's entry that differs from its act. The report MUST name the files that
the month's segment doesn't list, and the ids it lists that have no file. When
the segment's own file is missing, it names every file in the month.

**Late acts are dealt with before the merge.** They are given new ids.
Everything else in them stays as it was, their `timestamp` included, so a
harness may do this for the person's own acts too. Once the merge is shared the
acts can't be changed, and the month's segment is [written anew](#indexyaml)
instead. An act that was removed is put back as it was.

**A future id is a broken clock.** A validator warns on an id or a `timestamp`
later than now. It fails on a `timestamp` more than 24 hours later, and on an id
minted two or more months after its own current month, because such an id would
seal the month every correct writer is writing to. Either way [the file is not an
act](#act).

Skills are not sharded. A version's path is given by its name and number, and
its files are never modified in any month.

### `index.yaml`

The index is a cache of the acts, so that a consumer that can't list a
directory can still find them. The act files are the source of truth. A
consumer MUST NOT return a wrong answer because the index is missing or stale,
though it may be slower.

**Behind is not wrong.** An index falls behind whenever an act is written, and a
rebuild brings it up to date. None of these is a breach, and a validator SHOULD
warn about each:

- `index.yaml` or a segment is missing;
- the root doesn't list a segment that is there;
- the root's entries differ in any way from the acts of the open months;
- a sealed month has acts and no segment. This is so even when they were merged
  late: a segment keeps what it lists from changing, and there was none.

An index file that isn't in the form below is a breach, and so is a segment that
[disagrees with its month](#sharding). A rebuild puts the first right, once a
segment at fault has been removed.

The root lists the sealed segments and holds the entries for the open months:

```yaml
# index.yaml
format: technes/0.1
segments:
  - path: index/2026-10.yaml
    count: 14
entries:
  - id: act_01a24429-f89e-7160-9ac3-55266f03675a
    skill: search-web/v1/search-web@sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813
    standing: drafted
    timestamp: 2026-12-05T03:05:31Z
  - id: act_01a2442a-71d7-73d9-a344-5bb31738f7d9
    skill: search-web/v1/search-web@sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813
    standing: trial
    timestamp: 2026-12-05T03:06:02Z
  - id: act_01a254ee-fa17-7dda-b6d6-d7ea8f4d3e27
    skill: search-web/v1/search-web@sha256:7455bd41c7405e20576bdb23bba7ee9b28bfcd24a2b0b627372ce9f667ab2813
    standing: standing
    timestamp: 2026-12-08T09:14:37Z
```

```yaml
# index/2026-10.yaml
format: technes/0.1
entries:
  - id: act_…
    …
```

The root has all three keys and a segment has both of its, with `[]` for a list
that holds nothing. Each entry mirrors exactly `id`, `skill`, `standing` and
`timestamp`, and has no other key. Entries are sorted by `id`, and segments by
`path`. Whose act it was is not in the index, so the index can't show whether
an act is valid. A reader that relies on a version's standing uses the index to
find that version's acts, and reads the acts themselves.

When a month seals, its entries move from the root to a new segment, and the
root gains that segment's `path` and `count`, the number of files in the
month's directory, leaving out those whose names begin with a dot. A sealed
month with no acts has no segment. A month that isn't sealed has none either:
one that is there is a breach, and is put right by removing it and rebuilding.

**A segment never changes on its own.** A rebuild writes the root and any
segment that is missing, and MUST NOT rewrite one that exists, except as below:
when a segment and its month disagree it fails, as validation does. It MUST NOT
write the segment of a month that holds a file that is [not an act](#act), and
names the file instead, so that the file can still be removed.

When the person asks for it, a rebuild MAY write a segment anew to take in acts
that were merged late, with its `count` in the root. It MUST refuse, naming the
act, unless every act the segment lists is still there and is as its entry says,
so that no removal is hidden.

Two branches that each add an act both change `index.yaml`. The conflict is
resolved by rebuilding it, never by hand.

---

## Relation to Other Formats

*This section is informative. It describes how the family's formats and the MCP
Skills extension can be used with technes, and places no requirement on an
implementation of any of them.*

```
   person, or a policy the person set
                 │
                 │ act: standing
                 ▼
   skill v2 ── supersedes ──▶ skill v1
     │    │
     │    └── drawn_from ──▶ episode: what happened
     │                          ▲
     └── rests_on ──▶ claim ────┘
                        its own evidence
```

### particulars

In [particulars](https://github.com/nodelogicau/particulars), a rule of thumb
such as *this search tool stops at a hundred results without saying so* is an
inferred claim, and its `basis` names the claims it was inferred from. A
skill's `rests_on` lists the ids of such claims. It is not a `basis`: only a
claim has one, and a skill is not a claim.

- **Withdrawn means retracted.** A claim that has gained a `retracted` block
  makes the skills resting on it stale. Its `reason`, `kind` and
  `superseded-by` are what the person will want to see beside the report.
- **A redacted claim is not retracted.** Its text is gone and it may still
  hold, so it is reported as unavailable.
- **A claim may itself be stale**, when something in its basis was retracted.
  That is particulars' report to make. A reader may pass it on, but the skill
  isn't stale until the claim it names is retracted.

A claim id is unique but doesn't say which workspace holds it. A skill meant to
travel can use a URL for the claim instead.

### episodes

In [episodes](https://github.com/nodelogicau/episodes), the uses a skill was
learned from are episodes, and `drawn_from` lists their ids. A skill can name a
conversation or a log directly instead, but a bare URL doesn't say when the
thing happened or whose record it is, what it returns can change, and it can
stop resolving. An episode keeps the time and the standpoint, can hold a hash
that shows a change, and is still a record when its source is gone.

An episode is never withdrawn, so `drawn_from` can't make a skill stale. One
whose `source_status` is `gone` is reported as unavailable, and still says that
something happened, and when.

How a harness records its own use of a skill is for episodes to say, under
[When an episode is
recorded](https://github.com/nodelogicau/episodes#when-an-episode-is-recorded).
A use with a record elsewhere, such as a CI run, can be a reference episode. A
tool call in a conversation can be an inline one that holds the call and its
result. A harness
[never attests](https://github.com/nodelogicau/episodes#self-attested-acts) an
act of its own: if a use left no record, an episode can show only that the
harness said it happened. None of these names the skill that was used. A
version learned from the use cites the episode, in `drawn_from`.

### intentions

In [intentions](https://github.com/nodelogicau/intentions), a harness may draft
an intention and not make it firm, except under a policy the person holds. A
firm terminus, something the person means to keep doing for its own sake, is
retired only by their own act, and a harness may retire a tentative one only if
it wrote it. The rules for [whose act it is](#whose-act-it-is) are the same
rules applied to procedures, except that a policy may also retire. A person who
keeps their policies somewhere else can name those instead: `policy` is only a
reference. The conditions an intentions policy can carry today are about
selecting and firming intentions, so one can be named here but not evaluated
from its fields.

### Serving over MCP

A technes skill is served through the
[MCP Skills extension](https://github.com/modelcontextprotocol/ext-skills) as
published, and loads as an ordinary skill in a host that doesn't know the
profile.

- **Paths.** A version's skill path is already a valid one for the extension,
  since its last segment is the skill's name:
  `skill://search-web/v1/search-web/SKILL.md`.
- **A path for the current version.** A server can also offer the newest
  `standing` version at a path that doesn't change. It should not be a prefix
  of the versions' paths, as `skill://search-web/SKILL.md` would be: the
  extension would then read every version as nested inside it, and its files as
  part of it. `skill://standing/search-web/SKILL.md` avoids that.
- **Approval.** A host's approval covers the digests of all a skill's files,
  `technes.yaml` included, so what the person approved includes the reasons
  given. Acts are not among those files, so a change of standing revokes
  nothing. A new version at an unchanging path does, as it should. A renamed
  skill is at a new path, so to a host it is a new skill, approved afresh.
- **Standing isn't served.** The extension has no place for it. A server that
  lists only `standing` versions is presenting its own workspace's view, and
  the host still makes its own decision.
- **Provenance isn't trust.** The extension treats served skills as untrusted
  input, and technes doesn't change that. A skill can name a claim that does
  not exist, or one that doesn't support it.
- **A skill that came from a server.** When one is brought into a workspace, its
  `skill://` URI alone doesn't say where it came from, because two servers can
  use the same one. `adapted_from` should name the server as well, or give the
  URL of the skill's source. Bringing it in is writing a version, so a harness
  may put it on `trial` without asking. That says nothing about whether it is
  safe to run: the host's approval and its handling of untrusted content apply
  as before.

---

## Design Principles

**Point at reasons, don't copy them.** A skill names its claims and episodes.
What they say stays where it can be corrected.

**Reasons travel; standing doesn't.** Why a skill is as it is goes wherever the
skill goes. Whether it is how things are done is a fact about one person, and
stays in their workspace.

**Versions are fixed, reasons included.** What a person approved is what runs,
for the reasons it gave when they approved it.

**The harness drafts, the person decides.** The one step that makes a practice
the person's shows whose act it was, in a form a validator can check. Once they
have decided, only they change it.

**Report, don't repair.** A withdrawn reason is brought to the person. Nothing
changes standing as a side effect.

**Set aside, don't erase.** A retired skill keeps its files, its reasons and
its history, so that why it was dropped can still be asked.

**Add nothing a host must know.** A conforming skill is a valid Agent Skill
first, and stands without the rest of the family.

---

## Status

`technes/0.1` is declared. The condition was that a validator had been built from
the text and the Agent Skills specification alone, and that every question it
raised about the text had been settled. That validator is in [`cli/`](cli/). It
was built from a draft of this document, at a commit its README gives with
[a record of what its builder read](cli/README.md#what-was-read). Building it
raised 41 questions, listed in [its feedback](cli/SPEC-FEEDBACK.md). All of them
are settled in this text, and the validator follows it on each.

This text decides what the profile requires. Where a validator differs from it,
either the validator is wrong or the text needs to change.

A registry that writes, searches and serves technes skills, a benchmark, and a
site are left to later work.

---

## References

**Built on.**
[Agent Skills specification](https://agentskills.io/specification), at revision
[`83021e2`](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/docs/specification.mdx) ·
[SEP-2640](https://modelcontextprotocol.io/seps/2640-skills-extension), the MCP
Skills extension, whose current text is in
[ext-skills](https://github.com/modelcontextprotocol/ext-skills).

**Standards borrowed as grammars.**
[YAML 1.2](https://yaml.org/spec/1.2.2/) as the file format ·
[RFC 9562](https://www.rfc-editor.org/rfc/rfc9562) UUID version 7 for ids ·
[RFC 3339](https://www.rfc-editor.org/rfc/rfc3339) timestamps ·
[FIPS 180-4](https://csrc.nist.gov/pubs/fips/180-4/upd1/final) SHA-256 for
digests.

**Conceptual sources.**
[*Forgetting*](https://forgetting.fyi), the argument the family shares:
[§8](https://forgetting.fyi/#procedural) on procedural memory and whose
practice it is, and [§9](https://forgetting.fyi/#episode-to-habit) on the way
back from a habit to its reasons ·
Lisanne Bainbridge, "Ironies of automation" (1983), on people losing the skill
they delegate and needing it when the automation fails.

**Family.**
[particulars](https://github.com/nodelogicau/particulars), what is believed ·
[episodes](https://github.com/nodelogicau/episodes), what happened ·
[intentions](https://github.com/nodelogicau/intentions), what a person means to
do.

---

## License

[CC0 1.0 Universal](LICENSE), as for the formats.
