# Where the text failed

Points met while building a validator from the technes README at commit
`b2047c7010339148485c62aa6fc038de79c1befb` and the Agent Skills specification.
Section names are the README's headings. Each item gives the text, what is
unclear, what this validator does, and a wording that would settle it.

Marks:

- **blocking**: files that are likely to occur get a different verdict, or a
  different current standing, depending on a guess the text doesn't help with.
- **ambiguous**: more than one reading is possible, and one seemed more natural.
- **minor**: small, rare, or a matter of wording.

The items are as they were written then. One that the README has since settled
ends with a line that says how, and the validator follows the README from there.

The worked examples held up: both file digests, the version digest, and the
month, time and version of every UUID in the README were recomputed and agree.

## Conformance

### 1. Nothing says what a warning is for (ambiguous)

**Text.** "A skill or a workspace is *valid* when a validator has no breach to
report. A warning is not a breach." (Conformance)

**Unclear.** The only warning the text asks for is the one for a future id or
`timestamp`. It doesn't say whether an unmet SHOULD is reported, or how. Case: an
act whose fields are in another order than the table's.

**Validator.** Warns on each SHOULD that shows in the files: field order, the
order of a `supersedes` list, and a version no act or later version names.

**Could say.** "A validator SHOULD warn when a SHOULD that it can check is not
followed, and MUST NOT report it as a breach."

**Settled.** *Conformance* says what a warning is for, and that it never changes
the verdict.

### 2. Many rules have no key word (ambiguous)

**Text.** "The key words … are to be interpreted as described in BCP 14 … when,
and only when, they appear in all capitals." (Conformance) And: "The first
version is `v1`, and each new version takes the next integer after the highest
there is." (Versions) "All three are required." (`technes.yaml` at the workspace
root) "Entries are sorted by `id`, and segments by `path`." (`index.yaml`) "A
version that takes in nothing new doesn't repeat the field." (Skills from
elsewhere)

**Unclear.** A validator reports "each breach of a rule", and these read as rules
but have no MUST. Case: `v2` repeats the `adapted_from` of `v1` exactly. Is that
a breach, advice, or a description?

**Validator.** Treats plain statements about the form of a file or a path as
rules, so a departure is a breach. A repeated `adapted_from` is only a warning,
because the files can't show that nothing new was taken.

**Could say.** "A statement of what a file or path is, in a normative section, is
a requirement even without a key word." Or put MUST in each.

**Settled.** *Conformance* says that a plain statement of what a file, path,
field or value is, in a normative section, is a rule. Repeating `adapted_from`
became a SHOULD NOT.

### 3. Do a reader's rules bind a validator? (ambiguous)

**Text.** "Three roles conform separately". (Conformance) "Readers MUST ignore a
key the profile does not define." (`technes.yaml`) "A reader MUST refuse a
workspace whose `format` it does not implement". (`technes.yaml` at the
workspace root)

**Unclear.** Nothing says what a validator does with an unknown key or with a
workspace whose `format` is `technes/0.2`. Calling the second invalid would be
wrong, and so would calling it valid.

**Validator.** Follows the reader's rules. It is silent about unknown keys. For
`technes/0.2` it says it could not run and names the version, which is neither
verdict.

**Could say.** "A validator also follows the rules for readers. It gives no
verdict on a workspace or skill whose version it does not implement."

**Settled.** *Conformance* says that a validator follows the rules for readers,
and gives no verdict on a version of the profile it does not implement. The
validator gave one on a skill checked on its own, and was changed.

## Declaration and Agent Skills

### 4. "A valid Agent Skill" has no single meaning (blocking)

**Text.** "A conforming skill MUST pass Agent Skills validation as it stands."
(Declaration)

**Unclear.** The Agent Skills specification and its reference validator,
`skills-ref`, disagree, and the README doesn't say which one decides:

| Case | Specification | `skills-ref` 0.1.0 |
|---|---|---|
| an extra frontmatter field, such as `version: 2` | not mentioned | refused |
| `metadata: {version: 1.0}`, written as a block, unquoted | a map "to string values", so refused | accepted |
| `metadata: none` | a map, so refused | accepted |
| `compatibility: ""` | 1 to 500 characters, so refused | accepted |
| `name: навык` | "unicode lowercase alphanumeric characters (`a-z`, `0-9`)", which says both | accepted |
| `skill.md` | not `SKILL.md`, so refused | accepted |
| `metadata: {technes: "technes/0.1"}` in flow style | YAML, so accepted | refused |
| `description: one --- two`, then `name:` | accepted | refused: it ends the frontmatter at the inner `---` |

**Validator.** Follows the specification wherever it says something. Reports an
extra field as a breach, as `skills-ref` does, since the specification is silent.
Warns on lowercase letters outside `a-z`.

