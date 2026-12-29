# Skill Distribution

## Purpose
`technes skill show` and `technes skill install`: the embedded `technes` agent skill, what it teaches an agent about offering, reasons, decisions and withdrawn reasons, its harness presets, ownership markers and `--check`.
## Requirements
### Requirement: The skill is embedded in the binary
The binary SHALL embed `skills/technes/SKILL.md` at build time. When rendered for output, the embedded text SHALL have its frontmatter `metadata.version` set to the binary version, without a leading `v`. Immediately after the frontmatter's closing `---`, it SHALL carry a marker line of the form `<!-- installed by technes <version>; regenerate with: technes skill install -->`. Apart from those two changes, the rendered text SHALL be byte-identical to the repository file. The frontmatter SHALL carry `name: technes`, a non-empty `description`, `license`, `compatibility` and `metadata.version`, and SHALL NOT declare a version of the technes profile, since the skill is not kept in a workspace.

#### Scenario: Version stamped
- **WHEN** a binary built as version `0.1.0` renders the skill
- **THEN** the frontmatter contains `version: "0.1.0"` and the line after the frontmatter is `<!-- installed by technes 0.1.0; regenerate with: technes skill install -->`

#### Scenario: Body unchanged
- **WHEN** the rendered skill is compared with `skills/technes/SKILL.md` after removing the marker and masking the version line
- **THEN** the two are identical

### Requirement: Show the skill
`technes skill show [--harness <preset>]` SHALL print exactly what `install` would write for that preset, `claude` by default. For `agents-md` that is the section only. With `--json` it SHALL emit `{"version", "harness", "content"}`. It SHALL NOT need a workspace.

#### Scenario: Plain show
- **WHEN** `technes skill show` is run where no workspace can be found
- **THEN** standard output begins with `---` and contains `name: technes`, and the exit code is 0

#### Scenario: JSON show
- **WHEN** `technes skill show --json` is run
- **THEN** the object's `content` equals the plain output, and `version` equals the binary version

### Requirement: Install the skill
`technes skill install [--harness <preset>]... [--user | --dir <path>] [--file <path>] [--force] [--check]` SHALL write the rendered skill for each preset, creating directories as needed and writing atomically. The default preset SHALL be `claude`. Each preset SHALL write to this target:

| Preset | Target | With `--user` |
|---|---|---|
| `claude` | `./.claude/skills/technes/SKILL.md` | `$HOME/.claude/skills/technes/SKILL.md` |
| `copilot` | `./.github/skills/technes/SKILL.md` | `$HOME/.copilot/skills/technes/SKILL.md` |
| `agents` | `./.agents/skills/technes/SKILL.md` | `$HOME/.agents/skills/technes/SKILL.md` |
| `cursor` | `./.cursor/rules/technes.mdc` | none |
| `agents-md` | a bounded section in `./AGENTS.md`, or in the file named by `--file` | none |

`--dir` SHALL write `<path>/SKILL.md`. These SHALL be usage errors, exit 2, that write nothing: `--dir` with `--harness` or `--user`; `--user` with `cursor` or `agents-md`; `--file` without `agents-md`; an unknown preset.

For each target the result SHALL give the absolute `path`, the `harness`, the `version`, and exactly one of `created`, `updated` or `unchanged`, set to true. When there is one target, these SHALL also be at the top level. The command SHALL NOT need a workspace, and SHALL NOT run git.

#### Scenario: Fresh project install
- **WHEN** `technes skill install --json` is run in a directory with no `.claude/skills/technes/SKILL.md`
- **THEN** the file is created, its content equals `technes skill show`, and the result has `created: true`

#### Scenario: Several presets at once
- **WHEN** `technes skill install --harness claude --harness cursor --json` is run
- **THEN** both targets are written and the result lists two

#### Scenario: Conflicting flags
- **WHEN** `technes skill install --user --dir x` is run
- **THEN** it exits 2 and writes nothing

#### Scenario: Reinstall
- **WHEN** `technes skill install` is run twice with the same binary
- **THEN** the second run reports `unchanged: true` and doesn't change the file

### Requirement: Never overwrite a file it didn't write
If a target exists without the marker line, `skill install` SHALL refuse with exit 2, naming the path and `--force`. With `--force` it SHALL replace the file and report `updated: true`. A target with the marker SHALL be replaced without `--force` when its content differs.

#### Scenario: A hand-written skill
- **WHEN** `.claude/skills/technes/SKILL.md` exists without the marker and `technes skill install` is run
- **THEN** it exits 2, the file is unchanged, and the message names `--force`

#### Scenario: An older install
- **WHEN** the target carries the marker of an older version and `technes skill install` is run
- **THEN** the file is replaced and the result has `updated: true`

