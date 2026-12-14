# technes validator

Checks a skill, or a workspace and every skill in it, against the technes
profile. It changes no file and doesn't use the network.

**The [technes README](https://github.com/nodelogicau/technes) decides what the
profile requires, not this validator.** Where they differ, either this is wrong
or the text needs to change. The places where the text left a choice, and the
choice made here, are in [SPEC-FEEDBACK.md](../SPEC-FEEDBACK.md).

It was built from the technes README at commit
`b2047c7010339148485c62aa6fc038de79c1befb`, which describes the draft
`technes/0.1`, and the Agent Skills specification at commit
`83021e2be457a9b6679148719c1f6074f0ad975e`. It has followed the README since,
and the settled items in the feedback say what changed.

## Running it

```
go install ./cmd/technes
technes validate [path] [--json]
```

The path is one skill's directory or a workspace. When it is left out, the
validator checks the workspace given by `--workspace` or `TECHNES_WORKSPACE`, else
the current directory if it is a skill or a workspace, else the nearest workspace
above it. A directory with a `SKILL.md` is checked as a skill, on its own,
even when it lies in a workspace: give the workspace's path to have its
references resolved.

| Exit code | Meaning |
|---|---|
| 0 | No breach. There may be warnings. |
| 4 | At least one breach. |
| 1 | No verdict: a file that can't be read, a path that is neither a skill nor a workspace, or a workspace or a skill on its own that follows a version of the profile other than `technes/0.1`. The reason is on standard error. |
| 2 | Bad arguments. |
| 5 | No path was given, and there is no workspace. |

These are the exit codes of the whole family. Before `validate` was one verb of
several, a breach was 1 and no verdict was 2.

## The JSON report

With `--json`, codes 0 and 4 come with one object on standard output. The others
print none. Every code but 0 comes with
`{"error": {"code": …, "message": …}}` on standard error.

| Field | Meaning |
|---|---|
| `path` | The path as given. |
| `kind` | `skill` or `workspace`. |
| `valid` | Whether there is no breach. |
| `findings` | Each with `level` (`breach` or `warning`), `file` (relative to the path), `section` (the README heading the rule is under) and `message`. Agent Skills rules are under `The Skill`, and their messages begin `Agent Skills:`. |
| `versions` | One for each version, or the one skill. |

Each version has:

| Field | Meaning |
|---|---|
| `skill` | The skill path, or the directory's name outside a workspace. |
| `profile` | The version declared, or `""` when none is, or none that can be read. |
| `digest` | The version digest, or `null` when the files can't be given one. |
| `standing` | The current standing, or `null` when there is none, or no workspace to look in. |
| `ignored_acts` | The acts about it that don't count: `file`, `id` and `reason`. |
| `supersedes` | What its `technes.yaml` names, always a list. |
| `adapted_from` | The same. |

An act whose `skill` names no version in the workspace is only in `findings`.
So is a skill in a workspace that doesn't declare the profile, which is not a
version.

An act that wasn't its author's to write is a warning that begins `invalid act:`.
It has no effect, so the exit code can still be 0. To stop a change that adds
one, look for that warning.

## What it does not check

These rules in the normative sections can't be checked from the files, or not
without a guess.

| Rule | Why not |
|---|---|
| **Conformance** | |
| The rules for what readers report and how (lineage, history, staleness, the newest `standing` version) | They are about a program's behaviour. |
| **`technes.yaml`** | |
| A URI is used where one is known | The files don't show what the writer knew. |
| No copy of a claim's statement, an episode's content or a quote | An entry or comment doesn't show where its words came from. |
| `drawn_from` names only things that happened, and the best record of each | References are opaque. |
| No reference that grants access | That is a guess. There is a warning for a URL with a password, or with a parameter named like a token or a signature. It gives the entry's place and not the entry, but the report's `adapted_from` has what the file has. |
| **Versions** | |
| A version's files never change | Only a digest in an act or a later `supersedes` can show it, and that is checked. With none there is a warning. |
| Each new version takes the next number | A gap is reported, through `supersedes`. A version removed from the end is seen only if something names it. |
| Running a skill doesn't write into its version | Only what was left there shows, as a digest that doesn't match. |
| A version that replaces another skill names it | The files don't show that it replaces one. |
| **Skills from elsewhere** | |
| A version made from another skill has `adapted_from`, with a digest where possible | The files don't show it was made from one. |
| An entry of `adapted_from` in the form of a version reference | It may name a version in another workspace, and the README says not to check it. |
| Reasons are carried over only where relied on | That is a judgement. |
| **Standing** | |
| Standing is not recorded in a version's files | Only a `standing` key in its `technes.yaml` is checked, as the README says. |
| **`ACT`** | |
| `harness` is there whenever nobody acted by hand, and `model` only when one took part | The act doesn't show who really wrote it. A misspelt or misplaced key is reported, and one left out isn't. |
| Ids come from a monotonic counter | One id doesn't show how it was made. |
| Acts are never edited, moved or removed once shared | Seen only where the index or a path disagrees, and the files don't show what is shared. |
| **Whose act it is** | |
| A harness or a colleague drafts, tries and retires only versions they wrote | No file proves who wrote a version, and the README says not to report it. |
| A policy is the person's, and its conditions are met | `policy` is opaque. |
| An act with no harness was really the person's | Nothing in the files proves it. |
| **Retirement** | |
| A retired version keeps its files and acts | As for versions and acts above. |
| **Staleness** | |
| Stale versions | Claims are outside the profile, and the validator resolves no reference to one. `technes stale` does. |
| Staleness isn't written down or acted on | No field is defined for it, and an act doesn't give its motive. |
| **`technes.yaml` at the workspace root** | |
| `person` names an individual, and doesn't change | It is opaque, and the files hold no history. |
| **Sharding** | |
| No act is minted into a sealed month | Seen only through the count or segment, not from the act. |
| **`index.yaml`** | |
| When a rebuild writes a segment, or refuses to | This only reads. It does check what a rebuild leaves. |

It also doesn't check the recommendations in the Agent Skills specification,
such as keeping `SKILL.md` under 500 lines.

## Where skills-ref differs from the specification

This validator follows the Agent Skills specification, and agrees with the
reference validator, `skills-ref` 0.1.0, except here:

- `skills-ref` accepts an empty `compatibility`, a `metadata` that isn't a map or
  holds values that aren't strings, and a file called `skill.md`. The
  specification doesn't.
- `skills-ref` refuses YAML it doesn't parse, such as a flow mapping, and takes
  `---` anywhere as the end of the frontmatter. This accepts both.
- `skills-ref` compares a name with its directory after Unicode normalisation.
  This compares them as written.
- `skills-ref` refuses a frontmatter field the specification doesn't define. The
  specification doesn't say to, so this accepts one with a warning.
- `skills-ref` accepts lowercase letters of any alphabet in a name. The
  specification can be read either way, so this accepts them with a warning.

## Tests

`go test ./...` runs them. The agreement tests use `skills-ref` from
`$SKILLS_REF`, or from `../venv/bin/skills-ref`, and are skipped without it. The
README's examples are copied into `internal/validate/testdata/readme`, and are
compared with the declared README in `testdata/profile`.

`scenarios_test.go` was added after the validator was built, by the README's
authors. It tests each scenario in the technes repository's `openspec/specs`, copied to
`testdata/profile/specs`, that can be decided from
the files, and gives a reason for each that can't. The builder had not seen
them, and as built it passed every one.

## What was read

- The technes README and the Agent Skills specification, at the commits above.
- The source of `skills-ref` and its validator tests, which came with the brief.
- The general standards the README cites, and the Go and `gopkg.in/yaml.v3`
  documentation, from memory. Nothing was fetched from the web except by Go's
  own module tooling.

The session this was written in also showed some things nobody asked for:

- the git status of the technes repository: its branch, the name of one modified
  file in a change called `build-validator-from-readme`, and the titles of its
  last five commits;
- usage instructions for the *particulars* and *intentions* tools, cut short, a
  one-paragraph description of *episodes*, and the names of those servers' tools.

None of it was opened further or used, and I don't know of a choice it
influenced. The instructions do mention an `index.yaml` that isn't edited by
hand, and exit codes of their own. The codes were chosen without reference to
them, and were changed to the family's later.

The validator's only dependency is `gopkg.in/yaml.v3`, a general YAML parser.