**Could say.** "Valid means valid by the text of the Agent Skills specification;
`skills-ref` is a convenience. A field the specification does not define is
[not] a breach." And name the revision of that specification, which has no
version number.

**Settled.** *Declaration* says that the text of the Agent Skills specification
decides, at a named revision, and that a field it doesn't define is not a
breach. The validator reported one and was changed.

### 5. An undeclared skill inside a workspace (blocking)

**Text.** "A skill whose `metadata` has no `technes` key is an ordinary Agent
Skill. A reader MUST NOT apply any rule of this profile to it." (Declaration) "A
writer that brings a skill into a workspace … MUST give it the declaration and a
`technes.yaml` of its own." (Skills from elsewhere)

**Unclear.** Case: `skills/pdf/v1/pdf/` holds only a valid `SKILL.md` with no
declaration. By the first rule nothing applies to it and the workspace is valid.
By the second, somebody broke a rule and the file shows it.

**Validator.** Reports a breach, and checks the skill as a version. On its own,
outside a workspace, the same skill is an ordinary one and has no breach.

**Could say.** "Every skill under a workspace's `skills/` MUST declare the
profile. One that doesn't is a breach of the workspace, not of the skill."

**Settled.** *Declaration* says that every skill in a workspace declares the
profile, and that one that doesn't is a breach and not a version. The validator
checked it as a version and was changed.

### 6. A workspace and its skills can follow different versions (ambiguous)

**Text.** "`format` is the version of the profile the workspace follows."
(`technes.yaml` at the workspace root) "`<version>` is the version of the profile
the skill follows". (Declaration)

**Unclear.** Must they match? A version's files never change, so once a workspace
moves to a later `format`, its old versions still declare `technes/0.1`. Case: a
`technes/0.1` workspace that holds a skill declaring `technes/0.2`. Do its acts
count?

**Validator.** Doesn't compare the two. It warns that it doesn't implement the
skill's version, skips the `technes.yaml` rules for that skill, and still
computes its digest and standing.

**Could say.** "A workspace may hold versions that declare an earlier version of
the profile than its `format`, and none that declare a later one."

**Settled.** *Declaration* says that a workspace holds versions that declare its
own `format` or an earlier one. The validator only warned of a later one, and
was changed.

### 7. Leading zeros in the profile version (minor)

**Text.** "two decimal integers joined by a dot". (Declaration)

**Unclear.** Is `technes/0.01` the same as `technes/0.1`? As integers it is.
`<n>` in a path is said to have no leading zero, and this isn't.

**Validator.** Reports a leading zero as a breach.

**Could say.** "two decimal integers with no leading zeros, joined by a dot".

**Settled.** *Declaration* says that the integers have no leading zeros, as the
validator already had it.

## `technes.yaml`

### 8. YAML is named only as a reference, and types depend on it (blocking)

**Text.** "YAML 1.2 as the file format". (References, an informative section) "A
validator MUST reject an entry that is not a string". (`technes.yaml`)

**Unclear.** Whether a plain scalar is a string depends on the YAML version and
schema, and no normative section names either. Cases: `drawn_from: [2026-12-08]`
is a string in the YAML 1.2 core schema and a date in many 1.1 parsers, as is
every `timestamp` in the examples; `- 4821`, an unquoted CI run number, is an
integer, so a useful identifier is refused; `- no` is a string in 1.2 and false
in 1.1. Also unsaid: whether a file may hold two documents or a repeated key.

**Validator.** Resolves plain scalars by the YAML 1.2 core schema. `4821` is a
breach, and `2026-12-08` and `no` are strings. A repeated key, a second document
or a top level that isn't a map is a breach.

**Could say.** In File Layout: "Every file the profile defines is one YAML 1.2
document in UTF-8 whose top level is a mapping with no repeated key. Types are
those of the core schema, so an identifier that looks like a number must be
quoted."

**Settled.** *Conformance* says that every file the profile defines is one YAML
1.2 document in UTF-8, read by the core schema, with no key twice at any depth.
The validator now also finds a repeated key under a key it doesn't know.

### 9. A field written with nothing after it (minor)

**Text.** "MUST hold both lists even when they are empty." (`technes.yaml`)

**Unclear.** `drawn_from:` with no value is how many people write an empty list,
and in YAML it is null.

**Validator.** Breach: null is not a list. The same for an empty `supersedes`,
`adapted_from` or `policy`.

**Could say.** "An empty list is written `[]`."

**Settled.** *Conformance* says that a field with nothing after it is null, and
that an empty list is `[]`.

### 10. A credential in a URL can be seen, but the string is opaque (ambiguous)