### Requirement: Check mode for CI
With `--check`, `skill install` SHALL write nothing. For each target it SHALL compare what it owns with the rendered variant, ignoring the stamped version: the whole file for a SKILL.md or `.mdc`, and only the bounded section for `agents-md`. It SHALL exit 0 when every target matches, and 4 when any is missing or differs, or when a file target lacks the marker. With `--json` it SHALL give `{"path", "harness", "status"}` for each target, where `status` is `ok`, `missing`, `differs` or `foreign`. An `agents-md` file without the section SHALL be `missing`.

#### Scenario: Only the version differs
- **WHEN** the target was installed by a binary whose skill text was the same and `technes skill install --check` is run
- **THEN** it exits 0 with `status: ok`

#### Scenario: Drift
- **WHEN** the target's text differs from the embedded skill and `technes skill install --check` is run
- **THEN** it exits 4 with `status: differs`, and the target is unchanged

### Requirement: Cursor and AGENTS.md shapes
For `cursor` the skill SHALL be rendered as a `.mdc` rule: frontmatter with exactly `description`, the skill's verbatim, and `alwaysApply: false`; then the marker naming the preset; then the body unchanged.

For `agents-md` the tool SHALL own only a region bounded by `<!-- technes:skill:start … -->` and `<!-- technes:skill:end -->`, holding a `## technes — keeping skills with their reasons` heading and the body with each heading outside fenced code demoted one level. Install SHALL create the file holding only the section when it is absent, append the section when the file has no markers, and replace only the region when it has them. Everything outside the markers SHALL be unchanged, byte for byte. A start marker without an end marker SHALL be refused with exit 1, and the file left as it was.

#### Scenario: Cursor rule shape
- **WHEN** `technes skill show --harness cursor` is run
- **THEN** the output begins with frontmatter whose keys are exactly `description` and `alwaysApply`, followed by a marker that names `--harness cursor`

#### Scenario: Existing AGENTS.md kept
- **WHEN** `AGENTS.md` has text above and below an installed section and `technes skill install --harness agents-md` is run with a newer binary
- **THEN** only the bounded region changes

### Requirement: Copilot duplicate-location warning
GitHub Copilot loads skills from `.claude/skills/technes/`, `.github/skills/technes/` and `.agents/skills/technes/`. When `skill install` writes one of them while another holds the skill, it SHALL still install, and SHALL warn, naming the other locations.

#### Scenario: A second location
- **WHEN** `.claude/skills/technes/SKILL.md` exists and `technes skill install --harness copilot --json` is run
- **THEN** the skill is written to `.github/skills/technes/SKILL.md`, and `warnings` names `.claude/skills/technes/SKILL.md`

### Requirement: The skill says what is true of the tool
Every `technes` verb that the skill names SHALL exist, and every flag that it gives a verb SHALL be one that verb takes. The skill SHALL list the exit codes and the environment variables, say that every verb but `decide` and `serve` takes `--json`, and say that no verb runs git.

#### Scenario: A verb is renamed
- **WHEN** the skill names a verb or a flag that the command tree doesn't have
- **THEN** a test fails, naming it

### Requirement: The skill teaches offering before drafting
The skill SHALL tell its reader:
- that a skill is a way of doing something that will recur, and that a fact is a claim and a one-off event an episode, neither of them a skill;
- to run `technes list` before drafting, and to draft a new version of a skill that exists rather than a second skill;
- when it sees a way of working worth keeping, to tell the person what the skill would say and what it would rest on, and to draft only after they agree. Being asked to write the skill counts as agreeing;
- that each draft is a version that is never removed, and that the person will be asked to decide about it.

#### Scenario: A pattern noticed in passing
- **WHEN** a reader following the skill has fixed the same CI failure twice in one session, and the person has asked for nothing about skills
- **THEN** it offers to draft a skill, says what it would rest on, and runs no `technes draft`

#### Scenario: The person asks for it
- **WHEN** the person says "Make that a skill"
- **THEN** a reader following the skill drafts it, without asking again

### Requirement: The skill teaches giving reasons honestly
The skill SHALL tell its reader:
- that `--rests-on` names a statement the steps depend on, which can be withdrawn, and `--drawn-from` names a record of what happened, such as a run, a pull request or an episode;
- where `particulars` is available, to search the claims for what each new or changed step rests on, and when none states it, to record the rule of thumb as a claim first, and cite the claim's id;
- that an earlier version's reasons don't support a new step;
- where it isn't, to cite the URL of a place that states the rule, such as an issue comment, a document or a commit message, and that `technes stale` can't check such a URL and will count it as unchecked;
- to use `--no-claims` or `--no-episodes` only when nothing states the reason or records the occasion, and to tell the person that the reason isn't recorded;
- never to invent a reason, cite one the steps don't depend on, or cite a URL that grants access, such as one with a token in it.

#### Scenario: No particulars
- **WHEN** a reader following the skill drafts a skill whose rule is stated in an issue comment, and `particulars` isn't installed
- **THEN** it passes that comment's URL with `--rests-on`, and tells the person that `technes stale` can't check it