**Text.** "A writer MUST NOT put in `technes.yaml` a reference that gives whoever
holds it access to what it names, such as … a URL with a credential in it." And:
"It MUST treat what a string refers to as opaque: it checks neither its form nor
whether it resolves." (`technes.yaml`)

**Unclear.** `https://ben:hunter2@example.com/log` breaks the first rule visibly.
A validator MUST report every breach that can be checked from the files, and MUST
NOT check the form of an entry.

**Validator.** Takes opaque at its word and reports nothing.

**Could say.** "A validator does not check this", or "A validator MAY warn about
an entry that looks like it grants access".

**Settled.** *`technes.yaml`* says that a validator may warn about such an
entry, without repeating it, and that it is never a breach. The validator said
nothing, and now warns.

### 11. Blank and repeated entries (minor)

**Text.** "A validator MUST reject an entry that is not a string or is empty."
(`technes.yaml`)

**Unclear.** Is `" "` empty? May `rests_on` list the same claim twice, or
`adapted_from` the same skill twice? "No version named twice" is said of
`supersedes` only.

**Validator.** Only a string of no characters is empty. Repeats are allowed
outside `supersedes`.

**Could say.** "…or is empty or only white space. An entry appears once."

**Settled.** *`technes.yaml`* says that an entry of white space is a breach, and
that a list SHOULD NOT have the same entry twice. The validator accepted both
and was changed.

### 12. Standing written in a skill's own files (ambiguous)

**Text.** "A writer MUST NOT record a version's standing in any of its files."
(Standing) "Readers MUST ignore a key the profile does not define."
(`technes.yaml`)

**Unclear.** A sentence in `SKILL.md` can't be checked, but `standing: trial` as a
key in `technes.yaml` can. Is it a breach, or an unknown key to pass over?

**Validator.** Warns on a `standing` key in a skill's `technes.yaml`, and looks
nowhere else.

**Could say.** "A skill's `technes.yaml` MUST NOT have a `standing` key", as is
already said of `workspace`.

**Settled.** *`technes.yaml`* says that a skill's file has no `standing` key.
The validator warned of one, and now reports a breach.

## Versions

### 13. What else may be under `skills/` (ambiguous)

**Text.** "A workspace keeps each version at `skills/<name>/v<n>/<name>/`".
(Versions)

**Unclear.** Nothing says whether other files may be there. Cases:
`skills/README.md`; `skills/search-web/SKILL.md`, an ordinary flat skill;
`skills/search-web/v02/search-web/`; `skills/search-web/v1/notes.txt`.

**Validator.** A `SKILL.md` outside a version's path is a breach. Anything else
that isn't in a version is a warning.

**Could say.** "Every `SKILL.md` under `skills/` is in a version's directory at
that path. Other files there are not part of the profile."

**Settled.** *Versions* says that every `SKILL.md` under `skills/` is in a
version's directory, and that other files are no part of the profile. The
validator already had it so, and now passes over names that begin with a dot.

### 14. Files the operating system adds count in the digest (ambiguous)

**Text.** "Take every file at any depth under the version's directory." (Version
references)

**Unclear.** Opening a version in Finder can leave a `.DS_Store`, which makes
every act about it fail. The digest then differs between a working copy and a
clone, if git ignores the file. A leftover `__pycache__` does the same when a
bundled script runs. The text is clear, but the consequence looks unintended.

**Validator.** Counts every file, as written.

**Could say.** "This includes hidden files and files that version control
ignores. Running a skill must not write into its directory."

**Settled.** *Version references* leaves `.DS_Store`, `Thumbs.db` and
`desktop.ini` out of a version. Every other file counts, `__pycache__` included.
The validator counted all of them and was changed.

### 15. File names that aren't UTF-8, and things that aren't files (minor)

**Text.** "`<path>` is its path from the version's directory … in UTF-8." "A
version MUST NOT contain a symbolic link, or a file whose path contains a line
feed." (Version references)

**Unclear.** Linux allows names that aren't valid UTF-8, and sockets and named
pipes. A name such as `café.md` can also be composed on one machine and
decomposed on another, which changes the digest of the same skill. And when a
version does hold a link, its digest isn't defined, so it isn't said what becomes
of references to it.

**Validator.** A name that isn't UTF-8 and anything that isn't a regular file are
breaches, as a link is. Names are used byte for byte. A version with any of these
has no digest, so every reference to it is a breach too.

**Could say.** "…or anything but regular files, whose paths MUST be valid UTF-8
and are not normalised. A version that breaks this has no digest, and no
reference to it matches."

**Settled.** *Version references* says that a version holds only regular files
whose paths are UTF-8, that paths are not normalised, and that a version that
breaks this has no digest. The validator already had it so.

### 16. A skill checked on its own, but lying in a workspace (ambiguous)

**Text.** "A validator that checks a skill on its own, outside any workspace, has
nowhere to look." (Version references)

**Unclear.** Case: `technes validate skills/search-web/v2/search-web`, run in a
workspace. The skill isn't outside a workspace. Must the validator walk up,
resolve `supersedes`, and check that `v2` names `v1`?

**Validator.** Never looks above the path it is given. It checks the form of
`supersedes` and warns that each version named is unresolved.

**Could say.** "A validator given one skill checks it on its own. It MAY look for
an enclosing workspace."

**Settled.** *Conformance* says that a skill is checked on its own wherever it
lies, as the validator already did.

### 17. Telling a skill from a workspace when a file is wrong (minor)

**Text.** "They are told apart by the `workspace` key, which the workspace's file
MUST have and a skill's MUST NOT." (`technes.yaml` at the workspace root)

**Unclear.** Those are also the two rules that can be broken. A skill whose
`technes.yaml` has a `workspace` key looks like a workspace, and a workspace
without one looks like a skill with no `SKILL.md`, so neither breach could ever
be reported by the key alone.

**Validator.** A directory with a `SKILL.md` is a skill. Otherwise one whose
`technes.yaml` has `workspace`, `format` or `person`, or is beside `skills/` or
`acts/`, is a workspace. With `technes.yaml` alone it is a skill missing its
`SKILL.md`. With neither file there is nothing to check.

**Could say.** "A directory that holds a `SKILL.md` is a skill whatever its
`technes.yaml` says."

**Settled.** *Conformance* says that a directory with a `SKILL.md` is a skill,
and one without it that has a `technes.yaml` is a workspace. The validator also
went by other keys, and was changed.

### 18. "The walk always ends" holds only when digests match (minor)

**Text.** "The walk always ends: a reference holds the digest of the version it
names, so no two versions can each name the other." (Renaming, merging and
splitting)

**Unclear.** It holds for references that match. In a workspace where a file was
changed, `a/v1` can name `b/v1` and `b/v1` name `a/v1`, one with a digest that no
longer matches. A reader that follows paths loops. The text doesn't say whether a
walk goes on through a reference that doesn't match.

**Validator.** Doesn't walk. It reports the mismatch and lists only what each
version names itself.

**Could say.** "A reader stops at a reference whose digest does not match, and
says so."

**Settled.** *Renaming, merging and splitting* says that a reader doesn't follow
a reference whose digest doesn't match, and says that it stopped there.

### 19. A version reference in `adapted_from` is never checked (minor)

**Text.** "The entry is then a version reference, such as
`search-web/v3/search-web@sha256:…`." (Skills from elsewhere) "a validator MUST
report a version reference, in an act or in `supersedes`". (Version references)
"except a version reference to a version that should be in the workspace".
(Conformance)

**Unclear.** A version reference in `adapted_from` to a version that isn't in the
workspace: the second passage leaves it out, the third seems to take it in. The
same version under both `supersedes` and `adapted_from` contradicts itself, and
nothing says so.

**Validator.** Never looks inside `adapted_from`, which is "opaque to a
validator".

**Could say.** "A validator does not check an `adapted_from` entry, even one in
the form of a version reference."

**Settled.** *Skills from elsewhere* says that a validator doesn't check an
entry against the workspace, as the validator already had it. One entry in both
fields is a warning, which is new.

### 20. When has a version or an act been written? (ambiguous)

**Text.** "Once a version is written, a writer MUST NOT change, add, rename or
remove any of its files." (Versions) "The later branch renumbers its version, and
rewrites the version's acts". (Versions, informative) "A writer MUST NOT edit,
move or remove an act." (`ACT`) "Late acts are given new ids, and keep their
`timestamp`, before the branch is merged." (Sharding)

**Unclear.** The last sentence, which is normative, tells a writer to do what the
one before forbids. Case: a person's `standing` act on a branch is rewritten by a
harness to name a new path and digest. It still reads as the person's own act,
about files they never approved under that reference.

**Validator.** Can't see it, so checks nothing.

**Could say.** "A version or an act is written when it reaches the workspace's
shared history. Before that, only the two changes named here may be made to it."

**Settled.** *Versions* and *`ACT`* say that both are written once they are
shared, and that until then whoever wrote one may correct or drop it.
Renumbering drops the person's own acts, and they decide again.

## Standing

### 21. Which faulty acts are skipped (blocking)

**Text.** "a reader MUST skip an invalid one. The version's current standing is
that of its latest valid act." (Current standing) "A validator MUST report an act
that breaks either of the first two rules as invalid." (Whose act it is)

**Unclear.** *Invalid* is defined only for the two rules about whose act it is.
Nothing says whether an act counts when it is faulty in another way: `type: note`,
no `source`, a `timestamp` with an offset, an id that isn't version 7, or a file
in the wrong month. Case: the person's `retired` act sits in `acts/2026-11/`
though its id is from December. Is the version retired? An act with no
`timestamp` can't even be put in order.