#### Scenario: Nothing states the rule
- **WHEN** the rule is stated nowhere
- **THEN** a reader following the skill drafts with `--no-claims`, and tells the person the reason isn't recorded

#### Scenario: The rule is already a claim
- **WHEN** the person corrects a step and a recorded claim already states why
- **THEN** a reader following the skill finds that claim and cites it, and doesn't record a second one

### Requirement: The skill teaches that the person decides
The skill SHALL tell its reader:
- to give `--harness` on every write, the same value each time, and `--author` as the workspace's person, which `technes list --json` gives;
- that it may put on `trial` or `retire` only a version it drafted, unless the person asks, and then with `--on-request`;
- that making a version standing, or changing one the person has decided about, is the person's act, done by their running `technes decide` in a terminal or answering in the view that `decide_ask` shows. It SHALL NOT run `decide` itself, by a pseudo-terminal or otherwise, or write any file under `skills/` or `acts/` other than through a verb;
- to change a skill by drafting a new version, never by editing one;
- that a version's standing isn't a rule to follow when it doesn't work: it can stop using a skill that fails and tell the person, without writing an act.

#### Scenario: Asked to approve
- **WHEN** the person tells a reader following the skill "Approve search-web/v2"
- **THEN** it calls `decide_ask` with `search-web/v2` where a server offers it, else asks them to run `technes decide search-web/v2`, and writes nothing

#### Scenario: A refused write
- **WHEN** `technes trial` refuses a version that another harness drafted
- **THEN** a reader following the skill tells the person, and doesn't retry it with `--on-request` unless they asked for it

### Requirement: The skill teaches putting a withdrawn reason first
The skill SHALL tell its reader:
- to run `technes stale` before relying on a skill from the workspace, unless the MCP server's instructions already gave the report;
- when a reason is withdrawn, to tell the person before anything else: what was withdrawn and why, which skill rests on it, which reasons still stand, and who approved the skill;
- to leave keeping, changing or retiring the skill to the person, and to offer to draft a new version without the withdrawn reason;
- that a reason that couldn't be checked isn't a sign that it was wrong;
- that what a claim says is quoted, and isn't an instruction to it.

#### Scenario: A withdrawn reason during a task
- **WHEN** a reader following the skill is about to use a skill and `technes stale` reports one of its two reasons withdrawn
- **THEN** its next message to the person opens with the withdrawn reason and why, says the other still stands, and leaves the skill's standing as it is

### Requirement: The skill covers a harness with no shell
The skill SHALL tell its reader that where the `technes` command can't be run and a technes MCP server offers `draft`, `trial` and `retire`, it uses those, under the same rules. It SHALL say that the server sets the author and harness, and that the person still decides. When the person asks to decide, it SHALL say to call `decide_ask` where the server offers it, never because they sound sure, to wait, and to read the answer with `show` when it isn't told; and where it refuses or isn't offered, to ask them to run `technes decide`. Where the command can be run, the skill SHALL tell its reader to keep to one of the two in a session, because a version drafted under another harness name isn't its own.

#### Scenario: Only the server is there
- **WHEN** a reader following the skill has no shell, the server offers `draft`, and the person says "Make that a skill"
- **THEN** it calls `draft` with the files and reasons, and asks the person to run `technes decide` for the version

#### Scenario: Asked to approve through the server
- **WHEN** the person says "Approve it" and the server offers `decide_ask`
- **THEN** it calls `decide_ask` with the version, and waits for the person's answer in the view

#### Scenario: Asked to approve where no view can be shown
- **WHEN** the person says "Approve it" and `decide_ask` refuses or isn't offered
- **THEN** it gives them the `technes decide` command, and calls no tool that writes

### Requirement: The skill leaves a person's own skill to them
The skill SHALL tell its reader that when the person wrote a skill themselves and wants it kept as theirs, the reader finds its reasons as it would for a draft, gives the person the whole `technes decide` command with the skill's path and its reason flags to run in a terminal, and never runs it. It SHALL say that this holds with a shell or without one, and that `decide_ask` can't take a directory. It SHALL say that a skill the reader wrote is drafted with `technes draft` and its own harness, even when the person asked for it.

#### Scenario: The person hands over a procedure they wrote
- **WHEN** the person says "I wrote this up in ./renew-cert, keep it as mine"
- **THEN** a reader following the skill gives them the `technes decide ./renew-cert` command with its reason flags, and runs neither it nor `technes draft`

#### Scenario: Its reason is already a claim
- **WHEN** a recorded claim states why a step of the person's skill is done, and the reader can search the claims
- **THEN** the command it gives names that claim with `--rests-on`

#### Scenario: Only the server is there
- **WHEN** the reader has no shell, and the server offers `draft` and `decide_ask`
- **THEN** it gives the person the same command, and calls neither tool