**Validator.** An act with any breach in its fields or its place doesn't count,
and is listed with the reason.

**Could say.** "An act is valid when it follows every rule in `ACT` and
Sharding, names a version whose files match, and is allowed by Whose act it is."

**Settled.** *`ACT`* says what makes a file an act: its form, its place and its
dates. Anything else is not an act, is a breach, and may be removed. *Invalid*
is kept for the rules about whose act it is.

### 22. Standing when the files have changed (blocking)

**Text.** "A version is identified by its skill path together with a digest of
its files". (Version references) "A version's acts are read in order".
(Current standing)

**Unclear.** Case: `search-web/v1` was made `standing`, then one word of its
`SKILL.md` was edited. The validator reports the act's reference. But what does a
reader say the standing of `search-web/v1` is? By path it is `standing`. By
identity, the files there are a version no act names, so they have none. A reader
that goes by path presents as approved something nobody approved, which is what
"what was approved is what runs" is meant to prevent.

**Validator.** An act whose digest doesn't match doesn't count. The version at
that path has no standing from it, and the act is listed with that reason.

**Could say.** In Current standing: "A version's acts are those whose `skill`
names both its path and its present digest. An act whose digest differs gives the
files there no standing."

**Settled.** *Current standing* says that standing is for the files an act
names. An act with another digest gives the files there no standing, as the
validator already had it.

### 23. One invalid act makes a workspace invalid for good (blocking)

**Text.** "A writer MUST NOT edit, move or remove an act. A mistaken act is
answered by another act." (`ACT`) "A validator MUST report an act that breaks
either of the first two rules as invalid." (Whose act it is) "valid when a
validator has no breach to report". (Conformance)

**Unclear.** Case: a harness retires a `standing` version. The act is skipped, so
no harm is done, and the person may even answer it. But it can't be removed, so
every later validation fails, and one used as a gate in CI stays red. It can
happen with nobody at fault: the person decides on a branch on 1 December, the
harness writes `trial` on `main` on 3 December, and merging makes the second
invalid. Is the report a breach, or is an invalid act a lasting fact that a valid
workspace may hold?

**Validator.** Reports a breach, because a rule was broken.

**Could say.** "An invalid act is a breach", with a way to settle it; or "An
invalid act is reported as a warning: it has no effect, and a workspace that
holds one can be valid."

**Settled.** *Whose act it is* makes an invalid act a warning, so a workspace
that holds one can be valid. The validator reported a breach and was changed.

### 24. The digest mismatch can't be answered either (ambiguous)

**Text.** "a validator MUST report a version reference, in an act or in
`supersedes`, whose path is not in the workspace, or whose digest is not that of
the files there. The second means that the files were changed after the reference
was written." (Version references)

**Unclear.** It can also mean that the reference was written wrongly: a harness
that mistypes or computes a wrong digest leaves an act that nothing can correct,
since neither the act nor the files may change. This is item 23 again, for a
different fault.

**Validator.** Breach. The message says the digests differ and not why.

**Could say.** "The second means that the files were changed, or that the
reference was wrong when written." And say how a wrong act is answered.

**Settled.** *Version references* says that the reference may have been wrong
when written, and that it is a breach either way. It is corrected before the act
is shared.

### 25. An act with a `model` and no `harness` (ambiguous)

**Text.** "Its `source.author` equals the workspace's `person`, and it has
neither `harness` nor `policy`." (Whose act it is) "`model` … only when a model
took part". (`ACT`)

**Unclear.** Case: `author` is the person, `model: claude-opus-5-5`, no harness.
By the definition it is the person's own act. But a model took part, and the
informative note says the person's act is written "without a model in between".

**Validator.** Counts it as the person's decision, as defined.

**Could say.** "…and it has none of `harness`, `model` and `policy`." Or "A
`model` MUST NOT appear without a `harness`."

**Settled.** *`ACT`* says that `model` isn't there without `harness`, and such a
file is not an act. The validator counted it as the person's decision and was
changed.

### 26. A colleague acting by hand has no harness to name (ambiguous)

**Text.** "A writer MUST write `harness` on every act the person did not perform
directly". (`ACT`) "Anyone else is bound as a harness is. A colleague who writes
in the workspace may … draft, try and retire versions they wrote". (Whose act it
is)

**Unclear.** Everywhere else in the section "the person" is the workspace's
`person`. Read so, a colleague who presses a button must name a harness, and an
act by another `author` without one is a breach that shows in the files. But no
software performed it on its own.

**Validator.** Accepts an act with another `author` and no `harness`. Such an act
isn't a decision anyway.

**Could say.** "…on every act that no individual performed directly".

**Settled.** *`ACT`* asks for `harness` on every act that no individual
performed by hand, and says that someone who acts by hand is the `author`. The
validator already accepted such an act.

### 27. A misspelt `harness` makes an act the person's (ambiguous)

**Text.** "Readers MUST accept any order, and MUST ignore a field the profile
does not define." (`ACT`)

**Unclear.** `source: {author: <person>, harnes: claude}`: the unknown key is
ignored, and what's left is the person's own decision. The one signal that keeps
a harness's act from being the person's is the absence of a key, so ignoring a
typo turns it the dangerous way.

**Validator.** Ignores it, as told.

**Could say.** "`source` MUST NOT have a key other than these three", or "A
validator SHOULD warn about an unknown key in `source`".

**Settled.** *`ACT`* says that `source` has no key but its three, and that none
of them may be beside it. The validator ignored the key, and was changed to
report a breach. Any other unknown field in an act is now a warning.

### 28. Who wrote a version isn't recorded (ambiguous)

**Text.** "For a version it wrote, and for which there is no decision yet, a
harness may write `drafted`, `trial` and `retired` acts". (Whose act it is)

**Unclear.** No file says who wrote a version, so nobody reading the workspace can
apply this rule, and neither can a harness in a later session. The first act's
`source` is a hint, but that act is only a SHOULD. The text says a validator
reports the first two rules, and doesn't say why not this one.

**Validator.** Doesn't check it.

**Could say.** "A version was written by the `source` of its first act", or "No
file records who wrote a version, so this is a rule for writers."

**Settled.** *Whose act it is* says that a version's first act is what a writer
goes by, and that this is a rule for writers. A validator doesn't report it, and
the act is valid.

### 29. "Names that decision" when there are several (minor)

**Text.** "When the act follows a decision, the report names that decision as
well." (Whose act it is)

**Unclear.** The person made a version `trial`, then `standing`; a harness then
retires it. Which decision is named?

**Validator.** Names the latest one before the act.

**Could say.** "…names the latest decision before it".

**Settled.** *Whose act it is* says that the report names the latest decision
before the act, as the validator already did.

### 30. An act dated in the future already counts (ambiguous)

**Text.** "The version's current standing is that of its latest valid act."
(Current standing) "A validator warns on an id or a `timestamp` later than now".
(Sharding)

**Unclear.** An act with `timestamp: 2036-…` from a wrong clock is only warned
about, and stays the latest for ten years: nothing the person decides before then
has any effect. "Two or more months" fails an id, and not a `timestamp`.

**Validator.** Warns and counts it.

**Could say.** "A reader passes over an act whose `timestamp` is later than now",
and fail a `timestamp` as an id is failed.

**Settled.** *`ACT`* says that a file with a `timestamp` more than 24 hours
ahead is not an act. The validator counted one with a warning and was changed.

### 31. "Newest" version (minor)

**Text.** "a reader that offers only one offers the newest." (Current standing)

**Unclear.** The highest number, or the one made `standing` last? If the person
goes back to `v1` while `v2` is still `standing`, they differ.

**Validator.** Doesn't choose; it reports every version's standing.

**Could say.** "…offers the one with the highest version number".

**Settled.** *Current standing* says the highest version number.

### 32. Types of `harness` and `model`, and `source` itself (minor)

**Text.** "`source` MUST have at least one of `author` and `harness`". (`ACT`)

**Unclear.** Neither is said to be a string, or not to be empty. `harness: ""` is
present, yet names nothing, and its presence decides whose act it is.

**Validator.** `author`, `harness`, `model` and `policy` must be strings that
aren't empty when present. Otherwise the act is in breach and doesn't count.

**Could say.** "Each is a string that is not empty."

**Settled.** *`ACT`* says that each is a string that is not blank, as the
validator already had it.

### 33. Timestamps at the edges of RFC 3339 (minor)

**Text.** "an RFC 3339 `date-time` in UTC with `Z`, at seconds precision."
(`ACT`)

**Unclear.** RFC 3339 allows a lowercase `t` and `z`, and `23:59:60` for a leap
second. Ordering as text works only when the case is fixed.

**Validator.** Requires uppercase `T` and `Z`, and accepts second 60 only at
23:59.

**Could say.** "of the form `2026-12-08T09:14:37Z`, with uppercase `T` and `Z`".

**Settled.** *`ACT`* gives one form, with no leap second. The validator accepted
one and was changed.

## File Layout

### 34. Files under `acts/` that aren't acts (ambiguous)

**Text.** "A validator MUST report a file under `acts/` that is not at the path
its id derives". (Sharding) "`count`, the number of files in the month's
directory." (`index.yaml`)

**Unclear.** Cases: `acts/.gitkeep`, which a new workspace needs if git is to keep
the directory; `acts/2026-12/.DS_Store`; `acts/README.md`. They have no id, so
they're at no derived path. And read literally, a `.DS_Store` in a sealed month
changes the count and fails validation.

**Validator.** Takes it literally: each is a breach, and counts as a file.

**Could say.** "`acts/` holds act files and nothing else", or "A file whose name
does not begin `act_` and end `.yaml` is ignored, and not counted".

**Settled.** *`ACT`* says that names beginning with a dot are passed over and
not counted, and that anything else under `acts/` that isn't an act is a breach.
The validator counted every file and was changed.

### 35. Is a missing or stale index a breach? (blocking)

**Text.** "The index is a cache of the acts". "A consumer MUST NOT return a wrong
answer because the index is missing or stale". (`index.yaml`) "Validation then
fails". (Sharding)

**Unclear.** The text says what a validator does when a sealed month's count
differs, and nothing about the rest. Cases: there is no `index.yaml`; the root
lacks an act written a minute ago; the root lists an act that isn't there; a
month has just sealed and has no segment yet. Every one of them is ordinary
between writing an act and rebuilding.

**Validator.** Warns on all of these. It reports as breaches a sealed month that
disagrees with its `count` or its segment, and an index file that isn't in the
form described (not YAML, wrong `format`, extra or missing keys, unsorted).

**Could say.** "A missing or stale index is a warning. An index that disagrees
with a sealed month, or that isn't in this form, is a breach."

**Settled.** *`index.yaml`* lists what is only behind, which a validator warns
about, and says that a bad form or a segment that disagrees with its month is a
breach, as the validator already had it.

### 36. A late merge into a month with no segment isn't seen (ambiguous)

**Text.** "A late merge is detected by count." (Sharding) "A sealed month with no
acts has no segment." (`index.yaml`)

**Unclear.** A branch from October merges its only act in December, when main has
no October acts and so no segment and no count. That looks exactly like an index
that hasn't been rebuilt since October sealed. A rebuild then writes the segment,
and the late act is in for good.

**Validator.** Warns that the sealed month has no segment.

**Could say.** "A sealed month that has acts and no segment is a warning", or give
empty sealed months a segment with a count of 0 from the workspace's first month.

**Settled.** *`index.yaml`* says that this is an index that is behind, and no
fault: a segment protects what it lists, and there was none.

### 37. "Naming the files" needs more than the count (minor)

**Text.** "Validation then fails, naming the files." (Sharding)

**Unclear.** A count can't say which files are late, and a removed file can't be
named from a listing. The segment's entries can do both, but the text doesn't say
to compare them, and the segment itself may be missing.

**Validator.** Compares the month's file names with the segment's ids, and names
those on one side only. With no segment, it names every file in the month. It also
reports an act whose `skill`, `standing` or `timestamp` differs from its segment
entry, since neither may change.

**Could say.** "…naming the files that the segment does not list, and the ids it
lists that have no file".

**Settled.** *Sharding* says what the report names, and that an entry that
differs from its act is a breach, as the validator already had it.

### 38. An id with a broken clock also seals months (ambiguous)

**Text.** "A month is sealed once any act in the workspace was minted two or more
months after it." "fails on an id minted two or more months after its own current
month". (Sharding)

**Unclear.** Such an act can't be removed either (item 23). While it's there, does
it seal the current month for the rest of the checks?

**Validator.** Reports it, and leaves it out when working out which months are
sealed. Any other act with a version 7 id counts towards that, even one that is
faulty in some other way.

**Could say.** "An id that fails this way seals nothing." And say whether such an
act may be removed.

**Settled.** *Sharding* says that only an act seals a month. The validator let
an act that was faulty in another way seal one, and was changed. Such a file may
be removed.

### 39. Which parts of the index may be absent (minor)

**Text.** "The root lists the sealed segments and holds the entries for the open
months". (`index.yaml`)

**Unclear.** With no sealed month, is `segments` left out, or `[]`? And "Each
entry mirrors exactly" four fields: is a fifth a breach, where unknown keys are
ignored everywhere else?

**Validator.** `segments` and `entries` may be absent. An entry with other than
the four keys is a breach.

**Could say.** "Both lists are present, and `[]` when empty."

**Settled.** *`index.yaml`* says that both lists are always there, and that an
entry has exactly four keys. The validator accepted an index without them and
was changed.

### 40. The form of the workspace id (minor)

**Text.** "`id: 01a22f1d-…   # bare UUIDv7`". (`technes.yaml` at the workspace
root)

**Unclear.** The rule is only in a comment in an example. An act's id is
"lowercase canonical", and this one isn't said to be.

**Validator.** Requires the same lowercase canonical form.

**Could say.** In the prose: "`workspace.id` is a lowercase canonical UUID version
7."

**Settled.** *`technes.yaml` at the workspace root* says it in the text.

### 41. The example workspace is older than it is (minor)

**Text.** `workspace.id: 01a22f1d-9fcb-…` (`technes.yaml` at the workspace root),
and `acts/2026-10/`, "sealed". (File Layout)

**Unclear.** The workspace's id was minted on 1 December 2026, two months after
the acts it holds were. Nothing forbids that, but it made me look for a rule I
had missed. The example root index also lists one act where the layout shows
three.

**Validator.** Compares nothing with the time in the workspace's id.

**Could say.** Give the example an id from October, and list all three acts.

**Settled.** The example id is now from October, and the example index lists all
three acts.

## Raised by the writer and the readers

The items above came from building the validator. These came from building the
rest of the tool against the declared text, and none is settled. "Tool" says what
this one does.

### 42. Keeping a skill after its reason was withdrawn leaves no mark (ambiguous)

**Text.** "**It is reported, never acted on.** Staleness does not change a
version's standing." (Staleness)

**Unclear.** A person told that a reason was withdrawn can decide to keep the
skill as it is. They can write a second `standing` act, but nothing says that this
answers the report, so every reader goes on reporting the version. Case: one
reason of two is withdrawn as a mistake, and the practice still holds.

**Tool.** Reports it each time, and `technes decide` with no version offers it
again each time. `approved_after_withdrawal` says when the person's latest
approval came after the withdrawal, but not whether they knew of it.

**Could say.** "A reader MAY set apart a stale version whose latest decision is
later than the withdrawal, and MUST still report it." A new version without the
withdrawn reason is the other answer, and could be named as the usual one.

### 43. An act that the person asked for looks like the harness's own idea (ambiguous)

**Text.** "For a version it did not write it MUST NOT, unless the person asks it
to." (Whose act it is)

**Unclear.** Nothing in the act says that they asked. A validator can't report a
breach of this rule, and a person who reads the history can't see which it was.

**Tool.** `trial` and `retire` refuse such a version without `--on-request`, and
the act has no trace of the flag. An undefined field would be a warning to the
tool's own validator.

**Could say.** That this isn't recorded, as it says for other rules no file can
show. Or define a field for it.

### 44. A slow clock can't see that a month is sealed (minor)

**Text.** "A writer MUST NOT mint into a sealed month." and "Only an act seals a
month". (Sharding)

**Unclear.** A file whose id was minted two or more months after the current month
is not an act. So by a clock that is two months slow, the acts that sealed its
month aren't acts, and the month isn't sealed.

**Tool.** Refuses to write when any file under `acts/` has an id, in its own
month's directory, that would seal the current month if it were an act.

**Could say.** "A writer MUST NOT write an act while a file under `acts/` has an id
minted two or more months after the writer's own current month: one of the two
clocks is wrong."

### 45. A skill may be called `standing` (minor)

**Text.** "`skill://standing/search-web/SKILL.md` avoids that." (Serving over MCP,
informative)

**Unclear.** A skill called `standing` has versions at
`skill://standing/v1/standing/SKILL.md`. That is inside the path for the current
version of a skill called `v1`, and the overlap is the one the text warns of.

**Tool.** Serves the standing version of a skill called `standing`, and not its
versions on trial.

**Could say.** Use a first segment that no skill can be called, such as one with a
capital letter.

### 46. Whether a synthesis is a claim (minor)

**Text.** "A skill's `rests_on` lists the ids of such claims." (particulars,
informative)

**Unclear.** In particulars a synthesis reconciles claims, has an id of its own
that begins `syn_`, and can be retracted like a claim. The text doesn't say
whether a skill can rest on one.

**Tool.** Looks up an id that begins `syn_` as it does a claim id, through
`particulars show`, so a skill that rests on a retracted synthesis is reported as
stale with the synthesis's reason. Until it did, a synthesis was reported as
unresolved.

**Could say.** "or of a synthesis, which can be withdrawn in the same way."

### 47. An act doesn't say how the person gave it (minor)

**Text.** "Its `source.author` equals the workspace's `person`, and it has neither
`harness` nor `policy`." (Whose act it is)

**Unclear.** A person can give an answer in a terminal, or by a click in a view that
their client shows in a conversation with a model. Both acts have the person as
`author` and no `harness`, and nothing says which it was. A person who later finds
that a client let its model reach the view's buttons can't tell which of their acts
to look at again. Item 43 is alike: there the act doesn't show that the person asked.

**Tool.** Writes the same act from both, with no trace of the view. A `harness` would
be wrong, because the harness didn't decide, and would make the act invalid. An
undefined field would be a warning to the tool's own validator.

**Could say.** That an act doesn't record this. Or define an optional field for the
channel, which has no bearing on whose act it is.
